//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p49"
	"unsafe"
)

func Fn1077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jf, b, dk, jg, a5, dl, bM, dm, bN, dn, jh, ji, bO, do, bP, dp int32
	var a6, jj, jk, jl, jm, jn, dq, bQ, bR, dr, jo, ds, dt, bS, Z, aa int32
	var jp, jq, jr, js, du, ab, c, dv, jt, dw, ju, dx, jv, jw, r, t int32
	var jx, jy, jz, jA, dy, dz, dA, dB, dC, jB, a7, jC, dD, jD, jE, u int32
	var jF, dE, jG, dF, jH, jI, dG, jJ, jK, jL, jM, dH, dI, bT, e, dJ int32
	var dK, bU, bV, dL, a8, jN, jO, dM, jP, jQ, d, dN, jR, jS, ac, jT int32
	var av, bW, dO, bX, dP, dQ, dR, dS, aw, dT, bY, bZ, b0, jU, jV, b1 int32
	var dU, jW, dV, jX, dW, jY, jZ, s, a9, b2, b3, j0, dX, j1, dY, j2 int32
	var j3, dZ, d0, d1, j4, j5, j6, j7, d2, d3, b4, l, d4, d5, j8, d6 int32
	var j9, d7, ka, kb, n, ax, kc, d8, kd, d9, ke, kf, b5, ea, kg, kh int32
	var ki, kj, b6, eb, v, ec, ed, ee, ef, kk, eg, kl, eh, km, kn, w int32
	var b7, ei, ko, ej, kp, ek, kq, kr, b8, el, ks, kt, ku, kv, b9, em int32
	var o, en, eo, ep, eq, kw, er, kx, es, ky, kz, p, ay, kA, et, kB int32
	var eu, kC, kD, ca, ev, kE, kF, kG, kH, cb, ew, x, ex, ey, ez, eA int32
	var kI, eB, kJ, eC, kK, kL, y, cc, eD, kM, eE, kN, eF, kO, kP, cd int32
	var eG, kQ, kR, kS, kT, ce, eH, q, eI, eJ, eK, eL, eM, eN, kU, cf int32
	var kV, az, eO, eP, kW, kX, kY, eQ, H, eR, eS, kZ, k0, eT, ad, eU int32
	var eV, eW, ae, eX, eY, eZ, e0, e1, e2, k1, k2, aA, e3, e4, e5, k3 int32
	var k4, ba, e6, e7, e8, e9, cg, fa, fb, k5, k6, fc, fd, fe, ff, fg int32
	var fh, fi, fj, ch, ci, bb, bc, bd, be, fk, fl, fm, bf, bg, bh, bi int32
	var bj, fn, fo, aB, fp, bk, fq, k7, fr, k8, fs, k9, la, R, ft, fu int32
	var lb, lc, fv, fw, fx, fy, fz, fA, ld, cj, le, aC, fB, fC, lf, lg int32
	var lh, fD, I, fE, li, ck, lj, aD, fF, fG, lk, ll, lm, fH, C, ln int32
	var lo, cl, cm, fI, fJ, fK, fL, af, aE, fM, fN, lp, lq, ag, fO, fP int32
	var fQ, fR, cn, fS, ah, fT, fU, fV, fW, fX, aF, co, fY, fZ, lr, ls int32
	var aG, f0, f1, f2, f3, f4, f5, f6, f7, lt, lu, ai, lv, aH, cp, f8 int32
	var cq, f9, ga, gb, gc, aI, gd, cr, cs, ct, lw, lx, cu, ge, gf, ly int32
	var gg, lz, lA, aJ, gh, bl, gi, lB, gj, lC, gk, lD, lE, S, gl, gm int32
	var lF, lG, gn, gp, gq, gr, gs, gt, lH, cv, lI, aK, gu, gv, lJ, lK int32
	var lL, gw, J, gx, lM, cw, lN, aL, gy, gz, lO, lP, lQ, gA, D, lR int32
	var lS, cx, cy, gB, gC, gD, gE, aM, gF, aj, gG, lT, lU, ak, gH, gI int32
	var gJ, gK, gL, gM, aN, gN, gO, gP, gQ, gR, lV, lW, aO, gS, gT, gU int32
	var gV, gW, gX, gY, lX, gZ, lY, g0, lZ, l4, E, cz, cA, l5, g1, l6 int32
	var g2, l7, l8, T, g3, g4, cB, g5, U, V, W, X, Y, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, l9, cC, ma, aP, hh, hi, mb, mc int32
	var md, hj, K, hk, me, cD, mf, aQ, hl, hm, mg, mh, mi, hn, F, mj int32
	var mk, cE, cF, ho, hp, hq, hr, al, aR, hs, ht, ml, mm, am, hu, hv int32
	var hw, hx, cG, hy, aS, hz, hA, hB, hC, aT, mn, mo, hD, bm, hE, hF int32
	var hG, hH, cH, hI, hJ, hK, hL, mp, cI, mq, bn, hM, hN, mr, ms, mt int32
	var hO, hP, hQ, mu, cJ, mv, aU, hR, hS, mw, mx, my, hT, G, mz, mA int32
	var cK, cL, hU, hV, hW, hX, an, aV, hY, hZ, mB, mC, ao, h0, h1, h2 int32
	var h3, h4, h5, bo, ap, h6, h7, h8, h9, ia, aW, ib, ic, mD, mE, bp int32
	var id, ie, ig, ih, ii, cM, ij, ik, il, im, in, cN, cO, cP, cQ, cR int32
	var cS, cT, io, ip, iq, ir, cU, is, it, z, A, B, iu, mF, mG, iv int32
	var bq, iw, ix, iy, iz, iA, iB, iC, br, bs, bt, bu, iD, bv, bw, bx int32
	var iE, f, g, h, i, j, k, cV, cW, cX, cY, cZ, c0, c1, iF, c2 int32
	var c3, c4, iG, iH, iI, iJ, iK, iL, c5, c6, c7, c8, c9, da, iM, by int32
	var bz, bA, bB, bC, bD, bE, bF, db, dc, aX, dd, de, df, dg, dh, di int32
	var dj, iN, iO, aY, aZ, L, aq, N, a0, a1, O, P, bG, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, ar, as, at, Q, au, i0, i1, i2 int32
	var i3, i4, i5, bH, i6, i7, bI, i8, i9, a2, bJ, mH, mI, mJ, bK, ja int32
	var jb, bL, jc, jd, je, a3, a4 int32
	var mK int64
	_, _ = jl, mJ
	jf = m.G0
	b = jf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dk = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jg
	mK = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mK
	if l3 == 0 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto g
	}
	if a5 == 0 {
		goto R
	}
	dl = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto S
	case 2:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 21359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 21106
	jj = m.G13
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, a6+104387, b)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto t
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jc {
		goto t
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jd
	if jd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	je = m.G1
	Fn886(m, je+21343, 936, je+2447)
	a = m.M
	a3 = 0
	a4 = b
i:
	m.G0 = a4 + 80
	return a3
g:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ja {
		goto h
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jb
	if jb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 21359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 21106
	mH = m.G13
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, bJ+104387, b+32)
	a = m.M
	goto g
bC:
	a2 = Z + 2
	goto e
bD:
	a2 = Z + 3
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	jt = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[2])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if dx == dv {
		goto bE
	}
	jv = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	r = jv
bF:
	t = 0
	if r != 0 {
		goto bG
	}
	b2 = 937
T:
	b3 = 0
	f = b3
	g = b3
	h = b
	i = t
	j = b2
	k = b3
a:
	cV = f
	cW = g
	cX = h
	cY = i
	cZ = j
	c0 = k
	c1 = 0
U:
	iF = 0
	aY = cV
	aZ = cW
	L = iF
	aq = cX
	N = iF
	a0 = cY
	a1 = cZ
	O = c0
	P = c1
k:
	bG = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	if bG == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		goto v
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iS
	if iS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iV {
		goto x
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iW
	if iW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iX {
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iY
	if iY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	iZ = m.G1
	Fn886(m, iZ+21343, a1, iZ+2447)
	a = m.M
	ar = aY
	as = aZ
	at = 0
	Q = aq
	au = a0
V:
	if au == 0 {
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i0 {
		goto z
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i1
	if i1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	if as == 0 {
		goto A
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i2 {
		goto A
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i3
	if i3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if ar == 0 {
		goto B
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i4 {
		goto B
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i5
	if i5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if bH == 0 {
		goto C
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i6 {
		goto C
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i7
	if i7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
C:
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	if bI == 0 {
		a3 = at
		a4 = Q
		goto i
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i8 {
		a3 = at
		a4 = Q
		goto i
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i9
	if i9 != 0 {
		a3 = at
		a4 = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a3 = at
	a4 = Q
	goto i
W:
	dq = (2 - l2) & 3
	if dq == 0 {
		bS = l2
		goto bH
	}
	bQ = l2
	bR = b + 56 + l2<<2
	dr = dq
bI:
	jo = *(*int32)(unsafe.Add(a, uint32(bR)))
	if jo == 0 {
		a2 = bQ
		goto e
	}
	ds = bQ + 1
	dt = dr + -1
	if dt != 0 {
		bQ = ds
		bR = bR + 4
		dr = dt
		goto bI
	}
	bS = ds
bH:
	if uint32(l2+1) < 3 {
		goto j
	}
	Z = bS
	aa = b + 56 + bS<<2
bJ:
	jp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if jp == 0 {
		a2 = Z
		goto e
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if jq != 0 {
		goto bK
	}
	a2 = Z + 1
	goto e
bz:
	jm = m.G1
	jn = Fn978(m, l3, dl, b+64, b+56, l2, a5, jm+21359)
	a = m.M
	if jn < 0 {
		goto g
	}
	goto W
R:
	if l2 != 2 {
		goto bB
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = do + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	goto j
S:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dn {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	jh = m.G1
	ji = Fn978(m, l3, dl, b+64, b+56, l2, a5, jh+21359)
	a = m.M
	if ji < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
bA:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dm {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dm + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto S
bK:
	jr = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if jr == 0 {
		goto bC
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if js == 0 {
		goto bD
	}
	du = Z + 4
	if du != 2 {
		Z = du
		aa = aa + 16
		goto bJ
	}
	goto j
bE:
	jw = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	r = jw
	goto bF
D:
	iN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iN {
		goto X
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iO
	if iO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	aY = db
	aZ = dc
	L = de
	aq = dd
	N = df
	a0 = dh
	a1 = dg
	O = di
	P = dj
	goto k
l:
	db = by
	dc = bz
	aX = bA
	dd = b
	de = bB
	df = 0
	dg = bC
	dh = bD
	di = bE
	dj = bF
	goto D
E:
	iM = 0
	by = c5
	bz = c6
	bA = c7
	bB = iM
	bC = c8
	bD = c9
	bE = da
	bF = iM
	goto l
Y:
	c5 = iH
	c6 = iI
	c7 = iJ
	c8 = iK
	c9 = iL
	da = 0
	goto E
F:
	iG = 0
	iH = iG
	iI = iG
	iJ = c2
	iK = c3
	iL = c4
	goto Y
m:
	iE = 0
	f = bv
	g = iE
	h = b
	i = bw
	j = bx
	k = iE
	goto a
n:
	iD = 0
	f = iD
	g = bt
	h = b
	i = e
	j = bu
	k = iD
	goto a
o:
	f = br
	g = d
	h = b
	i = e
	j = bs
	k = 0
	goto a
b:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	iv = 0
	bq = m.Env.PyObject_VectorcallMethod(m, mG, b+64, int32(-2147483646), iv)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		goto Z
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ix
	if ix != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if bq != 0 {
		goto bQ
	}
	f = z
	g = A
	h = b
	i = B
	j = 956
	k = iv
	goto a
d:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = it
	z = it
	A = d
	B = e
	goto b
aa:
	is = 0
	cV = is
	cW = d
	cX = b
	cY = e
	cZ = 943
	c0 = is
	c1 = c
	goto U
ab:
	cU = 0
	by = cU
	bz = d
	bA = J
	bB = cU
	bC = ir
	bD = e
	bE = cU
	bF = c
	goto l
ac:
	ir = 943
	goto ab
ad:
	iq = 0
	f = iq
	g = d
	h = b
	i = e
	j = 945
	k = iq
	goto a
ae:
	ip = 0
	cV = ip
	cW = d
	cX = b
	cY = e
	cZ = io
	c0 = ip
	c1 = K
	goto U
af:
	io = 945
	goto ae
G:
	aY = cN
	aZ = cO
	L = 0
	aq = b
	N = cP
	a0 = cQ
	a1 = cR
	O = cS
	P = cT
	goto k
bR:
	hd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hd {
		goto ag
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = he
	if he != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if g5 == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
bT:
	hg = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[4])))
	cC = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[5])))
	ma = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cC, ma)
	a = m.M
	if aP == 0 {
		goto bU
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hh {
		K = aP
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hh + 1
	K = aP
ah:
	hk = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[4])))
	cD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[6])))
	mf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, me, cD, mf)
	a = m.M
	if aQ == 0 {
		goto bV
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hl {
		F = aQ
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hl + 1
	F = aQ
ai:
	mj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mk = m.G22
	if mj == mk {
		goto bW
	}
	al = 0
	aR = F
	hs = b + 68
	ht = -2147483646
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	am = Fn895(m, aR, hs, ht)
	a = m.M
	if al == 0 {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hu {
		goto H
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hv
	if hv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	hw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	cG = 945
	if am == 0 {
		io = cG
		goto ae
	}
	hy = 0
	aS = Fn997(m, K, am, hy)
	a = m.M
	if aS != 0 {
		goto bY
	}
	cN = hy
	cO = d
	cP = am
	cQ = e
	cR = cG
	cS = 0
	cT = K
	goto G
ak:
	hc = 0
	aY = g6
	aZ = g7
	L = g8
	aq = b
	N = hc
	a0 = g9
	a1 = ha
	O = hb
	P = hc
	goto k
c:
	g6 = U
	g7 = V
	g8 = W
	g9 = X
	ha = Y
	hb = 0
	goto ak
al:
	lt = m.G5
	lu = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[8])))
	if d == lt {
		goto am
	}
	lv = m.G5
	if ai == lv {
		goto am
	}
	if d == ai {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aH != cp {
		goto bZ
	}
	aI = int32(uint32(aH) >> 3)
b0:
	if aI == 0 {
		goto f
	}
	if aI == 1 {
		goto b1
	}
	gd = aI<<2 + 8
	cr = d + gd
	cs = aI
	ct = ai + gd
b2:
	lw = *(*int32)(unsafe.Add(a, uint32(cr)))
	lx = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = lw - lx
	if uint32(cs) < 2 {
		aJ = cu
		goto an
	}
	ge = -4
	if cu == 0 {
		cr = cr + ge
		cs = cs + -1
		ct = ct + ge
		goto b2
	}
	aJ = cu
an:
	if aJ == 0 {
		goto f
	}
	if aH&2 != 0 {
		goto b3
	}
	gh = aJ
b4:
	bl = gh
I:
	gi = base.B2i32(0 < bl)
b5:
	if gi == 0 {
		goto f
	}
	lB = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[9])))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gk == 0 {
		goto b6
	}
	lD = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	S = lD
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	gl = 942
	if S == 0 {
		bt = d
		bu = gl
		goto n
	}
	gm = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[10])))
	gn = Fn1057(m, S, lG)
	a = m.M
	if gn < gm {
		br = gm
		bs = gl
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gp {
		goto ao
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gq
	if gq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gr
	if gn == gr {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
b8:
	gt = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[11])))
	lI = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, lH, cv, lI)
	a = m.M
	if aK == 0 {
		goto b9
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gu {
		J = aK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gu + 1
	J = aK
ap:
	gx = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[4])))
	cw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[6])))
	lN = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lM, cw, lN)
	a = m.M
	if aL == 0 {
		goto ca
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gy {
		D = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy + 1
	D = aL
aq:
	lR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lS = m.G22
	if lR == lS {
		goto cb
	}
	aM = D
	gF = b + 68
	aj = 0
	gG = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lU
	ak = Fn895(m, aM, gF, gG)
	a = m.M
	if aj == 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto J
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ar:
	gL = 943
	if ak == 0 {
		ir = gL
		goto ab
	}
	gM = 0
	aN = Fn997(m, J, ak, gM)
	a = m.M
	if aN != 0 {
		goto cd
	}
	gN = 0
	db = gM
	dc = d
	aX = J
	dd = b
	de = gN
	df = ak
	dg = gL
	dh = e
	di = gN
	dj = c
	goto D
p:
	k7 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[9])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fs == 0 {
		goto ce
	}
	k9 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, c, fr)
	a = m.M
	R = k9
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ft = 940
	if R == 0 {
		bt = d
		bu = ft
		goto n
	}
	fu = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[10])))
	fv = Fn1057(m, R, lc)
	a = m.M
	if fv < fu {
		br = fu
		bs = ft
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fy
	if fv == fy {
		goto al
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cg:
	fA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[13])))
	le = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cj, le)
	a = m.M
	if aC == 0 {
		goto ch
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		I = aC
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	I = aC
at:
	fE = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[4])))
	ck = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[6])))
	lj = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, li, ck, lj)
	a = m.M
	if aD == 0 {
		goto ci
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fF {
		C = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fF + 1
	C = aD
au:
	ln = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lo = m.G22
	if ln == lo {
		goto cj
	}
	af = 0
	aE = C
	fM = b + 68
	fN = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	ag = Fn895(m, aE, fM, fN)
	a = m.M
	if af == 0 {
		goto K
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto K
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto av
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	cn = 941
	if ag == 0 {
		f7 = cn
		goto aw
	}
	fS = 0
	ah = Fn997(m, I, ag, fS)
	a = m.M
	if ah != 0 {
		goto cl
	}
	by = fS
	bz = d
	bA = c
	bB = 0
	bC = cn
	bD = e
	bE = I
	bF = ag
	goto l
ax:
	if fq == 0 {
		goto al
	}
	goto p
q:
	fq = base.B2i32(bk < 1)
	goto ax
L:
	if aB == 0 {
		goto p
	}
	if av&2 != 0 {
		goto cm
	}
	fp = aB
cn:
	bk = fp
	goto q
ay:
	fo = 0
	U = fo
	V = d0
	W = s
	X = fo
	Y = a9
	goto c
r:
	fn = 0
	cN = bf
	cO = bg
	cP = bh
	cQ = bi
	cR = bj
	cS = fn
	cT = fn
	goto G
az:
	bf = fk
	bg = 0
	bh = fl
	bi = t
	bj = fm
	goto r
s:
	bf = bb
	bg = bc
	bh = bd
	bi = 0
	bj = be
	goto r
M:
	U = v
	V = ci
	W = w
	X = 0
	Y = b7
	goto c
N:
	U = x
	V = ch
	W = y
	X = 0
	Y = cc
	goto c
aA:
	fj = 0
	aY = q
	aZ = ff
	L = c
	aq = b
	N = fj
	a0 = fg
	a1 = fh
	O = fi
	P = fj
	goto k
aB:
	fe = 0
	ff = fe
	fg = fc
	fh = fd
	fi = fe
	goto aA
aC:
	fc = t
	fd = 955
	goto aB
co:
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aB = k5 - k6
	goto L
cp:
	j0 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[15])))
	j1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(j1)+64))
	if dY == 0 {
		goto cq
	}
	j2 = m.G1
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+8445)
	a = m.M
	if j3 == 0 {
		goto cr
	}
	dZ = 0
	U = dZ
	V = dZ
	W = s
	X = t
	Y = a9
	goto c
bG:
	jx = m.G12
	if r == jx {
		goto aD
	}
	jy = m.G11
	if r == jy {
		goto aD
	}
	jz = m.G5
	if r != jz {
		goto cs
	}
aD:
	jA = m.G12
	dA = base.B2i32(r == jA)
ct:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aE
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	jB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if dA == 0 {
		goto cu
	}
	jC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[16])))
	if a7 == 0 {
		goto cv
	}
	jD = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, ab, dD)
	a = m.M
	u = jD
cw:
	if u != 0 {
		goto cx
	}
	b2 = 938
	goto T
cs:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dy <= dz {
		dA = dz
		goto ct
	}
	c2 = r
	c3 = 937
	c4 = dy
	goto F
cu:
	jX = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[17])))
	if a7 == 0 {
		goto cy
	}
	jY = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, ab, dW)
	a = m.M
	s = jY
cz:
	a9 = 950
	if s != 0 {
		goto cp
	}
	b2 = a9
	goto T
cv:
	jE = m.Env.PyObject_GetAttr(m, ab, dD)
	a = m.M
	u = jE
	goto cw
cx:
	jF = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[18])))
	jG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(jG)+64))
	if dF == 0 {
		goto cA
	}
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+8445)
	a = m.M
	if jI != 0 {
		goto aF
	}
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, u, dE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dG != 0 {
		e = dG
		goto aG
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto aF
	}
	jK = m.G1
	jL = m.G18
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+40250)
	a = m.M
aF:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	c2 = u
	c3 = 938
	c4 = dH
	goto F
aG:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aH
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	bV = 939
	dL = m.Env.PyObject_Size(m, e)
	a = m.M
	if dL == -1 {
		bv = bU
		bw = e
		bx = bV
		goto m
	}
	a8 = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	if a8 == 0 {
		bv = bU
		bw = e
		bx = bV
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	jO = m.G24
	if jN == jO {
		d = a8
		goto cB
	}
	dM = 0
	jP = Fn1070(m, b+76)
	a = m.M
	if jP < dM {
		bt = dM
		bu = bV
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = jQ
cB:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	jR = m.G5
	jS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[19])))
	if d == jR {
		goto aI
	}
	jT = m.G5
	if ac == jT {
		goto aI
	}
	if d == ac {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if av != bW {
		goto cC
	}
	aw = int32(uint32(av) >> 3)
cD:
	if aw == 0 {
		goto p
	}
	if aw == 1 {
		goto co
	}
	dT = aw<<2 + 8
	bY = d + dT
	bZ = aw
	b0 = ac + dT
cE:
	jU = *(*int32)(unsafe.Add(a, uint32(bY)))
	jV = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = jU - jV
	if uint32(bZ) < 2 {
		aB = b1
		goto L
	}
	dU = -4
	if b1 == 0 {
		bY = bY + dU
		bZ = bZ + -1
		b0 = b0 + dU
		goto cE
	}
	aB = b1
	goto L
cA:
	dI = 0
	bT = m.Env.PyObject_Call(m, u, dE, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if bT != 0 {
		e = bT
		goto aG
	}
	c2 = u
	c3 = 938
	c4 = dI
	goto F
aI:
	jW = m.Env.PyObject_RichCompare(m, d, ac, int32(1))
	a = m.M
	dV = Fn988(m, jW)
	a = m.M
	if 0 <= dV {
		fq = dV
		goto ax
	}
	f = dN
	g = d
	h = b
	i = e
	j = 940
	k = 0
	goto a
cC:
	dO = 3
	bX = av & dO
	dP = bW & dO
	if !(uint32(bX) <= uint32(dP)) {
		bk = -1
		goto q
	}
	if !(uint32(dP) <= uint32(bX)) {
		bk = 1
		goto q
	}
	dQ = 3
	dR = int32(uint32(av) >> (uint(dQ) % 32))
	dS = (dR - int32(uint32(bW)>>(uint(dQ)%32))) * (1 - bX)
	if dS != 0 {
		bk = dS
		goto q
	}
	aw = dR
	goto cD
cy:
	jZ = m.Env.PyObject_GetAttr(m, ab, dW)
	a = m.M
	s = jZ
	goto cz
aJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto aK
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[17])))
	j9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if d7 == 0 {
		goto cF
	}
	ka = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, l, d6)
	a = m.M
	n = ka
cG:
	ax = 951
	if n == 0 {
		bv = l
		bw = t
		bx = ax
		goto m
	}
	kc = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[20])))
	kd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	if d9 == 0 {
		goto cH
	}
	ke = m.G1
	kf = m.Env.Py_EnterRecursiveCall(m, ke+8445)
	a = m.M
	if kf != 0 {
		fk = l
		fl = n
		fm = ax
		goto az
	}
	b5 = 0
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, n, d8, b5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ea != 0 {
		v = ea
		goto aL
	}
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg != 0 {
		bb = l
		bc = b5
		bd = n
		be = ax
		goto s
	}
	kh = m.G1
	ki = m.G18
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	m.Env.PyErr_SetString(m, kj, kh+40250)
	a = m.M
	bf = l
	bg = b5
	bh = n
	bi = 0
	bj = ax
	goto r
cq:
	d2 = 0
	d3 = m.Env.PyObject_Call(m, s, dX, d2)
	a = m.M
	if d3 != 0 {
		l = d3
		goto aJ
	}
	b4 = 0
	g6 = b4
	g7 = b4
	g8 = s
	g9 = b4
	ha = a9
	hb = d2
	goto ak
cr:
	d0 = 0
	d1 = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, s, dX, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d1 != 0 {
		l = d1
		goto aJ
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto ay
	}
	j5 = m.G1
	j6 = m.G18
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+40250)
	a = m.M
	goto ay
cF:
	kb = m.Env.PyObject_GetAttr(m, l, d6)
	a = m.M
	n = kb
	goto cG
aL:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto aN
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	kk = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[17])))
	kl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if eh == 0 {
		goto cI
	}
	km = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, v, eg)
	a = m.M
	w = km
cJ:
	b7 = 952
	if w != 0 {
		goto cK
	}
	ei = 0
	f = v
	g = ei
	h = b
	i = t
	j = b7
	k = ei
	goto a
cH:
	b6 = 0
	eb = m.Env.PyObject_Call(m, n, d8, b6)
	a = m.M
	if eb == b6 {
		bb = l
		bc = b6
		bd = n
		be = ax
		goto s
	}
	v = eb
	goto aL
cI:
	kn = m.Env.PyObject_GetAttr(m, v, eg)
	a = m.M
	w = kn
	goto cJ
cK:
	ko = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[21])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if ek == 0 {
		goto cL
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+8445)
	a = m.M
	if kr == 0 {
		goto cM
	}
	U = v
	V = 0
	W = w
	X = t
	Y = b7
	goto c
aO:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto aP
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	ep = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ep {
		goto aQ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eq
	if eq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	kw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[17])))
	kx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if es == 0 {
		goto cN
	}
	ky = m.T0[es].(func(*base.Module, int32, int32) int32)(m, o, er)
	a = m.M
	p = ky
cO:
	ay = 953
	if p == 0 {
		bv = o
		bw = t
		bx = ay
		goto m
	}
	kA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[22])))
	kB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kB)+64))
	if eu == 0 {
		goto cP
	}
	kC = m.G1
	kD = m.Env.Py_EnterRecursiveCall(m, kC+8445)
	a = m.M
	if kD != 0 {
		fk = o
		fl = p
		fm = ay
		goto az
	}
	ca = 0
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, p, et, ca)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		x = ev
		goto aR
	}
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE != 0 {
		bb = o
		bc = ca
		bd = p
		be = ay
		goto s
	}
	kF = m.G1
	kG = m.G18
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.Env.PyErr_SetString(m, kH, kF+40250)
	a = m.M
	bf = o
	bg = ca
	bh = p
	bi = 0
	bj = ay
	goto r
cL:
	b9 = 0
	em = m.Env.PyObject_Call(m, w, ej, b9)
	a = m.M
	if em == b9 {
		ci = b9
		goto M
	}
	o = em
	goto aO
cM:
	b8 = 0
	el = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, w, ej, b8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if el != 0 {
		o = el
		goto aO
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks != 0 {
		ci = b8
		goto M
	}
	kt = m.G1
	ku = m.G18
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+40250)
	a = m.M
	ci = b8
	goto M
cN:
	kz = m.Env.PyObject_GetAttr(m, o, er)
	a = m.M
	p = kz
	goto cO
aR:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ez {
		goto aT
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	if eA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	kI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[17])))
	kJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eC == 0 {
		goto cQ
	}
	kK = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, x, eB)
	a = m.M
	y = kK
cR:
	cc = 954
	if y != 0 {
		goto cS
	}
	eD = 0
	f = x
	g = eD
	h = b
	i = t
	j = cc
	k = eD
	goto a
cP:
	cb = 0
	ew = m.Env.PyObject_Call(m, p, et, cb)
	a = m.M
	if ew == cb {
		bb = o
		bc = cb
		bd = p
		be = ay
		goto s
	}
	x = ew
	goto aR
cQ:
	kL = m.Env.PyObject_GetAttr(m, x, eB)
	a = m.M
	y = kL
	goto cR
cS:
	kM = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[23])))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kN)+64))
	if eF == 0 {
		goto cT
	}
	kO = m.G1
	kP = m.Env.Py_EnterRecursiveCall(m, kO+8445)
	a = m.M
	if kP == 0 {
		goto cU
	}
	U = x
	V = 0
	W = y
	X = t
	Y = cc
	goto c
aU:
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto aV
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto aW
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
cV:
	eN = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	cf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[24])))
	kV = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cf, kV)
	a = m.M
	if az == 0 {
		goto cW
	}
	eO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eO {
		H = az
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eO + 1
	H = az
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eR {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eR + 1
cX:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	eT = 0
	ad = m.Env.PyObject_VectorcallMethod(m, k0, b+64, int32(-2147483646), eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eU {
		goto aY
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eV
	if eV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ad != 0 {
		goto cY
	}
	ff = 0
	fg = eT
	fh = 955
	fi = H
	goto aA
cT:
	ce = 0
	eH = m.Env.PyObject_Call(m, y, eE, ce)
	a = m.M
	if eH == ce {
		ch = ce
		goto N
	}
	q = eH
	goto aU
cU:
	cd = 0
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, y, eE, cd)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eG != 0 {
		q = eG
		goto aU
	}
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ != 0 {
		ch = cd
		goto N
	}
	kR = m.G1
	kS = m.G18
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetString(m, kT, kR+40250)
	a = m.M
	ch = cd
	goto N
cW:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cZ
	}
	kW = m.G17
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, eP, kX)
	a = m.M
	if kY == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	eQ = Fn899(m, cf)
	a = m.M
	if eQ == 0 {
		goto aC
	}
	H = eQ
	goto aX
cY:
	eW = 0
	ae = Fn997(m, H, ad, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	if ae == 0 {
		eX = 0
		by = q
		bz = eX
		bA = ad
		bB = c
		bC = 955
		bD = eW
		bE = H
		bF = eX
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e0 {
		goto a0
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e1
	if e1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	e2 = 955
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[26])))
	aA = m.Env.PyNumber_Add(m, ae, k2)
	a = m.M
	if aA == 0 {
		fc = 0
		fd = e2
		goto aB
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto a1
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ba = m.Env.PyObject_VectorcallMethod(m, k4, b+64, int32(-2147483646), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e8 {
		goto a3
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e9
	if e9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a3:
	if ba == 0 {
		cg = 0
		f = q
		g = cg
		h = b
		i = cg
		j = e2
		k = cg
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fa {
		goto a4
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fb
	if fb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a4:
	z = q
	A = 0
	B = 0
	goto b
cm:
	fp = 0 - aB
	goto cn
ce:
	la = m.Env.PyObject_GetAttr(m, c, fr)
	a = m.M
	R = la
	goto cf
a5:
	iH = 0
	iI = d
	iJ = c
	iK = 941
	iL = e
	goto Y
ch:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c0
	}
	lf = m.G17
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, fC, lg)
	a = m.M
	if lh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fD = Fn899(m, cj)
	a = m.M
	if fD == 0 {
		goto a5
	}
	I = fD
	goto at
aw:
	c5 = 0
	c6 = d
	c7 = c
	c8 = f7
	c9 = e
	da = I
	goto E
a6:
	f7 = 941
	goto aw
ci:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c1
	}
	lk = m.G17
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, fG, ll)
	a = m.M
	if lm == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fH = Fn899(m, ck)
	a = m.M
	if fH == 0 {
		goto a6
	}
	C = fH
	goto au
cj:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fI {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fI + 1
c2:
	fJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fJ + 1
c3:
	fK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fK {
		goto a7
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fL
	if fL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a7:
	af = cm
	aE = cl
	fM = b + 64
	fN = 3
	goto ck
cl:
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fT {
		goto a8
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fU
	if fU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a8:
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto a9
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	fX = 0
	aF = Fn997(m, ah, e, fX)
	a = m.M
	if aF == 0 {
		co = 0
		db = fX
		dc = d
		aX = c
		dd = b
		de = co
		df = ah
		dg = cn
		dh = e
		di = co
		dj = co
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto ba
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fZ
	if fZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, ls, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto bb
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	if f1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto bc
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bc:
	if aG == 0 {
		f4 = 0
		f = f4
		g = d
		h = b
		i = e
		j = 941
		k = f4
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f5 {
		goto d
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f6
	if f6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
f:
	lX = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[28])))
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if g0 == 0 {
		goto c4
	}
	lZ = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, gZ)
	a = m.M
	E = lZ
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cz = 944
	cA = 0
	if E == cA {
		br = cA
		bs = cz
		goto o
	}
	l5 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[29])))
	l6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if g2 == 0 {
		goto c6
	}
	l7 = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, E, g1)
	a = m.M
	T = l7
c7:
	if T == 0 {
		br = cA
		bs = cz
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto bd
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	g5 = Fn996(m, d, T)
	a = m.M
	if cB <= g5 {
		goto bR
	}
	U = cB
	V = d
	W = T
	X = e
	Y = cz
	goto c
b1:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aJ = lz - lA
	goto an
am:
	gf = 0
	ly = m.Env.PyObject_RichCompare(m, d, ai, int32(4))
	a = m.M
	gg = Fn988(m, ly)
	a = m.M
	if gf <= gg {
		gi = gg
		goto b5
	}
	f = gf
	g = d
	h = b
	i = e
	j = 942
	k = 0
	goto a
bZ:
	f8 = 3
	cq = aH & f8
	f9 = cp & f8
	if !(uint32(cq) <= uint32(f9)) {
		bl = -1
		goto I
	}
	if !(uint32(f9) <= uint32(cq)) {
		bl = 1
		goto I
	}
	ga = 3
	gb = int32(uint32(aH) >> (uint(ga) % 32))
	gc = (gb - int32(uint32(cp)>>(uint(ga)%32))) * (1 - cq)
	if gc != 0 {
		bl = gc
		goto I
	}
	aI = gb
	goto b0
b3:
	gh = 0 - aJ
	goto b4
b6:
	lE = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	S = lE
	goto b7
b9:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto c8
	}
	lJ = m.G17
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, gv, lK)
	a = m.M
	if lL == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gw = Fn899(m, cv)
	a = m.M
	if gw == 0 {
		goto aa
	}
	J = gw
	goto ap
ca:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto c9
	}
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gz, lP)
	a = m.M
	if lQ == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gA = Fn899(m, cw)
	a = m.M
	if gA == 0 {
		goto ac
	}
	D = gA
	goto aq
cb:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gB {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gB + 1
da:
	gC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gC {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gC + 1
db:
	gD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gD {
		goto be
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gE
	if gE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	aM = cx
	gF = b + 64
	aj = cy
	gG = 3
	goto cc
cd:
	gO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gO {
		goto bf
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gP
	if gP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, lW, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bh
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	gU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gU {
		goto bi
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gV
	if gV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bi:
	if aO == 0 {
		gW = 0
		f = gW
		g = d
		h = b
		i = e
		j = 943
		k = gW
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gX {
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gY
	if gY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
c4:
	l4 = m.Env.PyObject_GetAttr(m, c, gZ)
	a = m.M
	E = l4
	goto c5
c6:
	l8 = m.Env.PyObject_GetAttr(m, E, g1)
	a = m.M
	T = l8
	goto c7
bS:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
dc:
	hL = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[4])))
	cI = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[5])))
	mq = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mp, cI, mq)
	a = m.M
	if bn == 0 {
		goto dd
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hM + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
df:
	hQ = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[4])))
	cJ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[6])))
	mv = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cJ, mv)
	a = m.M
	if aU == 0 {
		goto dg
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hR {
		G = aU
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hR + 1
	G = aU
bj:
	mz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mA = m.G22
	if mz == mA {
		goto dh
	}
	an = 0
	aV = G
	hY = b + 68
	hZ = -2147483646
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mC
	ao = Fn895(m, aV, hY, hZ)
	a = m.M
	if an == 0 {
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h0 {
		goto O
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h1
	if h1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	h2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h2 {
		goto bk
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h3
	if h3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	h4 = 947
	if ao == 0 {
		il = h4
		goto bl
	}
	h5 = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = Fn997(m, bo, ao, h5)
	a = m.M
	if ap != 0 {
		goto dj
	}
	cN = h5
	cO = d
	cP = ao
	cQ = e
	cR = h4
	cS = c
	cT = 0
	goto G
bU:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto dk
	}
	mb = m.G17
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, hi, mc)
	a = m.M
	if md == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	hj = Fn899(m, cC)
	a = m.M
	if hj == 0 {
		goto ad
	}
	K = hj
	goto ah
bV:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dl
	}
	mg = m.G17
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, hm, mh)
	a = m.M
	if mi == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hn = Fn899(m, cD)
	a = m.M
	if hn == 0 {
		goto af
	}
	F = hn
	goto ai
bW:
	cE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ho {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ho + 1
dm:
	hp = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hp {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hp + 1
dn:
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto bm
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	if hr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	al = cF
	aR = cE
	hs = b + 64
	ht = 3
	goto bX
bY:
	hz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hz {
		goto bn
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hA
	if hA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hB {
		goto bo
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hC
	if hC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[30])))
	hD = 0
	bm = m.Env.PyObject_VectorcallMethod(m, mo, b+64, int32(-2147483645), hD)
	a = m.M
	if aT == hD {
		goto P
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hE {
		goto P
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hF
	if hF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hG {
		goto bp
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hH
	if hH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if bm == 0 {
		bt = d
		bu = cG
		goto n
	}
	cH = 0
	hI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hI {
		z = cH
		A = d
		B = e
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hJ
	if hJ != 0 {
		z = cH
		A = d
		B = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	z = cH
	A = d
	B = e
	goto b
bq:
	f = im
	g = d
	h = b
	i = e
	j = in
	k = c
	goto a
bl:
	im = 0
	in = il
	goto bq
Q:
	il = 947
	goto bl
dd:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto br
	}
	mr = m.G17
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, hN, ms)
	a = m.M
	if mt != 0 {
		goto do
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	im = hO
	in = 947
	goto bq
br:
	hP = Fn899(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	if hP == 0 {
		goto Q
	}
	goto df
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
dg:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dp
	}
	mw = m.G17
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, hS, mx)
	a = m.M
	if my == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hT = Fn899(m, cJ)
	a = m.M
	if hT == 0 {
		goto Q
	}
	G = hT
	goto bj
dh:
	cK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hU {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hU + 1
dq:
	hV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hV + 1
dr:
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto bs
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bs:
	an = cL
	aV = cK
	hY = b + 64
	hZ = 3
	goto di
dj:
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bt:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h9 {
		goto bu
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ia
	if ia != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	aW = Fn997(m, ap, e, 0)
	a = m.M
	if aW == 0 {
		c5 = h8
		c6 = d
		c7 = ap
		c8 = 947
		c9 = e
		da = c
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ib {
		goto bv
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ic
	if ic != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, mE, b+64, int32(-2147483646), int32(0))
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < id {
		goto bw
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ie
	if ie != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	ig = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ig {
		goto bx
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ih
	if ih != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bx:
	if bp == 0 {
		ii = 0
		f = ii
		g = d
		h = b
		i = e
		j = 947
		k = ii
		goto a
	}
	cM = 0
	ij = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ij {
		z = cM
		A = d
		B = e
		goto b
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ik
	if ik != 0 {
		z = cM
		A = d
		B = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	z = cM
	A = d
	B = e
	goto b
bQ:
	iy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iy {
		goto by
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iz
	if iz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		ar = z
		as = A
		at = iA
		Q = b
		au = B
		goto V
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	ar = z
	as = A
	at = iC
	Q = b
	au = B
	goto V
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h4, b, bM, h5, aO, cS, bN, cT, bO, cU, bP, cV, bQ, cW, h6, h7 int32
	var bR, cX, bS, cY, bT, cZ, bU, c0, aP, h8, h9, ia, ib, ic, c1, c2 int32
	var bV, c3, bW, id, c4, c5, bX, V, W, ie, ig, ih, ii, c6, c7, aQ int32
	var v, o, p, q, c8, ij, ik, c9, il, da, im, in, k, bY, io, ip int32
	var db, dc, dd, de, aR, bZ, df, iq, dg, ir, b0, X, dh, b1, di, is int32
	var Y, dj, am, it, dk, iu, b2, dl, b3, dm, dn, b4, aS, b5, do, iv int32
	var iw, ix, Z, dp, dq, dr, ds, dt, iy, du, iz, iA, aT, aU, dv, dw int32
	var dx, dy, an, dz, aa, dA, dB, b6, dC, dD, dE, dF, dG, iB, iC, dH int32
	var iD, dI, iE, c, B, iF, b7, J, iG, dJ, ao, dK, aV, dL, iH, R int32
	var i, l, iI, dM, iJ, dN, iK, iL, u, dO, iM, iN, aW, dP, b8, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, b9, iO, iP int32
	var iQ, iR, ap, d4, d5, ab, d6, C, aq, iS, aX, aY, iT, aZ, K, L int32
	var iU, d7, iV, iW, iX, iY, iZ, ca, d8, cb, d9, i0, ea, cc, eb, i1 int32
	var i2, cd, i3, a0, i4, D, ec, i5, N, i6, ed, i7, i8, i9, ja, jb int32
	var ce, ee, cf, ef, jc, eg, cg, eh, jd, je, ch, jf, ci, jg, E, jh int32
	var F, ji, ei, jj, jk, jl, jm, jn, ej, cj, ek, el, ck, em, jo, en int32
	var cl, eo, jp, ar, ep, jq, cm, eq, j, er, jr, js, jt, cn, ju, jv int32
	var es, jw, et, eu, co, ev, ew, cp, ex, ey, ez, jx, eA, eB, eC, eD int32
	var eE, cq, eF, as, eG, cr, eH, a1, eI, eJ, jy, jz, jA, jB, jC, jD int32
	var eK, d, eL, jE, jF, eM, jG, eN, eO, cs, eP, eQ, ct, eR, eS, jH int32
	var cu, a2, cv, eT, cw, eU, jI, eV, cx, eW, jJ, at, eX, eY, jK, eZ int32
	var jL, e0, jM, jN, e1, jO, e2, jP, e3, e4, cy, e5, e6, cz, e7, e8 int32
	var e9, fa, a3, jQ, ac, jR, a4, fb, fc, fd, fe, ff, fg, cA, S, au int32
	var fh, G, cB, jS, fi, fj, cC, fk, av, fl, cD, fm, ad, ae, cE, fn int32
	var fo, fp, a5, fq, fr, fs, ft, fu, fv, af, a6, a7, jT, jU, a8, fw int32
	var fx, fy, fz, a9, ba, bb, bc, bd, be, fA, fB, aw, ax, ay, az, aA int32
	var aB, aC, ag, O, fC, bf, fD, fE, fF, fG, aD, fH, fI, fJ, jV, fK int32
	var fL, fM, fN, H, cF, fO, fP, jW, jX, ah, fQ, jY, cG, fR, cH, fS int32
	var fT, cI, fU, fV, fW, fX, fY, cJ, cK, cL, w, T, fZ, f0, bg, f1 int32
	var f2, f3, f4, f5, f6, f7, x, y, bh, jZ, f8, j0, f9, j1, j2, r int32
	var ga, gb, j3, j4, aE, gc, cM, gd, ge, gf, gg, gh, gi, gj, bi, gk int32
	var gl, gm, gn, gp, gq, gr, ai, bj, bk, j5, j6, bl, gs, gt, gu, gv int32
	var gw, gx, U, gy, bm, gz, gA, gB, gC, gD, gE, bn, gF, gG, gH, bo int32
	var gI, gJ, gK, bp, gL, gM, aF, cN, gN, j7, j8, j9, ka, aG, gO, gP int32
	var aj, gQ, I, cO, kb, gR, gS, gT, cP, gU, aH, gV, cQ, gW, z, A int32
	var bq, kc, gX, kd, gY, ke, kf, s, gZ, g0, kg, kh, aI, g1, cR, g2 int32
	var g3, g4, g5, g6, g7, g8, br, g9, ha, hb, hc, hd, he, hf, ak, bs int32
	var bt, ki, kj, bu, hg, hh, hi, hj, hk, hl, al, hm, bv, hn, ho, hp int32
	var hq, hr, hs, bw, ht, hu, hv, bx, hw, hx, hy, by, hz, hA, bz, f int32
	var g, h, bA, hB, hC, P, Q, aJ, bB, hD, hE, bC, hF, hG, hH, aK int32
	var hI, hJ, n, t, e, hK, hL, bD, hM, hN, bE, hO, hP, bF, hQ, hR int32
	var bG, hS, hT, aL, bH, kk, kl, km, bI, hU, hV, bJ, hW, hX, bK, hY int32
	var hZ, bL, h0, h1, h2, aM, aN int32
	var h3, kn, ko int64
	_, _, _, _, _, _ = ia, jR, jU, j6, kj, km
	h4 = m.G0
	b = h4 - 160
	m.G0 = b
	h3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h3
	bM = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h5
	kn = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ko
	if l3 == 0 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto i
	}
	if aO == 0 {
		goto aC
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 72382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 21106
	h8 = m.G13
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aP+104387, b)
	a = m.M
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bJ == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
u:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK == 0 {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hY {
		goto v
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hZ
	if hZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bL == 0 {
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h0 {
		goto w
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h1
	if h1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
w:
	h2 = m.G1
	Fn1429(m, h2+72326, 32, h2+2519)
	a = m.M
	aM = 0
	aN = b
k:
	m.G0 = aN + 160
	return aM
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bI == 0 {
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hU {
		goto j
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hV
	if hV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH + 72382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH + 21106
	kk = m.G13
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bH+104387, b+32)
	a = m.M
	goto i
bp:
	aL = W + 2
	goto d
bq:
	aL = W + 3
	goto d
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c8 + 1
br:
	ij = m.G5
	if v != ij {
		goto bs
	}
	ik = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[34])))
	il = *(*int32)(unsafe.Add(a, uint32(o)+4))
	da = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if da == 0 {
		goto bt
	}
	im = m.T0[da].(func(*base.Module, int32, int32) int32)(m, o, c9)
	a = m.M
	k = im
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	if k != 0 {
		goto bv
	}
	P = p
	Q = 0
	aJ = 37
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bB == 0 {
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hD {
		goto x
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hE
	if hE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bC == 0 {
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hF {
		goto y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hG
	if hG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	hH = m.G1
	Fn1429(m, hH+72326, aJ, hH+2519)
	a = m.M
	aK = 0
	if Q == aK {
		n = aK
		t = P
		e = b
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hI {
		n = aK
		t = P
		e = b
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hJ
	if hJ != 0 {
		n = aK
		t = P
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = aK
	t = P
	e = b
b:
	hK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hK {
		goto aG
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hL
	if hL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if bD == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bE == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bF == 0 {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if bG == 0 {
		aM = n
		aN = e
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hS {
		aM = n
		aN = e
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hT
	if hT != 0 {
		aM = n
		aN = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aM = n
	aN = e
	goto k
aH:
	c1 = 0
	c2 = (c1 - l2) & 3
	if c2 == c1 {
		bX = l2
		goto bw
	}
	bV = b + 96 + l2<<2
	c3 = c2
	bW = l2
bx:
	id = *(*int32)(unsafe.Add(a, uint32(bV)))
	if id == 0 {
		aL = bW
		goto d
	}
	c4 = bW + 1
	c5 = c3 + -1
	if c5 != 0 {
		bV = bV + 4
		c3 = c5
		bW = c4
		goto bx
	}
	bX = c4
bw:
	if uint32(l2+-1) < 3 {
		goto l
	}
	V = b + 96 + bX<<2
	W = bX
by:
	ie = *(*int32)(unsafe.Add(a, uint32(V)))
	if ie == 0 {
		aL = W
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ig != 0 {
		goto bz
	}
	aL = W + 1
	goto d
bm:
	ib = m.G1
	ic = Fn1480(m, l3, cS, b+64, b+96, l2, aO, ib+72382)
	a = m.M
	if ic < 0 {
		goto i
	}
	goto aH
aC:
	if l2 != 4 {
		goto bo
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cY + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	goto l
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cW + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	h6 = m.G1
	h7 = Fn1480(m, l3, cS, b+64, b+96, l2, aO, h6+72382)
	a = m.M
	if h7 < 0 {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto aH
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cV + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	goto aD
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cU + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	goto aE
bn:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cT {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cT + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	goto aF
bz:
	ih = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if ih == 0 {
		goto bp
	}
	ii = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if ii == 0 {
		goto bq
	}
	c6 = 4
	c7 = W + c6
	if c7 != c6 {
		V = V + 16
		W = c7
		goto by
	}
	goto l
a:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA == 0 {
		P = f
		Q = g
		aJ = h
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hB {
		P = f
		Q = g
		aJ = h
		goto m
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hC
	if hC != 0 {
		P = f
		Q = g
		aJ = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	P = f
	Q = g
	aJ = h
	goto m
aI:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j8
	j9 = m.G6
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	aG = Fn1422(m, ka, b+68, -2147483647)
	a = m.M
	if aG == gN {
		goto C
	}
	Fn1487(m, aG)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gO {
		goto C
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gP
	if gP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	if I == cO {
		goto bI
	}
	kb = m.G5
	if I != kb {
		goto bJ
	}
bI:
	gR = 0
	if I == gR {
		goto D
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto D
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	gW = 0
	z = gW
	A = gW
	bq = gR
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	Fn1492(m, aj, b+148, b+144, b+140)
	a = m.M
	kc = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[34])))
	kd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if gY == 0 {
		goto bL
	}
	ke = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, o, gX)
	a = m.M
	s = ke
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s == 0 {
		goto aJ
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gZ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gZ + 1
bN:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aI = m.Env.PyObject_VectorcallMethod(m, kh, b+64, int32(-2147483647), g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto E
	}
	cR = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		g3 = cR
		goto bO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2
bO:
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g4
	if g4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	if aI == g5 {
		goto aJ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g6 {
		goto aK
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g7
	if g7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aK:
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	br = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bq
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g9
	if br == g9 {
		goto F
	}
	ha = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ha {
		goto F
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hb
	if hb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hc {
		goto G
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hd
	if hd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < he {
		goto H
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hf
	if hf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bt == 0 {
		goto aL
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if ki == ak {
		goto aL
	}
	kj = m.Env.PyException_SetTraceback(m, bt, ak)
	a = m.M
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bt
	if bu == 0 {
		goto I
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hg {
		goto I
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hh
	if hh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
I:
	if bs == 0 {
		goto J
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hi {
		goto J
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hj
	if hj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hk {
		goto K
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hl
	if hl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	f = p
	g = cN
	h = 39
	goto a
bs:
	iy = m.G5
	if p != iy {
		c = p
		goto aM
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bP:
	iz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iA = m.G22
	if iz == iA {
		goto bQ
	}
	an = v
	dz = b + 68
	aa = 0
	dA = -2147483648
bR:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	b6 = Fn1422(m, an, dz, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	if aa == dB {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aN
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iB = m.G5
	if b6 != 0 {
		goto bS
	}
	f = iB
	g = dE
	h = 47
	goto a
bt:
	in = m.Env.PyObject_GetAttr(m, o, c9)
	a = m.M
	k = in
	goto bu
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	io = m.G37
	if bY == io {
		goto bT
	}
	ip = m.G32
	if bY != ip {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if db < 1073741824 {
		goto bV
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	Y = k
	dj = bY
	am = dc
bW:
	it = m.G37
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dj != it {
		goto bX
	}
	if am < dk {
		goto bY
	}
	Z = Y
M:
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dp {
		goto aO
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	if dq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dr = m.G11
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ds {
		n = dr
		t = p
		e = b
		goto b
	}
	dt = m.G11
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds + 1
	n = dt
	t = p
	e = b
	goto b
bZ:
	b5 = m.T0[b1].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b5
	if b5 != 0 {
		cN = b5
		goto aI
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		Z = X
		goto M
	}
	iv = m.G27
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = Fn1486(m, do, iw)
	a = m.M
	if ix != 0 {
		goto b0
	}
	f = p
	g = 0
	h = 37
	goto a
aP:
	if 1073741823 < b0 {
		goto aQ
	}
	di = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if b1 != 0 {
		goto bZ
	}
	is = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	dj = is
	am = dh
	goto bW
bU:
	aR = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	bZ = 0
	df = 37
	if aR == bZ {
		f = p
		g = bZ
		h = df
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	if dg == 0 {
		f = p
		g = bZ
		h = df
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = ir
	X = aR
	dh = -1
	b1 = dg
	goto aP
bV:
	dd = db + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	de = 0
	b0 = dd
	X = k
	dh = de
	b1 = de
	goto aP
N:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	cN = aS
	goto aI
aR:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dn + 1
	aS = b4
	goto N
bX:
	if am < dk {
		goto b1
	}
	Z = Y
	goto M
bY:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(iu+am<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dl < 1073741824 {
		dn = dl
		b4 = b2
		goto aR
	}
	aS = b2
	goto N
b1:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y+am<<2+16)))
	dm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dm {
		aS = b3
		goto N
	}
	dn = dm
	b4 = b3
	goto aR
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	Z = X
	goto M
aM:
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(B)+92))
	b7 = iF
b2:
	J = *(*int32)(unsafe.Add(a, uint32(b7)))
	if J == 0 {
		goto b3
	}
	iG = m.G5
	if J != iG {
		goto b4
	}
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dJ != 0 {
		b7 = dJ
		goto b2
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	R = ao
	i = ao
	l = ao
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	iI = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[34])))
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dN == 0 {
		goto b6
	}
	iK = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, o, dM)
	a = m.M
	u = iK
b7:
	if u == 0 {
		goto aS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dO + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aW = m.Env.PyObject_VectorcallMethod(m, iN, b+64, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if dP < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
O:
	if aW == 0 {
		goto aS
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dT {
		goto aT
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dU
	if dU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aT:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV
	if l == dV {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		goto P
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dY
	if R == dY {
		goto Q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto Q
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1
	if i == d1 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iP
	iQ = m.G6
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ap = Fn1422(m, iR, b+68, -2147483647)
	a = m.M
	if ap == b9 {
		goto S
	}
	Fn1487(m, ap)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(d6)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	if C == aq {
		goto ca
	}
	iS = m.G5
	if C != iS {
		goto cb
	}
ca:
	if C != 0 {
		goto cc
	}
T:
	f7 = 0
	x = f7
	y = f7
	bh = aq
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	Fn1492(m, ab, b+136, b+132, b+128)
	a = m.M
	jZ = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[34])))
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if f9 == 0 {
		goto ce
	}
	j1 = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, o, f8)
	a = m.M
	r = j1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	if r == 0 {
		goto aU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ga {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ga + 1
cg:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aE = m.Env.PyObject_VectorcallMethod(m, j4, b+64, int32(-2147483647), gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if gc < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
U:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gg
	if aE == gg {
		goto aU
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bh
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gk
	if bi == gk {
		goto V
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gl {
		goto V
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gm
	if gm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
V:
	if y == 0 {
		goto W
	}
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		goto W
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if x == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk == 0 {
		goto aW
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if j5 == ai {
		goto aW
	}
	j6 = m.Env.PyException_SetTraceback(m, bk, ai)
	a = m.M
aW:
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = bk
	if bl == 0 {
		goto Y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gs {
		goto Y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gt
	if gt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	if bj == 0 {
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gu {
		goto Z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv
	if gv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Z:
	if ai == 0 {
		goto aa
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aa:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	f = c
	g = U
	h = 72
	goto a
bQ:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dv {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dv + 1
ci:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dw + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto aX
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aX:
	an = aU
	dz = b + 64
	aa = aT
	dA = 1
	goto bR
bS:
	iC = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < dH {
		goto aY
	}
	iD = m.G5
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = dI
	if dI != 0 {
		goto aY
	}
	iE = m.G5
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c = b6
	goto aM
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dK + 1
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	dL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dL + 1
cl:
	iH = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	R = J
	i = iH
	l = aV
	goto b5
b6:
	iL = m.Env.PyObject_GetAttr(m, o, dM)
	a = m.M
	u = iL
	goto b7
c:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = R
	if bg == fZ {
		goto ab
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f1 {
		goto ab
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f2
	if f2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ab:
	if l == 0 {
		goto ac
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f3 {
		goto ac
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f4
	if f4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if i == 0 {
		n = w
		t = c
		e = b
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f5 {
		n = w
		t = c
		e = b
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	if f6 != 0 {
		n = w
		t = c
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = w
	t = c
	e = b
	goto b
ad:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	w = cJ
	T = cL
	goto c
n:
	fN = m.G1
	Fn1429(m, fN+72326, 49, fN+2519)
	a = m.M
	Fn1492(m, B, b+152, b+156, b+124)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		fP = cF
		goto cm
	}
	fO = cF + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = fO
	fP = fO
cm:
	jW = m.G12
	jX = m.G11
	if H == c {
		goto cn
	}
	ah = jW
co:
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fQ {
		cG = fP
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fQ + 1
	jY = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = jY
cp:
	if 1073741823 < cG {
		goto aZ
	}
	fR = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fS {
		goto a0
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fT
	if fT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fU = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fU {
		goto a1
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fV
	if fV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if fW <= 1073741823 {
		goto cq
	}
	w = ah
	T = b + 112
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	jV = m.G11
	if fJ <= 1073741823 {
		goto cr
	}
	w = jV
	T = b + 140
	goto c
f:
	fC = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = R
	if bf == 0 {
		goto ae
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fD {
		goto ae
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fE
	if fE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	if l == 0 {
		goto af
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto af
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	aD = 0
	if i == aD {
		f = c
		g = aD
		h = O
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fH {
		f = c
		g = aD
		h = O
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fI
	if fI != 0 {
		f = c
		g = aD
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = c
	g = aD
	h = O
	goto a
g:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = ag
	*(*int32)(unsafe.Add(a, uint32(aC))) = ag
	*(*int32)(unsafe.Add(a, uint32(aA))) = ag
	*(*int32)(unsafe.Add(a, uint32(ay))) = ag
	*(*int32)(unsafe.Add(a, uint32(ax))) = ag
	*(*int32)(unsafe.Add(a, uint32(aw))) = ag
	O = az
	goto f
o:
	eK = m.G1
	Fn1429(m, eK+72326, 49, eK+2519)
	a = m.M
	Fn1492(m, B, b+124, b+156, b+152)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
cs:
	if d != c {
		goto ct
	}
	jE = Fn1494(m, d, aQ)
	a = m.M
	if jE != -1 {
		goto cu
	}
	S = 56
ag:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(au)+92))
	G = *(*int32)(unsafe.Add(a, uint32(fh)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(fh))) = cB
	if G == cB {
		goto cv
	}
	jS = m.G5
	if G != jS {
		goto cw
	}
cv:
	if G == 0 {
		goto ah
	}
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	fm = 0
	ad = fm
	ae = fm
	cE = cB
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	Fn1492(m, au, b+112, b+116, b+120)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto a2
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	fp = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = cE
	if a5 == 0 {
		goto ai
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	if ae == 0 {
		goto aj
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fs {
		goto aj
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ft
	if ft != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	if ad == 0 {
		goto ak
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fu {
		goto ak
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fv
	if fv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto a3
	}
	jT = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if jT == af {
		goto a3
	}
	jU = m.Env.PyException_SetTraceback(m, a7, af)
	a = m.M
a3:
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	*(*int32)(unsafe.Add(a, uint32(au)+88)) = a7
	if a8 == 0 {
		goto al
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	a9 = b + 140
	ba = b + 144
	bb = b + 148
	bc = b + 120
	bd = b + 116
	be = b + 112
	if af == 0 {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aw = a9
	ax = ba
	ay = bb
	az = S
	aA = bc
	aB = bd
	aC = be
	goto g
a4:
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn1495(m, a1, b+120, b+116, b+112)
	a = m.M
	Fn1492(m, a1, b+140, b+144, b+148)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eI {
		goto a5
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	if eJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn1496(m, a1, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1493(m, a1, jB, jC, jD)
	a = m.M
	aw = b + 112
	ax = b + 116
	ay = b + 120
	az = eH
	aA = b + 148
	aB = b + 144
	aC = b + 140
	goto g
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + 1
cy:
	as = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if as != 0 {
		goto cz
	}
	cr = 0
a6:
	x = cr
	y = cq
	bh = C
	goto cd
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto T
aS:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(B)+88))
	iT = m.G27
	aZ = 49
	if aY == aX {
		O = aZ
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iT)))
	if K == L {
		goto n
	}
	iU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if d7&67108864 == 0 {
		goto cA
	}
	iV = Fn1491(m, K, L)
	a = m.M
	cd = iV
a7:
	if cd != 0 {
		goto n
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	a0 = i3
cB:
	if a0 == 0 {
		O = aZ
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = i4
	ec = a0
cC:
	i5 = m.G6
	N = *(*int32)(unsafe.Add(a, uint32(i5)))
	if D == N {
		goto o
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if ed&67108864 == 0 {
		goto cD
	}
	i7 = Fn1491(m, D, N)
	a = m.M
	ch = i7
a8:
	if ch != 0 {
		goto o
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ci = jf
cE:
	if ci == 0 {
		O = aZ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	E = jg
cF:
	jh = m.G53
	F = *(*int32)(unsafe.Add(a, uint32(jh)))
	if E == F {
		goto cG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if ei&67108864 == 0 {
		goto cH
	}
	jj = Fn1491(m, E, F)
	a = m.M
	cm = jj
a9:
	if cm == 0 {
		O = aZ
		goto f
	}
cG:
	eq = m.G1
	Fn1429(m, eq+72326, 49, eq+2519)
	a = m.M
	Fn1492(m, B, b+152, b+156, b+124)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+156))
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
cI:
	if j == c {
		goto cJ
	}
	jr = m.Env.PyThreadState_Get(m)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1493(m, jr, js, j, jt)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	eH = 68
	goto a4
b9:
	b8 = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dR = b8
cL:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto O
cK:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ
	goto cL
cA:
	iW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+84))
	if -1 < iX {
		goto p
	}
	if -1 < d7 {
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if iY&1073741824 == 0 {
		goto p
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if iZ&64 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if ca == 0 {
		goto cM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if d8 < 1 {
		D = K
		ec = aY
		goto cC
	}
	cb = ca + 16
	d9 = d8
cN:
	i0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if i0 == L {
		goto n
	}
	ea = d9 + -1
	if ea == 0 {
		a0 = aY
		goto cB
	}
	cb = cb + 4
	d9 = ea
	goto cN
p:
	i2 = m.Env.PyErr_GivenExceptionMatches(m, K, L)
	a = m.M
	cd = i2
	goto a7
cM:
	cc = K
cO:
	if cc == 0 {
		goto cP
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if eb == L {
		goto n
	}
	cc = eb
	goto cO
cP:
	i1 = m.G19
	cd = base.B2i32(L == i1)
	goto a7
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+84))
	if -1 < i9 {
		goto q
	}
	if -1 < ed {
		goto q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if ja&1073741824 == 0 {
		goto q
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jb&64 == 0 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if ce == 0 {
		goto cQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if ee < 1 {
		E = D
		goto cF
	}
	cf = ce + 16
	ef = ee
cR:
	jc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if jc == N {
		goto o
	}
	eg = ef + -1
	if eg == 0 {
		ci = ec
		goto cE
	}
	cf = cf + 4
	ef = eg
	goto cR
q:
	je = m.Env.PyErr_GivenExceptionMatches(m, D, N)
	a = m.M
	ch = je
	goto a8
cQ:
	cg = D
cS:
	if cg == 0 {
		goto cT
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	if eh == N {
		goto o
	}
	cg = eh
	goto cS
cT:
	jd = m.G19
	ch = base.B2i32(N == jd)
	goto a8
cH:
	jk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if -1 < jl {
		goto r
	}
	if -1 < ei {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if jm&1073741824 == 0 {
		goto r
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if jn&64 == 0 {
		goto r
	}
	ej = 1
	if E == F {
		ar = ej
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if cj == 0 {
		goto cU
	}
	ek = 0
	el = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if el < 1 {
		ar = ek
		goto h
	}
	ck = cj + 16
	em = el
cV:
	jo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jo == F {
		goto cW
	}
	en = em + -1
	if en == 0 {
		ar = ek
		goto h
	}
	ck = ck + 4
	em = en
	goto cV
r:
	jq = m.Env.PyErr_GivenExceptionMatches(m, E, F)
	a = m.M
	cm = jq
	goto a9
ba:
	cm = ep
	goto a9
h:
	ep = ar
	goto ba
cU:
	cl = E
cX:
	if cl == 0 {
		goto cY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eo != F {
		cl = eo
		goto cX
	}
	ar = ej
	goto h
cW:
	ep = 1
	goto ba
cY:
	jp = m.G19
	ar = base.B2i32(F == jp)
	goto h
cJ:
	ju = Fn1494(m, j, aQ)
	a = m.M
	if ju == -1 {
		eH = 69
		goto a4
	}
	jv = m.G11
	es = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < es {
		goto cZ
	}
	jw = m.G11
	*(*int32)(unsafe.Add(a, uint32(jw))) = es + 1
cZ:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto bb
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ev = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ev {
		goto bc
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ew
	if ew != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ex {
		goto bd
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ey
	if ey != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	jx = m.G11
	if !(ez <= 1073741823) {
		w = jx
		T = b + 112
		goto c
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	eB = b + 112
	eC = m.G11
	if eA == 0 {
		cJ = eC
		cK = j
		cL = eB
		goto ad
	}
	w = eC
	T = eB
	goto c
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eG {
		cr = as
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eG + 1
	cr = as
	goto a6
s:
	fa = m.Env.PyThreadState_Get(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jQ == ac {
		goto c0
	}
	jR = m.Env.PyException_SetTraceback(m, d, ac)
	a = m.M
c0:
	a4 = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	*(*int32)(unsafe.Add(a, uint32(fa)+88)) = d
	if a4 == 0 {
		goto an
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	if a3 == 0 {
		goto ao
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ao:
	if ac == 0 {
		goto ap
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	S = 63
	goto ag
be:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto e
ct:
	jH = m.G27
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(jH)))
	if cu == a2 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+172))
	if cv == 0 {
		goto c1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if eT < 1 {
		goto s
	}
	cw = cv + 16
	eU = eT
c2:
	jI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jI == a2 {
		goto t
	}
	eV = eU + -1
	if eV == 0 {
		goto s
	}
	cw = cw + 4
	eU = eV
	goto c2
cu:
	jF = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < eM {
		goto c3
	}
	jG = m.G11
	*(*int32)(unsafe.Add(a, uint32(jG))) = eM + 1
c3:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto bf
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eP {
		goto bg
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = eQ
	if eQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eR {
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = eS
	if eS == 0 {
		e9 = ct
		goto be
	}
	goto e
t:
	at = Fn1497(m, d)
	a = m.M
	if at != 0 {
		goto c4
	}
	S = 60
	goto ag
c1:
	cx = cu
c5:
	if cx == 0 {
		goto c6
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if eW != a2 {
		cx = eW
		goto c5
	}
	goto t
c6:
	jJ = m.G19
	if a2 != jJ {
		goto s
	}
	goto t
c4:
	eX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eX {
		goto bh
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eY
	if eY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bh:
	if at != c {
		goto s
	}
	jK = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[39])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if e0 == 0 {
		goto c7
	}
	jM = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, aQ)
	a = m.M
	e1 = jM
c8:
	if 0 <= e1 {
		goto c9
	}
	S = 61
	goto ag
c7:
	jN = m.Env.PyObject_SetAttr(m, c, eZ, aQ)
	a = m.M
	e1 = jN
	goto c8
c9:
	jO = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < e2 {
		goto da
	}
	jP = m.G11
	*(*int32)(unsafe.Add(a, uint32(jP))) = e2 + 1
da:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto bi
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e5 {
		goto bj
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = e6
	if e6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < e7 {
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = e8
	if e8 != 0 {
		goto e
	}
	e9 = cz
	goto be
cw:
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fk {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fk + 1
db:
	av = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if av != 0 {
		goto dc
	}
	cD = 0
bk:
	ad = cD
	ae = cC
	cE = G
	goto cx
dc:
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fl {
		cD = av
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fl + 1
	cD = av
	goto bk
cr:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	fL = b + 140
	fM = m.G11
	if fK == 0 {
		cJ = fM
		cK = d
		cL = fL
		goto ad
	}
	w = fM
	T = fL
	goto c
cn:
	ah = jX
	goto co
cq:
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	fY = b + 112
	if fX != 0 {
		w = ah
		T = fY
		goto c
	}
	cJ = ah
	cK = H
	cL = fY
	goto ad
ce:
	j2 = m.Env.PyObject_GetAttr(m, o, f8)
	a = m.M
	r = j2
	goto cf
aU:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = bh
	if bm == 0 {
		goto aq
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gz {
		goto aq
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gA
	if gA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto ar
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	if x == 0 {
		goto as
	}
	gD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn == 0 {
		goto at
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo == gH {
		goto au
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gK
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp == gK {
		goto av
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto av
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
av:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	f = c
	g = aF
	h = 74
	goto a
ch:
	cM = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ge = cM
de:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gf
	if gf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto U
dd:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gd {
		goto U
	}
	ge = gd
	goto de
bJ:
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gU {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gU + 1
df:
	aH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aH != 0 {
		goto dg
	}
	cQ = 0
bl:
	z = cQ
	A = cP
	bq = I
	goto bK
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gV {
		cQ = aH
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gV + 1
	cQ = aH
	goto bl
bL:
	kf = m.Env.PyObject_GetAttr(m, o, gX)
	a = m.M
	s = kf
	goto bM
aJ:
	hm = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bq
	if bv == 0 {
		goto aw
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hn {
		goto aw
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ho
	if ho != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aw:
	if A == 0 {
		goto ax
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		goto ax
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if z == 0 {
		goto ay
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hr {
		goto ay
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	if hs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bw == 0 {
		goto az
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ht {
		goto az
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hu
	if hu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
az:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hv
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx == hv {
		goto aA
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hw {
		goto aA
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hx
	if hx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aA:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hy
	by = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if by == hy {
		goto aB
	}
	hz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hz {
		goto aB
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hA
	if hA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	f = p
	g = cN
	h = 41
	goto a
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, b9, iW, bl, df, ca, dg, cb, dh, cc, di, cd, dj, iX, iY int32
	var ce, dk, cf, dl, cg, dm, ch, dn, bm, iZ, i0, i1, i2, i3, do, dp int32
	var ci, dq, cj, i4, dr, ds, ck, aG, aH, i5, i6, i7, i8, dt, du, dv int32
	var i9, aI, o, H, ja, cl, jb, aZ, dw, dx, jc, jd, je, dy, af, jf int32
	var jg, cm, cn, dz, dA, dB, dC, a0, dD, dE, aJ, dF, aK, dG, dH, dI int32
	var dJ, co, dK, jh, ji, dL, dM, dN, bn, a1, jj, dO, W, cp, d, bo int32
	var aL, Q, X, R, e, i, h, D, jk, jl, dP, jm, cq, dQ, cr, dR int32
	var cs, dS, ct, dT, dU, jn, jo, jp, bp, dV, dW, dX, dY, dZ, a2, c int32
	var d0, d1, jq, d2, jr, d3, d4, d5, js, cu, jt, a3, d6, d7, ju, jv int32
	var jw, jx, jy, d8, aB, d9, Y, jz, ea, eb, ec, ed, jA, jB, a4, ee int32
	var ef, jC, bq, eg, eh, jD, jE, jF, aM, ei, jG, ej, jH, ek, jI, jJ int32
	var jK, el, em, jL, jM, br, en, eo, jN, bs, jO, ep, jP, eq, er, jQ int32
	var E, es, cv, jR, jS, et, eu, cw, g, a5, ev, jT, jU, ew, ex, ey int32
	var ez, eA, bt, cx, jV, eB, k, bu, cy, B, au, jW, jX, eC, jY, cz int32
	var eD, cA, eE, eF, cB, cC, eG, eH, jZ, j0, j1, eI, eJ, eK, ag, j int32
	var eL, eM, eN, j2, j3, eO, eP, eQ, eR, bv, j4, eS, C, cD, bw, l int32
	var G, j5, j6, eT, j7, cE, eU, cF, eV, cG, eW, cH, eX, eY, j8, j9 int32
	var ka, eZ, e0, cI, kb, kc, ah, a6, kd, e1, cJ, e2, e3, cK, e4, e5 int32
	var e6, e7, ke, aC, kf, kg, kh, Z, e8, e9, fa, ki, kj, fb, kk, kl int32
	var fc, fd, fe, ff, fg, S, fh, fi, fj, fk, fl, fm, fn, km, cL, kn int32
	var a7, fo, fp, ko, kp, kq, fq, ai, kr, fr, ks, fs, kt, ku, aa, ft int32
	var fu, fv, kv, bx, kw, kx, ky, fw, ab, kz, by, kA, kB, kC, fx, aj int32
	var kD, bz, kE, kF, kG, fy, av, a8, kH, kI, kJ, kK, kL, fz, fA, fB int32
	var kM, kN, kO, kP, bA, bB, bC, bD, fC, aN, fD, fE, fF, fG, fH, fI int32
	var kQ, kR, cM, cN, fJ, fK, fL, fM, fN, aD, fO, aO, kS, kT, fP, kU int32
	var aE, fQ, bE, fR, fS, fT, fU, fV, fW, fX, fY, cO, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, f, aw, gd, ge, gf, kV int32
	var cP, kW, a9, gg, gh, kX, kY, kZ, gi, aF, gj, gk, gl, gm, k0, k1 int32
	var ac, gn, gp, gq, k2, k3, k4, k5, gr, gs, gt, k6, k7, ad, gu, gv int32
	var gw, k8, k9, la, lb, gx, gy, gz, gA, gB, cQ, lc, gC, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, bF, ak, lo, gD, gE, lp, gF, gG int32
	var al, gH, gI, gJ, bG, gK, lq, lr, bH, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, ls, gT, lt, gU, lu, lv, ax, ba, lw, bI, lx, ly, lz, gV, ay int32
	var gW, gX, gY, lA, lB, lC, gZ, am, bJ, g0, g1, g2, bK, g3, lD, lE int32
	var g4, g5, g6, bL, bM, bb, g7, g8, g9, cR, cS, cT, cU, ha, hb, cV int32
	var cW, cX, cY, hc, hd, he, hf, hg, hh, hi, n, cZ, hj, hk, bc, lF int32
	var bN, bd, lG, az, lH, lI, lJ, hl, hm, aP, hn, ho, hp, hq, hr, hs int32
	var lK, be, bO, lL, lM, lN, ht, T, lO, lP, lQ, hu, lR, lS, F, c0 int32
	var lT, hv, hw, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, bP, l9 int32
	var c1, bQ, hx, U, ma, bR, mb, mc, md, hy, aA, bS, me, mf, mg, mh int32
	var hz, bT, mi, mj, mk, hA, c2, c3, c4, hB, bf, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, ml, mm, bg, hK, hL, bU, bh, hM, hN, hO, c5, c6, hP int32
	var bV, bW, bX, bY, hQ, hR, bZ, p, q, r, s, t, u, v, w, x int32
	var y, z, A, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, an, I, ao, V, J, K, ap, aq, ar, as, at, L, N, O, P int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int32
	var in, aQ, c7, c8, c9, da, db, dc, dd, de, io, aR, aS, ae, aT, aU int32
	var aV, aW, aX, aY, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, b0, iD, iE, b1, iF, iG, b2, iH, iI, b3, iJ, iK, bi, b4 int32
	var mn, mo, mp, b5, iL, iM, b6, iN, iO, b7, iP, iQ, b8, iR, iS, iT int32
	var bj, bk int32
	var iU, mq, mr int64
	_, _ = i1, mp
	iV = m.G0
	b = iV - 176
	m.G0 = b
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iU
	b9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iW
	mq = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mr
	if l3 == 0 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto h
	}
	if bl == 0 {
		goto W
	}
	df = l1 + l2<<2
	switch l2 {
	case 0:
		goto bs
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 19777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 21106
	iZ = m.G13
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bm+104387, b)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b6 == 0 {
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iN {
		goto q
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO
	if iO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 == 0 {
		goto r
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iP {
		goto r
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iQ
	if iQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 == 0 {
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iR {
		goto s
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iS
	if iS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
s:
	iT = m.G1
	Fn2171(m, iT+19750, 109, iT+1602)
	a = m.M
	bj = b
	bk = 0
j:
	m.G0 = bj + 176
	return bk
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b5 == 0 {
		goto i
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iL {
		goto i
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iM
	if iM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 19777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 21106
	mn = m.G13
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, b4+104387, b+32)
	a = m.M
	goto h
bv:
	bi = aH + 2
	goto d
bw:
	bi = aH + 3
	goto d
k:
	dv = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ja = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[43])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[44])))
	jb = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cl, jb)
	a = m.M
	if aZ == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dw {
		af = aZ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dw + 1
	af = aZ
aa:
	jf = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jg = m.G22
	if jf == jg {
		goto by
	}
	a0 = af
	dD = -2147483648
	dE = b + 100
	aJ = 0
bz:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = Fn2168(m, a0, dE, dD)
	a = m.M
	if aJ == dF {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	dI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dI {
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dJ
	if dJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	co = 0
	if aK == co {
		in = co
		goto ac
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jh = m.G37
	if dK == jh {
		goto bA
	}
	ji = m.G32
	if dK != ji {
		goto bB
	}
bA:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		cp = dL
		d = H
		bo = dL
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dM + 1
	dN = 0
	cp = dN
	d = H
	bo = dN
ad:
	aL = 0
	Q = aL
	X = cp
	R = aL
	e = aL
	i = aL
	h = aL
	D = aL
l:
	if bo != 0 {
		goto bC
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jl = m.G37
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jk != jl {
		goto bD
	}
	if dP <= X {
		goto m
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jm+X<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if dQ < 1073741824 {
		cs = cq
		dS = dQ
		goto ae
	}
	ct = cq
af:
	a2 = X + 1
	c = ct
bE:
	if R == 0 {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	jq = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < d2 {
		goto bF
	}
	jr = m.G11
	*(*int32)(unsafe.Add(a, uint32(jr))) = d2 + 1
bF:
	if Q == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	d5 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[43])))
	cu = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	jt = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, js, cu, jt)
	a = m.M
	if a3 == 0 {
		goto bG
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		aB = a3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d6 + 1
	aB = a3
ag:
	d9 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	Y = 0
	jz = m.G11
	if d9 != -1 {
		goto bH
	}
	ea = 0
	p = jz
	q = aB
	r = c
	s = d
	t = Y
	u = e
	v = 119
	w = i
	x = h
	y = D
	z = ea
	A = ea
a:
	hS = p
	hT = q
	hU = r
	hV = s
	hW = 0
	hX = t
	hY = u
	hZ = v
	h0 = w
	h1 = x
	h2 = y
	h3 = z
	h4 = A
bI:
	h5 = 0
	an = hS
	I = hT
	ao = hU
	V = hV
	J = hW
	K = hX
	ap = hY
	aq = hZ
	ar = h0
	as = h1
	at = h2
	L = h3
	N = h4
	O = h5
	P = h5
b:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h6 {
		goto ah
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h7
	if h7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	if L == 0 {
		goto w
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h8 {
		goto w
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h9
	if h9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ia {
		goto x
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ib
	if ib != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if K == 0 {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if J == 0 {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ij {
		goto B
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ik
	if ik != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto C
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	c7 = an
	c8 = ao
	c9 = aK
	da = ap
	db = aq
	dc = ar
	dd = as
	de = at
ai:
	io = m.G1
	Fn2171(m, io+19750, db, io+1602)
	a = m.M
	aR = c7
	aS = c8
	ae = b
	aT = 0
	aU = c9
	aV = da
	aW = dc
	aX = dd
	aY = de
aj:
	if aU == 0 {
		goto D
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ip {
		goto D
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iq
	if iq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	if aS == 0 {
		goto E
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto E
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	if aR == 0 {
		goto F
	}
	it = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < it {
		goto F
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iu
	if iu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iv {
		goto G
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iw
	if iw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if aX == 0 {
		goto H
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ix {
		goto H
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iy
	if iy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	if aW == 0 {
		goto I
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iz {
		goto I
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iA
	if iA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	if aV == 0 {
		goto J
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iB {
		goto J
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iC
	if iC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	if b0 == 0 {
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iD {
		goto K
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iE
	if iE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	if b1 == 0 {
		goto L
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iF {
		goto L
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iG
	if iG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if b2 == 0 {
		goto M
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iH {
		goto M
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iI
	if iI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+76))
	if b3 == 0 {
		bj = ae
		bk = aT
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iJ {
		bj = ae
		bk = aT
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iK
	if iK != 0 {
		bj = ae
		bk = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	bj = ae
	bk = aT
	goto j
ak:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		ck = l2
		goto bJ
	}
	ci = b + 64 + l2<<2
	dq = dp
	cj = l2
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if i4 == 0 {
		bi = cj
		goto d
	}
	dr = cj + 1
	ds = dq + -1
	if ds != 0 {
		ci = ci + 4
		dq = ds
		cj = dr
		goto bK
	}
	ck = dr
bJ:
	if uint32(l2+-1) < 3 {
		goto k
	}
	aG = b + 64 + ck<<2
	aH = ck
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if i5 == 0 {
		bi = aH
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if i6 != 0 {
		goto bM
	}
	bi = aH + 1
	goto d
bs:
	i2 = m.G1
	i3 = Fn2280(m, l3, df, b+96, b+64, l2, bl, i2+19777)
	a = m.M
	if i3 < 0 {
		goto h
	}
	goto ak
W:
	if l2 != 4 {
		goto bu
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dk {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dk + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dm {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dm + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dn {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dn + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	goto k
X:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dj + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	iX = m.G1
	iY = Fn2280(m, l3, df, b+96, b+64, l2, bl, iX+19777)
	a = m.M
	if iY < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto ak
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = di + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	goto X
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	goto Y
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dg {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dg + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto Z
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if i7 == 0 {
		goto bv
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	if i8 == 0 {
		goto bw
	}
	dt = 4
	du = aH + dt
	if du != dt {
		aG = aG + 16
		aH = du
		goto bL
	}
	goto k
ac:
	aQ = 0
	c7 = aQ
	c8 = aQ
	c9 = aQ
	da = in
	db = 115
	dc = aQ
	dd = aQ
	de = aQ
	goto ai
al:
	in = 0
	goto ac
bx:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bV
	}
	jc = m.G17
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dx, jd)
	a = m.M
	if je == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	dy = Fn2174(m, cl)
	a = m.M
	if dy == 0 {
		goto al
	}
	af = dy
	goto aa
by:
	cm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dz + 1
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA + 1
bX:
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	a0 = cm
	dD = 1
	dE = b + 96
	aJ = cn
	goto bz
bB:
	bn = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if bn == 0 {
		a1 = 0
		c7 = a1
		c8 = a1
		c9 = aK
		da = co
		db = 117
		dc = a1
		dd = a1
		de = a1
		goto ai
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if dO != 0 {
		cp = -1
		d = bn
		bo = dO
		goto ad
	}
	W = 0
	p = W
	q = W
	r = W
	s = bn
	t = W
	u = W
	v = 117
	w = W
	x = W
	y = W
	z = W
	A = W
	goto a
an:
	bZ = 0
	p = hR
	q = bZ
	r = c
	s = d
	t = bZ
	u = e
	v = 119
	w = i
	x = h
	y = D
	z = bZ
	A = bZ
	goto a
n:
	hQ = 0
	p = g
	q = bV
	r = c
	s = d
	t = hQ
	u = e
	v = bW
	w = i
	x = h
	y = bX
	z = bY
	A = hQ
	goto a
N:
	hP = 0
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = c6
	w = i
	x = h
	y = n
	z = hP
	A = hP
	goto a
bY:
	lK = m.G1
	be = 129
	bO = m.Env.PyObject_Repr(m, o)
	a = m.M
	if bO == 0 {
		c6 = be
		goto N
	}
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[46])))
	lM = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	lN = m.G25
	if lM == lN {
		T = bO
		goto bZ
	}
	ht = Fn2287(m, bO, lL)
	a = m.M
	if ht == 0 {
		c6 = be
		goto N
	}
	T = ht
bZ:
	lO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+87)))
	if lP&16 == 0 {
		goto ao
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if hu == 0 {
		goto ao
	}
	lR = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	F = lR
b0:
	if F != 0 {
		goto b1
	}
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = be
	w = i
	x = h
	y = n
	z = 0
	A = T
	goto a
m:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		aR = Q
		aS = R
		ae = b
		aT = dX
		aU = aK
		aV = e
		aW = i
		aX = h
		aY = D
		goto aj
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 1
	aR = Q
	aS = R
	ae = b
	aT = dZ
	aU = aK
	aV = e
	aW = i
	aX = h
	aY = D
	goto aj
bC:
	dT = m.T0[bo].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dT != 0 {
		a2 = X
		c = dT
		goto bE
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto m
	}
	jn = m.G27
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn2193(m, dU, jo)
	a = m.M
	if jp != 0 {
		goto b2
	}
	bp = 0
	p = Q
	q = bp
	r = R
	s = d
	t = bp
	u = e
	v = 117
	w = i
	x = h
	y = D
	z = bp
	A = bp
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(cs))) = dS + 1
	ct = cs
	goto af
bD:
	if dP <= X {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+16+X<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dR {
		ct = cr
		goto af
	}
	cs = cr
	dS = dR
	goto ae
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bG:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b3
	}
	ju = m.G17
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.G11
	jx = m.Env.PyErr_GivenExceptionMatches(m, d7, jv)
	a = m.M
	if jx == 0 {
		hR = jw
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	jy = m.G11
	d8 = Fn2174(m, cu)
	a = m.M
	if d8 == 0 {
		hR = jy
		goto an
	}
	aB = d8
	goto ag
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eb {
		goto aq
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ec
	if ec != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	if d9 == 0 {
		goto b4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, jB, b+144, int32(-2147483646), int32(0))
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	jC = m.G11
	if a4 != 0 {
		goto b6
	}
	bq = 0
	p = jC
	q = bq
	r = c
	s = d
	t = bq
	u = e
	v = 120
	w = i
	x = h
	y = D
	z = bq
	A = bq
	goto a
e:
	if a5 == 0 {
		Q = g
		X = a2
		R = c
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jT = m.G37
	if ev == jT {
		goto b7
	}
	jU = m.G32
	if ev != jU {
		goto b8
	}
b7:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		k = aI
		bu = ew
		cy = ew
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ex + 1
	ey = 0
	k = aI
	bu = ey
	cy = ey
as:
	B = D
	au = cy
at:
	if bu != 0 {
		goto b9
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G37
	eC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jW != jX {
		goto ca
	}
	if eC <= au {
		goto o
	}
	jY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(jY+au<<2)))
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if eD < 1073741824 {
		eF = eD
		cB = cz
		goto au
	}
	cC = cz
av:
	n = cC
	cZ = au + 1
cb:
	if B == 0 {
		goto O
	}
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto O
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	bc = 0
	lF = m.Env.PyObject_HasAttrWithError(m, n, o)
	a = m.M
	switch lF + 1 {
	case 0:
		an = g
		I = k
		ao = c
		V = d
		J = bc
		K = Y
		ap = e
		aq = 126
		ar = i
		as = h
		at = n
		L = bc
		N = bc
		O = bc
		P = bc
		goto b
	case 1:
		B = n
		au = cZ
		goto at
	default:
	}
	bN = 127
	bd = 0
	lG = m.Env.PyObject_IsSubclass(m, n, aK)
	a = m.M
	switch lG + 1 {
	case 0:
		an = g
		I = k
		ao = c
		V = d
		J = bd
		K = Y
		ap = e
		aq = bN
		ar = i
		as = h
		at = n
		L = bd
		N = bd
		O = bd
		P = bd
		goto b
	case 1:
		goto aw
	default:
	}
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		c6 = bN
		goto N
	}
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[48])))
	lJ = m.Env.PyObject_GetOptionalAttr(m, n, lI, b+144)
	a = m.M
	if lJ != 0 {
		goto cc
	}
	hl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hl {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = hl + 1
cd:
	aP = az
ce:
	hn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hn {
		goto ax
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ho
	if ho != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	hp = 0
	hq = m.Env.PySequence_Contains(m, aP, o)
	a = m.M
	if hp <= hq {
		goto cf
	}
	p = g
	q = k
	r = c
	s = d
	t = aP
	u = e
	v = bN
	w = i
	x = h
	y = n
	z = hp
	A = 0
	goto a
f:
	es = m.G12
	cv = base.B2i32(E == es)
	if E == es {
		g = E
		a5 = cv
		goto e
	}
	jR = m.G11
	if E == jR {
		g = E
		a5 = cv
		goto e
	}
	jS = m.G5
	if E == jS {
		g = E
		a5 = cv
		goto e
	}
	et = 0
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if et <= eu {
		g = E
		a5 = eu
		goto e
	}
	cw = 0
	p = E
	q = cw
	r = c
	s = d
	t = cw
	u = e
	v = 124
	w = i
	x = h
	y = D
	z = et
	A = cw
	goto a
ay:
	jQ = m.G11
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
	E = er
	goto f
b4:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+87)))
	jK = m.G11
	el = 0
	if jJ&16 == el {
		g = jK
		a5 = el
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = em + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	br = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto az
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eo
	if eo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	jN = m.G11
	if br != 0 {
		goto ch
	}
	bs = 0
	p = jN
	q = bs
	r = c
	s = d
	t = bs
	u = e
	v = 122
	w = i
	x = h
	y = D
	z = bs
	A = bs
	goto a
b6:
	eg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	jD = m.G5
	jE = m.G12
	jF = m.G11
	if a4 == jD {
		goto ci
	}
	aM = jE
cj:
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ei {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ei + 1
ck:
	jG = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ej {
		E = aM
		goto f
	}
	jH = m.G11
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = ek
	if ek == 0 {
		er = aM
		goto ay
	}
	E = aM
	goto f
ci:
	aM = jF
	goto cj
ch:
	jO = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ep {
		E = br
		goto f
	}
	jP = m.G11
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = eq
	if eq != 0 {
		E = br
		goto f
	}
	er = br
	goto ay
b8:
	ez = 125
	eA = 0
	bt = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if bt == 0 {
		cx = 0
		p = g
		q = cx
		r = c
		s = d
		t = cx
		u = e
		v = ez
		w = i
		x = h
		y = D
		z = eA
		A = cx
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	if eB == 0 {
		bV = bt
		bW = ez
		bX = D
		bY = eA
		goto n
	}
	k = bt
	bu = eB
	cy = -1
	goto as
o:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	ag = 0
	j = m.Env.PyList_New(m, ag)
	a = m.M
	if j != 0 {
		goto cl
	}
	cV = e
	cW = 133
	cX = i
	cY = h
aC:
	hc = 0
	hd = hc
	he = cV
	hf = cW
	hg = cX
	hh = cY
	hi = hc
cm:
	p = g
	q = hd
	r = c
	s = d
	t = 0
	u = he
	v = hf
	w = hg
	x = hh
	y = B
	z = hi
	A = ag
	goto a
b9:
	eG = m.T0[bu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eG != 0 {
		n = eG
		cZ = au
		goto cb
	}
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto o
	}
	jZ = m.G27
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = Fn2193(m, eH, j0)
	a = m.M
	if j1 != 0 {
		goto cn
	}
	eI = 0
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = 125
	w = i
	x = h
	y = B
	z = eI
	A = eI
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(cB))) = eF + 1
	cC = cB
	goto av
ca:
	if eC <= au {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k+16+au<<2)))
	eE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eE {
		cC = cA
		goto av
	}
	eF = eE
	cB = cA
	goto au
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cl:
	if h == 0 {
		goto P
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		goto P
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eM
	if eM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j2 = m.G37
	if eN == j2 {
		goto co
	}
	j3 = m.G32
	if eN != j3 {
		goto cp
	}
co:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eP {
		C = H
		cD = eO
		bw = eO
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eP + 1
	eQ = 0
	C = H
	cD = eQ
	bw = eQ
aD:
	l = i
	G = cD
c:
	if bw != 0 {
		goto cq
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j6 = m.G37
	eT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if j5 != j6 {
		goto cr
	}
	if eT <= G {
		goto p
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(j7+G<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eU < 1073741824 {
		cG = cE
		eW = eU
		goto aE
	}
	cH = cE
aF:
	f = cH
	aw = G + 1
cs:
	if l == 0 {
		goto Q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto Q
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ge
	if ge != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gf = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[43])))
	cP = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[45])))
	kW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cP, kW)
	a = m.M
	if a9 == 0 {
		goto ct
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		aF = a9
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
	aF = a9
aG:
	gj = m.Env.PyObject_IsInstance(m, f, aF)
	a = m.M
	if gj != -1 {
		goto cu
	}
	bL = aF
	bM = 135
R:
	p = g
	q = C
	r = c
	s = d
	t = bL
	u = e
	v = bM
	w = f
	x = j
	y = B
	z = 0
	A = ag
	goto a
aH:
	cV = e
	cW = ha
	cX = hb
	cY = j
	goto aC
S:
	hd = cR
	he = cS
	hf = cT
	hg = cU
	hh = j
	hi = 0
	goto cm
aI:
	cR = g7
	cS = e
	cT = g8
	cU = g9
	goto S
cp:
	eR = 134
	bv = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if bv == 0 {
		ha = eR
		hb = i
		goto aH
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(j4)+112))
	if eS == 0 {
		g7 = bv
		g8 = eR
		g9 = i
		goto aI
	}
	C = bv
	cD = -1
	bw = eS
	goto aD
g:
	cR = C
	cS = e
	cT = bb
	cU = f
	goto S
aJ:
	bb = 135
	goto g
p:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	cI = 142
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[50])))
	ah = m.Env.PyUnicode_Join(m, kc, j)
	a = m.M
	if ah == 0 {
		ha = cI
		hb = l
		goto aH
	}
	a6 = 0
	kd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	switch kd + 1 {
	case 0:
		an = g
		I = ah
		ao = c
		V = d
		J = a6
		K = a6
		ap = e
		aq = cI
		ar = l
		as = j
		at = B
		L = a6
		N = ag
		O = a6
		P = a6
		goto b
	default:
	case 2:
		goto cv
	}
	e3 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[51])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < e4 {
		aC = cK
		goto aL
	}
	e5 = cK
	e6 = e4
	e7 = e3 + 803764
cw:
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6 + 1
	ke = *(*int32)(unsafe.Add(a, uint32(e7)))
	aC = ke
aL:
	kf = m.G5
	if aC != kf {
		Z = aC
		goto cx
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[52])))
	Z = kh
cx:
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e8 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8 + 1
cy:
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e9 {
		goto aM
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fa
	if fa != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	kk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	fd = 25
	fe = 31
	ff = 2
	fg = 7
	S = Fn2286(m, b+132, 3, kk+kl+1, fc<<(uint(fd)%32)>>(uint(fe)%32)+int32(uint32(fc)>>(uint(ff)%32))&fg|(fb<<(uint(fd)%32)>>(uint(fe)%32)+int32(uint32(fb)>>(uint(ff)%32))&fg))
	a = m.M
	if S != 0 {
		goto cz
	}
	p = g
	q = ah
	r = c
	s = d
	t = Z
	u = e
	v = cI
	w = l
	x = j
	y = B
	z = 0
	A = ag
	goto a
cq:
	eX = m.T0[bw].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if eX != 0 {
		f = eX
		aw = G
		goto cs
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto p
	}
	j8 = m.G27
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = Fn2193(m, eY, j9)
	a = m.M
	if ka != 0 {
		goto cA
	}
	g7 = C
	g8 = 134
	g9 = l
	goto aI
aE:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eW + 1
	cH = cG
	goto aF
cr:
	if eT <= G {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C+16+G<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eV {
		cH = cF
		goto aF
	}
	cG = cF
	eW = eV
	goto aE
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cv:
	e1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[54])))
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741824 <= e2 {
		aC = cJ
		goto aL
	}
	e5 = cJ
	e6 = e2
	e7 = e1 + 803772
	goto cw
cz:
	fh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fh {
		goto aN
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fi
	if fi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto aO
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk
	if fk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if e == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	fn = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[43])))
	cL = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[55])))
	kn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, km, cL, kn)
	a = m.M
	if a7 == 0 {
		goto cB
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fo {
		ai = a7
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fo + 1
	ai = a7
aP:
	kr = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[56])))
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fs == 0 {
		goto cC
	}
	kt = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ai, fr)
	a = m.M
	aa = kt
cD:
	ft = 144
	if aa != 0 {
		goto cE
	}
	cR = ai
	cS = S
	cT = ft
	cU = l
	goto S
aQ:
	cV = S
	cW = 144
	cX = l
	cY = j
	goto aC
cB:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cF
	}
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, fp, kp)
	a = m.M
	if kq == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fq = Fn2174(m, cL)
	a = m.M
	if fq == 0 {
		goto aQ
	}
	ai = fq
	goto aP
cC:
	ku = m.Env.PyObject_GetAttr(m, ai, fr)
	a = m.M
	aa = ku
	goto cD
cE:
	fu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	kv = m.G1
	bx = m.Env.PyObject_Repr(m, o)
	a = m.M
	if bx == 0 {
		goto aS
	}
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[46])))
	kx = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ky = m.G25
	if kx == ky {
		ab = bx
		goto cG
	}
	fw = Fn2287(m, bx, kw)
	a = m.M
	if fw == 0 {
		goto aS
	}
	ab = fw
cG:
	kz = m.G1
	by = m.Env.PyObject_Repr(m, i9)
	a = m.M
	if by == 0 {
		goto aT
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[46])))
	kB = *(*int32)(unsafe.Add(a, uint32(by)+4))
	kC = m.G25
	if kB == kC {
		aj = by
		goto cH
	}
	fx = Fn2287(m, by, kA)
	a = m.M
	if fx == 0 {
		goto aT
	}
	aj = fx
cH:
	kD = m.G1
	bz = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bz == 0 {
		goto aU
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[46])))
	kF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kG = m.G25
	if kF == kG {
		av = bz
		goto cI
	}
	fy = Fn2287(m, bz, kE)
	a = m.M
	if fy == 0 {
		goto aU
	}
	av = fy
cI:
	a8 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	fA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fB = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	kM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bA = 25
	bB = 31
	bC = 2
	bD = 7
	fC = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aN = Fn2286(m, b+96, 9, kM+kN+kO+kP+135, fA<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fA)>>(uint(bC)%32))&bD|(fz<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fz)>>(uint(bC)%32))&bD)|(fB<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fB)>>(uint(bC)%32))&bD)|(fC<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fC)>>(uint(bC)%32))&bD))
	a = m.M
	if aN != 0 {
		goto cJ
	}
	f9 = ab
	ga = aj
	gb = 0
	gc = av
cK:
	an = g
	I = f9
	ao = c
	V = d
	J = ga
	K = gb
	ap = S
	aq = 145
	ar = l
	as = j
	at = B
	L = aa
	N = ag
	O = gc
	P = 0
	goto b
aV:
	f9 = f6
	ga = f7
	gb = f8
	gc = 0
	goto cK
aW:
	f5 = 0
	f6 = f4
	f7 = f5
	f8 = f5
	goto aV
aS:
	f4 = 0
	goto aW
aT:
	f4 = ab
	goto aW
aU:
	f6 = ab
	f7 = aj
	f8 = 0
	goto aV
cJ:
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	kQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kR = m.G22
	if kQ == kR {
		goto cL
	}
	fN = -2147483646
	aD = 0
	fO = b + 144 | 4
	aO = aa
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	kS = m.G57
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kT
	fP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kU
	aE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[63])))
	if aE != 0 {
		goto cN
	}
	fZ = aD
	f0 = aO
	f1 = aN
cO:
	p = g
	q = 0
	r = c
	s = d
	t = fZ
	u = S
	v = ft
	w = l
	x = j
	y = B
	z = f0
	A = f1
	goto a
cL:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fJ + 1
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fK + 1
cQ:
	fL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fL {
		goto a0
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fM
	if fM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	fN = 3
	aD = cN
	fO = b + 144
	aO = cM
	goto cM
cR:
	f2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f2 {
		Q = g
		X = a2
		R = c
		e = S
		i = l
		h = j
		D = B
		goto l
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f3
	if f3 != 0 {
		Q = g
		X = a2
		R = c
		e = S
		i = l
		h = j
		D = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	Q = g
	X = a2
	R = c
	e = S
	i = l
	h = j
	D = B
	goto l
cN:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ + 1
cS:
	bE = m.Env.PyObject_Vectorcall(m, aO, fO, fN, aE)
	a = m.M
	if aD == 0 {
		goto U
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto U
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fS
	if fS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fT {
		goto a1
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU
	if fU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	fV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fV {
		goto a2
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fW
	if fW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto a3
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	if bE != 0 {
		goto cR
	}
	cO = 0
	fZ = cO
	f0 = cO
	f1 = cO
	goto cO
ct:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cT
	}
	kX = m.G17
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, gh, kY)
	a = m.M
	if kZ == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gi = Fn2174(m, cP)
	a = m.M
	if gi == 0 {
		goto aJ
	}
	aF = gi
	goto aG
cu:
	gk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gk {
		goto a4
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gl
	if gl != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a4:
	if gj == 0 {
		goto cU
	}
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gm + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	ac = m.Env.PyObject_VectorcallMethod(m, k1, b+144, int32(-2147483646), int32(0))
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gn {
		goto a5
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gp
	if gp != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a5:
	gq = 136
	if ac == 0 {
		bb = gq
		goto g
	}
	k2 = m.G12
	if ac == k2 {
		goto a6
	}
	k3 = m.G11
	if ac == k3 {
		goto a6
	}
	k4 = m.G5
	if ac != k4 {
		goto cW
	}
a6:
	k5 = m.G12
	gQ = base.B2i32(ac == k5)
cX:
	gR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gR {
		goto a7
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gS
	if gS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a7:
	if gQ != 0 {
		l = f
		G = aw
		goto c
	}
	ls = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[64])))
	lt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if gU == 0 {
		goto cY
	}
	lu = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, f, gT)
	a = m.M
	ax = lu
cZ:
	ba = 137
	if ax == 0 {
		bb = ba
		goto g
	}
	lw = m.G1
	bI = m.Env.PyObject_Repr(m, ax)
	a = m.M
	if bI == 0 {
		bL = ax
		bM = ba
		goto R
	}
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[46])))
	ly = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	lz = m.G25
	if ly == lz {
		ay = bI
		goto c0
	}
	gV = Fn2287(m, bI, lx)
	a = m.M
	if gV == 0 {
		bL = ax
		bM = ba
		goto R
	}
	ay = gV
c0:
	gW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a8:
	gY = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	lC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	am = Fn2286(m, b+132, 3, lC+12, gZ<<25>>31+int32(uint32(gZ)>>2)&7)
	a = m.M
	if am != 0 {
		goto c1
	}
	bJ = 0
	an = g
	I = C
	ao = c
	V = d
	J = bJ
	K = bJ
	ap = e
	aq = ba
	ar = f
	as = j
	at = B
	L = bJ
	N = ag
	O = bJ
	P = ay
	goto b
a9:
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	l = f
	G = aw
	goto c
ba:
	p = g
	q = C
	r = c
	s = d
	t = gN
	u = e
	v = gO
	w = f
	x = j
	y = B
	z = gP
	A = 0
	goto a
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gt + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	ad = m.Env.PyObject_VectorcallMethod(m, k7, b+144, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gu {
		goto bb
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gv
	if gv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	gw = 139
	if ad == 0 {
		bb = gw
		goto g
	}
	k8 = m.G12
	if ad == k8 {
		goto bc
	}
	k9 = m.G11
	if ad == k9 {
		goto bc
	}
	la = m.G5
	if ad != la {
		goto c3
	}
bc:
	lb = m.G12
	gz = base.B2i32(ad == lb)
c4:
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto bd
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	if gz != 0 {
		l = f
		G = aw
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lc = m.G25
	if cQ != lc {
		goto c5
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gC {
		ak = f
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gC + 1
	ak = f
be:
	lo = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	gE = 140
	lp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gF = 2
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	al = Fn2286(m, b+132, 3, lp+gF, gG<<25>>31+int32(uint32(gG)>>(uint(gF)%32))&7)
	a = m.M
	if al == 0 {
		bL = ak
		bM = gE
		goto R
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gH {
		goto bf
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gI
	if gI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gJ <= bG {
		goto bg
	}
	if bG <= gJ>>1 {
		goto bg
	}
	gK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gK + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG + 1
	lq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(lq+bG<<2))) = al
c7:
	gL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gL {
		l = f
		G = aw
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gM
	if gM != 0 {
		l = f
		G = aw
		goto c
	}
	g6 = al
	goto a9
cW:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if gr <= gs {
		gQ = gs
		goto cX
	}
	gN = ac
	gO = gq
	gP = gr
	goto ba
c3:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if gy < gx {
		gN = ad
		gO = gw
		gP = gx
		goto ba
	}
	gz = gy
	goto c4
c5:
	ld = m.G24
	if cQ != ld {
		goto c8
	}
	le = m.G24
	lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
	lg = m.T0[lf].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bF = lg
bh:
	if bF != 0 {
		ak = bF
		goto be
	}
	bb = 140
	goto g
c8:
	lh = m.G23
	if cQ == lh {
		li = m.G23
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bF = lk
		goto bh
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[46])))
	ln = m.Env.PyObject_Format(m, f, lm)
	a = m.M
	bF = ln
	goto bh
bg:
	lr = m.Env.PyList_Append(m, j, al)
	a = m.M
	if lr != -1 {
		goto c7
	}
	bH = 0
	an = g
	I = C
	ao = c
	V = d
	J = bH
	K = bH
	ap = e
	aq = gE
	ar = f
	as = j
	at = B
	L = bH
	N = ag
	O = bH
	P = al
	goto b
cY:
	lv = m.Env.PyObject_GetAttr(m, f, gT)
	a = m.M
	ax = lv
	goto cZ
c1:
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g2 <= bK {
		goto bj
	}
	if bK <= g2>>1 {
		goto bj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = g3 + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK + 1
	lD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(lD+bK<<2))) = am
da:
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		l = f
		G = aw
		goto c
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		l = f
		G = aw
		goto c
	}
	g6 = am
	goto a9
bj:
	lE = m.Env.PyList_Append(m, j, am)
	a = m.M
	if lE != -1 {
		goto da
	}
	p = g
	q = C
	r = c
	s = d
	t = am
	u = e
	v = ba
	w = f
	x = j
	y = B
	z = 0
	A = ag
	goto a
aw:
	goto bY
cc:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hm != 0 {
		aP = hm
		goto ce
	}
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = bN
	w = i
	x = h
	y = n
	z = az
	A = 0
	goto a
cf:
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		goto bk
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	if hq == 1 {
		B = n
		au = cZ
		goto at
	}
	goto aw
ao:
	lS = m.Env.PyObject_GetAttr(m, n, o)
	a = m.M
	F = lS
	goto b0
b1:
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lT = m.G25
	if c0 != lT {
		goto db
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if hv <= 1073741823 {
		goto dc
	}
	U = F
V:
	ma = m.G1
	bR = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bR == 0 {
		goto bl
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[46])))
	mc = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	md = m.G25
	if mc == md {
		aA = bR
		goto dd
	}
	hy = Fn2287(m, bR, mb)
	a = m.M
	if hy == 0 {
		goto bl
	}
	aA = hy
dd:
	bS = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	hz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bT = 7
	mi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	c2 = 25
	c3 = 31
	c4 = 2
	hB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bf = Fn2286(m, b+144, bT, mi+mj+mk+54, hA<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hA)>>(uint(c4)%32))&bT|(hz<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hz)>>(uint(c4)%32))&bT)|(hB<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hB)>>(uint(c4)%32))&bT))
	a = m.M
	if bf != 0 {
		goto de
	}
	hC = 0
	an = g
	I = k
	ao = c
	V = d
	J = aA
	K = Y
	ap = e
	aq = be
	ar = i
	as = h
	at = n
	L = hC
	N = T
	O = U
	P = hC
	goto b
bm:
	if 1073741823 < c1 {
		U = bQ
		goto V
	}
	hx = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	if hx != 0 {
		U = bQ
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	U = bQ
	goto V
db:
	lU = m.G24
	if c0 != lU {
		goto df
	}
	lV = m.G24
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+44))
	lX = m.T0[lW].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bP = lX
bn:
	if bP != 0 {
		goto dg
	}
	hS = g
	hT = k
	hU = c
	hV = d
	hW = F
	hX = Y
	hY = e
	hZ = be
	h0 = i
	h1 = h
	h2 = n
	h3 = 0
	h4 = T
	goto bI
dc:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	c1 = hw
	bQ = F
	goto bm
df:
	lY = m.G23
	if c0 == lY {
		lZ = m.G23
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+44))
		l5 = m.T0[l4].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		bP = l5
		goto bn
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[46])))
	l8 = m.Env.PyObject_Format(m, F, l7)
	a = m.M
	bP = l8
	goto bn
dg:
	l9 = *(*int32)(unsafe.Add(a, uint32(F)))
	c1 = l9
	bQ = bP
	goto bm
bl:
	c5 = 0
	an = g
	I = k
	ao = c
	V = d
	J = c5
	K = Y
	ap = e
	aq = 130
	ar = i
	as = h
	at = n
	L = c5
	N = T
	O = U
	P = c5
	goto b
de:
	hD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hD {
		goto bo
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hE
	if hE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bo:
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hF {
		goto bp
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hG
	if hG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto bq
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bq:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	ml = m.G26
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	bg = Fn2168(m, mm, b+92, -2147483647)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
br:
	bU = 128
	if bg == 0 {
		bV = k
		bW = bU
		bX = n
		bY = hJ
		goto n
	}
	bh = 0
	Fn2204(m, bg, bh, bh)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hM {
		bV = k
		bW = bU
		bX = n
		bY = bh
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hN
	if hN != 0 {
		bV = k
		bW = bU
		bX = n
		bY = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	hO = 0
	p = g
	q = k
	r = c
	s = d
	t = hO
	u = e
	v = bU
	w = i
	x = h
	y = n
	z = bh
	A = hO
	goto a
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, jp, b, ci, cj, jq, ck, dp, cl, dq, cm, dr, jr, js, ds, bR int32
	var dt, q, jt, cn, ju, co, jv, cp, jw, jx, jy, jz, bS, jA, jB, jC int32
	var cq, bT, jD, jE, jF, aQ, du, jG, jH, jI, jJ, jK, bU, dv, dw, bV int32
	var dx, dy, bW, dz, dA, bX, dB, dC, bY, dD, dE, dF, dG, dH, H, r int32
	var dI, jL, cr, jM, a6, dJ, dK, jN, jO, jP, dL, I, jQ, jR, cs, ct int32
	var dM, dN, dO, dP, dQ, a7, aR, dR, dS, i, dT, dU, dV, dW, dX, jS int32
	var cu, jT, a8, dY, dZ, d0, jU, jV, jW, cv, jX, a9, cw, d1, jY, d2 int32
	var jZ, d3, j0, j1, cx, d4, d5, g, j2, d6, j3, d7, j4, j5, e, d8 int32
	var j6, j7, j8, j9, d9, ea, eb, ec, ka, ed, kb, cy, kc, ba, ee, ef int32
	var kd, ke, kf, eg, J, kg, eh, kh, ei, ki, kj, w, ej, ek, el, kk int32
	var em, kl, en, km, kn, aS, ko, kp, cz, cA, eo, ep, eq, er, es, bb int32
	var aT, et, j, eu, ev, ew, ex, ey, ez, eA, eB, eC, kq, cB, kr, bc int32
	var eD, eE, ks, kt, ku, eF, K, kv, eG, kw, eH, kx, ky, l, eI, eJ int32
	var L, cC, eK, kz, eL, kA, eM, kB, kC, s, cD, cE, kD, kE, eN, eO int32
	var eP, kF, bZ, cF, eQ, am, x, eR, eS, eT, eU, kG, eV, kH, kI, cG int32
	var eW, eX, cH, kJ, eY, eZ, n, e0, e1, e2, e3, e4, kK, kL, e5, e6 int32
	var b0, e7, kM, e8, cI, e9, fa, bd, kN, kO, kP, kQ, cJ, fb, fc, fd int32
	var kR, kS, kT, b1, fe, cK, ff, fg, cL, fh, be, bf, fi, fj, t, fk int32
	var fl, kU, cM, aD, bg, fm, kV, kW, fn, fo, fp, fq, fr, bh, bi, fs int32
	var ft, kX, cN, kY, bj, fu, fv, kZ, k0, k1, fw, N, k2, fx, k3, fy int32
	var k4, k5, p, fz, fA, O, fB, k6, fC, k7, fD, k8, k9, u, b2, la int32
	var lb, fE, fF, fG, lc, b3, cO, fH, an, P, fI, fJ, fK, fL, fM, ld int32
	var fN, le, lf, cP, fO, fP, aU, lg, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, cQ, aE, f2, f3, f4, f5, f6, lh, cR, li, bk, f7 int32
	var f8, lj, lk, ll, f9, Q, lm, ga, ln, gb, lo, lp, R, cS, gc, gd int32
	var lq, lr, cT, cU, ge, gf, gg, gh, gi, bl, aV, gj, k, gk, gl, gm int32
	var gn, gp, gq, gr, gs, ls, cV, lt, bm, gt, gu, lu, lv, lw, gv, S int32
	var lx, gw, ly, gx, lz, lA, o, gy, gz, T, gA, gB, gC, b4, gD, lB int32
	var gE, lC, gF, lD, lE, v, cW, cX, lF, lG, gG, gH, gI, gJ, lH, b5 int32
	var cY, gK, ao, y, gL, gM, gN, gO, lI, gP, lJ, lK, cZ, gQ, gR, b6 int32
	var lL, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var h, f, lM, g7, lN, g8, lO, lP, c, g9, ha, lQ, c0, lR, bn, hb int32
	var hc, lS, lT, lU, hd, aW, he, hf, hg, hh, b7, hi, lV, c1, lW, bo int32
	var hj, hk, lX, lY, lZ, hl, U, l4, hm, l5, hn, l6, l7, aF, ho, hp int32
	var l8, aG, hq, l9, ma, hr, hs, ht, hu, hv, hw, hx, hy, mb, c2, mc int32
	var bp, hz, hA, md, me, mf, hB, V, mg, hC, mh, hD, mi, mj, aH, hE int32
	var hF, hG, mk, aI, hH, ml, mm, aX, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, mn, hR, mo, hS, mp, mq, hT, d, mr, hU, ms, hV, mt, mu, hW int32
	var mv, hX, mw, hY, mx, my, aY, c3, hZ, h0, mz, mA, h1, mB, h2, h3 int32
	var h4, h5, W, mC, h6, mD, h7, mE, mF, h8, h9, ia, ib, mG, mH, mI int32
	var mJ, ic, id, ie, mK, ig, mL, ih, mM, mN, mO, mP, ii, ij, ik, il int32
	var im, in, mQ, io, ip, mR, mS, mT, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, mU, mV, mW, bq, br, bs, bt, bu, dd, de, df, dg, dh, di, dj int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, bv, z, A, B, C, D, E int32
	var F, G, iz, iA, bw, bx, by, bz, bA, bB, bC, dk, X, Y, Z, aa int32
	var ab, ac, ad, ae, iB, iC, aZ, a0, a1, a2, a3, a4, a5, ap, aq, ar int32
	var as, at, au, av, iD, iE, bD, bE, bF, bG, bH, bI, iF, iG, iH, dl int32
	var aw, ax, ay, az, aA, aB, iI, iJ, b8, b9, ca, cb, cc, iK, dm, dn int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, aJ, aK, aL, aM, aN, aO, af, ag int32
	var ah, ai, aj, ak, al, iT, iU, iV, iW, iX, iY, iZ, bJ, bK, bL, bM int32
	var bN, bO, bP, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, aP int32
	var aC, jc, jd, cd, je, jf, ce, jg, jh, cf, ji, jj, cg, jk, jl, ch int32
	var jm, jn, bQ int32
	var jo, mX, mY, mZ int64
	_, _, _, _, _, _, _ = jz, jC, jF, jK, kQ, kT, mT
	do = 0
	jp = m.G0
	b = jp - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jo
	ci = m.G1
	mX = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mZ
	if l3 == do {
		goto S
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto e
	}
	if cj == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS + 36694
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS + 21106
	jA = m.G13
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bS+104387, b+16)
	a = m.M
i:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
p:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bW == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bX == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bY == 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
s:
	dF = m.G1
	Fn2171(m, dF+36667, 661, dF+1602)
	a = m.M
	bQ = 0
j:
	m.G0 = b + 208
	return bQ
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dG + 1
bB:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = *(*int32)(unsafe.Add(a, uint32(b)+180))
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dI = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[43])))
	cr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[73])))
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jL, cr, jM)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		I = a6
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dJ + 1
	I = a6
W:
	jQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jR = m.G22
	if jQ == jR {
		goto bD
	}
	dQ = b + 148
	a7 = I
	aR = 0
	dR = -2147483648
bE:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	i = Fn2168(m, a7, dQ, dR)
	a = m.M
	if aR == dS {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	dV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dW
	if dW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if i == 0 {
		goto u
	}
	dX = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[43])))
	cu = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[74])))
	jT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cu, jT)
	a = m.M
	if a8 == 0 {
		goto bF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dY < 1073741824 {
		goto bG
	}
	if q == a8 {
		goto v
	}
	g = q
w:
	j2 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[75])))
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if d7 == 0 {
		goto bH
	}
	j4 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, r, d6)
	a = m.M
	e = j4
bI:
	d8 = 0
	if e != 0 {
		goto bJ
	}
	dm = 674
	dn = 0
Y:
	iL = 0
	aJ = g
	aK = dm
	aL = iL
	aM = d8
	aN = iL
	aO = dn
c:
	af = aJ
	ag = aK
	ah = aL
	ai = aM
	aj = aN
	ak = 0
	al = aO
a:
	iT = m.G1
	Fn2171(m, iT+36667, ag, iT+1602)
	a = m.M
	iU = af
	iV = ah
	iW = ai
	iX = aj
	iY = ak
	iZ = al
bK:
	bJ = iU
	bK = 0
	bL = iV
	bM = iW
	bN = iX
	bO = iY
	bP = iZ
bL:
	i0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i0 {
		goto Z
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i1
	if i1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if bP == 0 {
		goto x
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i2 {
		goto x
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i3
	if i3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	if bL == 0 {
		goto y
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i4 {
		goto y
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i5
	if i5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i6 {
		goto z
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i7
	if i7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i8 {
		goto A
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i9
	if i9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bO == 0 {
		aP = bJ
		aC = bK
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ja {
		aP = bJ
		aC = bK
		goto k
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jb
	if jb != 0 {
		aP = bJ
		aC = bK
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aP = bJ
	aC = bK
k:
	jc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jc {
		goto aa
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jd
	if jd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == 0 {
		goto B
	}
	je = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < je {
		goto B
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jf
	if jf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ce == 0 {
		goto C
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jg {
		goto C
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jh
	if jh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
C:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == 0 {
		goto D
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ji {
		goto D
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jj
	if jj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
D:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cg == 0 {
		goto E
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jk {
		goto E
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jl
	if jl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
E:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == 0 {
		bQ = aC
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jm {
		bQ = aC
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jn
	if jn != 0 {
		bQ = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bQ = aC
	goto j
e:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto i
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aQ != 0 {
		goto bA
	}
	du = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du + 36694
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jH
	jI = m.G13
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, du+91793, b+48)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT + 36694
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT + 21106
	jD = m.G13
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_Format(m, jE, bT+104387, b+112)
	a = m.M
	goto e
S:
	if l2 != 3 {
		goto bz
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp + 36694
	jw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	jx = m.G13
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cp+91793, b)
	a = m.M
	goto e
T:
	jr = m.G1
	js = Fn2280(m, l3, l1+l2<<2, b+144, b+176, l2, cj, jr+36694)
	a = m.M
	if js < 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ds != 0 {
		q = ds
		goto bM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dt {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dt + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	q = bR
bM:
	if 3 <= uint32(l2) {
		goto l
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if jt != 0 {
		goto bO
	}
	cq = l2
	goto F
U:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dr {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dr + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	goto T
V:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dq + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	goto U
by:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dp {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dp + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ck
	goto V
bO:
	cn = l2 + 1
	if cn == 3 {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b+176+cn<<2)))
	if ju == 0 {
		cq = cn
		goto F
	}
	co = l2 + 2
	if co == 3 {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+176+co<<2)))
	if jv != 0 {
		goto l
	}
	cq = co
	goto F
ab:
	iS = 0
	aJ = iO
	aK = iP
	aL = iQ
	aM = iS
	aN = iS
	aO = iR
	goto c
ac:
	iN = 0
	iO = q
	iP = iM
	iQ = iN
	iR = iN
	goto ab
ad:
	iM = 671
	goto ac
ae:
	ka = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[43])))
	if ec == 0 {
		goto bS
	}
	kb = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[76])))
	kc = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ed, cy, kc)
	a = m.M
	if ba == 0 {
		goto bT
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ee {
		J = ba
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee + 1
	J = ba
af:
	kg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[77])))
	kh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if ei == 0 {
		goto bU
	}
	ki = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, J, eh)
	a = m.M
	w = ki
bV:
	if w != 0 {
		goto bW
	}
	ej = 0
	fT = ej
	fU = J
	fV = ej
	fW = 676
bX:
	fX = fT
	fY = fU
	fZ = fV
	f0 = 0
	f1 = fW
bY:
	cQ = 0
	X = fX
	Y = fY
	Z = fZ
	aa = cQ
	ab = cQ
	ac = cQ
	ad = f0
	ae = f1
d:
	iB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iB {
		aZ = X
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto m
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iC
	if iC != 0 {
		aZ = X
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aZ = X
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
m:
	if aZ == 0 {
		bD = a0
		bE = a1
		bF = a2
		bG = a3
		bH = a4
		bI = a5
		goto G
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
	at = a3
	au = a4
	av = a5
f:
	iD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iD {
		bD = aq
		bE = ar
		bF = as
		bG = at
		bH = au
		bI = av
		goto G
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iE
	if iE != 0 {
		bD = aq
		bE = ar
		bF = as
		bG = at
		bH = au
		bI = av
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bD = aq
	bE = ar
	bF = as
	bG = at
	bH = au
	bI = av
G:
	if bD == 0 {
		b8 = bE
		b9 = bF
		ca = bG
		cb = bH
		cc = bI
		goto H
	}
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
g:
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		b8 = ax
		b9 = ay
		ca = az
		cb = aA
		cc = aB
		goto H
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		b8 = ax
		b9 = ay
		ca = az
		cb = aA
		cc = aB
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	b8 = ax
	b9 = ay
	ca = az
	cb = aA
	cc = aB
H:
	iK = m.G1
	Fn2171(m, iK+36667, cc, iK+1602)
	a = m.M
	iU = g
	iV = b8
	iW = b9
	iX = ca
	iY = cb
	iZ = e
	goto bK
u:
	eb = m.G1
	Fn2171(m, eb+36667, 669, eb+1602)
	a = m.M
	aP = q
	aC = 0
	goto k
bC:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bZ
	}
	jN = m.G17
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, dK, jO)
	a = m.M
	if jP == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dL = Fn2174(m, cr)
	a = m.M
	if dL == 0 {
		goto u
	}
	I = dL
	goto W
bD:
	cs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dM {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dM + 1
b0:
	dN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dN + 1
b1:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto ag
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	dQ = b + 144
	a7 = cs
	aR = ct
	dR = 1
	goto bE
v:
	jY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[78])))
	jZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if d3 == 0 {
		goto b2
	}
	j0 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, r, d2)
	a = m.M
	cx = j0
b3:
	if cx != 0 {
		goto b4
	}
	iM = 672
	goto ac
ah:
	if 1073741823 < cw {
		goto ai
	}
	d1 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	if q == a9 {
		goto v
	}
	g = q
	goto w
bF:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto b5
	}
	jU = m.G17
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, d0, jV)
	a = m.M
	if jW == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	cv = Fn2174(m, cu)
	a = m.M
	if cv == 0 {
		goto ad
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cv)))
	a9 = cv
	cw = jX
	goto ah
bG:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dZ
	a9 = a8
	cw = dZ
	goto ah
ai:
	if q != a9 {
		g = q
		goto w
	}
	goto v
b2:
	j1 = m.Env.PyObject_GetAttr(m, r, d2)
	a = m.M
	cx = j1
	goto b3
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	g = cx
	goto w
bH:
	j5 = m.Env.PyObject_GetAttr(m, r, d6)
	a = m.M
	e = j5
	goto bI
bJ:
	j6 = m.G12
	if aQ == j6 {
		goto ak
	}
	j7 = m.G11
	if aQ == j7 {
		goto ak
	}
	j8 = m.G5
	if aQ != j8 {
		goto b6
	}
ak:
	j9 = m.G12
	ec = base.B2i32(aQ == j9)
	goto ae
b6:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if d9 <= ea {
		ec = ea
		goto ae
	}
	iO = g
	iP = 675
	iQ = d9
	iR = e
	goto ab
al:
	dm = 676
	dn = e
	goto Y
am:
	dl = 0
	aw = iF
	ax = dl
	ay = dl
	az = dl
	aA = iG
	aB = iH
	goto g
an:
	aJ = g
	aK = 677
	aL = j
	aM = 0
	aN = eA
	aO = e
	goto c
n:
	dk = 0
	if bx == dk {
		aZ = bw
		a0 = by
		a1 = bz
		a2 = dk
		a3 = bA
		a4 = bB
		a5 = bC
		goto m
	}
	X = bw
	Y = bx
	Z = by
	aa = bz
	ab = dk
	ac = bA
	ad = bB
	ae = bC
	goto d
b:
	iz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iz {
		bw = z
		bx = A
		by = B
		bz = D
		bA = E
		bB = F
		bC = G
		goto n
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iA
	if iA != 0 {
		bw = z
		bx = A
		by = B
		bz = D
		bA = E
		bB = F
		bC = G
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bw = z
	bx = A
	by = B
	bz = D
	bA = E
	bB = F
	bC = G
	goto n
ao:
	bv = 0
	z = bv
	A = bv
	B = bv
	C = iw
	D = ix
	E = bv
	F = bv
	G = iy
	goto b
ap:
	iv = 0
	z = iv
	A = ir
	B = is
	C = it
	D = j
	E = iu
	F = iv
	G = 677
	goto b
I:
	iq = 0
	z = de
	A = iq
	B = df
	C = dg
	D = dh
	E = di
	F = iq
	G = dj
	goto b
h:
	dd = 0
	X = bq
	Y = br
	Z = bs
	aa = bt
	ab = dd
	ac = dd
	ad = dd
	ae = bu
	goto d
J:
	mU = m.G1
	mV = m.G18
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	m.Env.PyErr_SetString(m, mW, mU+40250)
	a = m.M
	bq = c8
	br = c9
	bs = da
	bt = db
	bu = dc
	goto h
K:
	c7 = 0
	ap = n
	aq = c7
	ar = j
	as = c7
	at = c5
	au = c7
	av = c6
	goto f
aq:
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	mQ = Fn2294(m)
	a = m.M
	if mQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = il
	io = m.G1
	if aD != 0 {
		goto b8
	}
	ip = 21106
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = io + ip
	mR = m.G26
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, io+41674, b+96)
	a = m.M
b7:
	c4 = 0
	bw = c4
	bx = aD
	by = c4
	bz = j
	bA = 0
	bB = c4
	bC = 677
	goto n
as:
	lM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[79])))
	lN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if g8 == 0 {
		goto ca
	}
	lO = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, r, g7)
	a = m.M
	c = lO
cb:
	if c != 0 {
		goto cc
	}
	aJ = g
	aK = 695
	aL = h
	aM = d8
	aN = f
	aO = e
	goto c
L:
	h = bh
	f = bi
	goto as
at:
	dm = 684
	dn = e
	goto Y
au:
	aJ = g
	aK = g5
	aL = aE
	aM = 0
	aN = g6
	aO = e
	goto c
av:
	g5 = 688
	g6 = 0
	goto au
aw:
	aJ = g
	aK = 689
	aL = k
	aM = 0
	aN = gp
	aO = e
	goto c
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gD + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	lB = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[80])))
	lC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gF == 0 {
		goto cf
	}
	lD = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, H, gE)
	a = m.M
	v = lD
cg:
	cW = 0
	if v != 0 {
		goto ch
	}
	cX = 0
	z = o
	A = cX
	B = cX
	C = T
	D = k
	E = cW
	F = cX
	G = 691
	goto b
ax:
	b4 = 0
	ap = gA
	aq = b4
	ar = gB
	as = b4
	at = b4
	au = b4
	av = gC
	goto f
ay:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f2 {
		goto az
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f3
	if f3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto aA
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	f6 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[43])))
	cR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[76])))
	li = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cR, li)
	a = m.M
	if bk == 0 {
		goto ci
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f7 {
		Q = bk
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = f7 + 1
	Q = bk
aB:
	lm = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[77])))
	ln = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gb == 0 {
		goto cj
	}
	lo = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, Q, ga)
	a = m.M
	R = lo
ck:
	if R != 0 {
		goto cl
	}
	cS = 0
	aw = Q
	ax = aE
	ay = cS
	az = cS
	aA = cS
	aB = 688
	goto g
bS:
	kX = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[81])))
	kY = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, ed, cN, kY)
	a = m.M
	if bj == 0 {
		goto cm
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		N = bj
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fu + 1
	N = bj
aC:
	k2 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[82])))
	k3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fy == 0 {
		goto cn
	}
	k4 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, N, fx)
	a = m.M
	p = k4
co:
	if p != 0 {
		goto cp
	}
	gA = N
	gB = 0
	gC = 684
	goto ax
bT:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cq
	}
	kd = m.G17
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, ef, ke)
	a = m.M
	if kf == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	eg = Fn2174(m, cy)
	a = m.M
	if eg == 0 {
		goto al
	}
	J = eg
	goto af
bU:
	kj = m.Env.PyObject_GetAttr(m, J, eh)
	a = m.M
	w = kj
	goto bV
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aD
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aD:
	kk = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[78])))
	kl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	en = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if en == 0 {
		goto cr
	}
	km = m.T0[en].(func(*base.Module, int32, int32) int32)(m, r, em)
	a = m.M
	aS = km
cs:
	if aS != 0 {
		goto ct
	}
	iF = w
	iG = 0
	iH = 676
	goto am
cr:
	kn = m.Env.PyObject_GetAttr(m, r, em)
	a = m.M
	aS = kn
	goto cs
ct:
	ko = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kp = m.G22
	if ko == kp {
		goto cu
	}
	es = b + 148
	bb = w
	aT = 0
	et = -2147483646
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	j = Fn2168(m, bb, es, et)
	a = m.M
	if aT == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		goto aE
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex
	if ex != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aE:
	ey = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aF:
	eA = 0
	if j != 0 {
		goto cw
	}
	eB = 0
	aJ = g
	aK = 676
	aL = eB
	aM = eB
	aN = eA
	aO = e
	goto c
cu:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eo + 1
cx:
	ep = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ep {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ep + 1
cy:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto aG
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	es = b + 144
	bb = cz
	aT = cA
	et = 3
	goto cv
cw:
	eC = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[43])))
	cB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[81])))
	kr = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, kq, cB, kr)
	a = m.M
	if bc == 0 {
		goto cz
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		K = bc
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eD + 1
	K = bc
aH:
	kv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[83])))
	kw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eH == 0 {
		goto cA
	}
	kx = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, K, eG)
	a = m.M
	l = kx
cB:
	if l != 0 {
		goto cC
	}
	iw = K
	ix = j
	iy = 677
	goto ao
cz:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cD
	}
	ks = m.G17
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eE, kt)
	a = m.M
	if ku == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eF = Fn2174(m, cB)
	a = m.M
	if eF == 0 {
		goto an
	}
	K = eF
	goto aH
cA:
	ky = m.Env.PyObject_GetAttr(m, K, eG)
	a = m.M
	l = ky
	goto cB
cC:
	eI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	L = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if L == 0 {
		cC = 0
		aw = l
		ax = j
		ay = cC
		az = cC
		aA = cC
		aB = 677
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eK + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	kz = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[80])))
	kA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if eM == 0 {
		goto cF
	}
	kB = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, H, eL)
	a = m.M
	s = kB
cG:
	cD = 0
	if s != 0 {
		goto cH
	}
	cE = 0
	z = cE
	A = cE
	B = l
	C = L
	D = j
	E = cD
	F = cE
	G = 679
	goto b
cF:
	kC = m.Env.PyObject_GetAttr(m, H, eL)
	a = m.M
	s = kC
	goto cG
cH:
	kD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kE = m.G32
	if kD != kE {
		goto cI
	}
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	if eN <= 1073741823 {
		goto cJ
	}
	am = s
N:
	x = m.Env.PyNumber_Add(m, L, am)
	a = m.M
	if x != 0 {
		goto cK
	}
	de = am
	df = l
	dg = L
	dh = j
	di = cD
	dj = 677
	goto I
aJ:
	if 1073741823 < cF {
		am = bZ
		goto N
	}
	eQ = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eQ
	if eQ != 0 {
		am = bZ
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = bZ
	goto N
cI:
	eP = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if eP == 0 {
		ir = s
		is = l
		it = L
		iu = cD
		goto ap
	}
	kF = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = eP
	cF = kF
	goto aJ
cJ:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	bZ = s
	cF = eO
	goto aJ
cK:
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eT {
		goto aL
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eU
	if eU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	kG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(kG)+64))
	if eV == 0 {
		goto cL
	}
	kH = m.G1
	kI = m.Env.Py_EnterRecursiveCall(m, kH+8445)
	a = m.M
	if kI == 0 {
		goto cM
	}
	bq = 0
	br = x
	bs = l
	bt = j
	bu = 677
	goto h
aM:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aN
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto aO
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kK = m.G32
	if e4 == kK {
		goto cN
	}
	kL = m.G37
	if e4 != kL {
		goto cO
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e5 != 2 {
		bd = e5
		goto aP
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e7 {
		e8 = e6
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = e7 + 1
	kM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e8 = kM
cP:
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e9 <= 1073741823 {
		fg = b0
		cL = cI
		fh = e9
		goto aQ
	}
	be = b0
	bf = cI
aR:
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		bh = be
		bi = bf
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fj
	if fj == 0 {
		fp = be
		fq = bf
		fr = n
		goto aS
	}
	bh = be
	bi = bf
o:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		goto L
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	if ft != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto L
cL:
	eY = 0
	eZ = m.Env.PyObject_Call(m, l, x, eY)
	a = m.M
	if eZ != 0 {
		n = eZ
		goto aM
	}
	bq = eY
	br = x
	bs = l
	bt = j
	bu = 677
	goto h
cM:
	cG = 0
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, l, x, cG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eW != 0 {
		n = eW
		goto aM
	}
	eX = 677
	cH = 0
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ != 0 {
		X = cG
		Y = x
		Z = l
		aa = j
		ab = cH
		ac = cH
		ad = cH
		ae = eX
		goto d
	}
	c8 = cG
	c9 = x
	da = l
	db = j
	dc = eX
	goto J
aS:
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	bh = fp
	bi = fq
	goto o
cQ:
	fk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fk {
		goto aT
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fl
	if fl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	kU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(kU)+112))
	aD = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aD != 0 {
		goto cR
	}
	il = 0
	goto aq
aU:
	c5 = 0
	c6 = 677
	goto K
cO:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cQ
	}
	goto aU
aQ:
	*(*int32)(unsafe.Add(a, uint32(cL))) = fh + 1
	be = fg
	bf = cL
	goto aR
cS:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fe {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fe + 1
cT:
	cK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741824 <= ff {
		be = b1
		bf = cK
		goto aR
	}
	fg = b1
	cL = cK
	fh = ff
	goto aQ
aP:
	if bd < 3 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kN = m.G1
	kO = m.G26
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, kN+104471, b+64)
	a = m.M
	goto aU
cN:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fa == 2 {
		goto cS
	}
	bd = fa
	goto aP
cU:
	cJ = 0
	fb = 677
	if bd < cJ {
		c5 = cJ
		c6 = fb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	fc = m.G1
	if bd == 1 {
		goto cV
	}
	fd = 21106
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc + fd
	kR = m.G26
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, fc+41674, b+80)
	a = m.M
	c5 = cJ
	c6 = fb
	goto K
cV:
	fd = 104795
	goto cW
cR:
	bg = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bg == 0 {
		il = 1
		goto aq
	}
	fm = 0
	kV = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kW = Fn2298(m, kV, 2)
	a = m.M
	if kW < fm {
		ir = aD
		is = bg
		it = t
		iu = fm
		goto ap
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fn {
		bh = aD
		bi = bg
		goto o
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fo
	if fo != 0 {
		bh = aD
		bi = bg
		goto o
	}
	fp = aD
	fq = bg
	fr = t
	goto aS
cm:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cX
	}
	kZ = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, fv, k0)
	a = m.M
	if k1 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fw = Fn2174(m, cN)
	a = m.M
	if fw == 0 {
		goto at
	}
	N = fw
	goto aC
cn:
	k5 = m.Env.PyObject_GetAttr(m, N, fx)
	a = m.M
	p = k5
	goto co
cp:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto aV
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fA
	if fA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	O = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if O == 0 {
		iF = p
		iG = 0
		iH = 684
		goto am
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fB + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	k6 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[80])))
	k7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fD == 0 {
		goto cZ
	}
	k8 = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, H, fC)
	a = m.M
	u = k8
c0:
	if u != 0 {
		goto c1
	}
	b2 = 0
	ap = O
	aq = p
	ar = b2
	as = b2
	at = b2
	au = b2
	av = 686
	goto f
cZ:
	k9 = m.Env.PyObject_GetAttr(m, H, fC)
	a = m.M
	u = k9
	goto c0
c1:
	la = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lb = m.G32
	if la != lb {
		goto c2
	}
	fE = *(*int32)(unsafe.Add(a, uint32(u)))
	if fE <= 1073741823 {
		goto c3
	}
	an = u
O:
	P = m.Env.PyNumber_Add(m, O, an)
	a = m.M
	if P != 0 {
		goto c4
	}
	fI = 0
	de = O
	df = p
	dg = an
	dh = fI
	di = fI
	dj = 684
	goto I
aW:
	if 1073741823 < cO {
		an = b3
		goto O
	}
	fH = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		an = b3
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	an = b3
	goto O
c2:
	fG = m.Env.PySequence_Tuple(m, u)
	a = m.M
	if fG != 0 {
		goto c5
	}
	fX = O
	fY = u
	fZ = p
	f0 = 0
	f1 = 684
	goto bY
c3:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fF
	b3 = u
	cO = fF
	goto aW
c5:
	lc = *(*int32)(unsafe.Add(a, uint32(u)))
	b3 = fG
	cO = lc
	goto aW
c4:
	fJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fJ {
		goto aX
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fK
	if fK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	ld = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ld)+64))
	if fN == 0 {
		goto c6
	}
	le = m.G1
	lf = m.Env.Py_EnterRecursiveCall(m, le+8445)
	a = m.M
	if lf == 0 {
		goto c7
	}
	fS = 0
c8:
	fT = fS
	fU = P
	fV = p
	fW = 684
	goto bX
c6:
	fQ = 0
	fR = m.Env.PyObject_Call(m, p, P, fQ)
	a = m.M
	if fR != 0 {
		aE = fR
		goto ay
	}
	fS = fQ
	goto c8
c7:
	cP = 0
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, p, P, cP)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fO != 0 {
		aE = fO
		goto ay
	}
	fP = 684
	aU = 0
	lg = m.Env.PyErr_Occurred(m)
	a = m.M
	if lg == aU {
		c8 = cP
		c9 = P
		da = p
		db = aU
		dc = fP
		goto J
	}
	X = cP
	Y = P
	Z = p
	aa = aU
	ab = aU
	ac = aU
	ad = aU
	ae = fP
	goto d
ci:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto c9
	}
	lj = m.G17
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, f8, lk)
	a = m.M
	if ll == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	f9 = Fn2174(m, cR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	Q = f9
	goto aB
cj:
	lp = m.Env.PyObject_GetAttr(m, Q, ga)
	a = m.M
	R = lp
	goto ck
cl:
	gc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gc {
		goto aZ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gd
	if gd != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aZ:
	lq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lr = m.G22
	if lq == lr {
		goto da
	}
	gi = b + 148
	bl = R
	aV = 0
	gj = -2147483646
db:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	k = Fn2168(m, bl, gi, gj)
	a = m.M
	if aV == 0 {
		goto P
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gk {
		goto P
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gl
	if gl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	gm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gm {
		goto a0
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gn
	if gn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a0:
	gp = 0
	if k != 0 {
		goto dc
	}
	g5 = 688
	g6 = gp
	goto au
da:
	cT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ge {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ge + 1
dd:
	gf = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a1:
	gi = b + 144
	bl = cT
	aV = cU
	gj = 3
	goto db
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	gs = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[43])))
	cV = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[81])))
	lt = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ls, cV, lt)
	a = m.M
	if bm == 0 {
		goto df
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gt {
		S = bm
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gt + 1
	S = bm
a3:
	lx = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[82])))
	ly = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gx == 0 {
		goto dg
	}
	lz = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, S, gw)
	a = m.M
	o = lz
dh:
	if o != 0 {
		goto di
	}
	iw = S
	ix = k
	iy = 689
	goto ao
df:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dj
	}
	lu = m.G17
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_GivenExceptionMatches(m, gu, lv)
	a = m.M
	if lw == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gv = Fn2174(m, cV)
	a = m.M
	if gv == 0 {
		goto aw
	}
	S = gv
	goto a3
dg:
	lA = m.Env.PyObject_GetAttr(m, S, gw)
	a = m.M
	o = lA
	goto dh
di:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto a4
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	T = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto cd
	}
	gA = o
	gB = k
	gC = 689
	goto ax
cf:
	lE = m.Env.PyObject_GetAttr(m, H, gE)
	a = m.M
	v = lE
	goto cg
ch:
	lF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lG = m.G32
	if lF != lG {
		goto dk
	}
	gG = *(*int32)(unsafe.Add(a, uint32(v)))
	if gG <= 1073741823 {
		goto dl
	}
	ao = v
Q:
	y = m.Env.PyNumber_Add(m, T, ao)
	a = m.M
	if y != 0 {
		goto dm
	}
	de = o
	df = ao
	dg = T
	dh = k
	di = cW
	dj = 689
	goto I
a5:
	if 1073741823 < cY {
		ao = b5
		goto Q
	}
	gK = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		ao = b5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ao = b5
	goto Q
dk:
	gI = m.Env.PySequence_Tuple(m, v)
	a = m.M
	if gI != 0 {
		goto dn
	}
	gJ = 0
	z = o
	A = v
	B = gJ
	C = T
	D = k
	E = cW
	F = gJ
	G = 689
	goto b
dl:
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gH
	b5 = v
	cY = gH
	goto a5
dn:
	lH = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = gI
	cY = lH
	goto a5
dm:
	gL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gL {
		goto a6
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gM
	if gM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gN {
		goto a7
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gO
	if gO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	lI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(lI)+64))
	if gP == 0 {
		goto do
	}
	lJ = m.G1
	lK = m.Env.Py_EnterRecursiveCall(m, lJ+8445)
	a = m.M
	if lK == 0 {
		goto dp
	}
	bq = o
	br = y
	bs = 0
	bt = k
	bu = 689
	goto h
a8:
	gV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gV {
		goto a9
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gW
	if gW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		goto ba
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	gZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gZ {
		goto bb
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g0
	if g0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	g1 = m.G12
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < g2 {
		g4 = g1
		goto dq
	}
	g3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g3))) = g2 + 1
	g4 = g3
dq:
	h = gU
	f = g4
	goto as
do:
	gS = 0
	gT = m.Env.PyObject_Call(m, o, y, gS)
	a = m.M
	if gT != 0 {
		gU = gT
		goto a8
	}
	bq = o
	br = y
	bs = gS
	bt = k
	bu = 689
	goto h
dp:
	cZ = 0
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, o, y, cZ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gQ != 0 {
		gU = gQ
		goto a8
	}
	gR = 689
	b6 = 0
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == b6 {
		c8 = o
		c9 = y
		da = cZ
		db = k
		dc = gR
		goto J
	}
	X = o
	Y = y
	Z = cZ
	aa = k
	ab = b6
	ac = b6
	ad = b6
	ae = gR
	goto d
ca:
	lP = m.Env.PyObject_GetAttr(m, r, g7)
	a = m.M
	c = lP
	goto cb
cc:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
dr:
	ha = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[43])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[74])))
	lR = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c0, lR)
	a = m.M
	if bn == 0 {
		goto ds
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hb {
		aW = bn
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hb + 1
	aW = bn
bc:
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bd:
	hg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != aW {
		goto dt
	}
	if 1073741823 < b7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
du:
	hi = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[43])))
	c1 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[84])))
	lW = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lV, c1, lW)
	a = m.M
	if bo == 0 {
		goto dv
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hj {
		U = bo
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hj + 1
	U = bo
bf:
	l4 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[85])))
	l5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if hn == 0 {
		goto dw
	}
	l6 = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, U, hm)
	a = m.M
	aF = l6
dx:
	if aF != 0 {
		goto dy
	}
	ap = U
	aq = i
	ar = h
	as = 0
	at = f
	au = c
	av = 696
	goto f
bg:
	aw = c
	ax = h
	ay = 0
	az = f
	aA = c
	aB = 695
	goto g
ds:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto dz
	}
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hc, lT)
	a = m.M
	if lU == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	hd = Fn2174(m, c0)
	a = m.M
	if hd == 0 {
		goto bg
	}
	aW = hd
	goto bc
bh:
	aw = i
	ax = h
	ay = 0
	az = f
	aA = c
	aB = 696
	goto g
bi:
	ik = 0
	ap = i
	aq = ik
	ar = h
	as = ik
	at = f
	au = c
	av = 698
	goto f
bj:
	if ie != 0 {
		goto bk
	}
	mK = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[86])))
	mL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(mL)+76))
	if ih == 0 {
		goto dA
	}
	mM = m.G11
	mN = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, d, ig, mM)
	a = m.M
	ii = mN
dB:
	if 0 <= ii {
		goto bk
	}
	af = g
	ag = 704
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
dC:
	id = 0
	z = id
	A = id
	B = i
	C = aF
	D = h
	E = f
	F = c
	G = 696
	goto b
bl:
	mr = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[78])))
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(ms)+76))
	if hV == 0 {
		goto dD
	}
	mt = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, d, hU, h)
	a = m.M
	hW = mt
dE:
	if 0 <= hW {
		goto dF
	}
	af = g
	ag = 700
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
dt:
	if 1073741823 < b7 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
dG:
	hy = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[43])))
	c2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[84])))
	mc = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c2, mc)
	a = m.M
	if bp == 0 {
		goto dH
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hz {
		V = bp
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hz + 1
	V = bp
bm:
	mg = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[85])))
	mh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hD == 0 {
		goto dI
	}
	mi = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, V, hC)
	a = m.M
	aH = mi
dJ:
	if aH != 0 {
		goto dK
	}
	hE = 0
	z = i
	A = hE
	B = hE
	C = V
	D = h
	E = f
	F = c
	G = 698
	goto b
dv:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dL
	}
	lX = m.G17
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, hk, lY)
	a = m.M
	if lZ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hl = Fn2174(m, c1)
	a = m.M
	if hl == 0 {
		goto bh
	}
	U = hl
	goto bf
dw:
	l7 = m.Env.PyObject_GetAttr(m, U, hm)
	a = m.M
	aF = l7
	goto dx
dy:
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto bn
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hp
	if hp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	l8 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[87])))
	if aG == 0 {
		goto dC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hq + 1
dM:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[88])))
	hr = m.Env.PyObject_VectorcallMethod(m, ma, b+144, int32(-2147483646), aG)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hs {
		goto bo
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ht
	if ht != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bo:
	hu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hu {
		goto bp
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hv
	if hv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bp:
	hw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hw {
		goto bq
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hx
	if hx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bq:
	if hr != 0 {
		d = hr
		goto bl
	}
	af = g
	ag = 696
	ah = h
	ai = 0
	aj = f
	ak = c
	al = e
	goto a
dH:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto dN
	}
	md = m.G17
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, hA, me)
	a = m.M
	if mf == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hB = Fn2174(m, c2)
	a = m.M
	if hB == 0 {
		goto bi
	}
	V = hB
	goto bm
dI:
	mj = m.Env.PyObject_GetAttr(m, V, hC)
	a = m.M
	aH = mj
	goto dJ
dK:
	hF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hF {
		goto br
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hG
	if hG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	mk = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[87])))
	if aI != 0 {
		goto dO
	}
	hP = i
	hQ = aH
dP:
	aZ = hP
	a0 = hQ
	a1 = h
	a2 = 0
	a3 = f
	a4 = c
	a5 = 698
	goto m
dQ:
	mn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[79])))
	mo = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(mo)+76))
	if hS == 0 {
		goto dR
	}
	mp = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, aX, hR, c)
	a = m.M
	hT = mp
dS:
	if 0 <= hT {
		d = aX
		goto bl
	}
	af = g
	ag = 699
	ah = h
	ai = aX
	aj = f
	ak = c
	al = e
	goto a
dO:
	hH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hH + 1
dT:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[89])))
	aX = m.Env.PyObject_VectorcallMethod(m, mm, b+144, int32(-2147483645), aI)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hI {
		goto bs
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hJ
	if hJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bs:
	hK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hK {
		goto bt
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hL
	if hL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bt:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto bu
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bu:
	if aX != 0 {
		goto dQ
	}
	hO = 0
	hP = hO
	hQ = hO
	goto dP
dR:
	mq = m.Env.PyObject_SetAttr(m, aX, hR, c)
	a = m.M
	hT = mq
	goto dS
dD:
	mu = m.Env.PyObject_SetAttr(m, d, hU, h)
	a = m.M
	hW = mu
	goto dE
dF:
	mv = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[75])))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if hY == 0 {
		goto dU
	}
	mx = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, d, hX)
	a = m.M
	aY = mx
dV:
	c3 = 702
	if aY == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hZ {
		goto bv
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h0
	if h0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bv:
	mz = m.G5
	if aY == mz {
		goto dW
	}
	mA = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[75])))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if h2 == 0 {
		goto dX
	}
	h3 = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, d, h1)
	a = m.M
	if h3 == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	W = h3
R:
	mC = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[75])))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(mD)+76))
	if h7 == 0 {
		goto dY
	}
	mE = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, d, h6, W)
	a = m.M
	h8 = mE
dZ:
	h9 = 0
	if h9 <= h8 {
		goto d0
	}
	X = 0
	Y = W
	Z = h9
	aa = h
	ab = d
	ac = f
	ad = c
	ae = 702
	goto d
dU:
	my = m.Env.PyObject_GetAttr(m, d, hX)
	a = m.M
	aY = my
	goto dV
dW:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		W = e
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h5 + 1
	W = e
	goto R
dX:
	h4 = m.Env.PyObject_GetAttr(m, d, h1)
	a = m.M
	if h4 == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	W = h4
	goto R
dY:
	mF = m.Env.PyObject_SetAttr(m, d, h6, W)
	a = m.M
	h8 = mF
	goto dZ
d0:
	ia = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ia {
		goto bw
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ib
	if ib != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bw:
	mG = m.G12
	if f == mG {
		goto bx
	}
	mH = m.G11
	if f == mH {
		goto bx
	}
	mI = m.G5
	if f != mI {
		goto d1
	}
bx:
	mJ = m.G12
	ie = base.B2i32(f == mJ)
	goto bj
d1:
	ic = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ic {
		ie = ic
		goto bj
	}
	af = g
	ag = 703
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
bk:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ij + 1
d2:
	bJ = g
	bK = d
	bL = h
	bM = d
	bN = f
	bO = c
	bP = e
	goto bL
dA:
	mO = m.G11
	mP = m.Env.PyObject_SetAttr(m, d, ig, mO)
	a = m.M
	ii = mP
	goto dB
b8:
	ip = 104795
	goto b9
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, k, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, l, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var f, g, aw, ax, ay, az, N, aA, c, e, O, aB, aC, d, P, Q int32
	var n, aD, aE, aF, aG, R, S, T, U, V, W, aH, aI, X, Y, Z int32
	var aa, ab, h, ac, o, ad, ae, p, af, ag, i, q, aJ, aK, aL, r int32
	var ah, ai, s, aj, ak, al, j int32
	var aM int64
	_, _ = as, aL
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47002
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104387, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	al = m.G1
	Fn4108(m, al+46965, 291, al+1242)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104387, b+32)
	a = m.M
	goto c
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
f:
	aA = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == e {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	n = 293
	if d == 0 {
		h = n
		goto b
	}
	aD = m.G12
	if d == aD {
		goto l
	}
	aE = m.G11
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto x
	}
l:
	aG = m.G12
	S = base.B2i32(d == aG)
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if S == 0 {
		goto z
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	if c != 0 {
		o = e
		goto h
	}
	p = e
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = p
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto e
n:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
D:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		i = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto D
	}
	B = K
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = B
	g = b + 72 + B<<2
E:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto F
	}
	i = f + 1
	goto a
q:
	y = 0
	at = m.G1
	au = Fn4159(m, l3, D, b+56, y, b+72, l2, k, at+47002, y)
	a = m.M
	if au < y {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn4159(m, l3, D, b+56, v, b+72, l2, k, ao+47002, v)
	a = m.M
	if ap < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto u
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto E
	}
	goto f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if e == 0 {
		j = o
		goto e
	}
	p = o
	goto B
b:
	ac = m.G1
	Fn4108(m, ac+46965, h, ac+1242)
	a = m.M
	o = 0
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto b
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if X != 0 {
		o = X
		goto h
	}
	h = 295
	goto b
x:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto K
	}
	S = R
	goto y
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fA, lM, b, fB, co, fC, d9, fD, ea, fE, eb, fF, lN, lO, ec, fG int32
	var ed, fH, ee, fI, cp, lP, lQ, lR, lS, lT, fJ, fK, ef, eg, lU, eh int32
	var ei, a9, ba, lV, lW, lX, lY, fL, fM, cq, aK, aD, aE, fN, lZ, fO int32
	var fP, bu, l4, l5, fQ, fR, fS, fT, fU, c, fV, l6, ej, l7, bv, fW int32
	var fX, l8, l9, ma, fY, aa, mb, mc, ek, el, fZ, f0, f1, f2, bw, f3 int32
	var bb, f4, d, f5, f6, f7, f8, cr, K, f9, md, me, mf, E, cs, L int32
	var t, aL, aM, h, aN, u, v, w, k, x, y, p, ga, gb, mg, em int32
	var mh, bx, gc, gd, mi, mj, mk, ge, ab, ml, mm, en, eo, gf, gg, gh int32
	var gi, by, bc, gj, gk, mn, gl, gm, gn, gp, gq, ct, gr, gs, gt, mo int32
	var mp, gu, gv, gw, cu, mq, gx, F, ep, cv, q, f, Q, ac, mr, ms int32
	var gy, mt, eq, gz, er, gA, gB, es, et, gC, gD, mu, mv, mw, gE, gF int32
	var bz, gG, mx, my, gH, gI, cw, mz, gJ, N, eu, gK, g, ad, mA, mB int32
	var gL, mC, ev, gM, ew, gN, gO, ex, ey, gP, gQ, mD, mE, mF, gR, gS int32
	var i, gT, gU, l, gV, gW, gX, mG, mH, gY, gZ, g0, cx, mI, g1, n int32
	var ez, cy, z, ae, B, r, j, o, mJ, mK, g2, mL, eA, g3, eB, g4 int32
	var g5, eC, eD, g6, g7, mM, mN, mO, g8, g9, ha, mP, mQ, aF, mR, mS int32
	var eE, eF, hb, hc, hd, he, hf, bA, eG, hg, s, hh, hi, hj, aO, hk int32
	var hl, mT, mU, mV, mW, mX, U, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, mY, mZ, aG, m0, m1, eH, eI, hx, hy, hz, hA, bB, hB, eJ int32
	var hC, m2, m3, bC, hD, hE, eK, hF, hG, eL, eM, cz, A, hH, hI, hJ int32
	var hK, hL, hM, m4, m5, m6, m7, e, hN, hO, hP, hQ, cA, hR, m8, hS int32
	var hT, aP, m9, na, hU, hV, hW, hX, aH, hY, hZ, nb, bD, nc, nd, ne int32
	var nf, ng, aQ, h0, h1, h2, h3, C, bE, cB, h4, h5, h6, h7, h8, h9 int32
	var ia, aR, nh, ib, ni, nj, V, ic, id, ie, ig, ih, eN, nk, cC, ii int32
	var bF, nl, O, ij, ik, il, nm, nn, im, in, io, cD, ip, no, iq, np int32
	var cE, eO, cF, cG, ir, cH, H, bG, af, R, nq, nr, is, ns, eP, it int32
	var eQ, iu, iv, eR, eS, iw, ix, nt, nu, nv, iy, iz, cI, ag, iA, iB int32
	var iC, iD, iE, iF, nw, nx, ny, nz, ah, iG, iH, iI, iJ, nA, nB, nC int32
	var nD, aI, iK, nE, iL, iM, iN, iO, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, eT, eU, eV, iP, cJ, cK, eW, eX, eY, eZ, e0, e1, iQ, iR int32
	var iS, iT, iU, iV, W, cL, iW, iX, iY, nP, e2, nQ, bH, iZ, i0, nR int32
	var nS, nT, i1, X, cM, i2, i3, i4, i5, nU, nV, nW, nX, aS, i6, nY int32
	var nZ, e3, e4, i7, i8, i9, ja, bI, jb, jc, bd, be, jd, je, jf, jg int32
	var jh, ji, jj, n0, n1, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, cN, I, jD, jE, jF, jG, jH, jI int32
	var n2, n3, n4, n5, D, e5, jJ, jK, jL, n6, n7, jM, jN, jO, jP, cO int32
	var jQ, jR, n8, jS, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, jT int32
	var fh, J, cP, ai, S, n9, oa, jU, ob, fi, jV, fj, jW, jX, fk, fl int32
	var jY, jZ, oc, od, oe, j0, j1, Y, cQ, j2, j3, cR, j4, j5, j6, j7 int32
	var of, og, oh, oi, G, fm, j8, j9, ka, kb, oj, ok, ol, om, P, on int32
	var oo, kc, cS, kd, op, ke, oq, or, os, kf, cT, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj, ak int32
	var al, am, an, ao, Z, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, kU, kV, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, kW, kX, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, kY, kZ, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, aT, aU, d0, k0, k1, k2, k3, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, k4, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, k5, bf, bg, bh, ci, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, cj, ck, lw, T, a8, aJ, lx, ly, d1, lz, lA, d2, lB, lC int32
	var d3, lD, lE, cl, d4, ot, ou, ov, d5, lF, lG, d6, lH, lI, d7, lJ int32
	var lK, lL, cm, cn int32
	var ow, ox, d8 int64
	_, _, _, _, _, _ = lR, l4, m9, nJ, nO, ov
	fA = 0
	lM = m.G0
	b = lM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	fB = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ox
	if l3 == fA {
		goto am
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto e
	}
	if co == 0 {
		goto am
	}
	fC = l1 + l2<<2
	switch l2 {
	case 0:
		goto bG
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto bH
	default:
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 19725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp + 21106
	lP = m.G13
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_Format(m, lQ, cp+104387, b+32)
	a = m.M
f:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d6 == 0 {
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lH {
		goto r
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = lI
	if lI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d7 == 0 {
		goto s
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < lJ {
		goto s
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = lK
	if lK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
s:
	lL = m.G1
	Fn5516(m, lL+19682, 142, lL+2659)
	a = m.M
	cm = b
	cn = 0
g:
	m.G0 = cm + 128
	return cn
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d5 == 0 {
		goto f
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lF {
		goto f
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lG
	if lG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4 + 19725
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d4 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4 + 21106
	ot = m.G13
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, d4+104387, b+64)
	a = m.M
	goto e
bJ:
	cl = ba + 2
	goto c
bK:
	cl = ba + 3
	goto c
bL:
	cl = l2 + eg
	goto c
h:
	fM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[96])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[97])))
	if fN < 1 {
		goto ap
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if lZ != 12 {
		goto ap
	}
	fO = m.G1
	fP = fN + -1
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[97]))) = fP
	bu = *(*int32)(unsafe.Add(a, uint32(fO+838996+fP<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	l4 = m.Env.PyObject_Init(m, bu, cq)
	a = m.M
	m.Env.PyObject_GC_Track(m, bu)
	a = m.M
	c = bu
bM:
	fV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[99])))
	ej = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[100])))
	l7 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, l6, ej, l7)
	a = m.M
	if bv == 0 {
		goto bN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		aa = bv
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fW + 1
	aa = bv
aq:
	mb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mc = m.G22
	if mb == mc {
		goto bO
	}
	bw = aa
	f3 = b + 100
	bb = 0
	f4 = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	d = Fn5509(m, bw, f3, f4)
	a = m.M
	if bb == 0 {
		goto t
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto t
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ar:
	if d != 0 {
		goto bQ
	}
	cj = 156
	ck = c
i:
	lw = m.G1
	Fn5516(m, lw+19682, cj, lw+2659)
	a = m.M
	T = b
	a8 = ck
	aJ = 0
j:
	lx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lx {
		goto as
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ly
	if ly != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+112))
	if d1 == 0 {
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < lz {
		goto u
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = lA
	if lA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
u:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+116))
	if d2 == 0 {
		goto v
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < lB {
		goto v
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = lC
	if lC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+120))
	if d3 == 0 {
		cm = T
		cn = aJ
		goto g
	}
	lD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < lD {
		cm = T
		cn = aJ
		goto g
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = lE
	if lE != 0 {
		cm = T
		cn = aJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	cm = T
	cn = aJ
	goto g
at:
	fJ = 3
	fK = l2 & fJ
	if fK == fJ {
		ei = l2
		goto bR
	}
	ef = b + 112 + l2<<2
	eg = 0
bS:
	lU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if lU == 0 {
		goto bL
	}
	eh = eg + 1
	if fK^eh != 3 {
		ef = ef + 4
		eg = eh
		goto bS
	}
	ei = l2 + eh
bR:
	if uint32(l2) < 3 {
		goto h
	}
	a9 = b + 112 + ei<<2
	ba = ei
bT:
	lV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if lV == 0 {
		cl = ba
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if lW != 0 {
		goto bU
	}
	cl = ba + 1
	goto c
bG:
	lS = m.G1
	lT = Fn5653(m, l3, fC, b+96, b+112, l2, co, lS+19725)
	a = m.M
	if lT < 0 {
		goto e
	}
	goto at
am:
	if l2 != 3 {
		goto bI
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < fH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = fH + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < fI {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = fI + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	goto h
an:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < fF {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = fF + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	lN = m.G1
	lO = Fn5653(m, l3, fC, b+96, b+112, l2, co, lN+19725)
	a = m.M
	if lO < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto at
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < fE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = fE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea
	goto an
bH:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	goto ao
bU:
	lX = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if lX == 0 {
		goto bJ
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if lY == 0 {
		goto bK
	}
	fL = ba + 4
	if fL != 3 {
		a9 = a9 + 16
		ba = fL
		goto bT
	}
	goto h
ap:
	l5 = *(*int32)(unsafe.Add(a, uint32(cq)+152))
	fQ = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, cq, 0)
	a = m.M
	if fQ != 0 {
		c = fQ
		goto bM
	}
	fR = 142
	fS = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < fT {
		cj = fR
		ck = fS
		goto i
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = fT + 1
	cj = fR
	ck = fU
	goto i
bN:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto au
	}
	l8 = m.G17
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, fX, l9)
	a = m.M
	if ma != 0 {
		goto b1
	}
	cj = 156
	ck = c
	goto i
au:
	fY = Fn5519(m, ej)
	a = m.M
	if fY != 0 {
		aa = fY
		goto aq
	}
	cj = 156
	ck = c
	goto i
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bO:
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	el = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < fZ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = fZ + 1
b2:
	f0 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < f0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = f0 + 1
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto av
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f2
	if f2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	bw = ek
	f3 = b + 96
	bb = el
	f4 = 2
	goto bP
bQ:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr != 0 {
		goto b4
	}
	K = 0
	aV = 157
	aW = K
	aX = K
	aY = K
	aZ = K
	a0 = K
	a1 = K
	a2 = K
	a3 = K
	a4 = K
	a5 = K
	a6 = K
	a7 = K
b:
	k5 = m.G1
	Fn5516(m, k5+19682, aV, k5+2659)
	a = m.M
	bf = aW
	bg = b
	bh = aX
	ci = d
	bi = c
	bj = 0
	bk = aY
	bl = aZ
	bm = a0
	bn = a1
	bo = a2
	bp = a3
	bq = a4
	br = a5
	bs = a6
	bt = a7
aw:
	k6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < k6 {
		goto ax
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = k7
	if k7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ax:
	if bk == 0 {
		goto w
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k8 {
		goto w
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k9
	if k9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bl == 0 {
		goto x
	}
	la = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < la {
		goto x
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lb
	if lb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lc {
		goto y
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ld
	if ld != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	le = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < le {
		goto z
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lf
	if lf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if bm == 0 {
		goto A
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lg {
		goto A
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lh
	if lh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	if bn == 0 {
		goto B
	}
	li = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < li {
		goto B
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lj
	if lj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	if bo == 0 {
		goto C
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lk {
		goto C
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ll
	if ll != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	if bp == 0 {
		goto D
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lm {
		goto D
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ln
	if ln != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	if bt == 0 {
		goto E
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lo {
		goto E
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lp
	if lp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
E:
	if bq == 0 {
		goto F
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lq {
		goto F
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lr
	if lr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
F:
	if br == 0 {
		goto G
	}
	ls = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ls {
		goto G
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lt
	if lt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if bs == 0 {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lu {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lv
	if lv != 0 {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	T = bg
	a8 = bi
	aJ = bj
	goto j
b4:
	f9 = 0
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[101])))
	mf = m.Env.PyDict_SetItem(m, cr, me, d)
	a = m.M
	if f9 <= mf {
		goto b5
	}
	E = 0
	aj = E
	ak = b
	al = E
	am = E
	an = d
	ao = c
	Z = cr
	ap = f9
	aq = E
	ar = E
	as = E
	at = E
	au = 157
	av = E
	aw = E
	ax = E
	ay = E
	az = E
	aA = E
	aB = E
	aC = E
a:
	kU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kU {
		goto ay
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kV
	if kV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	if am == 0 {
		bJ = aj
		bK = ak
		bL = al
		bM = an
		bN = ao
		bO = ap
		bP = aq
		bQ = ar
		bR = as
		bS = at
		bT = au
		bU = av
		bV = aw
		bW = ax
		bX = ay
		bY = az
		bZ = aA
		b0 = aB
		b1 = aC
		goto H
	}
	c8 = aj
	c9 = ak
	da = al
	db = am
	dc = an
	dd = ao
	de = ap
	df = aq
	dg = ar
	dh = as
	di = at
	dj = au
	dk = av
	dl = aw
	dm = ax
	dn = ay
	do = az
	dp = aA
	dq = aB
	dr = aC
b6:
	kW = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kW {
		bJ = c8
		bK = c9
		bL = da
		bM = dc
		bN = dd
		bO = de
		bP = df
		bQ = dg
		bR = dh
		bS = di
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		bY = do
		bZ = dp
		b0 = dq
		b1 = dr
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kX
	if kX != 0 {
		bJ = c8
		bK = c9
		bL = da
		bM = dc
		bN = dd
		bO = de
		bP = df
		bQ = dg
		bR = dh
		bS = di
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		bY = do
		bZ = dp
		b0 = dq
		b1 = dr
		goto H
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	bJ = c8
	bK = c9
	bL = da
	bM = dc
	bN = dd
	bO = de
	bP = df
	bQ = dg
	bR = dh
	bS = di
	bT = dj
	bU = dk
	bV = dl
	bW = dm
	bX = dn
	bY = do
	bZ = dp
	b0 = dq
	b1 = dr
H:
	if bJ == 0 {
		dL = bK
		dM = bL
		dN = bM
		dO = bN
		dP = bO
		dQ = bP
		dR = bQ
		dS = bR
		dT = bS
		dU = bT
		dV = bU
		dW = bV
		dX = bW
		dY = bX
		dZ = bY
		aT = bZ
		aU = b0
		d0 = b1
		goto I
	}
	ds = bJ
	dt = bK
	du = bL
	dv = bM
	dw = bN
	dx = bO
	dy = bP
	dz = bQ
	dA = bR
	dB = bS
	dC = bT
	dD = bU
	dE = bV
	dF = bW
	dG = bX
	dH = bY
	dI = bZ
	dJ = b0
	dK = b1
b7:
	kY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kY {
		dL = dt
		dM = du
		dN = dv
		dO = dw
		dP = dx
		dQ = dy
		dR = dz
		dS = dA
		dT = dB
		dU = dC
		dV = dD
		dW = dE
		dX = dF
		dY = dG
		dZ = dH
		aT = dI
		aU = dJ
		d0 = dK
		goto I
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kZ
	if kZ != 0 {
		dL = dt
		dM = du
		dN = dv
		dO = dw
		dP = dx
		dQ = dy
		dR = dz
		dS = dA
		dT = dB
		dU = dC
		dV = dD
		dW = dE
		dX = dF
		dY = dG
		dZ = dH
		aT = dI
		aU = dJ
		d0 = dK
		goto I
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	dL = dt
	dM = du
	dN = dv
	dO = dw
	dP = dx
	dQ = dy
	dR = dz
	dS = dA
	dT = dB
	dU = dC
	dV = dD
	dW = dE
	dX = dF
	dY = dG
	dZ = dH
	aT = dI
	aU = dJ
	d0 = dK
I:
	if aT == 0 {
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k0 {
		goto J
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k1
	if k1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aU == 0 {
		goto K
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k2 {
		goto K
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = k3
	if k3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	b2 = dV
	b3 = dL
	b4 = dM
	b5 = dN
	b6 = dO
	b7 = dP
	b8 = dQ
	b9 = dW
	ca = dX
	cb = dY
	cc = dZ
	cd = dR
	ce = dS
	cf = dT
	cg = d0
	ch = dU
k:
	k4 = m.G1
	Fn5516(m, k4+19682, ch, k4+2659)
	a = m.M
	bf = b2
	bg = b3
	bh = b4
	ci = b5
	bi = b6
	bj = 0
	bk = b7
	bl = b8
	bm = b9
	bn = ca
	bo = cb
	bp = cc
	bq = cd
	br = ce
	bs = cf
	bt = cg
	goto aw
b5:
	cs = b + 100
	L = 0
	t = L
	aL = L
	aM = L
	h = cr
	aN = L
	u = L
	v = L
	w = L
	k = L
	x = L
	y = L
	p = L
	ga = L
b8:
	gb = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[99])))
	em = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[102])))
	mh = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mg, em, mh)
	a = m.M
	if bx == 0 {
		goto b9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gc {
		ab = bx
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc + 1
	ab = bx
az:
	ml = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mm = m.G22
	if ml == mm {
		goto ca
	}
	by = ab
	bc = 0
	gj = -2147483647
	gk = cs
cb:
	mn = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	gl = Fn5509(m, by, gk, gj)
	a = m.M
	if bc == 0 {
		goto L
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gm {
		goto L
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gn
	if gn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
L:
	gp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gp {
		goto aA
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gq
	if gq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aA:
	if gl != 0 {
		goto cc
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
l:
	aj = cU
	ak = b
	al = cV
	am = cW
	an = d
	ao = c
	Z = cX
	ap = h
	aq = cY
	ar = cZ
	as = t
	at = k
	au = c1
	av = c2
	aw = c3
	ax = c4
	ay = c5
	az = c6
	aA = c7
	aB = 0
	aC = c0
	goto a
M:
	cU = fn
	cV = fo
	cW = fp
	cX = fq
	cY = fr
	cZ = fs
	c0 = ft
	c1 = fu
	c2 = fv
	c3 = fw
	c4 = fx
	c5 = fy
	c6 = fz
	c7 = 0
	goto l
aB:
	fn = 0
	fo = kI
	fp = kJ
	fq = kK
	fr = kL
	fs = kO
	ft = kP
	fu = kQ
	fv = kR
	fw = kS
	fx = kT
	fy = kM
	fz = kN
	goto M
aC:
	kI = kD
	kJ = kE
	kK = kF
	kL = kG
	kM = u
	kN = v
	kO = w
	kP = x
	kQ = kH
	kR = kC
	kS = y
	kT = p
	goto aB
aD:
	kC = kx
	kD = ky
	kE = 0
	kF = kz
	kG = kA
	kH = kB
	goto aC
aE:
	kx = kt
	ky = ku
	kz = kv
	kA = kw
	kB = 161
	goto aD
aF:
	cU = 0
	cV = kq
	cW = kr
	cX = F
	cY = I
	cZ = w
	c0 = x
	c1 = ks
	c2 = D
	c3 = y
	c4 = p
	c5 = u
	c6 = v
	c7 = e5
	goto l
cd:
	kq = kn
	kr = ko
	ks = kp
	goto aF
b9:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto aG
	}
	mi = m.G17
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gd, mj)
	a = m.M
	if mk != 0 {
		goto ce
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
aG:
	ge = Fn5519(m, em)
	a = m.M
	if ge != 0 {
		ab = ge
		goto az
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
ca:
	en = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gf {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gg + 1
cg:
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto aH
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gi
	if gi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	by = en
	bc = eo
	gj = 2
	gk = b + 96
	goto cb
cc:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gl
	if ct == 0 {
		goto N
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gr {
		goto N
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gs
	if gs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mo = m.G37
	if gt == mo {
		goto ch
	}
	mp = m.G32
	if gt != mp {
		goto ci
	}
ch:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		F = d
		ep = gu
		cv = gu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gv + 1
	gw = 0
	F = d
	ep = gw
	cv = gw
aI:
	q = aL
	f = aM
	Q = aN
	ac = ep
O:
	if cv != 0 {
		goto cj
	}
	mr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ms = m.G37
	gy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if mr != ms {
		goto ck
	}
	if gy <= ac {
		goto m
	}
	mt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(mt+ac<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(eq)))
	if gz < 1073741824 {
		gB = gz
		es = eq
		goto aJ
	}
	et = eq
aK:
	cN = ac + 1
	I = et
cl:
	if Q == 0 {
		goto P
	}
	jD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jD {
		goto P
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jE
	if jE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+52))
	jH = *(*int32)(unsafe.Add(a, uint32(jF)+56))
	if jH == 0 {
		goto aL
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	if jI == 0 {
		goto aL
	}
	n2 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, aE, I)
	a = m.M
	D = n2
aM:
	e5 = 0
	if D != 0 {
		goto cm
	}
	jQ = 162
	jR = q
cn:
	e6 = F
	e7 = I
	e8 = w
	e9 = x
	fa = jQ
	fb = jR
	fc = y
	fd = p
	fe = u
	ff = v
	fg = e5
aN:
	jT = 0
	cU = jT
	cV = f
	cW = jT
	cX = e6
	cY = e7
	cZ = e8
	c0 = e9
	c1 = fa
	c2 = fb
	c3 = fc
	c4 = fd
	c5 = fe
	c6 = ff
	c7 = fg
	goto l
ci:
	cu = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if cu == 0 {
		aV = 161
		aW = aL
		aX = aM
		aY = h
		aZ = aN
		a0 = y
		a1 = p
		a2 = u
		a3 = v
		a4 = w
		a5 = t
		a6 = k
		a7 = x
		goto b
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	if gx == 0 {
		kt = aL
		ku = aM
		kv = cu
		kw = aN
		goto aE
	}
	F = cu
	ep = -1
	cv = gx
	goto aI
aO:
	goto cd
Q:
	ai = fh
	S = f
R:
	if cP != 0 {
		goto co
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oa = m.G37
	jU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if n9 != oa {
		goto cp
	}
	if jU <= ai {
		goto n
	}
	ob = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ob+ai<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(fi)))
	if jV < 1073741824 {
		jX = jV
		fk = fi
		goto aP
	}
	fl = fi
aQ:
	Y = fl
	cQ = ai + 1
cq:
	if S == 0 {
		goto S
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j2 {
		goto S
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j3
	if j3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+52))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j6 == 0 {
		goto aR
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	if j7 == 0 {
		goto aR
	}
	of = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, cR, Y)
	a = m.M
	G = of
aS:
	fm = 164
	if G != 0 {
		goto cr
	}
	kq = Y
	kr = J
	ks = fm
	goto aF
m:
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto aT
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	mx = m.G37
	if gG == mx {
		goto cs
	}
	my = m.G32
	if gG != my {
		goto ct
	}
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gH {
		gI = 0
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gH + 1
	gI = 0
cu:
	N = bz
	eu = gI
	gK = 0
cv:
	g = Q
	ad = gK
T:
	if eu != 0 {
		goto cw
	}
	mA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mB = m.G37
	gL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mA != mB {
		goto cx
	}
	if gL <= ad {
		goto o
	}
	mC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(mC+ad<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if gM < 1073741824 {
		gO = gM
		ex = ev
		goto aU
	}
	ey = ev
aV:
	W = ey
	cL = ad + 1
cy:
	if g == 0 {
		goto U
	}
	iW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iW {
		goto U
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iX
	if iX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	iY = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[99])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[103])))
	nQ = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nP, e2, nQ)
	a = m.M
	if bH == 0 {
		goto cz
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iZ {
		X = bH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iZ + 1
	X = bH
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+52))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+56))
	if i4 == 0 {
		goto aX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if i5 == 0 {
		goto aX
	}
	nU = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, cM, W)
	a = m.M
	aS = nU
aY:
	i6 = 169
	if aS != 0 {
		goto cA
	}
	jk = X
	jl = 0
cB:
	jo = jk
	jp = jl
	jq = N
	jr = W
	js = v
	jt = w
	ju = x
	jv = i6
	jw = q
	jx = y
	jy = p
	jz = u
cC:
	fn = jo
	fo = f
	fp = jp
	fq = jq
	fr = jr
	fs = jt
	ft = ju
	fu = jv
	fv = jw
	fw = jx
	fx = jy
	fy = jz
	fz = js
	goto M
cj:
	gC = m.T0[cv].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if gC != 0 {
		cN = ac
		I = gC
		goto cl
	}
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto m
	}
	mu = m.G27
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = Fn5540(m, gD, mv)
	a = m.M
	if mw == 0 {
		kt = q
		ku = f
		kv = F
		kw = Q
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(es))) = gB + 1
	et = es
	goto aK
ck:
	if gy <= ac {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(F+16+ac<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gA {
		et = er
		goto aK
	}
	gB = gA
	es = er
	goto aJ
aZ:
	kx = q
	ky = f
	kz = jB
	kA = jC
	kB = 168
	goto aD
ct:
	cw = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if cw == 0 {
		b2 = q
		b3 = b
		b4 = f
		b5 = d
		b6 = c
		b7 = h
		b8 = Q
		b9 = y
		ca = p
		cb = u
		cc = v
		cd = w
		ce = t
		cf = k
		cg = x
		ch = 168
		goto k
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mz)+112))
	if gJ == 0 {
		jB = cw
		jC = Q
		goto aZ
	}
	N = cw
	eu = gJ
	gK = -1
	goto cv
a0:
	kC = q
	kD = f
	kE = 0
	kF = N
	kG = W
	kH = jA
	goto aC
a1:
	jA = 169
	goto a0
o:
	gR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gR {
		goto a2
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gS
	if gS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto cD
	}
	b2 = q
	b3 = b
	b4 = f
	b5 = d
	b6 = c
	b7 = h
	b8 = g
	b9 = y
	ca = p
	cb = u
	cc = v
	cd = w
	ce = t
	cf = k
	cg = x
	ch = 172
	goto k
cw:
	gP = m.T0[eu].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if gP != 0 {
		W = gP
		cL = ad
		goto cy
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto o
	}
	mD = m.G27
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn5540(m, gQ, mE)
	a = m.M
	if mF == 0 {
		jB = N
		jC = g
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aU:
	*(*int32)(unsafe.Add(a, uint32(ex))) = gO + 1
	ey = ex
	goto aV
cx:
	if gL <= ad {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N+16+ad<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < gN {
		ey = ew
		goto aV
	}
	gO = gN
	ex = ew
	goto aU
cD:
	if y == 0 {
		goto V
	}
	gT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gT {
		goto V
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gU
	if gU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b2 = q
		b3 = b
		b4 = f
		b5 = d
		b6 = c
		b7 = h
		b8 = g
		b9 = i
		ca = p
		cb = u
		cc = v
		cd = w
		ce = t
		cf = k
		cg = x
		ch = 173
		goto k
	}
	if p == 0 {
		goto W
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto W
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	gX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mG = m.G37
	if gX == mG {
		goto cE
	}
	mH = m.G32
	if gX != mH {
		goto cF
	}
cE:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gZ {
		n = aK
		ez = gY
		cy = gY
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gZ + 1
	g0 = 0
	n = aK
	ez = g0
	cy = g0
a3:
	z = q
	ae = ez
	B = u
	r = v
	j = w
	o = x
X:
	if cy != 0 {
		goto cG
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mK = m.G37
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != mK {
		goto cH
	}
	if g2 <= ae {
		goto p
	}
	mL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(mL+ae<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if g3 < 1073741824 {
		g5 = g3
		eC = eA
		goto a4
	}
	eD = eA
a5:
	cz = ae + 1
	A = eD
cI:
	if B == 0 {
		goto Y
	}
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hH {
		goto Y
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	if hI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	hJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+52))
	hL = *(*int32)(unsafe.Add(a, uint32(hJ)+56))
	if hL == 0 {
		goto a6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if hM == 0 {
		goto a6
	}
	m4 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aE, A)
	a = m.M
	e = m4
a7:
	hN = 0
	if e != 0 {
		goto cJ
	}
	cJ = 175
	cK = z
Z:
	fn = hN
	fo = f
	fp = 0
	fq = n
	fr = g
	fs = j
	ft = o
	fu = cJ
	fv = cK
	fw = i
	fx = l
	fy = A
	fz = r
	goto M
a8:
	kI = f
	kJ = 0
	kK = iR
	kL = g
	kM = iS
	kN = iT
	kO = iU
	kP = iV
	kQ = 174
	kR = iQ
	kS = i
	kT = l
	goto aB
aa:
	b2 = eW
	b3 = b
	b4 = f
	b5 = d
	b6 = c
	b7 = h
	b8 = g
	b9 = i
	ca = l
	cb = eX
	cc = eY
	cd = eZ
	ce = t
	cf = k
	cg = e0
	ch = e1
	goto k
cF:
	cx = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if cx == 0 {
		eW = q
		eX = u
		eY = v
		eZ = w
		e0 = x
		e1 = 174
		goto aa
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if g1 == 0 {
		iQ = q
		iR = cx
		iS = u
		iT = v
		iU = w
		iV = x
		goto a8
	}
	n = cx
	ez = -1
	cy = g1
	goto a3
a9:
	jo = hN
	jp = aQ
	jq = n
	jr = g
	js = r
	jt = j
	ju = o
	jv = 177
	jw = e
	jx = i
	jy = l
	jz = A
	goto cC
ab:
	iP = 0
	aj = iP
	ak = b
	al = f
	am = eT
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = eU
	as = t
	at = k
	au = eV
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = iP
	aC = V
	goto a
ba:
	eT = 0
	eU = j
	eV = cC
	goto ab
cK:
	nK = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nK
	nL = m.G1
	nM = m.G13
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_Format(m, nN, nL+29486, b)
	a = m.M
	goto a9
cL:
	nF = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nF
	nG = m.G1
	nH = m.G13
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_Format(m, nI, nG+52717, b+16)
	a = m.M
	eT = 0
	eU = j
	eV = 183
	goto ab
p:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g8 {
		goto bb
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	if g9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	ha = 185
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[104])))
	aF = Fn5503(m, mQ)
	a = m.M
	if aF == 0 {
		eW = z
		eX = B
		eY = r
		eZ = j
		e0 = o
		e1 = ha
		goto aa
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mS = m.G22
	if mR == mS {
		goto cM
	}
	hf = -2147483646
	bA = aF
	eG = 0
	hg = cs
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eG
	s = Fn5509(m, bA, hg, hf)
	a = m.M
	Fn5484(m, eG)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hh {
		goto bc
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hi
	if hi != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bc:
	if s == 0 {
		eW = z
		eX = B
		eY = r
		eZ = j
		e0 = o
		e1 = ha
		goto aa
	}
	Fn5484(m, t)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hj + 1
cO:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cP
	}
	hk = 0
	ds = s
	dt = b
	du = f
	dv = d
	dw = c
	dx = h
	dy = g
	dz = j
	dA = s
	dB = k
	dC = 186
	dD = z
	dE = i
	dF = l
	dG = B
	dH = r
	dI = hk
	dJ = hk
	dK = o
	goto b7
cG:
	g6 = m.T0[cy].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if g6 != 0 {
		cz = ae
		A = g6
		goto cI
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto p
	}
	mM = m.G27
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = Fn5540(m, g7, mN)
	a = m.M
	if mO == 0 {
		iQ = z
		iR = n
		iS = B
		iT = r
		iU = j
		iV = o
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a4:
	*(*int32)(unsafe.Add(a, uint32(eC))) = g5 + 1
	eD = eC
	goto a5
cH:
	if g2 <= ae {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(n+16+ae<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < g4 {
		eD = eB
		goto a5
	}
	g5 = g4
	eC = eB
	goto a4
cM:
	eE = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hb {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hb + 1
cQ:
	hc = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hc {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hc + 1
cR:
	hd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hd {
		goto bd
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = he
	if he != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bd:
	hf = 3
	bA = eE
	eG = eF
	hg = b + 96
	goto cN
cP:
	hl = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[101])))
	mV = m.Env.PyDict_SetItem(m, aO, mU, d)
	a = m.M
	if !(hl <= mV) {
		c8 = s
		c9 = b
		da = f
		db = aO
		dc = d
		dd = c
		de = h
		df = g
		dg = j
		dh = s
		di = k
		dj = 186
		dk = z
		dl = i
		dm = l
		dn = B
		do = r
		dp = 0
		dq = hl
		dr = o
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	U = m.Env.PyObject_VectorcallMethod(m, mX, b+96, int32(-2147483646), int32(0))
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto be
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hn
	if hn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	ho = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ho {
		goto bf
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hp
	if hp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bf:
	if U == 0 {
		aV = 186
		aW = z
		aX = f
		aY = h
		aZ = g
		a0 = i
		a1 = l
		a2 = B
		a3 = r
		a4 = j
		a5 = s
		a6 = k
		a7 = o
		goto b
	}
	Fn5484(m, k)
	a = m.M
	hq = Fn5654(m, h, U)
	a = m.M
	if 0 <= hq {
		goto cS
	}
	eL = 187
	eM = h
bg:
	aV = eL
	aW = z
	aX = f
	aY = eM
	aZ = g
	a0 = i
	a1 = l
	a2 = B
	a3 = r
	a4 = j
	a5 = s
	a6 = U
	a7 = o
	goto b
cS:
	if hq == 0 {
		goto cT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hr + 1
cU:
	bf = z
	bg = b
	bh = f
	ci = d
	bi = c
	bj = s
	bk = h
	bl = g
	bm = i
	bn = l
	bo = B
	bp = r
	bq = j
	br = s
	bs = U
	bt = o
	goto aw
cT:
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
cV:
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ht {
		goto bh
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hu
	if hu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	hv = ga + 1
	if hv != 100 {
		t = s
		aL = z
		aM = f
		h = U
		aN = g
		u = B
		v = r
		w = j
		k = U
		x = o
		y = i
		p = l
		ga = hv
		goto b8
	}
	hw = 192
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[106])))
	aG = Fn5503(m, mZ)
	a = m.M
	if aG == 0 {
		goto ac
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m1 = m.G22
	if m0 == m1 {
		goto cW
	}
	bB = aG
	hB = -2147483647
	eJ = 0
	hC = cs
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eJ
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m3
	bC = Fn5509(m, bB, hC, hB)
	a = m.M
	Fn5484(m, eJ)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bi:
	if bC == 0 {
		goto ac
	}
	eK = 0
	Fn5551(m, bC, eK, eK, eK)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hF {
		goto ac
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hG
	if hG == 0 {
		m.Env.X_Py_Dealloc(m, bC)
		a = m.M
		eL = hw
		eM = U
		goto bg
	}
ac:
	eL = hw
	eM = U
	goto bg
cW:
	eH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hx {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hx + 1
cY:
	hy = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hy {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hy + 1
cZ:
	hz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hz {
		goto bj
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hA
	if hA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	bB = eH
	hB = 2
	eJ = eI
	hC = b + 96
	goto cX
a6:
	if hK == 0 {
		goto c0
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	if m5 != 0 {
		m6 = Fn5520(m, aE, A)
		a = m.M
		e = m6
		goto a7
	}
c0:
	m7 = Fn5521(m, aE, A)
	a = m.M
	e = m7
	goto a7
cJ:
	if z == 0 {
		goto ad
	}
	hO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hO {
		goto ad
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hP
	if hP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	hQ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[108])))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[109])))
	if hR < 1 {
		goto bk
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if m8 != 32 {
		goto bk
	}
	hS = m.G1
	hT = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[109]))) = hT
	aP = *(*int32)(unsafe.Add(a, uint32(hS+838996+hT<<2)+uint32(_consts[110])))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP))) = d8
	m9 = m.Env.PyObject_Init(m, aP, cA)
	a = m.M
	m.Env.PyObject_GC_Track(m, aP)
	a = m.M
	aH = aP
c1:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = c
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hY + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = e
	hZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hZ + 1
c3:
	nb = m.G2
	bD = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	nd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	ne = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	nf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	ng = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[115])))
	aQ = Fn5656(m, nc, nb+2971, nd, aH, ne, nf, ng)
	a = m.M
	if aQ == 0 {
		bE = aH
		goto ae
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h0 {
		goto bl
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h1
	if h1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	if h3 == 0 {
		goto cK
	}
	C = m.T0[h3].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	if C == 0 {
		Fn5657(m)
		a = m.M
		goto a9
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		goto bm
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bm:
	if r == 0 {
		goto af
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h9 {
		goto af
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ia
	if ia != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	aR = 0
	nh = m.Env.PyDict_SetItem(m, i, A, C)
	a = m.M
	if aR <= nh {
		goto c4
	}
	e6 = n
	e7 = g
	e8 = j
	e9 = o
	fa = 178
	fb = e
	fc = i
	fd = l
	fe = A
	ff = C
	fg = aR
	goto aN
ae:
	cB = 177
	h4 = m.G1
	Fn5516(m, h4+26532, cB, h4+2659)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h5 {
		cJ = cB
		cK = e
		goto Z
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h6
	if h6 != 0 {
		cJ = cB
		cK = e
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	cJ = cB
	cK = e
	goto Z
bk:
	na = *(*int32)(unsafe.Add(a, uint32(cA)+152))
	hU = m.T0[na].(func(*base.Module, int32, int32) int32)(m, cA, 0)
	a = m.M
	if hU != 0 {
		aH = hU
		goto c1
	}
	hV = m.G5
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < hW {
		bE = hV
		goto ae
	}
	hX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hX))) = hW + 1
	bE = hX
	goto ae
c4:
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ib {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ib + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	V = m.Env.PyObject_VectorcallMethod(m, nj, b+96, int32(-2147483646), int32(0))
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ic {
		goto bn
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = id
	if id != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bn:
	if V == 0 {
		e6 = n
		e7 = g
		e8 = j
		e9 = o
		fa = 182
		fb = e
		fc = i
		fd = l
		fe = A
		ff = C
		fg = aR
		goto aN
	}
	if o == 0 {
		goto ag
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ie {
		goto ag
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ig
	if ig != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ih)+56))
	if eN == 0 {
		goto bo
	}
	nk = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if nk == 0 {
		goto bo
	}
	cC = 183
	ii = m.G5
	bF = m.Env.PySlice_New(m, V, ii, ii)
	a = m.M
	if bF == 0 {
		goto ba
	}
	nl = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	O = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ij {
		goto bp
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ik
	if ik != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bp:
	if O == 0 {
		goto ba
	}
	il = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nm = m.G37
	if il == nm {
		goto c6
	}
	nn = m.G32
	if il != nn {
		goto c7
	}
c6:
	im = *(*int32)(unsafe.Add(a, uint32(O)))
	if im <= 1073741823 {
		goto c8
	}
	cH = 0
	H = O
	bG = 0
ah:
	af = cH
	R = j
ai:
	if bG != 0 {
		goto c9
	}
	nq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nr = m.G37
	is = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if nq != nr {
		goto da
	}
	if is <= af {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ns+af<<2)))
	it = *(*int32)(unsafe.Add(a, uint32(eP)))
	if it < 1073741824 {
		iv = it
		eR = eP
		goto bq
	}
	eS = eP
br:
	cI = af + 1
	ag = eS
db:
	if R == 0 {
		goto aj
	}
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		goto aj
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	iC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+52))
	iE = *(*int32)(unsafe.Add(a, uint32(iC)+56))
	if iE == 0 {
		goto bs
	}
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	if iF == 0 {
		goto bs
	}
	nw = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, aD, C)
	a = m.M
	ah = nw
bt:
	if ah != 0 {
		goto dc
	}
	iK = 0
dd:
	aj = iK
	ak = b
	al = f
	am = H
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = ag
	as = t
	at = k
	au = 184
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = 0
	aC = V
	goto a
bo:
	goto cL
bu:
	if 1073741823 < eO {
		cH = cE
		H = cF
		bG = cG
		goto ah
	}
	ir = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ir
	if ir != 0 {
		cH = cE
		H = cF
		bG = cG
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cH = cE
	H = cF
	bG = cG
	goto ah
c7:
	cD = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if cD != 0 {
		goto de
	}
	ip = 0
	aj = O
	ak = b
	al = f
	am = ip
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = j
	as = t
	at = k
	au = cC
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = ip
	aC = V
	goto a
c8:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = in
	io = 0
	cE = io
	eO = in
	cF = O
	cG = io
	goto bu
de:
	no = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(no)+112))
	if iq == 0 {
		aj = O
		ak = b
		al = f
		am = cD
		an = d
		ao = c
		Z = n
		ap = h
		aq = g
		ar = j
		as = t
		at = k
		au = cC
		av = e
		aw = i
		ax = l
		ay = A
		az = C
		aA = aR
		aB = 0
		aC = V
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(O)))
	cE = -1
	eO = np
	cF = cD
	cG = iq
	goto bu
q:
	iy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iy {
		z = e
		ae = cz
		B = A
		r = C
		j = R
		o = V
		goto X
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iz
	if iz != 0 {
		z = e
		ae = cz
		B = A
		r = C
		j = R
		o = V
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = e
	ae = cz
	B = A
	r = C
	j = R
	o = V
	goto X
c9:
	iw = m.T0[bG].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if iw != 0 {
		cI = af
		ag = iw
		goto db
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto q
	}
	nt = m.G27
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = Fn5540(m, ix, nu)
	a = m.M
	if nv == 0 {
		eT = H
		eU = R
		eV = cC
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bq:
	*(*int32)(unsafe.Add(a, uint32(eR))) = iv + 1
	eS = eR
	goto br
da:
	if is <= af {
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(H+16+af<<2)))
	iu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iu {
		eS = eQ
		goto br
	}
	iv = iu
	eR = eQ
	goto bq
bs:
	if iD == 0 {
		goto df
	}
	nx = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	if nx != 0 {
		ny = Fn5520(m, aD, C)
		a = m.M
		ah = ny
		goto bt
	}
df:
	nz = Fn5521(m, aD, C)
	a = m.M
	ah = nz
	goto bt
dg:
	nE = m.Env.PyDict_SetItem(m, l, aI, ah)
	a = m.M
	if 0 <= nE {
		goto dh
	}
	aj = ah
	ak = b
	al = f
	am = H
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = ag
	as = t
	at = k
	au = 184
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = 0
	aB = aI
	aC = V
	goto a
dc:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(iG)+56))
	if iI == 0 {
		goto bv
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if iJ == 0 {
		goto bv
	}
	nA = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, aD, ag)
	a = m.M
	aI = nA
bw:
	if aI != 0 {
		goto dg
	}
	iK = ah
	goto dd
bv:
	if iH == 0 {
		goto di
	}
	nB = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if nB != 0 {
		nC = Fn5520(m, aD, ag)
		a = m.M
		aI = nC
		goto bw
	}
di:
	nD = Fn5521(m, aD, ag)
	a = m.M
	aI = nD
	goto bw
dh:
	iL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iL {
		goto bx
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iM
	if iM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bx:
	iN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iN {
		af = cI
		R = ag
		goto ai
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iO
	if iO != 0 {
		af = cI
		R = ag
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	af = cI
	R = ag
	goto ai
cz:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto dj
	}
	nR = m.G17
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, i0, nS)
	a = m.M
	if nT == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	i1 = Fn5519(m, e2)
	a = m.M
	if i1 == 0 {
		goto a1
	}
	X = i1
	goto aW
aX:
	if i3 == 0 {
		goto dk
	}
	nV = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	if nV != 0 {
		nW = Fn5520(m, cM, W)
		a = m.M
		aS = nW
		goto aY
	}
dk:
	nX = Fn5521(m, cM, W)
	a = m.M
	aS = nX
	goto aY
dl:
	jm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jm {
		g = W
		ad = cL
		goto T
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jn
	if jn != 0 {
		g = W
		ad = cL
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = W
	ad = cL
	goto T
cA:
	nY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nZ = m.G22
	if nY == nZ {
		goto dm
	}
	bI = X
	jb = -2147483647
	jc = cs
	bd = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = Fn5509(m, bI, jc, jb)
	a = m.M
	if bd == 0 {
		goto ak
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jd {
		goto ak
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = je
	if je != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jf {
		goto by
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jg
	if jg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
by:
	jh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jh {
		goto bz
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ji
	if ji != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bz:
	if be == 0 {
		jA = i6
		goto a0
	}
	jj = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n1 = m.Env.PyObject_SetItem(m, n0, W, be)
	a = m.M
	if jj <= n1 {
		goto dl
	}
	jk = jj
	jl = be
	goto cB
dm:
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < i7 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = i7 + 1
do:
	i8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < i8 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = i8 + 1
dp:
	i9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i9 {
		goto bA
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ja
	if ja != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bA:
	bI = e3
	jb = 2
	jc = b + 96
	bd = e4
	goto dn
aL:
	if jG == 0 {
		goto dq
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	if n3 != 0 {
		n4 = Fn5520(m, aE, I)
		a = m.M
		D = n4
		goto aM
	}
dq:
	n5 = Fn5521(m, aE, I)
	a = m.M
	D = n5
	goto aM
dr:
	n8 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	if jS != 0 {
		fh = -1
		J = cO
		cP = jS
		goto Q
	}
	kn = f
	ko = cO
	kp = jP
	goto aO
cm:
	if q == 0 {
		goto al
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jJ {
		goto al
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jK
	if jK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	jL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n6 = m.G37
	if jL == n6 {
		goto ds
	}
	n7 = m.G32
	if jL != n7 {
		goto dt
	}
ds:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jN {
		fh = jM
		J = D
		cP = jM
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jN + 1
	jO = 0
	fh = jO
	J = D
	cP = jO
	goto Q
dt:
	jP = 163
	cO = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cO != 0 {
		goto dr
	}
	jQ = jP
	jR = D
	goto cn
n:
	j0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j0 {
		q = D
		f = S
		Q = I
		ac = cN
		goto O
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j1
	if j1 != 0 {
		q = D
		f = S
		Q = I
		ac = cN
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = D
	f = S
	Q = I
	ac = cN
	goto O
co:
	jY = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if jY != 0 {
		Y = jY
		cQ = ai
		goto cq
	}
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto n
	}
	oc = m.G27
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = Fn5540(m, jZ, od)
	a = m.M
	if oe != 0 {
		goto du
	}
	kn = S
	ko = J
	kp = 163
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(fk))) = jX + 1
	fl = fk
	goto aQ
cp:
	if jU <= ai {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(J+16+ai<<2)))
	jW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < jW {
		fl = fj
		goto aQ
	}
	jX = jW
	fk = fj
	goto aP
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aR:
	if j5 == 0 {
		goto dv
	}
	og = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	if og != 0 {
		oh = Fn5520(m, cR, Y)
		a = m.M
		G = oh
		goto aS
	}
dv:
	oi = Fn5521(m, cR, Y)
	a = m.M
	G = oi
	goto aS
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+52))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+56))
	if ka == 0 {
		goto bB
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if kb == 0 {
		goto bB
	}
	oj = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	P = oj
bC:
	if P != 0 {
		goto dw
	}
	cU = G
	cV = Y
	cW = J
	cX = F
	cY = I
	cZ = w
	c0 = x
	c1 = fm
	c2 = D
	c3 = y
	c4 = p
	c5 = u
	c6 = v
	c7 = e5
	goto l
bB:
	if j9 == 0 {
		goto dx
	}
	ok = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	if ok != 0 {
		ol = Fn5520(m, d, I)
		a = m.M
		P = ol
		goto bC
	}
dx:
	om = Fn5521(m, d, I)
	a = m.M
	P = om
	goto bC
dw:
	on = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oo = m.G37
	if on != oo {
		goto dy
	}
	kc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if kc <= cS {
		goto bD
	}
	if cS <= kc>>1 {
		goto bD
	}
	kd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kd {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kd + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cS + 1
	op = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(op+cS<<2))) = P
d:
	kj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kj {
		goto bE
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kk
	if kk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bE:
	kl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kl {
		ai = cQ
		S = Y
		goto R
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = km
	if km != 0 {
		ai = cQ
		S = Y
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ai = cQ
	S = Y
	goto R
dA:
	kh = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kh {
		goto d
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ki
	if ki != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto d
bF:
	aj = G
	ak = b
	al = Y
	am = J
	an = d
	ao = c
	Z = F
	ap = h
	aq = I
	ar = w
	as = t
	at = k
	au = fm
	av = D
	aw = y
	ax = p
	ay = u
	az = v
	aA = P
	aB = kg
	aC = x
	goto a
dy:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	kf = 0
	cT = m.Env.PyObject_VectorcallMethod(m, os, b+96, int32(-2147483646), kf)
	a = m.M
	if cT != 0 {
		goto dA
	}
	kg = kf
	goto bF
bD:
	ke = 0
	oq = m.Env.PyList_Append(m, G, P)
	a = m.M
	if oq < ke {
		kg = ke
		goto bF
	}
	goto d
	goto d
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ip, b, iq, bU, bV, dl, ir, is, al, bc, it, iu, iv, bd, dm int32
	var aa, dn, iw, ix, do, be, iy, iz, iA, dp, dq, bW, l, dr, e, bX int32
	var ds, bf, iB, iC, dt, iD, iE, d, bY, du, dv, iF, dw, iG, iH, bZ int32
	var iI, iJ, dx, iK, dy, iL, iM, iN, iO, am, bg, an, iP, dz, dA, dB int32
	var dC, ao, aN, dD, iQ, iR, iS, dE, dF, iT, k, b0, dG, iU, iV, dH int32
	var b1, dI, dJ, dK, b2, dL, dM, iW, iX, iY, iZ, f, dN, dO, dP, dQ int32
	var i0, b3, i1, aO, dR, dS, i2, i3, i4, dT, y, dU, i5, i6, dV, b4 int32
	var i7, dW, dX, i8, i9, ja, jb, jc, jd, je, jf, jg, bh, aP, aF, aG int32
	var aH, z, ab, ap, aQ, jh, ji, jj, b5, dY, E, p, bi, dZ, d0, c int32
	var d1, d2, d3, d4, jk, jl, aI, b6, d5, d6, d7, jm, jn, jo, jp, jq int32
	var jr, js, jt, d8, d9, ju, aJ, b7, ea, eb, jv, jw, ec, ed, ee, bj int32
	var A, ef, eg, jx, eh, ei, jy, jz, jA, ej, jB, ek, b8, aR, el, jC int32
	var jD, em, b9, jE, en, eo, jF, jG, jH, jI, jJ, jK, jL, jM, ep, eq int32
	var jN, j, ca, er, jO, jP, es, jQ, jR, jS, bk, cb, et, eu, ev, ew int32
	var ex, aS, ey, ez, cc, cd, ce, jT, jU, cf, eA, jV, jW, cg, eB, jX int32
	var jY, ch, aq, eC, eD, eE, eF, ci, jZ, j0, cj, g, eG, eH, eI, B int32
	var j1, j2, ck, aT, cl, eJ, cm, eK, eL, eM, eN, aU, eO, eP, cn, co int32
	var cp, j3, j4, cq, eQ, eR, j5, eS, cr, j6, j7, aV, eT, bl, aW, eU int32
	var eV, F, aX, j8, j9, ka, bm, cs, eW, eX, eY, eZ, e0, aY, e1, e2 int32
	var e3, ct, cu, cv, kb, kc, e4, e5, kd, ke, ar, e6, e7, C, kf, kg int32
	var e8, e9, fa, kh, cw, bn, fb, ki, kj, as, cx, kk, fc, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, aZ, at, cy, kw, kx, ky, fd, kz int32
	var kA, bo, fe, ff, fg, fh, fi, fj, T, fk, fl, fm, fn, kB, fo, kC int32
	var cz, aK, fp, fq, bp, fr, bq, kD, cA, fs, ft, fu, cB, cC, fv, kE int32
	var fw, fx, G, kF, kG, kH, H, fy, fz, kI, cD, kJ, a0, fA, fB, kK int32
	var kL, kM, br, cE, fC, au, kN, kO, kP, fD, fE, kQ, fF, fG, kR, kS int32
	var kT, fH, kU, fI, fJ, kV, kW, kX, kY, h, av, fK, fL, kZ, k0, fM int32
	var cF, k1, fN, fO, k2, k3, k4, k5, k6, k7, k8, k9, fP, fQ, la, U int32
	var fR, fS, lb, lc, ld, fT, fU, le, fV, fW, lf, lg, lh, fX, li, fY int32
	var fZ, lj, lk, ll, lm, i, f0, ln, lo, f1, cG, lp, f2, f3, lq, lr int32
	var ls, lt, lu, lv, lw, lx, f4, f5, ly, ac, f6, f7, n, f8, lz, cH int32
	var f9, lA, lB, ga, lC, gb, lD, lE, gc, lF, lG, lH, lI, gd, ge, o int32
	var gf, gg, gh, gi, cI, lJ, gj, gk, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, bs, lV, bt, cJ, gl, I, gm, gn, lW, lX, lY, cK, cL int32
	var cM, cN, gp, V, gq, gr, gs, gt, gu, gv, gw, bu, gx, lZ, l4, gy int32
	var gz, cO, gA, gB, cP, gC, l5, bv, cQ, bw, bx, by, bz, gD, cR, gE int32
	var gF, ad, gG, l6, l7, bA, gH, l8, l9, ae, gI, ma, mb, mc, gJ, bB int32
	var gK, bC, gL, gM, a1, gN, gO, md, a2, af, ag, ah, ai, cS, cT, cU int32
	var cV, cW, cX, a3, gP, gQ, gR, gS, gT, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, gU, gV, gW, gX, gY, gZ, D, g0, me, mf, g1, c7, mg, g2 int32
	var g3, mh, mi, mj, mk, ml, mm, mn, mo, g4, g5, mp, J, mq, mr, c8 int32
	var c9, g6, g7, g8, g9, a4, aL, ha, hb, ms, mt, mu, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, q, da, mv, hl, hm, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, bD, mH, db, bE, hn, aj, dc, mI, mJ, aw, ho int32
	var hp, a5, mK, dd, mL, de, hq, hr, bF, hs, bG, df, ht, W, X, Y int32
	var dg, hu, hv, a6, a7, a8, hw, dh, a9, hx, hy, hz, hA, hB, hC, aM int32
	var di, r, s, K, t, u, L, v, N, Z, w, x, O, P, Q, R int32
	var S, bH, hD, hE, bI, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, dj, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, hU int32
	var hV, ax, ay, ak, az, aA, aB, aC, aD, aE, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, bT, ia, ib, ba, bb int32
	var mM, mN, mO, ic, id, mP, mQ, ie, ig, mR, mS, ih, ii, mT, mU, ij int64
	var ik, mV, mW, il, im, mX, mY, in, io int64
	var mZ, m0, m1, m2, m3, m4, m5 float64
	_, _ = iv, iA
	dk = 0
	ip = m.G0
	b = ip - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	iq = m.G1
	mM = *(*int64)(unsafe.Add(a, uint32(iq)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mM
	if l3 == dk {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto f
	}
	if bU == 0 {
		goto ak
	}
	switch l2 {
	case 0:
		goto al
	case 1:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 37197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 104795
	iy = m.G13
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, be+104387, b)
	a = m.M
f:
	dr = m.G1
	Fn5516(m, dr+37176, 2857, dr+2659)
	a = m.M
	ba = 0
	bb = b
s:
	m.G0 = bb + 112
	return ba
t:
	if aE == 0 {
		goto w
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hW {
		goto w
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hX
	if hX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aD == 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto x
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	if ay == 0 {
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h0 {
		goto y
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h1
	if h1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	if az == 0 {
		goto z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h4 {
		goto A
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h5
	if h5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aB == 0 {
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto B
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h8 {
		goto C
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h9
	if h9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	if bT == 0 {
		ba = ax
		bb = ak
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		ba = ax
		bb = ak
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		ba = ax
		bb = ak
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	ba = ax
	bb = ak
	goto s
am:
	hU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hU {
		ax = bJ
		ay = bK
		ak = bL
		az = bM
		aA = bO
		aB = bP
		aC = bQ
		aD = bR
		aE = bS
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hV
	if hV != 0 {
		ax = bJ
		ay = bK
		ak = bL
		az = bM
		aA = bO
		aB = bP
		aC = bQ
		aD = bR
		aE = bS
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	ax = bJ
	ay = bK
	ak = bL
	az = bM
	aA = bO
	aB = bP
	aC = bQ
	aD = bR
	aE = bS
	goto t
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bH == 0 {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto D
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hE
	if hE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto E
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hF {
		goto E
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hG
	if hG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	if x == 0 {
		goto F
	}
	hH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hH {
		goto F
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hI
	if hI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if u == 0 {
		goto G
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hJ {
		goto G
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hK
	if hK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if t == 0 {
		goto H
	}
	hL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hL {
		goto H
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hM
	if hM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	hN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hN {
		goto I
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hO
	if hO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if v == 0 {
		goto J
	}
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		goto J
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if w == 0 {
		goto K
	}
	hR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hR {
		goto K
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hS
	if hS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	hT = m.G1
	Fn5516(m, hT+37176, Z, hT+2659)
	a = m.M
	dj = 0
	if N == dj {
		ax = dj
		ay = K
		ak = b
		az = L
		aA = O
		aB = P
		aC = Q
		aD = R
		aE = S
		goto t
	}
	bJ = dj
	bK = K
	bL = b
	bM = L
	bN = N
	bO = O
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto am
L:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ds == -1 {
		di = bX
		goto M
	}
	bf = m.Env.PyLong_FromSsize_t(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if bf == 0 {
		di = bX
		goto M
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iC = m.G24
	if iB == iC {
		d = bf
		goto bj
	}
	dt = 0
	iD = Fn5847(m, b+108)
	a = m.M
	if iD < dt {
		di = dt
		goto M
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = iE
bj:
	bY = 0
	du = m.Env.PyList_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	if du == bY {
		dh = bY
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	dv = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	dw = b + 84
	iG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[120])))
	iH = m.G33
	bZ = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if iG != bZ {
		goto bk
	}
	dx = 24
bl:
	iK = m.G33
	dy = *(*int32)(unsafe.Add(a, uint32(iK+dx)))
	if dy == 0 {
		goto an
	}
	iL = m.G33
	iM = m.T0[dy].(func(*base.Module, int32, int32, int32, int32) int32)(m, iL, dw, -2147483646, 0)
	a = m.M
	am = iM
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	bg = 0
	if am == bg {
		dh = bg
		goto N
	}
	an = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if an == 0 {
		dh = bg
		goto N
	}
	iP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	if dz != 0 {
		goto bn
	}
	dA = 0
	a6 = dA
	a7 = dA
	a8 = bg
u:
	hw = 0
	hx = a6
	hy = a7
	hz = a8
	hA = hw
	hB = hw
	hC = an
bo:
	aM = 0
	s = hx
	K = aM
	t = hy
	u = hz
	L = aM
	v = hA
	N = e
	Z = 2861
	w = hB
	x = hC
	O = aM
	P = aM
	Q = aM
	R = aM
	S = d
	goto a
bp:
	bW = m.Env.PyObject_Str(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	if bW != 0 {
		e = bW
		goto L
	}
	l = 0
	s = l
	K = l
	t = l
	u = dn
	L = l
	v = l
	N = l
	Z = 2859
	w = l
	x = l
	O = l
	P = l
	Q = l
	R = l
	S = l
	goto a
bq:
	if al == 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
O:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	iw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ix = m.G25
	if iw != ix {
		goto bp
	}
	do = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < do {
		e = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = do + 1
	e = aa
	goto L
ak:
	if l2 != 1 {
		goto bi
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	aa = bd
	goto O
al:
	ir = m.G1
	is = Fn5653(m, l3, l1+l2<<2, b+80, b+64, l2, bU, ir+37197)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if is < 0 {
		goto bq
	}
	if l2 != 0 {
		aa = al
		goto O
	}
	if al != 0 {
		aa = al
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc + 37197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + 104795
	it = m.G13
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, bc+104387, b+32)
	a = m.M
	goto f
bh:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	goto al
M:
	r = 0
	s = r
	K = r
	t = r
	u = di
	L = r
	v = r
	N = e
	Z = 2860
	w = r
	x = r
	O = r
	P = r
	Q = r
	R = r
	S = r
	goto a
N:
	a9 = 0
	hx = a9
	hy = a9
	hz = dh
	hA = a9
	hB = a9
	hC = a9
	goto bo
an:
	iN = m.G33
	iO = m.Env.PyObject_VectorcallDict(m, iN, dw, int32(-2147483646), int32(0))
	a = m.M
	am = iO
	goto bm
bk:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if iI&8 == 0 {
		goto an
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	dx = iJ
	goto bl
bn:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	ao = 0
bt:
	aN = m.T0[dz].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN != 0 {
		goto bu
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto bv
	}
	iQ = m.G27
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = Fn5540(m, dD, iR)
	a = m.M
	if iS == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	Fn5484(m, ao)
	a = m.M
	iT = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[121])))
	dG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dG {
		dH = b0
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dG + 1
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[121])))
	dH = iV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		dJ = b1
		goto bx
	}
	dI = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	dJ = dI
bx:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b2&32 == 0 {
		goto by
	}
	if b2&64 != 0 {
		goto bz
	}
	dL = 28
bA:
	bh = e + dL
bB:
	if 1 <= dK {
		goto bC
	}
	aP = 0
	bv = aP
	cQ = dJ
	bw = aP
	bx = aP
	by = aP
	bz = aP
bD:
	if 1073741823 < cQ {
		goto ar
	}
	gD = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gE {
		goto as
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gF
	if gF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
as:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	gG = 2869
	l6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch l6 + 1 {
	case 0:
		s = ad
		K = bv
		t = ad
		u = ad
		L = bw
		v = ad
		N = e
		Z = gG
		w = ad
		x = ad
		O = bx
		P = by
		Q = bz
		R = k
		S = d
		goto a
	default:
	case 2:
		goto bE
	}
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[122])))
	ae = m.Env.PyUnicode_Join(m, l9, k)
	a = m.M
	if ae != 0 {
		goto bF
	}
	gK = 0
bG:
	bC = 0
	s = bC
	K = bv
	t = ad
	u = gK
	L = bw
	v = bC
	N = e
	Z = gG
	w = bC
	x = bC
	O = bx
	P = by
	Q = bz
	R = k
	S = d
	goto a
c:
	dg = 0
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		a6 = W
		a7 = Y
		a8 = dg
		goto u
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		a6 = W
		a7 = Y
		a8 = dg
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	a6 = W
	a7 = Y
	a8 = dg
	goto u
P:
	df = 0
	if bG != 0 {
		W = df
		X = bG
		Y = df
		goto c
	}
	ht = 0
	a6 = df
	a7 = ht
	a8 = ht
	goto u
bH:
	hs = 0
	W = hs
	X = f
	Y = hs
	goto c
g:
	if D != 0 {
		goto bI
	}
	W = 0
	X = f
	Y = y
	goto c
at:
	gZ = 0
	s = gV
	K = c
	t = gW
	u = gX
	L = p
	v = gZ
	N = e
	Z = gY
	w = e
	x = gZ
	O = z
	P = ab
	Q = A
	R = k
	S = d
	goto a
Q:
	gU = 0
	gV = gU
	gW = gU
	gX = c5
	gY = c6
	goto at
R:
	s = cY
	K = c
	t = cZ
	u = c0
	L = p
	v = c1
	N = e
	Z = c2
	w = e
	x = c3
	O = c4
	P = g
	Q = A
	R = k
	S = d
	goto a
au:
	gT = 0
	cY = E
	cZ = gQ
	c0 = gR
	c1 = gT
	c2 = gS
	c3 = gT
	c4 = z
	goto R
j:
	gP = 0
	gQ = gP
	gR = gP
	gS = a3
	goto au
S:
	cY = cS
	cZ = cT
	c0 = cU
	c1 = cV
	c2 = cW
	c3 = cX
	c4 = T
	goto R
b:
	cS = af
	cT = ag
	cU = ah
	cV = H
	cW = ai
	cX = G
	goto S
k:
	af = E
	ag = a2
	ah = 0
	ai = av
	goto b
bJ:
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dW != 0 {
		goto bK
	}
	gO = gN
bL:
	md = m.Env.PyLong_FromLong(m, gO+-1)
	a = m.M
	D = md
	goto g
by:
	jg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bh = jg
	goto bB
T:
	if ao == 0 {
		goto U
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto U
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	dQ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[99])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
	i1 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i0, b3, i1)
	a = m.M
	if aO == dP {
		goto bM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dR {
		y = aO
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR + 1
	y = aO
av:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i5 = m.G24
	i6 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[119])))
	if dU != i5 {
		goto bN
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4&1 == 0 {
		goto bO
	}
	i7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	D = i7
	goto g
bP:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = iZ
	goto T
ap:
	bG = ao
	goto P
bu:
	dM = m.G5
	if aN == dM {
		f = dM
		goto T
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iX = m.G24
	if iW == iX {
		f = aN
		goto T
	}
	iY = Fn5847(m, b+104)
	a = m.M
	if 0 <= iY {
		goto bP
	}
	goto ap
bz:
	dL = 20
	goto bA
bM:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bQ
	}
	i2 = m.G17
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, dS, i3)
	a = m.M
	if i4 == 0 {
		bG = f
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dT = Fn5519(m, b3)
	a = m.M
	if dT == 0 {
		bG = f
		goto P
	}
	y = dT
	goto av
bN:
	jd = m.G23
	if dU != jd {
		goto bR
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	je = m.Env.PyFloat_FromDouble(m, base.F64_add(mZ, float64(-1)))
	a = m.M
	D = je
	goto g
bO:
	dW = b4 & 2
	dX = int32(uint32(b4) >> 3)
	if dX == 1 {
		goto bJ
	}
	if dX != 2 {
		goto bS
	}
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mO = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	ic = mN<<30 | mO
	if dW != 0 {
		goto bT
	}
	id = ic
bU:
	i8 = m.Env.PyLong_FromLongLong(m, id+-1)
	a = m.M
	D = i8
	goto g
bS:
	i9 = m.G24
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	jc = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	D = jc
	goto g
bT:
	id = 0 - ic
	goto bU
bR:
	jf = m.Env.PyNumber_Subtract(m, f, dV)
	a = m.M
	D = jf
	goto g
bC:
	aF = 0
	aG = aF
	aH = aF
	z = aF
	ab = aF
	ap = aF
	aQ = aF
bV:
	switch int32(uint32(b2)>>2)&7 + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bh+aQ<<2)))
	b5 = jj
aw:
	dY = 2862
	E = 0
	p = m.Env.PyUnicode_FromOrdinal(m, b5)
	a = m.M
	if p != 0 {
		goto bY
	}
	bi = 0
	s = E
	K = aG
	t = bi
	u = bi
	L = aH
	v = bi
	N = e
	Z = dY
	w = e
	x = bi
	O = z
	P = ab
	Q = ap
	R = k
	S = d
	goto a
bZ:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = c
	cQ = l5
	bw = p
	bx = cP
	by = g
	bz = A
	goto bD
bX:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(bh+aQ<<1))))
	b5 = ji
	goto aw
bW:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aQ))))
	b5 = jh
	goto aw
bY:
	if aH == 0 {
		goto V
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
b0:
	if aG == 0 {
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		goto W
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
W:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = m.G24
	jl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[119])))
	if d4 != jk {
		goto b1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b6&1 == 0 {
		goto b2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d5 {
		b7 = aI
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5 + 1
	b7 = aI
ax:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	jv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jw = m.G24
	if jv != jw {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		A = p
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ec + 1
	A = p
az:
	if ap == 0 {
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	jx = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[121])))
	if c != eh {
		goto b4
	}
	aR = 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jC = m.G24
	jD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[119])))
	if el != jC {
		goto b6
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b9&1 == 0 {
		goto b7
	}
	jE = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = jE
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	ca = 2865
	if j != 0 {
		goto b8
	}
	er = 0
	gV = E
	gW = er
	gX = er
	gY = ca
	goto at
aA:
	bj = 0
	s = E
	K = c
	t = bj
	u = bj
	L = p
	v = bj
	N = e
	Z = ee
	w = e
	x = bj
	O = z
	P = ab
	Q = ap
	R = k
	S = d
	goto a
m:
	if aJ == 0 {
		ee = dY
		goto aA
	}
	b7 = aJ
	goto ax
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d6 != 0 {
		goto ca
	}
	d9 = d8
cb:
	ju = m.Env.PyLong_FromLong(m, d9+1)
	a = m.M
	aJ = ju
	goto m
b1:
	jr = m.G23
	if d4 != jr {
		goto cc
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	js = m.Env.PyFloat_FromDouble(m, base.F64_add(m0, float64(1)))
	a = m.M
	aJ = js
	goto m
b2:
	d6 = b6 & 2
	d7 = int32(uint32(b6) >> 3)
	if d7 == 1 {
		goto b9
	}
	if d7 != 2 {
		goto cd
	}
	mP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ie = mP<<30 | mQ
	if d6 != 0 {
		goto ce
	}
	ig = ie
cf:
	jm = m.Env.PyLong_FromLongLong(m, ig+1)
	a = m.M
	aJ = jm
	goto m
cd:
	jn = m.G24
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+48))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	aJ = jq
	goto m
ce:
	ig = 0 - ie
	goto cf
cc:
	jt = m.Env.PyNumber_Add(m, c, aI)
	a = m.M
	aJ = jt
	goto m
ca:
	d9 = 0 - d8
	goto cb
b3:
	ed = m.Env.PyNumber_Long(m, p)
	a = m.M
	if ed != 0 {
		A = ed
		goto az
	}
	ee = 2863
	goto aA
b4:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = m.G24
	if ei != jy {
		goto cg
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = jz & 1
aB:
	aR = base.B2i32(b8 != 0)
	goto b5
cg:
	jA = m.G23
	if ei == jA {
		m1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b8 = base.F64_eq(m1, float64(0))
		goto aB
	}
	ej = 0
	jB = m.Env.PyObject_RichCompare(m, c, eh, int32(2))
	a = m.M
	ek = Fn5669(m, jB)
	a = m.M
	if ej <= ek {
		b8 = ek
		goto aB
	}
	c5 = ej
	c6 = 2864
	goto Q
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if en != 0 {
		goto ci
	}
	eq = ep
cj:
	jN = m.Env.PyLong_FromLong(m, eq+-1)
	a = m.M
	j = jN
	goto l
b6:
	jK = m.G23
	if el != jK {
		goto ck
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jL = m.Env.PyFloat_FromDouble(m, base.F64_add(m2, float64(-1)))
	a = m.M
	j = jL
	goto l
b7:
	en = b9 & 2
	eo = int32(uint32(b9) >> 3)
	if eo == 1 {
		goto ch
	}
	if eo != 2 {
		goto cl
	}
	mR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	mS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ih = mR<<30 | mS
	if en != 0 {
		goto cm
	}
	ii = ih
cn:
	jF = m.Env.PyLong_FromLongLong(m, ii+-1)
	a = m.M
	j = jF
	goto l
cl:
	jG = m.G24
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+48))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	jJ = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, d, em)
	a = m.M
	j = jJ
	goto l
cm:
	ii = 0 - ih
	goto cn
ck:
	jM = m.Env.PyNumber_Subtract(m, d, em)
	a = m.M
	j = jM
	goto l
ci:
	eq = 0 - ep
	goto cj
b8:
	jO = m.G5
	if j != jO {
		goto co
	}
	jP = m.G5
	if c != jP {
		goto aC
	}
	aq = 1
h:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aD
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eE
	if aq == eE {
		goto cp
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		g = A
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eF + 1
	g = A
aE:
	if ab == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	eI = 2866
	B = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	if B == 0 {
		a3 = eI
		goto j
	}
	j1 = m.G5
	if g == j1 {
		goto aF
	}
	j2 = m.G5
	if B == j2 {
		goto aF
	}
	ck = 1
	if g == B {
		aW = ck
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aT != cl {
		goto cq
	}
	aU = int32(uint32(aT) >> 3)
cr:
	if aU == 0 {
		aW = ck
		goto v
	}
	if aU == 1 {
		goto cs
	}
	eO = aU << 2
	eP = 8
	cn = aU
	co = g + eO + eP
	cp = B + eO + eP
ct:
	j3 = *(*int32)(unsafe.Add(a, uint32(co)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = j3 - j4
	if uint32(cn) < 2 {
		aV = cq
		goto aG
	}
	eQ = -4
	if cq == 0 {
		cn = cn + -1
		co = co + eQ
		cp = cp + eQ
		goto ct
	}
	aV = cq
aG:
	if aV == 0 {
		aW = ck
		goto v
	}
	if aT&2 != 0 {
		goto cu
	}
	eT = aV
cv:
	bl = eT
Z:
	aW = int32(uint32(bl^-1) >> 31)
v:
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	if aW == 0 {
		cP = z
		goto aI
	}
	F = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aX = 2867
	if F == 0 {
		a3 = aX
		goto j
	}
	j8 = m.G5
	if F != j8 {
		goto cw
	}
	j9 = m.G5
	if g != j9 {
		goto aa
	}
	ar = 0
i:
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ar != 0 {
		goto cx
	}
	C = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		a3 = aX
		goto j
	}
	kf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kg = m.G25
	if kf != kg {
		goto cy
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if e8 <= 1073741823 {
		goto cz
	}
	T = C
n:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	if z == fk {
		goto ab
	}
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto ab
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fn + 1
cA:
	kB = m.G5
	if c != kB {
		goto cB
	}
	aK = 2147483647
aK:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK < bp {
		goto cC
	}
	fr = bp
cD:
	if aK < 0 {
		goto cE
	}
	bq = fr
cF:
	if 0 < bq {
		goto cG
	}
	kD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[124])))
	fs = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fs < 1073741824 {
		fu = fs
		cB = cA
		goto aM
	}
	G = cA
ac:
	kF = m.G5
	if T != kF {
		H = T
		goto cH
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[125])))
	H = kH
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fy + 1
cI:
	fz = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	cD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[123])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cD, kJ)
	a = m.M
	if a0 == 0 {
		goto cJ
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	au = a0
cL:
	kN = m.G5
	if d == kN {
		goto cM
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kP = m.G24
	if kO != kP {
		goto ad
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fD) {
		goto cN
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fE) {
		goto aN
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = kQ * (1 - fE&3)
	if fF != 0 {
		goto cO
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fG {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fG + 1
	h = d
d:
	av = 2868
	if h != 0 {
		goto cP
	}
	fK = 0
	af = E
	ag = fK
	ah = fK
	ai = av
	goto b
ae:
	aq = base.B2i32(ch == 0)
	goto h
cQ:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = jX - jY
	goto ae
aO:
	eB = 0
	if eB <= cg {
		aq = cg
		goto h
	}
	c5 = eB
	c6 = ca
	goto Q
aC:
	jV = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	jW = Fn5669(m, jV)
	a = m.M
	cg = jW
	goto aO
co:
	if c == j {
		aq = 1
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = m.G23
	if es == jQ {
		jR = Fn5662(m, c, j)
		a = m.M
		cg = jR
		goto aO
	}
	jS = m.G24
	if es != jS {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bk != cb {
		goto cR
	}
	aS = int32(uint32(bk) >> 3)
cS:
	if aS == 0 {
		aq = 1
		goto h
	}
	if aS == 1 {
		goto cQ
	}
	ey = aS << 2
	ez = 8
	cc = aS
	cd = c + ey + ez
	ce = j + ey + ez
cT:
	jT = *(*int32)(unsafe.Add(a, uint32(cd)))
	jU = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = jT - jU
	if uint32(cc) < 2 {
		ch = cf
		goto ae
	}
	eA = -4
	if cf == 0 {
		cc = cc + -1
		cd = cd + eA
		ce = ce + eA
		goto cT
	}
	ch = cf
	goto ae
cR:
	et = 3
	eu = bk & et
	if eu != cb&et {
		aq = 0
		goto h
	}
	ev = 0
	ew = 3
	ex = int32(uint32(bk) >> (uint(ew) % 32))
	if base.B2i32(ex-int32(uint32(cb)>>(uint(ew)%32)) != ev)&base.B2i32(eu != 1) != 0 {
		aq = ev
		goto h
	}
	aS = ex
	goto cS
cp:
	ci = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[119])))
	cj = Fn5695(m, A, j0, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	if cj == ci {
		c5 = ci
		c6 = ca
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g = cj
	goto aE
cs:
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aV = j6 - j7
	goto aG
aF:
	eR = 0
	j5 = m.Env.PyObject_RichCompare(m, g, B, int32(5))
	a = m.M
	eS = Fn5669(m, j5)
	a = m.M
	if eR <= eS {
		aW = eS
		goto v
	}
	cr = 0
	cY = cr
	cZ = cr
	c0 = eR
	c1 = cr
	c2 = eI
	c3 = B
	c4 = z
	goto R
cq:
	eJ = 3
	cm = aT & eJ
	eK = cl & eJ
	if !(uint32(cm) <= uint32(eK)) {
		bl = -1
		goto Z
	}
	if !(uint32(eK) <= uint32(cm)) {
		bl = 1
		goto Z
	}
	eL = 3
	eM = int32(uint32(aT) >> (uint(eL) % 32))
	eN = (eM - int32(uint32(cl)>>(uint(eL)%32))) * (1 - cm)
	if eN != 0 {
		bl = eN
		goto Z
	}
	aU = eM
	goto cr
cu:
	eT = 0 - aV
	goto cv
aI:
	gC = aQ + 1
	if gC != dK {
		aG = c
		aH = p
		z = cP
		ab = g
		ap = A
		aQ = gC
		goto bV
	}
	goto bZ
cU:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = base.B2i32(kd-ke != 0)
	goto i
aa:
	ar = 1
	goto i
cw:
	ka = m.G5
	if g == ka {
		goto aa
	}
	if F == g {
		ar = 0
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bm != cs {
		goto cV
	}
	aY = int32(uint32(bm) >> 3)
cW:
	e1 = 0
	if aY == e1 {
		ar = e1
		goto i
	}
	if aY == 1 {
		goto cU
	}
	e2 = aY << 2
	e3 = 8
	ct = aY
	cu = F + e2 + e3
	cv = g + e2 + e3
cX:
	kb = *(*int32)(unsafe.Add(a, uint32(cu)))
	kc = *(*int32)(unsafe.Add(a, uint32(cv)))
	e4 = kb - kc
	if uint32(ct) < 2 {
		goto cY
	}
	e5 = -4
	if e4 == 0 {
		ct = ct + -1
		cu = cu + e5
		cv = cv + e5
		goto cX
	}
cY:
	ar = base.B2i32(e4 != 0)
	goto i
cV:
	eW = 3
	eX = bm & eW
	if eX != cs&eW {
		goto aa
	}
	eY = 1
	eZ = 3
	e0 = int32(uint32(bm) >> (uint(eZ) % 32))
	if base.B2i32(e0-int32(uint32(cs)>>(uint(eZ)%32)) != 0)&base.B2i32(eX != eY) != 0 {
		ar = eY
		goto i
	}
	aY = e0
	goto cW
aP:
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	T = fj
	goto n
cx:
	ki = m.G1
	kj = int32(*(*int8)(unsafe.Add(a, uint32(ki+461632+aR<<1)+1)))
	as = m.Env.PyUnicode_FromOrdinal(m, kj)
	a = m.M
	if as == 0 {
		a3 = aX
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kk = m.G25
	if cx != kk {
		goto cZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fc + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	at = g
c1:
	cy = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fd = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	kA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bo = Fn5688(m, b+80, 5, kz+kA+3, fd<<25>>31+int32(uint32(fd)>>2)&7)
	a = m.M
	if bo == 0 {
		goto aQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fe {
		goto aR
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ff
	if ff != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		T = bo
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fh
	if fh == 0 {
		fi = at
		fj = bo
		goto aP
	}
	T = bo
	goto n
aS:
	if 1073741823 < cw {
		T = bn
		goto n
	}
	fb = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fb
	if fb != 0 {
		T = bn
		goto n
	}
	fi = C
	fj = bn
	goto aP
cy:
	fa = m.Env.PyObject_Str(m, C)
	a = m.M
	if fa == 0 {
		a3 = aX
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = kh
	bn = fa
	goto aS
cz:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	cw = e9
	bn = C
	goto aS
aQ:
	gQ = as
	gR = 0
	gS = aX
	goto au
cZ:
	kl = m.G24
	if cx != kl {
		goto c2
	}
	km = m.G24
	kn = *(*int32)(unsafe.Add(a, uint32(km)+44))
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aZ = ko
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ == 0 {
		goto aQ
	}
	at = aZ
	goto c1
c2:
	kp = m.G23
	if cx == kp {
		kq = m.G23
		kr = *(*int32)(unsafe.Add(a, uint32(kq)+44))
		ks = m.T0[kr].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aZ = ks
		goto aT
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[124])))
	kv = m.Env.PyObject_Format(m, g, ku)
	a = m.M
	aZ = kv
	goto aT
cB:
	fo = Fn5648(m, c)
	a = m.M
	if fo != -1 {
		aK = fo
		goto aK
	}
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC != 0 {
		cz = 0
		cS = E
		cT = cz
		cU = cz
		cV = cz
		cW = 2868
		cX = c
		goto S
	}
	aK = -1
	goto aK
aU:
	gA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gA {
		goto aV
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gB
	if gB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	cP = T
	goto aI
aW:
	cO = 0
	cS = E
	cT = cO
	cU = gy
	cV = cO
	cW = gz
	cX = cO
	goto S
c3:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cC&32 == 0 {
		goto c4
	}
	if cC&64 != 0 {
		goto c5
	}
	fv = 28
c6:
	fw = e + fv
c7:
	fx = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(cC)>>2)&7, fw, bq)
	a = m.M
	if fx != 0 {
		G = fx
		goto ac
	}
	gy = 0
	gz = 2868
	goto aW
aM:
	*(*int32)(unsafe.Add(a, uint32(cB))) = fu + 1
	G = cB
	goto ac
cG:
	if bq != bp {
		goto c3
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ft {
		G = e
		goto ac
	}
	fu = ft
	cB = e
	goto aM
cC:
	fr = aK
	goto cD
cE:
	bq = bp + aK
	goto cF
c4:
	kE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fw = kE
	goto c7
c5:
	fv = 20
	goto c6
cJ:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto aX
	}
	kK = m.G17
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fB, kL)
	a = m.M
	if kM != 0 {
		goto c8
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	af = br
	ag = br
	ah = br
	ai = 2868
	goto b
aX:
	cE = Fn5519(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	if cE != 0 {
		au = cE
		goto cL
	}
	fC = 0
	af = E
	ag = fC
	ah = fC
	ai = 2868
	goto b
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cM:
	kX = m.G5
	kY = m.Env.PyNumber_Subtract(m, kX, c)
	a = m.M
	h = kY
	goto d
ad:
	kW = Fn5848(m, d, c)
	a = m.M
	h = kW
	goto d
aN:
	kU = m.G24
	fI = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if fI == 0 {
		goto ad
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if fJ == 0 {
		goto ad
	}
	kV = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	h = kV
	goto d
cN:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kT&1 == 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fH {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fH + 1
	h = d
	goto d
cO:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kS = m.Env.PyLong_FromSsize_t(m, kR*(1-fD&3)-fF)
	a = m.M
	h = kS
	goto d
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kZ = m.G24
	k0 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[119])))
	if fL != kZ {
		goto c9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF&1 == 0 {
		goto da
	}
	k1 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	U = k1
o:
	if U == 0 {
		a2 = h
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fR {
		goto aY
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fS
	if fS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	lb = m.G5
	if d == lb {
		goto db
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ld = m.G24
	if lc != ld {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fT) {
		goto dc
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fU) {
		goto aZ
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = le * (1 - fU&3)
	if fV != 0 {
		goto dd
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		i = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
	i = d
e:
	if i != 0 {
		goto de
	}
	f8 = 0
df:
	af = U
	ag = 0
	ah = f8
	ai = av
	goto b
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fN != 0 {
		goto dh
	}
	fQ = fP
di:
	la = m.Env.PyLong_FromLong(m, fQ+-1)
	a = m.M
	U = la
	goto o
c9:
	k7 = m.G23
	if fL != k7 {
		goto dj
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	k8 = m.Env.PyFloat_FromDouble(m, base.F64_add(m3, float64(-1)))
	a = m.M
	U = k8
	goto o
da:
	fN = cF & 2
	fO = int32(uint32(cF) >> 3)
	if fO == 1 {
		goto dg
	}
	if fO != 2 {
		goto dk
	}
	mT = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	mU = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ij = mT<<30 | mU
	if fN != 0 {
		goto dl
	}
	ik = ij
dm:
	k2 = m.Env.PyLong_FromLongLong(m, ik+-1)
	a = m.M
	U = k2
	goto o
dk:
	k3 = m.G24
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+48))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	k6 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, h, fM)
	a = m.M
	U = k6
	goto o
dl:
	ik = 0 - ij
	goto dm
dj:
	k9 = m.Env.PyNumber_Subtract(m, h, fM)
	a = m.M
	U = k9
	goto o
dh:
	fQ = 0 - fP
	goto di
db:
	ll = m.G5
	lm = m.Env.PyNumber_Subtract(m, ll, c)
	a = m.M
	i = lm
	goto e
af:
	lk = Fn5848(m, d, c)
	a = m.M
	i = lk
	goto e
aZ:
	li = m.G24
	fY = *(*int32)(unsafe.Add(a, uint32(li)+48))
	if fY == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if fZ == 0 {
		goto af
	}
	lj = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = lj
	goto e
dc:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if lh&1 == 0 {
		goto aZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		i = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
	i = d
	goto e
dd:
	lf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lg = m.Env.PyLong_FromSsize_t(m, lf*(1-fT&3)-fV)
	a = m.M
	i = lg
	goto e
dn:
	lz = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[129])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f9 {
		ga = cH
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f9 + 1
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[129])))
	ga = lB
do:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ga
	lC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lC)+64))
	if gb == 0 {
		goto dp
	}
	lD = m.G1
	lE = m.Env.Py_EnterRecursiveCall(m, lD+8445)
	a = m.M
	if lE != 0 {
		a2 = n
		goto k
	}
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, au, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gc != 0 {
		o = gc
		goto a0
	}
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		a2 = n
		goto k
	}
	lG = m.G1
	lH = m.G18
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	m.Env.PyErr_SetString(m, lI, lG+40250)
	a = m.M
	a2 = n
	goto k
de:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G24
	lo = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[119])))
	if f0 != ln {
		goto dq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cG&1 == 0 {
		goto dr
	}
	lp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ac = lp
p:
	if ac != 0 {
		goto ds
	}
	af = U
	ag = i
	ah = 0
	ai = av
	goto b
dt:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f2 != 0 {
		goto du
	}
	f5 = f4
dv:
	ly = m.Env.PyLong_FromLong(m, f5+-1)
	a = m.M
	ac = ly
	goto p
dq:
	lv = m.G23
	if f0 != lv {
		goto dw
	}
	m4 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	lw = m.Env.PyFloat_FromDouble(m, base.F64_add(m4, float64(-1)))
	a = m.M
	ac = lw
	goto p
dr:
	f2 = cG & 2
	f3 = int32(uint32(cG) >> 3)
	if f3 == 1 {
		goto dt
	}
	if f3 != 2 {
		goto dx
	}
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	mW = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	il = mV<<30 | mW
	if f2 != 0 {
		goto dy
	}
	im = il
dz:
	lq = m.Env.PyLong_FromLongLong(m, im+-1)
	a = m.M
	ac = lq
	goto p
dx:
	lr = m.G24
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+48))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	lu = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, i, f1)
	a = m.M
	ac = lu
	goto p
dy:
	im = 0 - il
	goto dz
dw:
	lx = m.Env.PyNumber_Subtract(m, i, f1)
	a = m.M
	ac = lx
	goto p
du:
	f5 = 0 - f4
	goto dv
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	n = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if n != 0 {
		goto dn
	}
	f8 = ac
	goto df
a0:
	gf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lJ = m.G25
	if cI != lJ {
		goto dA
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if gj <= 1073741823 {
		goto dB
	}
	I = o
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	gm = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	gn = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	lW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = 25
	cL = 31
	cM = 2
	cN = 7
	gp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	V = Fn5688(m, b+68, 3, lW+lX+lY, gn<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gn)>>(uint(cM)%32))&cN|(gm<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gm)>>(uint(cM)%32))&cN)|(gp<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gp)>>(uint(cM)%32))&cN))
	a = m.M
	if V == 0 {
		a2 = I
		goto k
	}
	gq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gq {
		goto a4
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gr
	if gr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	gs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gs {
		goto a5
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gt
	if gt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	gu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gu {
		goto a6
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gv
	if gv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gw <= bu {
		goto a7
	}
	if bu <= gw>>1 {
		goto a7
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gx + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bu + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bu<<2))) = V
	goto aU
dp:
	gd = m.Env.PyObject_Call(m, au, n, int32(0))
	a = m.M
	if gd != 0 {
		o = gd
		goto a0
	}
	ge = 0
	af = ge
	ag = n
	ah = ge
	ai = av
	goto b
a8:
	if 1073741823 < cJ {
		I = bt
		goto ag
	}
	gl = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gl
	if gl != 0 {
		I = bt
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	I = bt
	goto ag
dA:
	lK = m.G24
	if cI != lK {
		goto dD
	}
	lL = m.G24
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+44))
	lN = m.T0[lM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bs = lN
a9:
	if bs != 0 {
		goto dE
	}
	af = E
	ag = 0
	ah = o
	ai = av
	goto b
dB:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gk
	bt = o
	cJ = gk
	goto a8
dD:
	lO = m.G23
	if cI == lO {
		lP = m.G23
		lQ = *(*int32)(unsafe.Add(a, uint32(lP)+44))
		lR = m.T0[lQ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bs = lR
		goto a9
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[124])))
	lU = m.Env.PyObject_Format(m, o, lT)
	a = m.M
	bs = lU
	goto a9
dE:
	lV = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = bs
	cJ = lV
	goto a8
a7:
	l4 = m.Env.PyList_Append(m, k, V)
	a = m.M
	if l4 != -1 {
		goto aU
	}
	gy = V
	gz = av
	goto aW
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = a1
	bK = bv
	bL = b
	bM = bw
	bN = e
	bO = bx
	bP = by
	bQ = bz
	bR = k
	bS = d
	goto am
bE:
	l7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l7)))
	gH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gH {
		a1 = bA
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gH + 1
	a1 = bA
	goto q
dF:
	gL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gL {
		a1 = bB
		goto q
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gM
	if gM != 0 {
		a1 = bB
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	a1 = bB
	goto q
bF:
	gI = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	mc = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bB = Fn5688(m, b+68, 3, mc+4, gJ<<25>>31+int32(uint32(gJ)>>2)&7)
	a = m.M
	if bB != 0 {
		goto dF
	}
	gK = ae
	goto bG
bK:
	gO = 0 - gN
	goto bL
bI:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	me = m.G24
	mf = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[119])))
	if g0 != me {
		goto dG
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c7&1 == 0 {
		goto dH
	}
	mg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = mg
r:
	if J == 0 {
		W = D
		X = f
		Y = y
		goto c
	}
	mq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mr = m.G22
	if mq == mr {
		goto dI
	}
	a4 = y
	aL = 0
	ha = -2147483645
	hb = b + 80 | 4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = Fn5509(m, a4, hb, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mu
	if aL == 0 {
		goto ah
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hc {
		goto ah
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hd
	if hd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	he = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < he {
		goto ba
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hf
	if hf != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hg {
		goto bb
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hh
	if hh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bb:
	hi = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	hk = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q != 0 {
		goto dK
	}
	W = hk
	X = f
	Y = 0
	goto c
dL:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g2 != 0 {
		goto dM
	}
	g5 = g4
dN:
	mp = m.Env.PyLong_FromLong(m, g5+-1)
	a = m.M
	J = mp
	goto r
dG:
	mm = m.G23
	if g0 != mm {
		goto dO
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	mn = m.Env.PyFloat_FromDouble(m, base.F64_add(m5, float64(-1)))
	a = m.M
	J = mn
	goto r
dH:
	g2 = c7 & 2
	g3 = int32(uint32(c7) >> 3)
	if g3 == 1 {
		goto dL
	}
	if g3 != 2 {
		goto dP
	}
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mY = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	in = mX<<30 | mY
	if g2 != 0 {
		goto dQ
	}
	io = in
dR:
	mh = m.Env.PyLong_FromLongLong(m, io+-1)
	a = m.M
	J = mh
	goto r
dP:
	mi = m.G24
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+48))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	ml = m.T0[mk].(func(*base.Module, int32, int32) int32)(m, f, g1)
	a = m.M
	J = ml
	goto r
dQ:
	io = 0 - in
	goto dR
dO:
	mo = m.Env.PyNumber_Subtract(m, f, g1)
	a = m.M
	J = mo
	goto r
dM:
	g5 = 0 - g4
	goto dN
dI:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < g6 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = g6 + 1
dS:
	g7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < g7 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = g7 + 1
dT:
	g8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g8 {
		goto bd
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g9
	if g9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	a4 = c8
	aL = c9
	ha = 4
	hb = b + 80
	goto dJ
dK:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mv = m.G25
	if da != mv {
		goto dU
	}
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if hl <= 1073741823 {
		goto dV
	}
	aj = q
ai:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[132])))
	aw = m.Env.PyUnicode_Concat(m, mJ, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if aw == dc {
		W = dc
		X = f
		Y = aj
		goto c
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
be:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mK = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if mK <= dd {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dd + 1
	mL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(mL+dd<<2))) = aw
	bF = 0
aj:
	if bF == 0 {
		ao = f
		goto bt
	}
	goto bH
bf:
	if 1073741823 < db {
		aj = bE
		goto ai
	}
	hn = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		aj = bE
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aj = bE
	goto ai
dU:
	mw = m.G24
	if da != mw {
		goto dX
	}
	mx = m.G24
	my = *(*int32)(unsafe.Add(a, uint32(mx)+44))
	mz = m.T0[my].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bD = mz
bg:
	if bD != 0 {
		goto dY
	}
	W = hk
	X = f
	Y = 0
	goto c
dV:
	hm = hl + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hm
	db = hm
	bE = q
	goto bf
dX:
	mA = m.G23
	if da == mA {
		mB = m.G23
		mC = *(*int32)(unsafe.Add(a, uint32(mB)+44))
		mD = m.T0[mC].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		bD = mD
		goto bg
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[124])))
	mG = m.Env.PyObject_Format(m, q, mF)
	a = m.M
	bD = mG
	goto bg
dY:
	mH = *(*int32)(unsafe.Add(a, uint32(q)))
	db = mH
	bE = bD
	goto bf
dW:
	de = m.Env.PyList_Append(m, a5, aw)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hq {
		bF = de
		goto aj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hr
	if hr != 0 {
		bF = de
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bF = de
	goto aj
}
