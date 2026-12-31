//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p60"
	"unsafe"
)

func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, hn, b, ho, bI, bJ, cM, bK, hp, hq, S, a0, hr, hs, ht, a1 int32
	var cN, d, cO, cP, hu, bL, hv, aw, cQ, a2, hw, hx, hy, cR, cS, cT int32
	var hz, hA, hB, cU, x, hC, hD, bM, bN, cV, cW, cX, cY, cZ, ax, Z int32
	var c0, c1, c, c2, c3, c4, c5, hE, hF, hG, c6, hH, c7, c8, c9, da int32
	var hI, db, hJ, dc, hK, hL, r, dd, hM, bO, hN, ay, de, df, hO, hP int32
	var hQ, dg, y, hR, dh, hS, di, hT, hU, z, bP, a3, dj, dk, hV, hW int32
	var bQ, bR, dl, dm, dn, do, dp, az, aa, dq, hX, hY, v, dr, ds, dt int32
	var du, hZ, h0, dv, a4, dw, h1, dx, h2, h3, h4, dy, a5, dz, dA, dB int32
	var dC, dD, dE, dF, a6, dG, dH, dI, h5, dJ, h6, h7, dK, dL, h8, dM int32
	var h9, ia, bS, T, dN, ib, bT, ic, aA, dO, dP, id, ie, ig, ih, ii int32
	var dQ, U, dR, dS, ij, dT, dU, dV, dW, ik, dX, il, bU, im, aB, dY int32
	var dZ, in, io, ip, iq, ir, d0, A, is, it, bV, bW, d1, d2, d3, d4 int32
	var aC, d5, ab, d6, n, d7, d8, d9, ea, iu, eb, ec, iv, iw, ed, ee int32
	var a7, ef, ix, eg, bX, eh, ei, aD, iy, iz, iA, iB, ej, iC, bY, ek int32
	var iD, el, em, iE, iF, iG, iH, a8, en, bZ, eo, ep, eq, b0, aE, aF int32
	var er, es, iI, s, et, eu, ev, iJ, b1, F, aG, ew, iK, iL, iM, ex int32
	var ey, ez, eA, eB, o, f, iN, eC, iO, eD, iP, eE, eF, iQ, iR, iS int32
	var iT, eG, eH, iU, eI, iV, eJ, iW, iX, B, b2, b3, iY, iZ, G, i0 int32
	var eK, i1, eL, i2, i3, C, eM, eN, i4, i5, b4, b5, eO, eP, eQ, eR int32
	var eS, aH, b6, eT, i6, i7, ac, eU, eV, b7, i8, b8, b9, ca, cb, cc int32
	var cd, eW, eX, eY, eZ, e0, e1, i9, a9, e2, e3, aI, q, ja, e4, jb int32
	var jc, jd, je, aJ, ce, e5, e6, jf, e7, jg, jh, ji, jj, jk, e8, jl int32
	var e9, jm, aK, fa, fb, jn, fc, fd, ba, fe, ff, jo, bb, fg, fh, aL int32
	var fi, fj, fk, fl, jp, cf, fm, jq, fn, fo, jr, js, jt, ju, fp, fq int32
	var fr, g, u, fs, jv, cg, jw, aM, ft, fu, jx, jy, jz, fv, D, jA int32
	var jB, ch, ci, fw, fx, fy, fz, fA, aN, ad, fB, p, fC, fD, fE, fF int32
	var fG, jC, jD, fH, fI, bc, fJ, jE, fK, cj, fL, fM, aO, jF, jG, jH int32
	var jI, ck, fN, fO, fP, jJ, jK, jL, bd, fQ, cl, fR, cm, fS, fT, aP int32
	var aQ, fU, fV, t, fW, fX, jM, cn, V, aR, fY, jN, jO, fZ, f0, f1 int32
	var f2, f3, f4, h, e, f5, f6, jP, f7, jQ, f8, jR, jS, W, f9, ga int32
	var gb, jT, jU, gc, jV, jW, be, gd, ge, gf, gg, jX, gh, jY, gi, jZ int32
	var j0, w, co, cp, j1, j2, H, j3, gj, j4, gk, j5, j6, E, gl, gm int32
	var j7, j8, cq, cr, gn, gp, gq, gr, gs, cs, aS, gt, j9, ka, ae, gu int32
	var gv, kb, gw, gx, gy, gz, gA, bf, gB, gC, kc, X, gD, kd, gE, gF int32
	var gG, ke, kf, kg, kh, ki, gH, kj, kk, kl, gI, gJ, gK, gL, km, kn int32
	var gM, bg, gN, ko, kp, kq, kr, bh, gO, gP, bi, gQ, gR, aT, ct, cu int32
	var cv, gS, gT, gU, ks, gV, gW, kt, ku, kv, bj, bk, bl, bm, bn, gX int32
	var gY, cw, I, J, K, L, N, O, gZ, bo, bp, bq, br, bs, bt, bu int32
	var bv, cx, bw, cy, cz, cA, cB, cC, cD, cE, g0, g1, bx, by, bz, bA int32
	var bB, bC, bD, bE, g2, g3, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, g4, g5, aU, P, aV, aW, aX, aY, g6, g7, cF, cG int32
	var cH, cI, at, g8, g9, ha, cJ, cK, i, j, k, l, hb, au, av, Q int32
	var R, hc, hd, he, hf, hg, hh, bF, bG, hi, hj, Y, bH, hk, hl, hm int32
	var aZ int32
	var kw int64
	_, _, _, _, _, _, _, _, _ = ht, hy, iB, iG, jt, jI, jL, ki, kv
	cL = 0
	hn = m.G0
	b = hn - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	ho = m.G1
	kw = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kw
	if l3 == cL {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bI < 0 {
		goto c
	}
	if bI == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 7985
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 107136
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, a2+106516, b+112)
	a = m.M
c:
	hm = m.G1
	Fn780(m, hm+7958, 1938, hm+2244)
	a = m.M
	aZ = 0
g:
	m.G0 = b + 176
	return aZ
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		aZ = Y
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hk {
		aZ = Y
		goto g
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hl
	if hl != 0 {
		aZ = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	aZ = Y
	goto g
L:
	hi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hi {
		Y = bF
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hj
	if hj != 0 {
		Y = bF
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	Y = bF
	goto h
d:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hc {
		goto M
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	if hd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if R == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if av == 0 {
		Y = au
		goto h
	}
	bF = au
	bG = av
	goto L
a:
	hb = m.G1
	Fn780(m, hb+7958, i, hb+2244)
	a = m.M
	au = 0
	av = j
	Q = k
	R = l
	goto d
v:
	i = cJ
	j = d
	k = cK
	l = 0
	goto a
N:
	if da != 0 {
		goto a3
	}
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[3])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dc == 0 {
		goto a4
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	r = hK
a5:
	if r != 0 {
		goto a6
	}
	cJ = 1945
	cK = 0
	goto v
w:
	c9 = m.G1
	Fn780(m, c9+7958, 1943, c9+2244)
	a = m.M
	bF = 0
	bG = d
	goto L
x:
	hC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hD = m.G32
	if hC == hD {
		goto a7
	}
	cZ = b + 172
	ax = x
	Z = 0
	c0 = -2147483648
a8:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	c = Fn772(m, ax, cZ, c0)
	a = m.M
	if Z == c1 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
O:
	if c == 0 {
		goto w
	}
	hE = m.G5
	hF = m.G14
	hG = m.G26
	c6 = base.B2i32(d == hG) | (base.B2i32(d == hF) | base.B2i32(d == hE))
	if c6 != 1 {
		goto a9
	}
	hH = m.G26
	da = base.B2i32(d == hH)
	goto N
ba:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bb
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cT, hA)
	a = m.M
	if hB == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cU = Fn783(m, bL)
	a = m.M
	if cU == 0 {
		goto w
	}
	x = cU
	goto x
bc:
	if S == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
z:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bd:
	cP = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[2])))
	hv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bL, hv)
	a = m.M
	if aw == 0 {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cQ {
		x = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ + 1
	x = aw
	goto x
J:
	if l2 != 1 {
		goto a2
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	d = a1
	goto z
K:
	bK = 0
	hp = m.G1
	hq = Fn927(m, l3, l1+l2<<2, b+168, bK, b+164, l2, bI, hp+7985, bK)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hq < bK {
		goto bc
	}
	if l2 != 0 {
		d = S
		goto z
	}
	if S != 0 {
		d = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0 + 7985
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0 + 107136
	hr = m.G16
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, a0+106516, b+144)
	a = m.M
	goto c
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cM + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	goto K
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cW + 1
bh:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	cZ = b + 168
	ax = bM
	Z = bN
	c0 = 1
	goto a8
a9:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c7 <= c8 {
		da = c8
		goto N
	}
	cJ = 1944
	cK = c7
	goto v
A:
	if at == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	ha = m.G1
	Fn780(m, ha+7958, cI, ha+2244)
	a = m.M
	au = 0
	av = cF
	Q = cG
	R = cH
	goto d
e:
	if P == 0 {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto C
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cF = aW
	cG = aX
	cH = aU
	cI = aV
	at = aY
	goto A
i:
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aU = an
	P = ao
	aV = ap
	aW = aq
	aX = ar
	aY = as
	goto e
f:
	if af == 0 {
		aU = ag
		P = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		goto e
	}
	am = af
	an = ag
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	goto i
Q:
	g2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g2 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g3
	if g3 != 0 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bx
	ag = by
	ah = bz
	ai = bA
	aj = bB
	ak = bC
	al = bE
	goto f
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g0 {
		goto S
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g1
	if g1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	if cD == 0 {
		af = cx
		ag = cy
		ah = cz
		ai = cA
		aj = cB
		ak = cC
		al = cE
		goto f
	}
	bx = cx
	by = cy
	bz = cz
	bA = cA
	bB = cB
	bC = cC
	bD = cD
	bE = cE
	goto Q
j:
	cx = bo
	bw = bp
	cy = bq
	cz = br
	cA = bs
	cB = bt
	cC = bu
	cD = bv
	cE = 0
	goto R
b:
	gZ = 0
	bo = gZ
	bp = I
	bq = J
	br = gZ
	bs = K
	bt = L
	bu = N
	bv = O
	goto j
T:
	cw = 0
	I = r
	J = cw
	K = gY
	L = d
	N = cw
	O = cw
	goto b
U:
	gY = 1945
	goto T
D:
	i = 1962
	j = u
	k = 0
	l = g
	goto a
k:
	gX = 0
	am = bj
	an = bk
	ao = gX
	ap = bl
	aq = bm
	ar = bn
	as = gX
	goto i
V:
	fs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[4])))
	jw = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cg, jw)
	a = m.M
	if aM == 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ft {
		D = aM
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft + 1
	D = aM
W:
	jA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jB = m.G32
	if jA == jB {
		goto bj
	}
	fA = b + 172
	aN = D
	ad = 0
	fB = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	p = Fn772(m, aN, fA, fB)
	a = m.M
	if ad == 0 {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	if p == 0 {
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jC = m.G13
	if fG == jC {
		goto bl
	}
	jD = m.G11
	if fG != jD {
		goto bm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fH != 2 {
		aO = fH
		goto Y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fJ {
		fK = fI
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fJ + 1
	jE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fK = jE
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if fL <= 1073741823 {
		cm = cj
		fS = fL
		fT = bc
		goto Z
	}
	aP = cj
	aQ = bc
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		h = aP
		e = aQ
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV == 0 {
		f2 = p
		f3 = aP
		f4 = aQ
		goto ab
	}
	h = aP
	e = aQ
l:
	f5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	jP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[5])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if f8 == 0 {
		goto bo
	}
	jR = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	W = jR
bp:
	if W != 0 {
		goto bq
	}
	i = 1963
	j = h
	k = e
	l = g
	goto a
ad:
	g = fr
	u = d
	goto V
ae:
	bj = T
	bk = fq
	bl = 1949
	bm = d
	bn = 0
	goto k
af:
	i = 1950
	j = d
	k = 0
	l = fp
	goto a
ag:
	fk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	jp = m.G5
	cf = 0
	fm = 1950
	jq = Fn1035(m)
	a = m.M
	if jq == cf {
		goto br
	}
	cF = d
	cG = cf
	cH = jp
	cI = fm
	at = F
	goto A
ai:
	I = B
	J = o
	K = b2
	L = f
	N = fi
	O = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = f
	au = aL
	av = f
	Q = 0
	R = o
	goto d
bs:
	aI = 0
	q = Fn948(m, f, aI, aI)
	a = m.M
	if q != 0 {
		goto bt
	}
	i = 1959
	j = f
	k = aI
	l = o
	goto a
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eZ {
		goto ak
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e0
	if e0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	e1 = 0
	i9 = Fn1026(m, c, o)
	a = m.M
	if i9 != -1 {
		goto bv
	}
	i = 1957
	j = f
	k = e1
	l = o
	goto a
F:
	eW = 0
	bo = b8
	bp = b9
	bq = ca
	br = eW
	bs = cb
	bt = cc
	bu = cd
	bv = eW
	goto j
a3:
	h5 = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < dJ {
		goto bw
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = dJ + 1
bw:
	if c6 == 0 {
		goto bx
	}
	h7 = m.G26
	dM = base.B2i32(d == h7)
by:
	h9 = m.G5
	if dM == 0 {
		fr = h9
		goto ad
	}
	ia = m.G5
	bS = 0
	T = Fn948(m, d, bS, bS)
	a = m.M
	if T != 0 {
		goto bz
	}
	i = 1949
	j = d
	k = bS
	l = ia
	goto a
a4:
	hL = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	r = hL
	goto a5
a6:
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[6])))
	hN = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bO, hN)
	a = m.M
	if ay == 0 {
		goto bA
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		y = ay
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = de + 1
	y = ay
al:
	hR = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[7])))
	hS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if di == 0 {
		goto bB
	}
	hT = m.T0[di].(func(*base.Module, int32, int32) int32)(m, y, dh)
	a = m.M
	z = hT
bC:
	bP = 1945
	if z != 0 {
		goto bD
	}
	a3 = 0
	bo = a3
	bp = r
	bq = a3
	br = y
	bs = bP
	bt = d
	bu = a3
	bv = a3
	goto j
bA:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bE
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, df, hP)
	a = m.M
	if hQ == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dg = Fn783(m, bO)
	a = m.M
	if dg == 0 {
		goto U
	}
	y = dg
	goto al
bB:
	hU = m.Env.PyObject_GetAttr(m, y, dh)
	a = m.M
	z = hU
	goto bC
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G32
	if hV == hW {
		goto bF
	}
	dp = b + 172
	az = z
	aa = 0
	dq = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	v = Fn772(m, az, dp, dq)
	a = m.M
	if aa == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if v == 0 {
		gY = bP
		goto T
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G11
	if hZ != h0 {
		goto bH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dv <= a4 {
		goto ao
	}
	if a4 <= dv>>1 {
		goto ao
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(h1+a4<<2))) = v
n:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bJ
	}
	cJ = 1947
	cK = 0
	goto v
bF:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dm + 1
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dp = b + 168
	az = bQ
	aa = bR
	dq = 2
	goto bG
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
as:
	b8 = v
	b9 = r
	ca = dz
	cb = bP
	cc = d
	cd = 0
	goto F
bH:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	dy = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, h4, b+168, int32(-2147483646), dy)
	a = m.M
	if a5 != 0 {
		goto bM
	}
	dz = dy
	goto as
ao:
	dx = 0
	h2 = m.Env.PyList_Append(m, r, v)
	a = m.M
	if h2 < dx {
		dz = dx
		goto as
	}
	goto n
bJ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = c
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = d
	dI = 0
	au = a6
	av = d
	Q = dI
	R = dI
	goto d
bx:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	h8 = m.G5
	if dK <= dL {
		dM = dL
		goto by
	}
	i = 1949
	j = d
	k = dK
	l = h8
	goto a
bz:
	dN = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[10])))
	ic = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bT, ic)
	a = m.M
	if aA == 0 {
		goto bP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		U = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
	U = aA
at:
	dR = 0
	dS = m.Env.PySequence_Contains(m, U, T)
	a = m.M
	ij = m.G5
	if dR <= dS {
		goto bQ
	}
	b8 = T
	b9 = U
	ca = ij
	cb = 1949
	cc = d
	cd = dR
	goto F
bP:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bR
	}
	id = m.G20
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.G5
	ih = m.Env.PyErr_GivenExceptionMatches(m, dP, ie)
	a = m.M
	if ih == 0 {
		fq = ig
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	ii = m.G5
	dQ = Fn783(m, bT)
	a = m.M
	if dQ == 0 {
		fq = ii
		goto ae
	}
	U = dQ
	goto at
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	ik = m.G5
	if dS != 1 {
		fr = ik
		goto ad
	}
	dX = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[11])))
	im = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, il, bU, im)
	a = m.M
	if aB == 0 {
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		A = aB
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dY + 1
	A = aB
aw:
	is = *(*int32)(unsafe.Add(a, uint32(A)+4))
	it = m.G32
	if is == it {
		goto bT
	}
	aC = A
	d5 = b + 172
	ab = 0
	d6 = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	n = Fn772(m, aC, d5, d6)
	a = m.M
	if ab == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto H
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	if d8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	iu = m.G5
	eb = 0
	if n != 0 {
		goto bV
	}
	i = 1950
	j = d
	k = eb
	l = iu
	goto a
bS:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	in = m.G20
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.G5
	iq = m.Env.PyErr_GivenExceptionMatches(m, dZ, io)
	a = m.M
	if iq == 0 {
		fp = ip
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ir = m.G5
	d0 = Fn783(m, bU)
	a = m.M
	if d0 == 0 {
		fp = ir
		goto af
	}
	A = d0
	goto aw
bT:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	aC = bV
	d5 = b + 168
	ab = bW
	d6 = 2
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iv = m.G13
	if ec == iv {
		goto bZ
	}
	iw = m.G11
	if ec != iw {
		goto b0
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ed != 2 {
		aD = ed
		goto az
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ef {
		eg = ee
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ef + 1
	ix = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eg = ix
b1:
	bX = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eh <= 1073741823 {
		ep = eh
		eq = a7
		b0 = bX
		goto aA
	}
	aE = a7
	aF = bX
aB:
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		o = aE
		f = aF
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es == 0 {
		ez = n
		eA = aE
		eB = aF
		goto aC
	}
	o = aE
	f = aF
o:
	iN = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < eC {
		goto aD
	}
	iO = m.G5
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = eD
	if eD != 0 {
		goto aD
	}
	iP = m.G5
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	iQ = m.G26
	if f == iQ {
		goto aF
	}
	iR = m.G14
	if f == iR {
		goto aF
	}
	iS = m.G5
	if f != iS {
		goto b2
	}
aF:
	iT = m.G26
	eH = base.B2i32(f == iT)
b3:
	if eH != 0 {
		goto bs
	}
	iU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[3])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eJ == 0 {
		goto b4
	}
	iW = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	B = iW
b5:
	if B != 0 {
		goto b6
	}
	i = 1955
	j = f
	k = eb
	l = o
	goto a
aC:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	o = eA
	f = eB
	goto o
b0:
	iI = m.G5
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto b7
	}
	et = 0
	I = n
	J = iI
	K = 1950
	L = d
	N = et
	O = et
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ep + 1
	aE = eq
	aF = b0
	goto aB
b8:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = en + 1
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= eo {
		aE = a8
		aF = bZ
		goto aB
	}
	ep = eo
	eq = a8
	b0 = bZ
	goto aA
az:
	if aD < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iy = m.G1
	iz = m.G34
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+106600, b+64)
	a = m.M
	ej = 0
	iC = m.G5
	I = n
	J = iC
	K = 1950
	L = d
	N = ej
	O = ej
	goto b
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ei == 2 {
		goto b8
	}
	aD = ei
	goto az
ca:
	bY = 0
	ek = 1950
	iD = m.G5
	if !(bY <= aD) {
		I = n
		J = iD
		K = ek
		L = d
		N = bY
		O = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	el = m.G1
	if aD == 1 {
		goto cb
	}
	em = 29060
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el + em
	iE = m.G34
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, el+55638, b+80)
	a = m.M
	iH = m.G5
	I = n
	J = iH
	K = ek
	L = d
	N = bY
	O = 0
	goto b
cb:
	em = 107136
	goto cc
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	F = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if F == 0 {
		fj = 0
		goto ag
	}
	aG = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG == 0 {
		fj = 1
		goto ag
	}
	ew = 0
	iK = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn1038(m, iK, 2)
	a = m.M
	iM = m.G5
	if !(ew <= iL) {
		bx = aG
		by = iM
		bz = ew
		bA = 1950
		bB = d
		bC = 0
		bD = s
		bE = F
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		o = F
		f = aG
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		o = F
		f = aG
		goto o
	}
	ez = s
	eA = F
	eB = aG
	goto aC
b2:
	eG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eG {
		eH = eG
		goto b3
	}
	i = 1951
	j = f
	k = 0
	l = o
	goto a
b4:
	iX = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	B = iX
	goto b5
b6:
	b2 = 1955
	b3 = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[6])))
	G = Fn769(m, iZ)
	a = m.M
	if G == b3 {
		fi = b3
		goto ai
	}
	i0 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[7])))
	i1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eL == 0 {
		goto cd
	}
	i2 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, G, eK)
	a = m.M
	C = i2
ce:
	if C == 0 {
		I = B
		J = o
		K = b2
		L = f
		N = b3
		O = G
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G32
	if i4 == i5 {
		goto cf
	}
	eS = b + 172
	aH = C
	b6 = 0
	eT = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i7
	ac = Fn772(m, aH, eS, eT)
	a = m.M
	Fn746(m, b6)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	b7 = 0
	if ac == b7 {
		fi = b7
		goto ai
	}
	i8 = Fn1026(m, B, ac)
	a = m.M
	if i8 != -1 {
		goto bu
	}
	b8 = ac
	b9 = B
	ca = o
	cb = b2
	cc = f
	cd = b7
	goto F
cd:
	i3 = m.Env.PyObject_GetAttr(m, G, eK)
	a = m.M
	C = i3
	goto ce
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eP + 1
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto aJ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	eS = b + 168
	aH = b4
	b6 = b5
	eT = 2
	goto cg
bv:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 == 0 {
		i = 1958
		j = f
		k = e1
		l = o
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		aL = a9
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e3 + 1
	aL = a9
	goto m
bt:
	ja = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[13])))
	if q != e4 {
		goto ck
	}
	ba = 1
I:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	if ba == 0 {
		g = o
		u = f
		goto V
	}
	jo = Fn1026(m, c, o)
	a = m.M
	if jo != -1 {
		goto cl
	}
	i = 1960
	j = f
	k = aI
	l = o
	goto a
ck:
	jb = m.G5
	if q == jb {
		ba = 0
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jd = m.G33
	if jc != jd {
		goto cm
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if je != 1 {
		goto cn
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ce = aJ & 32
	e5 = int32(uint32(aJ)>>2) & 7
	if e5 == 1 {
		goto co
	}
	if e5 != 2 {
		goto cp
	}
	if ce == 0 {
		goto cq
	}
	if aJ&64 != 0 {
		goto cr
	}
	e6 = 28
cs:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(q+e6))))
	aK = jf
p:
	if aK == 59 {
		fa = 2
		goto ct
	}
cn:
	fa = 3
ct:
	ba = base.B2i32(2 == fa)
	goto I
cm:
	fb = 0
	jn = m.Env.PyObject_RichCompare(m, q, e4, int32(2))
	a = m.M
	fc = Fn963(m, jn)
	a = m.M
	if fb <= fc {
		ba = fc
		goto I
	}
	fd = 0
	af = q
	ag = o
	ah = fd
	ai = 1959
	aj = f
	ak = fd
	al = fb
	goto f
cp:
	if ce == 0 {
		goto cu
	}
	if aJ&64 != 0 {
		goto cv
	}
	e8 = 28
cw:
	e9 = q + e8
cx:
	jm = *(*int32)(unsafe.Add(a, uint32(e9)))
	aK = jm
	goto p
cq:
	jj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	aK = jk
	goto p
co:
	if ce == 0 {
		goto cy
	}
	if aJ&64 != 0 {
		goto cz
	}
	e7 = 28
cA:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(q+e7))))
	aK = jg
	goto p
cr:
	e6 = 20
	goto cs
cy:
	jh = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto p
cz:
	e7 = 20
	goto cA
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(q)+28))
	e9 = jl
	goto cx
cv:
	e8 = 20
	goto cw
cl:
	bb = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bb == 0 {
		i = 1961
		j = f
		k = aI
		l = o
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fg + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		aL = bb
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fh + 1
	aL = bb
	goto m
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	fn = m.G1
	if F != 0 {
		goto cC
	}
	fo = 29060
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	jr = m.G34
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, fn+55638, b+96)
	a = m.M
	ju = m.G5
	cF = d
	cG = cf
	cH = ju
	cI = fm
	at = F
	goto A
cC:
	fo = 107136
	goto cD
bi:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cE
	}
	jx = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fu, jy)
	a = m.M
	if jz == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fv = Fn783(m, cg)
	a = m.M
	if fv == 0 {
		goto D
	}
	D = fv
	goto W
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fw {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fw + 1
cF:
	fx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fx {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fx + 1
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	fA = b + 168
	aN = ch
	ad = ci
	fB = 2
	goto bk
aM:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	ks = Fn1035(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	gV = m.G1
	if V != 0 {
		goto cI
	}
	gW = 29060
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV + gW
	kt = m.G34
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, gV+55638, b+48)
	a = m.M
cH:
	aU = g
	P = V
	aV = 1962
	aW = u
	aX = 0
	aY = 0
	goto e
ab:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	h = f3
	e = f4
	goto l
cK:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aO
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	jM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(jM)+112))
	V = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if V != 0 {
		goto cL
	}
	gS = 0
	goto aM
aP:
	bj = p
	bk = g
	bl = 1962
	bm = u
	bn = 0
	goto k
bm:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cK
	}
	goto aP
Z:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fS + 1
	aP = cm
	aQ = fT
	goto aa
cM:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fQ + 1
cN:
	cl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fR {
		aP = cl
		aQ = bd
		goto aa
	}
	cm = cl
	fS = fR
	fT = bd
	goto Z
Y:
	if aO < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jF = m.G1
	jG = m.G34
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, jF+106600, b+16)
	a = m.M
	goto aP
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fM == 2 {
		goto cM
	}
	aO = fM
	goto Y
cO:
	ck = 0
	fN = 1962
	if aO < ck {
		bj = p
		bk = g
		bl = fN
		bm = u
		bn = ck
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	fO = m.G1
	if aO == 1 {
		goto cP
	}
	fP = 29060
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	jJ = m.G34
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, fO+55638, b+32)
	a = m.M
	bj = p
	bk = g
	bl = fN
	bm = u
	bn = ck
	goto k
cP:
	fP = 107136
	goto cQ
cL:
	aR = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aR == 0 {
		gS = 1
		goto aM
	}
	fY = 0
	jN = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jO = Fn1038(m, jN, 2)
	a = m.M
	if !(fY <= jO) {
		fZ = 0
		cx = fZ
		bw = aR
		cy = g
		cz = V
		cA = 1962
		cB = u
		cC = fY
		cD = fZ
		cE = t
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		h = aR
		e = V
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		h = aR
		e = V
		goto l
	}
	f2 = t
	f3 = aR
	f4 = V
	goto ab
bo:
	jS = m.Env.PyObject_GetAttr(m, e, f7)
	a = m.M
	W = jS
	goto bp
bq:
	f9 = m.Env.PyObject_Size(m, W)
	a = m.M
	if f9 != -1 {
		goto cR
	}
	ct = W
	cu = 0
	cv = 1963
aQ:
	am = ct
	an = g
	ao = cu
	ap = cv
	aq = h
	ar = e
	as = 0
	goto i
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aR:
	if f9 != 0 {
		goto cS
	}
	jT = m.G5
	if g == jT {
		goto aS
	}
	jU = Fn1026(m, c, g)
	a = m.M
	if jU != -1 {
		goto aS
	}
	i = 1965
	j = h
	k = e
	l = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = h
	au = aT
	av = h
	Q = e
	R = g
	goto d
cS:
	kc = m.G5
	if g == kc {
		goto r
	}
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X != 0 {
		goto cT
	}
	i = 1971
	j = h
	k = e
	l = g
	goto a
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	be = m.Env.PyObject_VectorcallMethod(m, jW, b+168, int32(-2147483646), int32(0))
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	if be == 0 {
		i = 1966
		j = h
		k = e
		l = g
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	jX = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[3])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if gi == 0 {
		goto cV
	}
	jZ = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	w = jZ
cW:
	if w != 0 {
		goto cX
	}
	i = 1967
	j = h
	k = e
	l = g
	goto a
cV:
	j0 = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	w = j0
	goto cW
cX:
	co = 1967
	cp = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[6])))
	H = Fn769(m, j2)
	a = m.M
	if H == cp {
		ct = w
		cu = cp
		cv = co
		goto aQ
	}
	j3 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[15])))
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if gk == 0 {
		goto cY
	}
	j5 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, H, gj)
	a = m.M
	E = j5
cZ:
	if E != 0 {
		goto c0
	}
	am = w
	an = g
	ao = cp
	ap = co
	aq = h
	ar = e
	as = H
	goto i
cY:
	j6 = m.Env.PyObject_GetAttr(m, H, gj)
	a = m.M
	E = j6
	goto cZ
c0:
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto aV
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	j7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j8 = m.G32
	if j7 == j8 {
		goto c1
	}
	gs = b + 172
	cs = 0
	aS = E
	gt = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ka
	ae = Fn772(m, aS, gs, gt)
	a = m.M
	Fn746(m, cs)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if ae != 0 {
		goto c3
	}
	ct = w
	cu = 0
	cv = co
	goto aQ
c1:
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gn + 1
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gp + 1
c5:
	gq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	gs = b + 168
	cs = cr
	aS = cq
	gt = 2
	goto c2
c3:
	kb = Fn1026(m, w, ae)
	a = m.M
	if kb == -1 {
		gw = 0
		bo = w
		bp = ae
		bq = g
		br = gw
		bs = 1967
		bt = h
		bu = e
		bv = gw
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aY:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aZ:
	bf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bf == 0 {
		i = 1969
		j = h
		k = e
		l = g
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gB + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = c
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		aT = bf
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
	aT = bf
	goto q
r:
	km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = m.G11
	if km != kn {
		goto c7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gM <= bg {
		goto a0
	}
	if bg <= gM>>1 {
		goto a0
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg + 1
	ko = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bg<<2))) = e
s:
	bi = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bi != 0 {
		goto c9
	}
	i = 1973
	j = h
	k = e
	l = g
	goto a
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gD + 1
da:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd))) = g
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+56))
	if gF == 0 {
		goto db
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if gG != 0 {
		goto dc
	}
db:
	ke = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	kf = m.G1
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, kf+10588, b)
	a = m.M
	gI = 1971
	gJ = 0
dd:
	I = X
	J = g
	K = gI
	L = h
	N = e
	O = gJ
	goto b
de:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto r
dc:
	gH = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[17])))
	kl = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, e, kk, X)
	a = m.M
	if gH <= kl {
		goto de
	}
	gI = 1971
	gJ = gH
	goto dd
c7:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bh = m.Env.PyObject_VectorcallMethod(m, kr, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bh != 0 {
		goto df
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
a0:
	kp = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= kp {
		goto s
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
df:
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gO {
		goto s
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gP
	if gP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto s
c9:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = c
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		aT = bi
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gR + 1
	aT = bi
	goto q
cI:
	gW = 107136
	goto cJ
}
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gQ, b, co, aQ, cp, bx, cq, by, cr, bz, cs, bA, gR, gS, bB int32
	var ct, bC, cu, bD, cv, aR, gT, gU, gV, bE, gW, gX, cw, cx, bF, bG int32
	var gY, bH, bI, ac, ad, gZ, g0, g1, g2, cy, d, S, c, bJ, cz, g3 int32
	var g4, g5, g6, cA, cB, cC, cD, g7, g8, cE, g9, ha, hb, k, cF, cG int32
	var hc, bK, hd, as, cH, cI, he, hf, hg, cJ, B, hh, cK, hi, cL, hj int32
	var hk, t, aS, cM, cN, hl, hm, aT, aU, cO, cP, cQ, cR, ae, at, cS int32
	var cT, bL, u, cU, cV, cW, cX, cY, cZ, hn, ho, c0, aV, c1, hp, c2 int32
	var hq, hr, hs, bM, aW, c3, c4, c5, c6, c7, c8, bN, ht, hu, hv, hw int32
	var c9, aX, da, hx, hy, hz, db, hA, bO, hB, au, dc, dd, hC, hD, hE int32
	var de, bP, hF, hG, df, hH, hI, hJ, bQ, av, hK, bR, T, hL, dg, bS int32
	var dh, bT, di, hM, U, l, n, dj, dk, hN, bU, hO, aw, dl, dm, hP int32
	var hQ, hR, dn, v, hS, do, hT, dp, hU, hV, w, aY, dq, hW, hX, af int32
	var ag, dr, ds, bV, bW, dt, du, G, V, aZ, a0, dv, ah, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, f, dK, hY, hZ, h0 int32
	var dL, a1, dM, dN, dO, ai, a2, dP, dQ, bX, dR, h1, a3, W, H, h2 int32
	var dS, h3, h4, h5, h6, h7, bY, dT, bZ, dU, h8, dV, b0, dW, h9, ia int32
	var b1, b2, dX, ib, dY, ic, id, ie, e, a4, dZ, ig, b3, ih, ax, d0 int32
	var d1, ii, ij, ik, d2, C, il, d3, im, d4, in, io, D, d5, d6, ip int32
	var iq, ay, az, d7, d8, b4, b5, d9, ea, I, X, a5, a6, ir, is, eb int32
	var o, ec, ed, ee, ef, it, iu, eg, a7, eh, iv, ei, iw, ix, iy, ej int32
	var a8, ek, el, em, en, eo, ep, a9, iz, iA, iB, iC, eq, iD, b6, iE int32
	var aA, er, es, iF, iG, iH, et, E, iI, eu, iJ, ev, iK, iL, F, b7 int32
	var ew, ex, iM, iN, aB, aC, ey, ez, b8, b9, eA, eB, J, Y, ba, bb int32
	var ca, aj, eC, eD, eE, eF, eG, eH, iO, iP, iQ, eI, eJ, eK, iR, eL int32
	var iS, cb, eM, eN, cc, eO, eP, cd, eQ, eR, eS, bc, eT, eU, eV, eW int32
	var eX, iT, eY, iU, eZ, iV, iW, e0, e1, iX, ce, iY, aD, e2, e3, iZ int32
	var i0, i1, e4, cf, e5, e6, Z, i2, e7, i3, e8, i4, i5, x, e9, fa int32
	var fb, i6, i7, fc, i8, i9, ja, bd, jb, jc, be, cg, fd, fe, ff, fg int32
	var aE, fh, fi, fj, fk, jd, bf, fl, fm, ch, fn, fo, fp, fq, fr, aF int32
	var fs, je, jf, jg, ft, fu, fv, fw, jh, ji, fx, jj, jk, jl, aa, fy int32
	var fz, jm, jn, ak, fA, fB, fC, fD, fE, fF, fG, fH, fI, jo, jp, jq int32
	var fJ, fK, fL, fM, fN, fO, ci, fP, fQ, aG, aH, aI, aJ, fR, al, am int32
	var an, ao, ap, fS, bg, fT, fU, fV, fW, fX, fY, ab, jr, fZ, js, f0 int32
	var jt, ju, y, cj, f1, f2, jv, jw, bh, ck, f3, f4, f5, f6, aq, f7 int32
	var aK, f8, cl, ar, f9, ga, gb, gc, cm, gd, jx, jy, jz, ge, gf, gg int32
	var gh, gi, g, h, i, gj, aL, aM, gk, bi, bj, bk, bl, bm, gl, gm int32
	var K, L, N, O, P, bn, gn, gp, p, Q, z, q, r, R, bo, gq int32
	var gr, gs, gt, bp, gu, gv, gw, gx, gy, gz, gA, s, A, j, gB, gC int32
	var bq, gD, gE, br, gF, gG, bs, gH, gI, aN, bt, jA, jB, jC, bu, gJ int32
	var gK, bv, gL, gM, bw, gN, gO, gP, aO, aP int32
	var jD, jE int64
	_, _ = gV, jC
	cn = 0
	gQ = m.G0
	b = gQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	co = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == cn {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto j
	}
	if aQ == 0 {
		goto U
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 29060
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aR+106516, b)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bv == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	gP = m.G1
	Fn2266(m, gP+64701, 290, gP+777)
	a = m.M
	aO = 0
	aP = b
l:
	m.G0 = aP + 112
	return aO
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 29060
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bt+106516, b+32)
	a = m.M
	goto j
aW:
	aN = ad + 2
	goto e
aX:
	aN = ad + 3
	goto e
aY:
	aN = l2 + bG
	goto e
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
aZ:
	g3 = m.G26
	if c == g3 {
		goto X
	}
	g4 = m.G14
	if c == g4 {
		goto X
	}
	g5 = m.G5
	if c != g5 {
		goto a0
	}
X:
	g6 = m.G26
	cC = base.B2i32(c == g6)
a1:
	if cC != 0 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G9
	g8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[20])))
	if cD == g7 {
		goto a3
	}
	g9 = m.G10
	if cD != g9 {
		goto a4
	}
a3:
	ha = Fn2392(m, d, cE)
	a = m.M
	k = ha
a5:
	if k != 0 {
		goto a6
	}
	g = 0
	h = c
	i = 293
a:
	gj = 0
	K = g
	L = h
	N = gj
	O = gj
	P = i
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	p = K
	Q = L
	z = b
	q = N
	r = O
	R = P
c:
	bo = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bo == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bp == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	gA = m.G1
	Fn2266(m, gA+64701, R, gA+777)
	a = m.M
	s = 0
	A = Q
	j = z
d:
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gB {
		goto Y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gC
	if gC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if bq == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if br == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if bs == 0 {
		aO = s
		aP = j
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gH {
		aO = s
		aP = j
		goto l
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI
	if gI != 0 {
		aO = s
		aP = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aO = s
	aP = j
	goto l
Z:
	cw = 3
	cx = l2 & cw
	if cx == cw {
		bI = l2
		goto a7
	}
	bF = b + 88 + l2<<2
	bG = 0
a8:
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gY == 0 {
		goto aY
	}
	bH = bG + 1
	if cx^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a8
	}
	bI = l2 + bH
a7:
	if uint32(l2) < 3 {
		goto m
	}
	ac = b + 88 + bI<<2
	ad = bI
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gZ == 0 {
		aN = ad
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if g0 != 0 {
		goto ba
	}
	aN = ad + 1
	goto e
aT:
	bE = 0
	gW = m.G1
	gX = Fn2356(m, l3, cp, b+64, bE, b+88, l2, aQ, gW+64873, bE)
	a = m.M
	if gX < bE {
		goto j
	}
	goto Z
U:
	if l2 != 3 {
		goto aV
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	goto m
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = 0
	gR = m.G1
	gS = Fn2356(m, l3, cp, b+64, bA, b+88, l2, aQ, gR+64873, bA)
	a = m.M
	if gS < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto Z
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cr {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cr + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	goto V
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	goto W
ba:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if g1 == 0 {
		goto aW
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if g2 == 0 {
		goto aX
	}
	cy = ad + 4
	if cy != 3 {
		ac = ac + 16
		ad = cy
		goto a9
	}
	goto m
aa:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	K = bi
	L = c
	N = bk
	O = bl
	P = bm
	goto n
f:
	gk = 0
	bi = aL
	bj = k
	bk = gk
	bl = gk
	bm = aM
	goto aa
ab:
	aL = 0
	aM = 293
	goto f
a0:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cA <= cB {
		cC = cB
		goto a1
	}
	g = cA
	h = c
	i = 292
	goto a
ac:
	jr = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[21])))
	js = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if f0 == 0 {
		goto bh
	}
	jt = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, ab, fZ)
	a = m.M
	y = jt
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	cj = 296
	if y == 0 {
		g = aX
		h = c
		i = cj
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f1 {
		goto ad
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f2
	if f2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jw = m.G32
	if jv == jw {
		goto bj
	}
	aq = 0
	f7 = b + 68
	aK = y
	f8 = -2147483648
bk:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = Fn2257(m, aK, f7, f8, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	if aq == cl {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	gb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if ar == cm {
		g = cm
		h = c
		i = cj
		goto a
	}
	gd = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[22])))
	jz = m.Env.PyObject_SetItem(m, d, jy, ar)
	a = m.M
	if jz < gd {
		g = gd
		h = c
		i = cj
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		s = gg
		A = c
		j = b
		goto d
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	s = gi
	A = c
	j = b
	goto d
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bl
	}
	f = c
o:
	dK = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[23])))
	h0 = m.Env.PyObject_SetItem(m, d, hZ, f)
	a = m.M
	if dK <= h0 {
		goto bm
	}
	g = dK
	h = f
	i = 307
	goto a
a4:
	hb = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	k = hb
	goto a5
a6:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
	bK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[25])))
	hd = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bK, hd)
	a = m.M
	if as == cF {
		goto bn
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cH {
		B = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + 1
	B = as
ag:
	hh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[26])))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cL == 0 {
		goto bo
	}
	hj = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, B, cK)
	a = m.M
	t = hj
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aS = 293
	if t == 0 {
		aL = B
		aM = aS
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	hl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hm = m.G32
	if hl == hm {
		goto bq
	}
	ae = 0
	at = t
	cS = b + 68
	cT = -2147483648
br:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	u = Fn2257(m, at, cS, cT, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if ae == bL {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	if u == cZ {
		aL = cW
		aM = aS
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ho = m.G11
	if hn != ho {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= aV {
		goto aj
	}
	if aV <= c0>>1 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV + 1
	hp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hp+aV<<2))) = u
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[23])))
	hv = m.G5
	hw = m.Env.PyObject_SetItem(m, d, hu, hv)
	a = m.M
	if bN <= hw {
		goto bu
	}
	c9 = 0
	p = c9
	Q = c
	z = b
	q = bN
	r = c9
	R = 294
	goto c
bn:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bv
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cI, hf)
	a = m.M
	if hg == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cJ = Fn2273(m, bK)
	a = m.M
	if cJ == 0 {
		goto ab
	}
	B = cJ
	goto ag
bo:
	hk = m.Env.PyObject_GetAttr(m, B, cK)
	a = m.M
	t = hk
	goto bp
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cO + 1
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto am
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ae = aT
	at = aU
	cS = b + 64
	cT = 1
	goto br
bs:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bM = 0
	aW = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), bM)
	a = m.M
	if aW == bM {
		aL = bM
		aM = aS
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto p
aj:
	c2 = 0
	hq = m.Env.PyList_Append(m, k, u)
	a = m.M
	if hq < c2 {
		aL = c2
		aM = aS
		goto f
	}
	goto p
bu:
	aX = 0
	da = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
	hy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	hz = m.Env.PyObject_SetItem(m, d, hx, hy)
	a = m.M
	if !(aX <= hz) {
		g = aX
		h = c
		i = 295
		goto a
	}
	db = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[24])))
	bO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
	hB = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bO, hB)
	a = m.M
	if au == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	ab = au
	goto ac
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto an
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dd, hD)
	a = m.M
	if hE != 0 {
		goto bA
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	g = de
	h = c
	i = 296
	goto a
an:
	bP = Fn2273(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if bP != 0 {
		ab = bP
		goto ac
	}
	g = aX
	h = c
	i = 296
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
g:
	fS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = U
	if bg == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if am == 0 {
		K = al
		L = c
		N = an
		O = ao
		P = ap
		goto n
	}
	bi = al
	bj = am
	bk = an
	bl = ao
	bm = ap
	goto aa
h:
	fR = 0
	al = fR
	am = fR
	an = aH
	ao = aI
	ap = aJ
	goto g
i:
	aH = ai
	aI = 0
	aJ = aG
	goto h
ao:
	al = 0
	am = e
	an = fP
	ao = fQ
	ap = a4
	goto g
G:
	fP = ci
	fQ = 0
	goto ao
ap:
	aH = 0
	aI = a9
	aJ = 305
	goto h
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[31])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == e0 {
		goto bB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	Z = aD
bD:
	i2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[32])))
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e8 == 0 {
		goto bE
	}
	i4 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, Z, e7)
	a = m.M
	x = i4
bF:
	if x != 0 {
		goto bG
	}
	g = 0
	h = f
	i = 308
	goto a
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == ai {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
H:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	dR = *(*int32)(unsafe.Add(a, uint32(av)+88))
	h1 = m.G34
	a3 = 301
	if dR == bX {
		aG = a3
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h1)))
	if W == H {
		goto I
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(h2)+84))
	if dS&67108864 == 0 {
		goto bH
	}
	h3 = Fn2402(m, W, H)
	a = m.M
	b1 = h3
aq:
	if b1 == 0 {
		aG = a3
		goto i
	}
I:
	b2 = m.G1
	Fn2266(m, b2+64701, 301, b2+777)
	a = m.M
	Fn2389(m, av, b+108, b+100, b+104)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ib = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	if dX == ib {
		goto bI
	}
	ic = m.G10
	if dX != ic {
		goto bJ
	}
bI:
	id = Fn2392(m, d, dY)
	a = m.M
	e = id
bK:
	a4 = 303
	if e == 0 {
		aG = a4
		goto i
	}
	dZ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b3, ih)
	a = m.M
	if ax == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d0 + 1
	C = ax
ar:
	il = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[33])))
	im = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if d4 == 0 {
		goto bM
	}
	in = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, C, d3)
	a = m.M
	D = in
bN:
	if D == 0 {
		fP = ai
		fQ = C
		goto ao
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iq = m.G32
	if ip == iq {
		goto bO
	}
	I = 0
	X = D
	a5 = -2147483647
	a6 = bQ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	eb = 0
	o = Fn2257(m, X, a6, a5, eb)
	a = m.M
	if I == eb {
		goto K
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if o != 0 {
		goto bP
	}
	ci = 0
	goto G
au:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto b
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto b
	}
	dO = a1
	goto au
bR:
	if 1073741823 < aY {
		goto b
	}
	dL = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL == 0 {
		dO = v
		goto au
	}
	goto b
bl:
	df = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[28])))
	hJ = m.Env.PyObject_SetItem(m, d, hI, c)
	a = m.M
	if !(df <= hJ) {
		g = df
		h = c
		i = 299
		goto a
	}
	bQ = b + 68
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = hK
bS:
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	if T == 0 {
		goto bT
	}
	hL = m.G5
	if T != hL {
		goto bU
	}
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dg != 0 {
		bR = dg
		goto bS
	}
	bS = 0
	U = bS
	l = bS
	n = bS
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[24])))
	bU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	hO = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bU, hO)
	a = m.M
	if aw == dj {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	v = aw
av:
	hS = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[35])))
	hT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dp == 0 {
		goto bX
	}
	hU = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, v, do)
	a = m.M
	w = hU
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto bR
	}
	if 1073741823 < aY {
		goto aw
	}
	dq = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = m.G32
	if hW == hX {
		goto bZ
	}
	G = 0
	V = w
	aZ = bQ
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	dv = 0
	ah = Fn2257(m, V, aZ, a0, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if G == dv {
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ax
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ah == dA {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if l == dD {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if n == 0 {
		f = ah
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		f = ah
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		f = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = ah
	goto o
bU:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dh + 1
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < di {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = di + 1
b1:
	hM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = bT
	n = hM
	goto bV
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto b2
	}
	hP = m.G20
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dm, hQ)
	a = m.M
	if hR == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dn = Fn2273(m, bU)
	a = m.M
	if dn == 0 {
		goto b
	}
	v = dn
	goto av
bX:
	hV = m.Env.PyObject_GetAttr(m, v, do)
	a = m.M
	w = hV
	goto bY
bZ:
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ds + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	bV = 2
	bW = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = af
	V = ag
	aZ = bW
	a0 = bV
	goto L
bH:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+84))
	if -1 < h5 {
		goto q
	}
	if -1 < dS {
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h6&1073741824 == 0 {
		goto q
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if h7&64 == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bY == 0 {
		goto b5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if dT < 1 {
		aG = a3
		goto i
	}
	bZ = bY + 16
	dU = dT
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if h8 == H {
		goto I
	}
	dV = dU + -1
	if dV == 0 {
		aG = a3
		goto i
	}
	bZ = bZ + 4
	dU = dV
	goto b6
q:
	ia = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	b1 = ia
	goto aq
b5:
	b0 = W
b7:
	if b0 == 0 {
		goto b8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if dW != H {
		b0 = dW
		goto b7
	}
	goto I
b8:
	h9 = m.G23
	b1 = base.B2i32(H == h9)
	goto aq
bJ:
	ie = m.Env.PyObject_GetItem(m, d, dY)
	a = m.M
	e = ie
	goto bK
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto b9
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, d1, ij)
	a = m.M
	if ik == 0 {
		ci = ai
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d2 = Fn2273(m, b3)
	a = m.M
	if d2 == 0 {
		ci = ai
		goto G
	}
	C = d2
	goto ar
bM:
	io = m.Env.PyObject_GetAttr(m, C, d3)
	a = m.M
	D = io
	goto bN
bO:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
ca:
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
cb:
	b4 = 2
	b5 = b + 64
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = az
	X = ay
	a5 = b4
	a6 = b5
	goto J
bP:
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iu = m.G11
	if it != iu {
		goto cc
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eg <= a7 {
		goto az
	}
	if a7 <= eg>>1 {
		goto az
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	iv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+a7<<2))) = o
r:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	a9 = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[23])))
	iB = m.G5
	iC = m.Env.PyObject_SetItem(m, d, iA, iB)
	a = m.M
	if a9 <= iC {
		goto ce
	}
	aH = 0
	aI = a9
	aJ = 304
	goto h
cc:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), ej)
	a = m.M
	if a8 != 0 {
		goto cf
	}
	al = o
	am = e
	an = ej
	ao = 0
	ap = a4
	goto g
az:
	ei = 0
	iw = m.Env.PyList_Append(m, e, o)
	a = m.M
	if ei <= iw {
		goto r
	}
	al = o
	am = e
	an = ei
	ao = 0
	ap = a4
	goto g
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto r
ce:
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[24])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	iE = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b6, iE)
	a = m.M
	if aA == 0 {
		goto cg
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		E = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = er + 1
	E = aA
aC:
	iI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[21])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ev == 0 {
		goto ch
	}
	iK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, E, eu)
	a = m.M
	F = iK
ci:
	b7 = 305
	if F == 0 {
		aH = E
		aI = a9
		aJ = b7
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iN = m.G32
	if iM == iN {
		goto cj
	}
	J = 0
	Y = F
	ba = -2147483648
	bb = bQ
P:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	aj = Fn2257(m, Y, bb, ba, ca)
	a = m.M
	if J == ca {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	eE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	if aj != 0 {
		goto ck
	}
	eG = 0
	aH = eG
	aI = eG
	aJ = b7
	goto h
cg:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cl
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, es, iG)
	a = m.M
	if iH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	et = Fn2273(m, b6)
	a = m.M
	if et == 0 {
		goto ap
	}
	E = et
	goto aC
ch:
	iL = m.Env.PyObject_GetAttr(m, E, eu)
	a = m.M
	F = iL
	goto ci
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez + 1
cn:
	b8 = 1
	b9 = b + 64
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	J = aC
	Y = aB
	ba = b8
	bb = b9
	goto P
ck:
	eH = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[22])))
	iQ = m.Env.PyObject_SetItem(m, d, iP, aj)
	a = m.M
	if !(eH <= iQ) {
		eI = 0
		al = aj
		am = eI
		an = eH
		ao = eI
		ap = b7
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	iR = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eL {
		goto co
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eL + 1
co:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = U
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if bc == eT {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	iT = m.G5
	if n == 0 {
		s = iT
		A = c
		j = b
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	iU = m.G5
	if 1073741823 < eY {
		s = iU
		A = c
		j = b
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	iV = m.G5
	if eZ != 0 {
		s = iV
		A = c
		j = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	iW = m.G5
	s = iW
	A = c
	j = b
	goto d
bB:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aJ
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, e3, i0)
	a = m.M
	if i1 != 0 {
		goto cp
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	e5 = e4
cq:
	e6 = 0
	p = e6
	Q = f
	z = b
	q = e5
	r = e6
	R = 308
	goto c
aJ:
	cf = Fn2273(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	if cf != 0 {
		Z = cf
		goto bD
	}
	e5 = 0
	goto cq
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	i5 = m.Env.PyObject_GetAttr(m, Z, e7)
	a = m.M
	x = i5
	goto bF
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = m.G9
	i7 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[23])))
	if fb == i6 {
		goto cr
	}
	i8 = m.G10
	if fb != i8 {
		goto cs
	}
cr:
	i9 = Fn2392(m, d, fc)
	a = m.M
	bd = i9
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd != 0 {
		goto cu
	}
	fF = x
	fG = 0
	fH = 308
cv:
	p = fF
	Q = f
	z = b
	q = fG
	r = 0
	R = fH
	goto c
cs:
	ja = m.Env.PyObject_GetItem(m, d, fc)
	a = m.M
	bd = ja
	goto ct
cw:
	fI = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[22])))
	jq = m.Env.PyObject_SetItem(m, d, jp, ak)
	a = m.M
	if fI <= jq {
		goto cx
	}
	g = fI
	h = f
	i = 309
	goto a
cu:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jc = m.G32
	if jb == jc {
		goto cy
	}
	aE = x
	fh = 0
	fi = b + 68
	fj = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	fk = 0
	jd = Fn2257(m, aE, fi, fj, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == fk {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fr = 308
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		goto cA
	}
	g = 0
	h = f
	i = fr
	goto a
cy:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
cC:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	aE = cg
	fh = be
	fi = b + 64
	fj = 2
	goto cz
cA:
	fs = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[28])))
	jg = m.Env.PyObject_SetItem(m, d, jf, aF)
	a = m.M
	if !(fs <= jg) {
		g = fs
		h = f
		i = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fv + 1
cD:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jh = m.G9
	ji = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[28])))
	if fw == jh {
		goto cE
	}
	jj = m.G10
	if fw != jj {
		goto cF
	}
cE:
	jk = Fn2392(m, d, fx)
	a = m.M
	aa = jk
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	fy = 309
	if aa != 0 {
		goto cH
	}
	fz = 0
	p = S
	Q = f
	z = b
	q = fz
	r = fz
	R = fy
	goto c
cF:
	jl = m.Env.PyObject_GetItem(m, d, fx)
	a = m.M
	aa = jl
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aP
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	if ak != 0 {
		goto cw
	}
	fF = fE
	fG = 0
	fH = fy
	goto cv
cx:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		fO = fL
		goto cI
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	fO = fN
cI:
	s = fO
	A = f
	j = b
	goto d
bh:
	ju = m.Env.PyObject_GetAttr(m, ab, fZ)
	a = m.M
	y = ju
	goto bi
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f3 + 1
cJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto aS
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aq = ck
	f7 = b + 64
	aK = bh
	f8 = 1
	goto bk
}
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bT, gK, b, d, gL, gM, bU, gN, gO, gP, gQ, gR, gS, bV, a3, gT int32
	var bW, gU, gV, k, bX, gW, gX, gY, gZ, bY, bZ, b0, b1, b2, b3, g0 int32
	var g1, a4, g2, b4, a5, g3, b5, g4, g5, f, aJ, g6, g7, g8, g9, ha int32
	var hb, b6, a6, hc, b7, q, hd, b8, he, b9, ca, cb, hf, hg, cc, hh int32
	var hi, hj, hk, cd, e, ce, cf, cg, ch, ci, cj, hl, a7, hm, aa, ck int32
	var cl, hn, ho, hp, cm, l, cn, hq, a8, hr, ab, co, cp, hs, ht, hu int32
	var cq, r, hv, hw, cr, cs, ct, cu, cv, cw, cx, hx, a9, hy, ac, cy int32
	var cz, cA, cB, cC, cD, cE, ba, cF, hz, cG, hA, hB, hC, cH, n, hD int32
	var cI, bb, hE, cJ, hF, hG, J, hH, hI, bc, bd, cK, cL, cM, cN, ad int32
	var cO, cP, K, cQ, o, cR, cS, cT, cU, cV, cW, hJ, hK, hL, hM, cX int32
	var cY, cZ, c0, c1, hN, hO, s, c2, ae, hP, hQ, hR, hS, af, hT, hU int32
	var be, bf, c3, c4, c5, c6, c7, ag, c8, bg, z, c9, da, db, dc, dd int32
	var hV, hW, bh, bi, de, df, dg, dh, ah, di, bj, dj, dk, dl, dm, dn int32
	var hX, hY, t, do, ai, hZ, h0, h1, h2, aj, h3, h4, bk, bl, dp, dq int32
	var dr, ds, dt, du, bm, ak, A, dv, dw, dx, dy, dz, h5, h6, bn, bo int32
	var dA, dB, dC, dD, al, dE, bp, dF, dG, dH, dI, dJ, aK, dK, h7, bq int32
	var h8, am, dL, dM, h9, ia, ib, dN, E, ic, dO, dP, dQ, aL, id, ie int32
	var dR, ig, dS, ih, ii, g, dT, an, dU, ij, ik, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, il, br, im, ao, d3, d4, in, io, ip, d5, u, d6, d7 int32
	var iq, bs, ir, ap, d8, d9, is, it, iu, ea, eb, iv, bt, iw, aq, ec int32
	var ed, ix, iy, iz, ee, v, iA, iB, bu, bv, ef, eg, eh, ei, L, ar int32
	var ej, ek, iC, el, em, en, eo, ep, eq, w, iD, iE, bw, bx, er, es int32
	var et, eu, N, as, ev, ew, by, at, ex, ey, ez, eA, iF, iG, eB, eC int32
	var eD, eE, eF, h, eG, iH, bz, iI, au, eH, eI, iJ, iK, iL, eJ, B int32
	var iM, eK, bA, iN, eL, iO, iP, x, eM, eN, eO, iQ, iR, eP, iS, iT int32
	var iU, O, eQ, eR, iV, iW, bB, bC, eS, eT, eU, eV, eW, P, eX, av int32
	var eY, bD, eZ, e0, e1, e2, e3, e4, e5, e6, Q, e7, iX, e8, iY, iZ int32
	var bE, e9, fa, i0, R, fb, fc, i1, i2, C, i3, i4, bF, bG, fd, fe int32
	var ff, fg, fh, aw, bH, fi, fj, ax, fk, fl, i5, i6, fm, fn, fo, bI int32
	var fp, fq, i7, i8, i9, ja, ay, fr, jb, fs, bJ, jc, ft, jd, je, S int32
	var jf, jg, jh, aM, fu, fv, fw, fx, fy, ji, bK, jj, az, fz, fA, jk int32
	var jl, jm, fB, y, jn, jo, bL, bM, fC, fD, fE, fF, T, aA, fG, fH int32
	var jp, jq, fI, fJ, fK, fL, fM, fN, fO, jr, fP, bN, js, fQ, jt, ju int32
	var U, fR, fS, jv, fT, jw, bO, jx, aB, fU, fV, jy, jz, jA, fW, p int32
	var jB, fX, bP, jC, fY, jD, jE, V, jF, jG, bQ, bR, fZ, f0, f1, f2 int32
	var W, f3, f4, aC, jH, f5, f6, f7, f8, f9, ga, gb, gc, bS, gd, ge int32
	var X, gf, jI, jJ, jK, aD, gg, gh, gi, gj, gk, gl, aN, gm, gn, aO int32
	var aP, gp, gq, gr, gs, gt, gu, gv, gw, gx, F, G, H, I, aE, aQ int32
	var aR, aS, aT, gy, gz, aU, aV, aW, aX, aY, gA, gB, aF, aG, aH, aI int32
	var aZ, a0, a1, a2, gC, gD, Y, D, Z, gE, gF, i, j, gG, gH, c int32
	var jL, gI, jM, gJ int32
	bT = 0
	gK = m.G0
	b = gK - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gL {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		gJ = bT
	}
a2:
	m.G0 = b + 16
	return gJ
v:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gJ = jM
	goto a2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	goto v
a:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jL == 0 {
		goto f
	}
	Fn4949(m, 0)
	a = m.M
	gI = m.G1
	Fn4659(m, gI+38675, c, gI+1823)
	a = m.M
	goto f
b:
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		c = i
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if D == 0 {
		goto k
	}
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gE {
		goto k
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gF
	if gF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if Z == 0 {
		c = Y
		goto a
	}
	i = Y
	j = Z
	goto b
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gC {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Y = a0
	D = a1
	Z = a2
	goto d
g:
	if aF == 0 {
		Y = aG
		D = aH
		Z = aI
		goto d
	}
	aZ = aF
	a0 = aG
	a1 = aH
	a2 = aI
	goto w
x:
	gA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gA {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gB
	if gB != 0 {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aF = aU
	aG = aV
	aH = aX
	aI = aY
	goto g
l:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aR == 0 {
		Y = aQ
		D = aS
		Z = aT
		goto d
	}
	aU = 0
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	goto x
c:
	aE = F
	aQ = G
	aR = H
	aS = I
	aT = 0
	goto l
z:
	g2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[38])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if b5 == 0 {
		goto a3
	}
	g4 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, a5, b4)
	a = m.M
	f = g4
a4:
	if f != 0 {
		goto a5
	}
	c = 701
	goto a
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if b1 != 0 {
		goto z
	}
	g0 = m.G12
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	a4 = 0
	Fn4693(m, g1, a4, a4, a4)
	a = m.M
	c = bX
	goto a
a1:
	if l2 != 0 {
		goto a6
	}
	c = 730
	goto a
a0:
	gM = m.G5
	if l2 == gM {
		goto a7
	}
	bU = 693
	if l2 == 0 {
		c = bU
		goto a
	}
	gN = m.G1
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+68209)
	a = m.M
	c = bU
	goto a
a7:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[37])))
	if gR == 0 {
		goto z
	}
	gS = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[38])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if bW == 0 {
		goto a8
	}
	gU = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, a3, bV)
	a = m.M
	k = gU
a9:
	bX = 700
	if k == 0 {
		c = bX
		goto a
	}
	gW = m.G26
	if k == gW {
		goto C
	}
	gX = m.G14
	if k == gX {
		goto C
	}
	gY = m.G5
	if k != gY {
		goto ba
	}
C:
	gZ = m.G26
	b1 = base.B2i32(k == gZ)
	goto A
a8:
	gV = m.Env.PyObject_GetAttr(m, a3, bV)
	a = m.M
	k = gV
	goto a9
ba:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bY <= bZ {
		b1 = bZ
		goto A
	}
	F = k
	G = 700
	H = bY
	I = 0
	goto c
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto f
a3:
	g5 = m.Env.PyObject_GetAttr(m, a5, b4)
	a = m.M
	f = g5
	goto a4
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g6 = m.G5
	if aJ != g6 {
		goto bc
	}
	g7 = m.G1
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+67335)
	a = m.M
bd:
	gv = f
	gw = 701
be:
	gx = 0
	F = gv
	G = gw
	H = gx
	I = gx
	goto c
D:
	hd = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[39])))
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if b9 == 0 {
		goto bf
	}
	ca = 701
	cb = 0
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+14034)
	a = m.M
	if hg != 0 {
		goto E
	}
	cc = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, b8, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cc != 0 {
		e = cc
		goto F
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto E
	}
	hi = m.G1
	hj = m.G24
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+53068)
	a = m.M
	F = f
	G = ca
	H = q
	I = cb
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	hc = m.G9
	b7 = Fn4655(m, hc, b+4, -2147483647, a6)
	a = m.M
	if b7 != 0 {
		q = b7
		goto D
	}
	F = f
	G = 701
	H = a6
	I = 0
	goto c
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hb = m.G9
	if ha != hb {
		goto bg
	}
	b6 = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	if b6 != 0 {
		q = b6
		goto D
	}
	goto bd
E:
	F = f
	G = ca
	H = q
	I = cb
	goto c
F:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
bh:
	cj = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[40])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[41])))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hl, a7, hm)
	a = m.M
	if aa == 0 {
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		l = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	l = aa
I:
	cn = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[40])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[42])))
	hr = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hq, a8, hr)
	a = m.M
	if ab == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		r = ab
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = co + 1
	r = ab
J:
	hv = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if hv != 0 {
		goto bk
	}
	hw = m.Env.PyObject_IsInstance(m, e, r)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if hw != 0 {
		goto h
	}
	cx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[40])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[43])))
	hy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hx, a9, hy)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		n = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	n = ac
N:
	hD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[38])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cJ == 0 {
		goto bm
	}
	hF = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	J = hF
bn:
	if J != 0 {
		goto bo
	}
	gv = n
	gw = 705
	goto be
bf:
	cd = m.Env.PyObject_Call(m, f, b8, q)
	a = m.M
	if cd != 0 {
		e = cd
		goto F
	}
	F = f
	G = 701
	H = q
	I = 0
	goto c
O:
	gu = 0
	aZ = gs
	a0 = gt
	a1 = gu
	a2 = gu
	goto w
P:
	gs = e
	gt = 703
	goto O
bi:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bp
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, cl, ho)
	a = m.M
	if hp == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cm = Fn4666(m, a7)
	a = m.M
	if cm == 0 {
		goto P
	}
	l = cm
	goto I
Q:
	gr = 0
	aU = e
	aV = 703
	aW = l
	aX = gr
	aY = gr
	goto x
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	hs = m.G20
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cp, ht)
	a = m.M
	if hu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn4666(m, a8)
	a = m.M
	if cq == 0 {
		goto Q
	}
	r = cq
	goto J
R:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		c = aP
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gq
	if gq != 0 {
		c = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aP
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	dK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[40])))
	bq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[41])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bq, h8)
	a = m.M
	if am == 0 {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		E = am
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
	E = am
S:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = m.Env.PyObject_IsInstance(m, ic, E)
	a = m.M
	if dO != -1 {
		goto bs
	}
	gs = E
	gt = 710
	goto O
bl:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto T
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, cG, hB)
	a = m.M
	if hC != 0 {
		goto bt
	}
	c = 705
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		aK = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	hz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aK = hz
	goto i
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
T:
	cH = Fn4666(m, a9)
	a = m.M
	if cH != 0 {
		n = cH
		goto N
	}
	c = 705
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bm:
	hG = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	J = hG
	goto bn
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G32
	if hH == hI {
		goto bu
	}
	ad = n
	cO = b + 4
	cP = -2147483647
	K = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	cQ = 0
	o = Fn4655(m, ad, cO, cP, cQ)
	a = m.M
	if K == cQ {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if o != 0 {
		goto bw
	}
	c = 705
	goto a
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ad = bc
	cO = b
	cP = 2
	K = bd
	goto bv
bw:
	hJ = m.G26
	if o == hJ {
		goto Z
	}
	hK = m.G14
	if o == hK {
		goto Z
	}
	hL = m.G5
	if o != hL {
		goto bz
	}
Z:
	hM = m.G26
	cZ = base.B2i32(o == hM)
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cZ == 0 {
		goto bB
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[44])))
	s = Fn4654(m, hO)
	a = m.M
	if s != 0 {
		goto bC
	}
	c = 706
	goto a
bz:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bA
	}
	aF = o
	aG = 705
	aH = 0
	aI = cX
	goto g
bB:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[45])))
	t = Fn4654(m, hY)
	a = m.M
	if t != 0 {
		goto bD
	}
	c = 708
	goto a
bC:
	c2 = 0
	ae = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47])))
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	af = Fn4653(m, ae+782628, c2, hP, d, hQ, hR, hS)
	a = m.M
	if af == 0 {
		aO = s
		aP = 706
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G32
	if hT == hU {
		goto bE
	}
	c7 = b + 4
	ag = s
	c8 = -2147483647
	bg = c2
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = Fn4655(m, ag, c7, c8, 0)
	a = m.M
	Fn4616(m, bg)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	dd = 706
	if z == 0 {
		c = dd
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G32
	if hV == hW {
		goto bG
	}
	ah = z
	di = b + 4
	bj = 0
	dj = -2147483648
bH:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	dl = Fn4655(m, ah, di, dj, dk)
	a = m.M
	Fn4616(m, bj)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if dl == 0 {
		c = dd
		goto a
	}
	aK = dl
	goto i
bE:
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
bI:
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	c7 = b
	ag = be
	c8 = 2
	bg = bf
	goto bF
bG:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = de + 1
bK:
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	ah = bh
	di = b
	bj = bi
	dj = 1
	goto bH
bD:
	do = 0
	ai = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[47])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	aj = Fn4653(m, ai+782644, do, hZ, d, h0, h1, h2)
	a = m.M
	if aj == 0 {
		i = 708
		j = t
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bM
	}
	dt = b + 4
	du = -2147483647
	bm = do
	ak = t
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	A = Fn4655(m, ak, dt, du, 0)
	a = m.M
	Fn4616(m, bm)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	dz = 708
	if A == 0 {
		c = dz
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bO
	}
	al = A
	dE = b + 4
	bp = 0
	dF = -2147483648
bP:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	dH = Fn4655(m, al, dE, dF, dG)
	a = m.M
	Fn4616(m, bp)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	if dH == 0 {
		c = dz
		goto a
	}
	aK = dH
	goto i
bM:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dt = b
	du = 2
	bm = bl
	ak = bk
	goto bN
bO:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA + 1
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB + 1
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	al = bn
	dE = b
	bp = bo
	dF = 1
	goto bP
br:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dM, ia)
	a = m.M
	if ib != 0 {
		goto bU
	}
	c = 710
	goto a
al:
	dN = Fn4666(m, bq)
	a = m.M
	if dN != 0 {
		E = dN
		goto S
	}
	c = 710
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if dO == 0 {
		goto bV
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	id = m.G5
	if aL == id {
		goto bW
	}
	ie = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[50])))
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dS == 0 {
		goto bX
	}
	ih = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aL, dR)
	a = m.M
	g = ih
bY:
	if g != 0 {
		goto bZ
	}
	c = 713
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fO
	jr = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[51])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fQ == 0 {
		goto b0
	}
	jt = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, bN, fP)
	a = m.M
	U = jt
b1:
	if U != 0 {
		goto b2
	}
	c = 728
	goto a
e:
	fy = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[40])))
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[52])))
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ji, bK, jj)
	a = m.M
	if az == 0 {
		goto b3
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		y = az
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
	y = az
ao:
	jn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jo = m.G32
	if jn == jo {
		goto b4
	}
	T = 0
	aA = y
	fG = b + 4
	fH = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	fI = 0
	fJ = Fn4655(m, aA, fG, fH, fI)
	a = m.M
	if T == fI {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto ap
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	if fJ != 0 {
		fO = fJ
		goto an
	}
	c = 725
	goto a
o:
	eG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[40])))
	bz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[53])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if au == 0 {
		goto b6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		B = au
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eH + 1
	B = au
aq:
	iM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[50])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eL == 0 {
		goto b7
	}
	iO = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bA, eK)
	a = m.M
	x = iO
b8:
	eM = 715
	eN = 0
	if x != 0 {
		goto b9
	}
	aE = B
	aQ = eM
	aR = 0
	aS = eN
	aT = h
	goto l
p:
	iD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iE = m.G32
	if iD == iE {
		goto ca
	}
	N = 0
	as = w
	ev = -2147483648
	ew = b + 4
cb:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	at = Fn4655(m, as, ew, ev, by)
	a = m.M
	if N == by {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	if at != 0 {
		goto cc
	}
	i = 724
	j = u
	goto b
bV:
	eb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[40])))
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[54])))
	iw = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bt, iw)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		v = aq
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ec + 1
	v = aq
as:
	iA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iB = m.G32
	if iA == iB {
		goto ce
	}
	L = 0
	ar = v
	ej = b + 4
	ek = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	iC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	el = 0
	em = Fn4655(m, ar, ej, ek, el)
	a = m.M
	if L == el {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if em != 0 {
		fO = em
		goto an
	}
	c = 727
	goto a
bW:
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
cg:
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[40])))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[55])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if ap == 0 {
		goto ch
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		w = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8 + 1
	w = ap
	goto p
bX:
	ii = m.Env.PyObject_GetAttr(m, aL, dR)
	a = m.M
	g = ii
	goto bY
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT + 1
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		F = g
		G = 713
		H = 0
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	dU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dV = m.Env.PyObject_VectorcallMethod(m, ik, b, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if dV == 0 {
		c = 713
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dV
	d2 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[40])))
	br = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ao == 0 {
		goto cj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		h = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	h = ao
	goto o
cj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ax
	}
	in = m.G20
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, d4, io)
	a = m.M
	if ip != 0 {
		goto ck
	}
	c = 715
	goto a
ax:
	d5 = Fn4666(m, br)
	a = m.M
	if d5 != 0 {
		h = d5
		goto o
	}
	c = 715
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
ch:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d9, it)
	a = m.M
	if iu != 0 {
		goto cl
	}
	i = 724
	j = u
	goto b
ay:
	ea = Fn4666(m, bs)
	a = m.M
	if ea != 0 {
		w = ea
		goto p
	}
	i = 724
	j = u
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto az
	}
	ix = m.G20
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, ed, iy)
	a = m.M
	if iz != 0 {
		goto cm
	}
	c = 727
	goto a
az:
	ee = Fn4666(m, bt)
	a = m.M
	if ee != 0 {
		v = ee
		goto as
	}
	c = 727
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
ce:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ef {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ef + 1
cn:
	eg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eg + 1
co:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	L = bv
	ar = bu
	ej = b
	ek = 2
	goto cf
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cp:
	es = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < es {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = es + 1
cq:
	et = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	N = bx
	as = bw
	ev = 1
	ew = b
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	eB = m.Env.PyObject_VectorcallMethod(m, iG, b, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	if eB == 0 {
		c = 724
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eB
	goto e
b6:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aE
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eI, iK)
	a = m.M
	if iL != 0 {
		goto cr
	}
	i = 715
	j = h
	goto b
aE:
	eJ = Fn4666(m, bz)
	a = m.M
	if eJ != 0 {
		B = eJ
		goto aq
	}
	i = 715
	j = h
	goto b
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b7:
	iP = m.Env.PyObject_GetAttr(m, bA, eK)
	a = m.M
	x = iP
	goto b8
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G9
	iR = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[60])))
	if eO == iQ {
		goto cs
	}
	iS = m.G10
	if eO != iS {
		goto ct
	}
cs:
	iT = Fn4993(m, x, eP)
	a = m.M
	O = iT
cu:
	if O == 0 {
		aE = B
		aQ = eM
		aR = x
		aS = eN
		aT = h
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	iV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G32
	if iV == iW {
		goto cv
	}
	eW = b + 4
	P = 0
	eX = -2147483646
	av = h
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eY = 0
	bD = Fn4655(m, av, eW, eX, eY)
	a = m.M
	if P == eY {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	if bD != 0 {
		goto cx
	}
	c = 715
	goto a
ct:
	iU = m.Env.PyObject_GetItem(m, x, eP)
	a = m.M
	O = iU
	goto cu
cv:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eT + 1
cz:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	eW = b
	P = bC
	eX = 3
	av = bB
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		e8 = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7 + 1
	iX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e8 = iX
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e8
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	bE = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483646), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	if bE == 0 {
		c = 716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	i0 = m.G5
	if bE != i0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fb + 1
cB:
	fc = 720
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[55])))
	C = Fn4654(m, i2)
	a = m.M
	if C == 0 {
		i = fc
		j = R
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i4 = m.G32
	if i3 == i4 {
		goto cC
	}
	fh = b + 4
	aw = C
	bH = 0
	fi = -2147483648
cD:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	ax = Fn4655(m, aw, fh, fi, fj)
	a = m.M
	Fn4616(m, bH)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if ax == 0 {
		i = fc
		j = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	fm = m.Env.PyObject_VectorcallMethod(m, i6, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4616(m, R)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if fm != 0 {
		goto cE
	}
	c = 720
	goto a
cC:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fd + 1
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fe {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fe + 1
cG:
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fh = b
	aw = bF
	bH = bG
	fi = 1
	goto cD
cE:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fm
	fp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fp {
		goto aO
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	if fq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ja = m.Env.PyObject_SetItem(m, i7, i8, i9)
	a = m.M
	if !(0 <= ja) {
		c = 721
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr + 1
cH:
	jb = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[62])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if ft == 0 {
		goto cI
	}
	jd = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, bJ, fs)
	a = m.M
	S = jd
cJ:
	if S != 0 {
		goto cK
	}
	aO = ay
	aP = 722
	goto R
cI:
	je = m.Env.PyObject_GetAttr(m, bJ, fs)
	a = m.M
	S = je
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	jf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jh, b, int32(-2147483645), int32(0))
	a = m.M
	Fn4616(m, ay)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto aP
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	if aM == 0 {
		c = 722
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx
	if fx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b3:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto aQ
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fA, jl)
	a = m.M
	if jm != 0 {
		goto cL
	}
	c = 725
	goto a
aQ:
	fB = Fn4666(m, bK)
	a = m.M
	if fB != 0 {
		y = fB
		goto ao
	}
	c = 725
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fC + 1
cM:
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD + 1
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	T = bM
	aA = bL
	fG = b
	fH = 3
	goto b5
b0:
	ju = m.Env.PyObject_GetAttr(m, bN, fP)
	a = m.M
	U = ju
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	jv = m.G5
	if U == jv {
		goto j
	}
	fT = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[40])))
	bO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[64])))
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jw, bO, jx)
	a = m.M
	if aB == 0 {
		goto cO
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		p = aB
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU + 1
	p = aB
aT:
	jB = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[51])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fY == 0 {
		goto cP
	}
	jD = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, bP, fX)
	a = m.M
	V = jD
cQ:
	if V != 0 {
		goto cR
	}
	i = 729
	j = p
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gf + 1
cS:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aD = m.Env.PyObject_VectorcallMethod(m, jK, b, int32(-2147483646), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gi = 730
	if aD == 0 {
		c = gi
		goto a
	}
	gj = Fn4994(m, l0, aD, b+12)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	if gj == 1 {
		goto cT
	}
	if gj != 0 {
		c = gi
		goto a
	}
	goto f
cO:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aW
	}
	jy = m.G20
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fV, jz)
	a = m.M
	if jA != 0 {
		goto cU
	}
	c = 729
	goto a
aW:
	fW = Fn4666(m, bO)
	a = m.M
	if fW != 0 {
		p = fW
		goto aT
	}
	c = 729
	goto a
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cP:
	jE = m.Env.PyObject_GetAttr(m, bP, fX)
	a = m.M
	V = jE
	goto cQ
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jG = m.G32
	if jF == jG {
		goto cV
	}
	W = 0
	f3 = -2147483646
	f4 = b + 4
	aC = p
cW:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	f5 = 0
	f6 = Fn4655(m, aC, f4, f3, f5)
	a = m.M
	if W == f5 {
		goto t
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto t
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f8
	if f8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	if f6 != 0 {
		goto cX
	}
	c = 729
	goto a
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ + 1
cY:
	f0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f0 + 1
cZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	W = bR
	f3 = 3
	f4 = b
	aC = bQ
	goto cW
cX:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f6
	gd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gd {
		goto j
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ge
	if ge != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto j
cT:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gm {
		goto u
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gn
	if gn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, iv, b, c, iw, ix, dF, iy, iz, iA, dG, dH, iB, cD, iC, br int32
	var dI, dJ, iD, iE, iF, cE, cF, cG, dK, cH, cI, cJ, cK, cL, cM, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, iG, iH, cN, iI, cO, cP, dU, cQ int32
	var cR, cS, cT, cU, dV, cV, cW, cX, cY, dW, dX, iJ, iK, dY, iL, cZ int32
	var c0, c1, dZ, d0, d1, am, iM, iN, bN, bO, d2, d3, d4, d5, a7, bs int32
	var d6, d7, c2, v, d8, d9, ea, eb, iO, ec, ed, aK, iP, ee, ef, eg int32
	var an, eh, iQ, ei, ej, aL, ek, el, em, bP, iR, en, aM, iS, bQ, bR int32
	var eo, ep, eq, er, a8, bt, es, et, c3, a9, eu, ev, ew, ex, ey, ez int32
	var eA, eB, iT, bS, eC, eD, bT, s, bu, eE, eF, eG, iU, c4, aN, iV int32
	var eH, c5, eI, c6, eJ, iW, w, x, y, iX, iY, eK, iZ, i0, eL, i1 int32
	var c7, i2, bv, eM, eN, i3, i4, i5, c8, i6, i7, aO, ba, eO, eP, i8 int32
	var i9, bw, c9, eQ, eR, ao, ja, jb, bb, bx, eS, eT, da, db, eU, eV int32
	var bU, ap, aP, bV, dc, aQ, eW, eX, eY, eZ, e0, dd, jc, e1, e2, aR int32
	var jd, e3, e4, e5, aq, je, e6, e7, aS, e8, e9, fa, bW, jf, aT, fb int32
	var jg, bX, de, fc, fd, fe, ff, by, bc, fg, fh, df, bd, fi, fj, fk int32
	var fl, fm, fn, fo, fp, jh, ji, bY, fq, fr, bZ, bz, C, D, E, F int32
	var G, fs, ft, jj, dg, aU, jk, fu, dh, fv, di, fw, jl, H, I, J int32
	var jm, jn, fx, jo, jp, fy, jq, b0, fz, jr, js, jt, fA, fB, ju, jv int32
	var z, fC, jw, jx, jy, be, bf, fD, fE, dj, dk, fF, fG, ar, aV, b1 int32
	var b2, jz, jA, fH, bg, fI, fJ, fK, fL, fM, fN, fO, fP, dl, fQ, fR int32
	var b3, fS, fT, bA, bB, bC, bD, bE, bF, bG, bH, fU, fV, fW, fX, fY int32
	var fZ, b4, f0, f1, f2, jB, jC, jD, b5, f3, f4, jE, jF, aW, aX, aY int32
	var aZ, a0, dm, f5, f6, jG, jH, dn, do, dp, dq, dr, ds, dt, du, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, Q, R, S, T, U, K, V, W int32
	var bh, b6, gg, gh, gi, jI, jJ, jK, bi, jL, gj, jM, jN, jO, gk, jP int32
	var jQ, jR, jS, a1, gl, gm, gn, gp, gq, gr, gs, jT, gt, jU, jV, gu int32
	var jW, X, as, bI, at, au, av, bj, aw, ax, jX, jY, jZ, j0, j1, dv int32
	var gv, gw, j2, j3, j4, j5, dw, aa, bk, ab, ac, ad, ae, af, gx, b7 int32
	var gy, gz, gA, gB, b8, gC, gD, b9, gE, gF, gG, ca, gH, gI, gJ, cb int32
	var gK, gL, gM, cc, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, L, N, O, A, P, j6, g0, j7, g1, j8, j9, ka, g2, kb, kc int32
	var kd, ke, a2, g3, g4, g5, g6, g7, g8, g9, kf, cd, ha, hb, ce, cf int32
	var dx, bJ, cg, dy, ch, ci, cj, ck, hc, ay, az, aA, aB, aC, aD, aE int32
	var aF, hd, he, hf, hg, hh, hi, f, h, d, e, p, g, i, j, k int32
	var cl, hj, hk, cm, hl, hm, cn, hn, ho, hp, kg, kh, ki, bl, kj, hq int32
	var kk, kl, km, hr, kn, ko, kp, kq, a3, hs, ht, hu, hv, hw, hx, hy int32
	var kr, hz, ks, hA, kt, ku, aG, ag, Y, l, bm, bn, bK, aH, aI, kv int32
	var kw, kx, ky, kz, dz, hB, hC, kA, kB, kC, kD, dA, ah, Z, ai, bo int32
	var aj, ak, hD, co, hE, hF, hG, hH, cp, hI, hJ, cq, hK, hL, hM, cr int32
	var hN, hO, hP, cs, hQ, hR, hS, ct, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, t, aJ, u, a4, B, kE, h6, kF, h7, kG, kH int32
	var kI, h8, kJ, kK, kL, kM, a5, h9, ia, ib, ic, id, ie, ig, kN, cu int32
	var ih, ii, cv, dB, cw, dC, ij, bp, a6, ik, il, kO, o, q, n, r int32
	var cx, im, in, cy, io, ip, cz, iq, ir, kP, is, bL, cA, al, kQ, it int32
	var iu int32
	var dD, cB, bM, dE, cC int64
	_, _ = jt, jD
	bq = 0
	iv = m.G0
	b = iv - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iw {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 7:
		goto a9
	default:
		it = b
		iu = bq
	}
ba:
	m.G0 = it + 48
	return iu
c:
	kQ = *(*int32)(unsafe.Add(a, uint32(al)+44))
	it = al
	iu = kQ
	goto ba
m:
	*(*int32)(unsafe.Add(a, uint32(bL)+56)) = -1
	Fn6268(m, bL)
	a = m.M
	al = cA
	goto c
a:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if cx == 0 {
		goto n
	}
	im = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < im {
		goto n
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = in
	if in != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
n:
	cy = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if cy == 0 {
		goto o
	}
	io = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < io {
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ip
	if ip != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
o:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if cz == 0 {
		goto p
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iq {
		goto p
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ir
	if ir != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
p:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if kP == 0 {
		bL = o
		cA = n
		goto m
	}
	Fn6696(m, 0)
	a = m.M
	is = m.G1
	Fn6255(m, is+45833, r, is+2714)
	a = m.M
	bL = o
	cA = n
	goto m
i:
	ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6)+44)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < il {
		bL = bp
		cA = a6
		goto m
	}
	kO = m.G5
	*(*int32)(unsafe.Add(a, uint32(kO))) = il + 1
	bL = bp
	cA = a6
	goto m
af:
	if 1073741823 < dC {
		bp = cv
		a6 = cw
		goto i
	}
	ij = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ij
	if ij != 0 {
		bp = cv
		a6 = cw
		goto i
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	bp = cv
	a6 = cw
	goto i
d:
	if B == 0 {
		bp = t
		a6 = u
		goto i
	}
	kE = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[66])))
	kF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if h7 != 0 {
		goto bb
	}
	kG = m.Env.PyObject_Call(m, B, h6, int32(0))
	a = m.M
	a5 = kG
ag:
	h9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	ib = 220
	if a5 == 0 {
		o = t
		q = aJ
		n = u
		r = ib
		goto a
	}
	ic = Fn6701(m, t, a5, u+44)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < id {
		goto ai
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ie
	if ie != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	if ic == 1 {
		goto bc
	}
	if ic != 0 {
		o = t
		q = aJ
		n = u
		r = ib
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(u)+44))
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(ig)))
	cv = t
	dB = ig
	cw = u
	dC = kN
	goto af
aj:
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	t = h0
	aJ = h1
	u = h2
	a4 = h3
	B = h4
	goto d
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if cq == 0 {
		goto q
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hK {
		goto q
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hL
	if hL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
q:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = hM
	cr = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cr == hM {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hN {
		goto r
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hO
	if hO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
r:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = hP
	cs = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if cs == hP {
		goto s
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hQ {
		goto s
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hR
	if hR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bK
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = hT
	if ct == hT {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	if aH == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if aI == 0 {
		t = aG
		aJ = ag
		u = l
		a4 = bm
		B = bn
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hY {
		t = aG
		aJ = ag
		u = l
		a4 = bm
		B = bn
		goto d
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hZ
	if hZ != 0 {
		t = aG
		aJ = ag
		u = l
		a4 = bm
		B = bn
		goto d
	}
	h0 = aG
	h1 = ag
	h2 = l
	h3 = bm
	h4 = bn
	h5 = aI
	goto aj
f:
	hD = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	co = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = bo
	if co == 0 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hE {
		goto v
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hF
	if hF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	cp = 220
	if ak == 0 {
		o = ah
		q = Z
		n = ai
		r = cp
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hI {
		o = ah
		q = Z
		n = ai
		r = cp
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hJ
	if hJ != 0 {
		o = ah
		q = Z
		n = ai
		r = cp
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	o = ah
	q = Z
	n = ai
	r = cp
	goto a
x:
	kv = m.G26
	if Y == kv {
		goto ak
	}
	kw = m.G14
	if Y == kw {
		goto ak
	}
	kx = m.G5
	if Y != kx {
		goto be
	}
ak:
	ky = m.G26
	dz = base.B2i32(Y == ky)
bf:
	hB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hB {
		goto al
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hC
	if hC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
al:
	if dz < 0 {
		ah = aG
		Z = ag
		ai = l
		bo = bK
		aj = aH
		ak = aI
		goto f
	}
	if dz != 0 {
		goto bd
	}
	kA = m.Env.PyThreadState_Get(m)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(l)+36))
	kD = *(*int32)(unsafe.Add(a, uint32(l)+40))
	Fn6286(m, kA, kB, kC, kD)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = dA
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = dA
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = dA
	ah = aG
	Z = ag
	ai = l
	bo = bK
	aj = aH
	ak = aI
	goto f
b:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cl == 0 {
		goto y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		goto y
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hk
	if hk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
y:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cm == 0 {
		goto z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hl {
		goto z
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hm
	if hm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cn == 0 {
		goto A
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hn {
		goto A
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ho
	if ho != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
A:
	hp = m.G1
	Fn6255(m, hp+45679, p, hp+2714)
	a = m.M
	Fn6697(m, h, d+32, d+36, d+40)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ki
	bl = m.Env.PyTuple_FromArray(m, d+20, int32(3))
	a = m.M
	if bl == 0 {
		ah = f
		Z = h
		ai = d
		bo = i
		aj = j
		ak = k
		goto f
	}
	kj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(kj)+64))
	if hq != 0 {
		goto bg
	}
	kk = m.Env.PyObject_Call(m, g, bl, int32(0))
	a = m.M
	a3 = kk
am:
	hs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hs {
		goto an
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ht
	if ht != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hu {
		goto ao
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hv
	if hv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ao:
	if a3 == 0 {
		ah = f
		Z = h
		ai = d
		bo = i
		aj = j
		ak = k
		goto f
	}
	hw = Fn6701(m, f, a3, d+44)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hx {
		goto ap
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hy
	if hy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ap:
	if hw == 1 {
		goto bh
	}
	if hw != 0 {
		ah = f
		Z = h
		ai = d
		bo = i
		aj = j
		ak = k
		goto f
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hz
	aG = f
	ag = h
	Y = kr
	l = d
	bm = e
	bn = hz
	bK = i
	aH = j
	aI = k
	goto x
j:
	if aE == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aD == 0 {
		goto C
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hf {
		goto C
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hg
	if hg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	if aF == 0 {
		t = ay
		aJ = az
		u = aA
		a4 = aB
		B = aC
		goto d
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hh {
		t = ay
		aJ = az
		u = aA
		a4 = aB
		B = aC
		goto d
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hi
	if hi == 0 {
		h0 = ay
		h1 = az
		h2 = aA
		h3 = aB
		h4 = aC
		h5 = aF
		goto aj
	}
	t = ay
	aJ = az
	u = aA
	a4 = aB
	B = aC
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(bJ)+32)) = 0
	if 1073741823 < dy {
		ay = ce
		az = cf
		aA = bJ
		aB = cg
		aC = ch
		aD = ci
		aE = cj
		aF = ck
		goto j
	}
	hc = dy + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = hc
	if hc != 0 {
		ay = ce
		az = cf
		aA = bJ
		aB = cg
		aC = ch
		aD = ci
		aE = cj
		aF = ck
		goto j
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	ay = ce
	az = cf
	aA = bJ
	aB = cg
	aC = ch
	aD = ci
	aE = cj
	aF = ck
	goto j
e:
	if A == 0 {
		ay = l0
		az = l1
		aA = b
		aB = c
		aC = L
		aD = N
		aE = O
		aF = P
		goto j
	}
	j6 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[66])))
	j7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	if g1 != 0 {
		goto bi
	}
	j8 = m.Env.PyObject_Call(m, A, g0, int32(0))
	a = m.M
	a2 = j8
ar:
	g3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g3 {
		goto as
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g4
	if g4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	g5 = 222
	if a2 == 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = g5
		g = L
		i = N
		j = O
		k = P
		goto b
	}
	g6 = Fn6701(m, l0, a2, b+44)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g7 {
		goto at
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g8
	if g8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
at:
	if g6 == 1 {
		goto bj
	}
	if g6 != 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = g5
		g = L
		i = N
		j = O
		k = P
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(g9)))
	ce = l0
	cf = l1
	dx = g9
	bJ = b
	cg = c
	dy = kf
	ch = L
	ci = N
	cj = O
	ck = P
	goto aq
au:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	L = gU
	N = gV
	O = gW
	A = gX
	P = gY
	goto e
bk:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b9 == 0 {
		goto D
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
D:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ca == gG {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
E:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cb == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = bI
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gN
	if cc == gN {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
G:
	if as == 0 {
		goto H
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gQ {
		goto H
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gR
	if gR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	if ax == 0 {
		L = at
		N = au
		O = av
		A = bj
		P = aw
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gS {
		L = at
		N = au
		O = av
		A = bj
		P = aw
		goto e
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gT
	if gT != 0 {
		L = at
		N = au
		O = av
		A = bj
		P = aw
		goto e
	}
	gU = at
	gV = au
	gW = av
	gX = bj
	gY = aw
	gZ = ax
	goto au
g:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bk
	if b7 == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		goto I
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gz
	if gz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
I:
	if aa == 0 {
		goto J
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gA {
		goto J
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	if gB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	b8 = 222
	if af == 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = b8
		g = ab
		i = ac
		j = ad
		k = ae
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gC {
		f = l0
		h = l1
		d = b
		e = c
		p = b8
		g = ab
		i = ac
		j = ad
		k = ae
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gD
	if gD != 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = b8
		g = ab
		i = ac
		j = ad
		k = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = l0
	h = l1
	d = b
	e = c
	p = b8
	g = ab
	i = ac
	j = ad
	k = ae
	goto b
K:
	jX = m.G26
	if X == jX {
		goto av
	}
	jY = m.G14
	if X == jY {
		goto av
	}
	jZ = m.G5
	if X != jZ {
		goto bl
	}
av:
	j0 = m.G26
	dv = base.B2i32(X == j0)
bm:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gv {
		goto aw
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	if gw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if dv < 0 {
		aa = as
		bk = bI
		ab = at
		ac = au
		ad = av
		ae = aw
		af = ax
		goto g
	}
	if dv != 0 {
		goto bk
	}
	j2 = m.Env.PyThreadState_Get(m)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6286(m, j2, j3, j4, j5)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	aa = as
	bk = bI
	ab = at
	ac = au
	ad = av
	ae = aw
	af = ax
	goto g
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == 0 {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	gi = m.G1
	Fn6255(m, gi+45679, bh, gi+2714)
	a = m.M
	Fn6697(m, l1, b+40, b+36, b+32)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jK
	bi = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if bi == 0 {
		aa = Q
		bk = R
		ab = S
		ac = T
		ad = U
		ae = V
		af = W
		goto g
	}
	jL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(jL)+64))
	if gj != 0 {
		goto bn
	}
	jM = m.Env.PyObject_Call(m, K, bi, int32(0))
	a = m.M
	a1 = jM
ax:
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	gn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
az:
	if a1 == 0 {
		aa = Q
		bk = R
		ab = S
		ac = T
		ad = U
		ae = V
		af = W
		goto g
	}
	gq = Fn6701(m, l0, a1, b+44)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aA:
	if gq == 1 {
		goto bo
	}
	if gq != 0 {
		aa = Q
		bk = R
		ab = S
		ac = T
		ad = U
		ae = V
		af = W
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gt
	X = jT
	as = Q
	bI = R
	at = S
	au = T
	av = U
	bj = gt
	aw = V
	ax = W
	goto K
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Q = f7
	R = f8
	S = f9
	T = ga
	U = gb
	K = gc
	V = gd
	W = ge
	bh = gf
	goto h
M:
	f7 = dn
	f8 = do
	f9 = dp
	ga = dq
	gb = dr
	gc = ds
	gd = dt
	ge = du
	gf = 224
	goto aB
bp:
	jG = m.G4
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.Env.PyErr_SetObject(m, jH, e2)
	a = m.M
	f = l0
	h = l1
	d = b
	e = c
	p = dd
	g = s
	i = w
	j = x
	k = y
	goto b
k:
	dm = 222
	f5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f5 {
		f = l0
		h = l1
		d = b
		e = c
		p = dm
		g = aW
		i = aX
		j = aY
		k = a0
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f6
	if f6 != 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = dm
		g = aW
		i = aX
		j = aY
		k = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	f = l0
	h = l1
	d = b
	e = c
	p = dm
	g = aW
	i = aX
	j = aY
	k = a0
	goto b
bq:
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetObject(m, jF, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aW = s
	aX = w
	aY = x
	aZ = aq
	a0 = y
	goto k
br:
	f2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f2 + 49480
	jB = m.G17
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, f2+67619, b+16)
	a = m.M
	b5 = 224
	if z == 0 {
		Q = H
		R = I
		S = C
		T = D
		U = E
		K = F
		V = G
		W = J
		bh = b5
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		Q = H
		R = I
		S = C
		T = D
		U = E
		K = F
		V = G
		W = J
		bh = b5
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f4
	if f4 != 0 {
		Q = H
		R = I
		S = C
		T = D
		U = E
		K = F
		V = G
		W = J
		bh = b5
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	Q = H
	R = I
	S = C
	T = D
	U = E
	K = F
	V = G
	W = J
	bh = b5
	goto h
bs:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto N
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < f0 {
		goto N
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = f1
	if f1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Q = H
	R = I
	S = C
	T = D
	U = E
	K = F
	V = G
	W = J
	bh = 224
	goto h
aC:
	if bA == 0 {
		goto O
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fU {
		goto O
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fV
	if fV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	if bB == 0 {
		goto P
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fW {
		goto P
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fX
	if fX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	if bH == 0 {
		L = bC
		N = bD
		O = bE
		A = bF
		P = bG
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fY {
		L = bC
		N = bD
		O = bE
		A = bF
		P = bG
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fZ
	if fZ == 0 {
		gU = bC
		gV = bD
		gW = bE
		gX = bF
		gY = bG
		gZ = bH
		goto au
	}
	L = bC
	N = bD
	O = bE
	A = bF
	P = bG
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = jj
bt:
	aU = *(*int32)(unsafe.Add(a, uint32(dg)))
	if aU == 0 {
		goto bu
	}
	jk = m.G5
	if aU != jk {
		goto bv
	}
bu:
	fu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if fu != 0 {
		dg = fu
		goto bt
	}
	dh = 0
	H = dh
	I = dh
	J = dh
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[67])))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	jo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jp = m.Env.PyObject_SetItem(m, jo, jn, bZ)
	a = m.M
	if fx <= jp {
		goto bx
	}
	f7 = H
	f8 = I
	f9 = C
	ga = D
	gb = E
	gc = F
	gd = G
	ge = J
	gf = 223
	goto aB
aE:
	ja = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jb = m.G32
	if ja == jb {
		goto by
	}
	bU = -2147483648
	ap = 0
	aP = ao
	bV = eG
R:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	aQ = Fn6235(m, aP, bV, bU, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	if ap == dc {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto aF
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e0
	dd = 222
	if aQ == e0 {
		f = l0
		h = l1
		d = b
		e = c
		p = dd
		g = s
		i = w
		j = x
		k = y
		goto b
	}
	jc = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[68])))
	aR = m.Env.X_PyType_Lookup(m, e1, e2)
	a = m.M
	if aR == 0 {
		goto bp
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jd)+136))
	if e3 != 0 {
		goto bz
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e4 {
		aq = aR
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = e4 + 1
	aq = aR
aG:
	je = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[69])))
	aS = m.Env.X_PyType_Lookup(m, e6, e7)
	a = m.M
	if aS == 0 {
		goto bq
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+136))
	if e9 != 0 {
		goto bA
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fa {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fa + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = aS
	fb = e8
bC:
	jg = m.G32
	if fb == jg {
		goto bD
	}
	by = aT
	bc = 0
	fg = eG
	fh = -2147483648
bE:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	bd = Fn6235(m, by, fg, fh, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	if bc == df {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
T:
	fk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aH:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	if bd == fm {
		aW = s
		aX = w
		aY = x
		aZ = aq
		a0 = y
		goto k
	}
	fn = Fn6701(m, l0, bd, b+44)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if fn == 1 {
		goto bF
	}
	if fn != 0 {
		aW = s
		aX = w
		aY = x
		aZ = aq
		a0 = y
		goto k
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bZ = jh
	bz = ji
	C = s
	D = w
	E = x
	F = aq
	G = y
	goto Q
U:
	c9 = 220
	eQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eQ {
		o = l0
		q = l1
		n = b
		r = c9
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eR
	if eR != 0 {
		o = l0
		q = l1
		n = b
		r = c9
		goto a
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	o = l0
	q = l1
	n = b
	r = c9
	goto a
bG:
	i8 = m.G4
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetObject(m, i9, ed)
	a = m.M
	bw = v
	goto U
l:
	eO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eO {
		goto aJ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eP
	if eP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aJ:
	if ba != 0 {
		bw = ba
		goto U
	}
	o = l0
	q = l1
	n = b
	r = 220
	goto a
bH:
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetObject(m, i7, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aO = an
	ba = v
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aK:
	eG = b + 24
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c4 = iU
bI:
	aN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if aN == 0 {
		goto bJ
	}
	iV = m.G5
	if aN != iV {
		goto bK
	}
bJ:
	eH = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if eH != 0 {
		c4 = eH
		goto bI
	}
	c5 = 0
	w = c5
	x = c5
	y = c5
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[70])))
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eK
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i0 = m.Env.PyObject_SetItem(m, iZ, iY, bT)
	a = m.M
	if eK <= i0 {
		goto bM
	}
	f = l0
	h = l1
	d = b
	e = c
	p = 221
	g = s
	i = w
	j = x
	k = y
	goto b
aL:
	iM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iN = m.G32
	if iM == iN {
		goto bN
	}
	a7 = 0
	bs = am
	d6 = -2147483648
	d7 = b + 24
bO:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	v = Fn6235(m, bs, d7, d6, c2)
	a = m.M
	if a7 == c2 {
		goto W
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ea {
		goto aM
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb
	if eb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if v != 0 {
		goto bP
	}
	o = l0
	q = l1
	n = b
	r = 220
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto bQ
	}
	o = l0
	q = l1
	n = b
	r = 220
	goto a
a8:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cC
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cC
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cC
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	if l2 == 0 {
		ah = l0
		Z = l1
		ai = b
		bo = cZ
		aj = c0
		ak = c1
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dZ {
		aG = l0
		ag = l1
		Y = l2
		l = b
		bm = c
		bn = dY
		bK = cZ
		aH = c0
		aI = c1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dZ + 1
	aG = l0
	ag = l1
	Y = l2
	l = b
	bm = c
	bn = dY
	bK = cZ
	aH = c0
	aI = c1
	goto x
a7:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dE
	cV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dE
	cX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dE
	if l2 != 0 {
		goto bR
	}
	f = l0
	h = l1
	d = b
	e = c
	p = 222
	g = cW
	i = cY
	j = cV
	k = cX
	goto b
a6:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bM
	cO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bM
	dU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iI
	cR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cS
	cU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bM
	if l2 == cS {
		aa = cR
		bk = cT
		ab = cN
		ac = cO
		ad = cP
		ae = cQ
		af = cU
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dV {
		X = l2
		as = cR
		bI = cT
		at = cN
		au = cO
		av = cP
		bj = dU
		aw = cQ
		ax = cU
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV + 1
	X = l2
	as = cR
	bI = cT
	at = cN
	au = cO
	av = cP
	bj = dU
	aw = cQ
	ax = cU
	goto K
a5:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cB
	dO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cB
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cB
	dS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cB
	if l2 == 0 {
		dn = dQ
		do = dT
		dp = dN
		dq = dP
		dr = dM
		ds = dR
		dt = dO
		du = dS
		goto M
	}
	bA = dQ
	bB = dT
	bC = dN
	bD = dP
	bE = dM
	bF = dR
	bG = dO
	bH = dS
	goto aC
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dD
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dD
	cL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	if l2 == 0 {
		aW = cH
		aX = cJ
		aY = cK
		aZ = cL
		a0 = cM
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dL {
		bZ = l2
		bz = cI
		C = cH
		D = cJ
		E = cK
		F = cL
		G = cM
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dL + 1
	bZ = l2
	bz = cI
	C = cH
	D = cJ
	E = cK
	F = cL
	G = cM
	goto Q
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 == 0 {
		aO = cF
		ba = cG
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dK {
		bT = l2
		s = cF
		bu = cG
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dK + 1
	bT = l2
	s = cF
	bu = cG
	goto V
a2:
	ix = m.G5
	if l2 == ix {
		goto bS
	}
	dF = 219
	if l2 == 0 {
		o = l0
		q = l1
		n = b
		r = dF
		goto a
	}
	iy = m.G1
	iz = m.G16
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+68209)
	a = m.M
	o = l0
	q = l1
	n = b
	r = dF
	goto a
bS:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[71])))
	cD = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[72])))
	iC = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, iB, cD, iC)
	a = m.M
	if br == dG {
		goto bT
	}
	dI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dI {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dI + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	am = br
	goto aL
bT:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aN
	}
	iD = m.G20
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dJ, iE)
	a = m.M
	if iF != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	o = l0
	q = l1
	n = b
	r = 220
	goto a
aN:
	cE = Fn6258(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	if cE != 0 {
		am = cE
		goto aL
	}
	o = l0
	q = l1
	n = b
	r = 220
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dW {
		ay = l0
		az = l1
		aA = b
		aB = c
		aC = cW
		aD = cY
		aE = cV
		aF = cX
		goto j
	}
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dX
	ce = l0
	cf = l1
	dx = l2
	bJ = b
	cg = c
	dy = dX
	ch = cW
	ci = cY
	cj = cV
	ck = cX
	goto aq
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d0 {
		bp = l0
		a6 = b
		goto i
	}
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d1
	cv = l0
	dB = l2
	cw = b
	dC = d1
	goto af
bN:
	bN = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d2 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2 + 1
bW:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d3 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO
	d4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d4 {
		goto aO
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d5
	if d5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aO:
	a7 = bN
	bs = bO
	d6 = 1
	d7 = b + 20
	goto bO
bP:
	iO = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[68])))
	aK = m.Env.X_PyType_Lookup(m, ec, ed)
	a = m.M
	if aK == 0 {
		goto bG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iP)+136))
	if ee != 0 {
		goto bY
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ef {
		an = aK
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef + 1
	an = aK
aP:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	iQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[69])))
	aL = m.Env.X_PyType_Lookup(m, ei, ej)
	a = m.M
	if aL == eh {
		goto bH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+136))
	if el != 0 {
		goto bZ
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = em + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	en = ek
	aM = aL
b1:
	iS = m.G32
	if en == iS {
		goto b2
	}
	a8 = 0
	bt = aM
	es = b + 24
	et = -2147483648
b3:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = Fn6235(m, bt, es, et, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	if a8 == c3 {
		goto X
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aQ:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	if a9 == ey {
		aO = an
		ba = v
		goto l
	}
	ez = Fn6701(m, l0, a9, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if ez == 1 {
		goto b4
	}
	if ez != 0 {
		aO = an
		ba = v
		goto l
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bT = iT
	s = an
	bu = v
	goto V
bY:
	eg = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, aK, v, ec)
	a = m.M
	if eg == 0 {
		bw = v
		goto U
	}
	an = eg
	goto aP
bZ:
	bP = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, aL, v, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	if bP == 0 {
		aO = an
		ba = v
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	en = iR
	aM = bP
	goto b1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eo {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eo + 1
b5:
	ep = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ep {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ep + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		goto aS
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	a8 = bQ
	bt = bR
	es = b + 20
	et = 1
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bS == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	al = b
	goto c
bK:
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eI + 1
b7:
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eJ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eJ + 1
b8:
	iW = m.Env.PyException_GetTraceback(m, aN)
	a = m.M
	w = aN
	x = c6
	y = iW
	goto bL
bM:
	eL = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[71])))
	c7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[72])))
	i2 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, i1, c7, i2)
	a = m.M
	if bv == 0 {
		goto b9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eM {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eM + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	ao = bv
	goto aE
b9:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto aT
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, eN, i4)
	a = m.M
	if i5 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	f = l0
	h = l1
	d = b
	e = c
	p = 222
	g = s
	i = w
	j = x
	k = y
	goto b
aT:
	c8 = Fn6258(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c8
	if c8 != 0 {
		ao = c8
		goto aE
	}
	f = l0
	h = l1
	d = b
	e = c
	p = 222
	g = s
	i = w
	j = x
	k = y
	goto b
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
by:
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eT + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	da = 1
	db = b + 20
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		bU = da
		ap = bx
		aP = bb
		bV = db
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		bU = da
		ap = bx
		aP = bb
		bV = db
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bU = da
	ap = bx
	aP = bb
	bV = db
	goto R
bz:
	e5 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, aR, aQ, e1)
	a = m.M
	if e5 == 0 {
		f = l0
		h = l1
		d = b
		e = c
		p = dd
		g = s
		i = w
		j = x
		k = y
		goto b
	}
	aq = e5
	goto aG
bA:
	bW = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, aS, aQ, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	if bW == 0 {
		aW = s
		aX = w
		aY = x
		aZ = aq
		a0 = y
		goto k
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aT = bW
	fb = jf
	goto bC
bD:
	bX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fc {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fc + 1
ce:
	fd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fd {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fd + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	fe = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aU:
	by = bX
	bc = de
	fg = b + 20
	fh = 1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	al = b
	goto c
bv:
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fv + 1
cg:
	di = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fw + 1
ch:
	jl = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	H = di
	I = aU
	J = jl
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	if b0 == 0 {
		fz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = fz + 79553
		jr = m.G17
		js = *(*int32)(unsafe.Add(a, uint32(jr)))
		jt = m.Env.PyErr_Format(m, js, fz+67619, b)
		a = m.M
		dn = H
		do = I
		dp = C
		dq = D
		dr = E
		ds = F
		dt = G
		du = J
		goto M
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fA {
		z = b0
		fC = fy
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fA + 1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	z = jv
	fC = fB
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	jw = *(*int32)(unsafe.Add(a, uint32(fC)+28))
	if jw == 0 {
		goto br
	}
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jy = m.G32
	if jx == jy {
		goto cj
	}
	ar = 0
	aV = z
	b1 = b + 24
	b2 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jA
	fH = 0
	bg = Fn6235(m, aV, b1, b2, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	if ar == fH {
		goto ab
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto ab
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fK {
		goto aV
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fL
	if fL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aV:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fM
	if bg == fM {
		goto bs
	}
	fN = Fn6701(m, l0, bg, b+44)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto aW
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if fN == 1 {
		goto ck
	}
	if fN != 0 {
		dn = H
		do = I
		dp = C
		dq = D
		dr = E
		ds = F
		dt = G
		du = J
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fQ {
		goto aX
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = fR
	if fR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bA = H
	bB = I
	bC = C
	bD = D
	bE = E
	bF = F
	bG = G
	bH = J
	goto aC
cj:
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fD + 1
cl:
	fE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fE + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	dj = 2
	dk = b + 20
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		ar = be
		aV = bf
		b1 = dk
		b2 = dj
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		ar = be
		aV = bf
		b1 = dk
		b2 = dj
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ar = be
	aV = bf
	b1 = dk
	b2 = dj
	goto aa
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b3 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	al = b
	goto c
bn:
	jN = m.G1
	jO = m.Env.Py_EnterRecursiveCall(m, jN+14034)
	a = m.M
	if jO != 0 {
		goto aY
	}
	gk = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, K, bi, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gk != 0 {
		a1 = gk
		goto ax
	}
	jP = m.Env.PyErr_Occurred(m)
	a = m.M
	if jP != 0 {
		goto aY
	}
	jQ = m.G1
	jR = m.G24
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	m.Env.PyErr_SetString(m, jS, jQ+53068)
	a = m.M
aY:
	a1 = 0
	goto ax
bo:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	jV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jV
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	jW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	al = b
	goto c
bl:
	j1 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dv = j1
	goto bm
bi:
	j9 = m.G1
	ka = m.Env.Py_EnterRecursiveCall(m, j9+14034)
	a = m.M
	if ka != 0 {
		goto aZ
	}
	g2 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, A, g0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g2 != 0 {
		a2 = g2
		goto ar
	}
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb != 0 {
		goto aZ
	}
	kc = m.G1
	kd = m.G24
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	m.Env.PyErr_SetString(m, ke, kc+53068)
	a = m.M
aZ:
	a2 = 0
	goto ar
bj:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cd == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	al = b
	goto c
bg:
	kl = m.G1
	km = m.Env.Py_EnterRecursiveCall(m, kl+14034)
	a = m.M
	if km != 0 {
		goto a0
	}
	hr = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, g, bl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hr != 0 {
		a3 = hr
		goto am
	}
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn != 0 {
		goto a0
	}
	ko = m.G1
	kp = m.G24
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.Env.PyErr_SetString(m, kq, ko+53068)
	a = m.M
a0:
	a3 = 0
	goto am
bh:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ks
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = hA
	kt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kt
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hA
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	ku = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ku
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 6
	al = d
	goto c
be:
	kz = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	dz = kz
	goto bf
bb:
	kH = m.G1
	kI = m.Env.Py_EnterRecursiveCall(m, kH+14034)
	a = m.M
	if kI != 0 {
		goto a1
	}
	h8 = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, B, h6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if h8 != 0 {
		a5 = h8
		goto ag
	}
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ != 0 {
		goto a1
	}
	kK = m.G1
	kL = m.G24
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	m.Env.PyErr_SetString(m, kM, kK+53068)
	a = m.M
a1:
	a5 = 0
	goto ag
bc:
	*(*int64)(unsafe.Add(a, uint32(a4)+32)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cu == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ih {
		goto ae
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ii
	if ii != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = 7
	al = u
	goto c
}
func Fn7295(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, O, P, s, h, Q, R int32
	var S, T, U, V, W, X, Y, t, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, u, f, ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar int32
	var as, at, au, av, aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, x, l, aJ, aK, aL, aM, aN, y, e, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, d, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, A, n, bd, be, bf, bg, B, C, D int32
	var p, E, q, F, G, o int32
	var bh, bi, bj int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	s = Fn7313(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	t = Fn7313(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	u = Fn7313(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	v = Fn7313(m, b+32, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bi = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	w = Fn7313(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	x = Fn7313(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	y = Fn7313(m, b+20, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	z = Fn7313(m, b+16, b+48, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	A = Fn7313(m, b+12, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	bj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bj, int64(32))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	B = Fn7313(m, b+8, b+48, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, aq, hf, x, bL, bM, cS, bN, cT, bO, cU, bP, cV, bQ, cW int32
	var bR, cX, bS, cY, bT, cZ, bU, hg, hh, hi, bV, c0, hj, bW, c1, hk int32
	var bX, c2, hl, bY, c3, c4, a0, c5, ar, hm, bZ, hn, b0, ho, b1, c6 int32
	var b2, c7, b3, c8, b4, c9, b5, da, b6, db, b7, dc, b8, dd, hp, b9 int32
	var de, hq, ca, df, hr, cb, dg, hs, cc, dh, di, a1, dj, as, ht, dk int32
	var dl, hu, hv, hw, i, d, c, hx, hy, at, e, l, dm, dn, hz, hA int32
	var hB, do, hC, dp, dq, dr, ds, ab, dt, du, au, dv, dw, dx, hD, dy int32
	var hE, hF, hG, dz, hH, hI, dA, hJ, hK, dB, dC, cd, G, dD, dE, hL int32
	var hM, ce, cf, dF, dG, hN, A, ac, H, dH, o, j, cg, hO, hP, av int32
	var dI, dJ, aw, dK, dL, dM, dN, dO, hQ, hR, ad, ax, dP, dQ, ch, ci int32
	var dR, dS, B, a2, I, a3, a4, dT, dU, dV, dW, dX, dY, dZ, g, f int32
	var hS, hT, hU, hV, d0, d1, d2, d3, d4, p, d5, d6, hW, hX, d7, d8 int32
	var d9, cj, a5, hY, ea, eb, hZ, h0, a6, ck, ec, ed, ee, ef, eg, eh int32
	var ae, ay, w, ei, ej, ek, el, em, en, h1, eo, ep, h2, h3, h4, eq int32
	var h5, er, h6, az, es, et, eu, cl, aA, ev, h7, h8, a7, cm, ew, ex int32
	var ey, ez, eA, eB, aB, af, ag, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, cn, eM, eN, eO, eP, n, co, a8, h9, q, cp, ia, ib, eQ, ah int32
	var ic, cq, eR, cr, eS, cs, eT, id, ct, cu, eU, eV, eW, ie, ig, ih int32
	var eX, eY, eZ, e0, ii, ij, ik, ai, aC, e1, e2, cv, cw, e3, e4, a9 int32
	var J, C, ba, aj, e5, e6, e7, e8, e9, fa, r, fb, fc, fd, fe, ff int32
	var il, fg, fh, fi, bb, fj, k, fk, im, fl, in, io, ip, fm, iq, ir int32
	var fn, is, it, fo, fp, fq, D, fr, fs, ft, iu, iv, cx, fu, fv, iw int32
	var ak, cy, aD, z, K, cz, ix, iy, bc, fw, fx, fy, iz, iA, aE, aF int32
	var fz, fA, cA, cB, fB, fC, E, L, bd, be, N, fD, fE, fF, fG, iB int32
	var cC, iC, cD, fH, fI, bf, al, fJ, fK, iD, iE, fL, fM, cE, cF, fN int32
	var fO, fP, fQ, fR, cG, aG, fS, am, fT, fU, fV, fW, cH, bg, fX, fY int32
	var fZ, f0, bh, bi, aH, f1, f2, f3, iF, iG, aI, aJ, f4, f5, cI, cJ int32
	var f6, f7, O, F, bj, bk, P, f8, f9, ga, gb, iH, cK, iI, iJ, gc int32
	var gd, ge, bl, cL, cM, gf, gg, y, gh, gi, aK, aL, aM, aN, aO, aP int32
	var aQ, cN, gj, gk, gl, gm, s, t, u, v, gn, Q, R, S, T, U int32
	var V, gp, aR, aS, aT, aU, aV, aW, aX, gq, gr, W, X, bm, Y, bn int32
	var bo, gs, gt, gu, gv, gw, gx, an, ao, ap, bp, gy, gz, gA, gB, gC int32
	var gD, cO, iK, bq, br, cP, bs, cQ, gE, Z, h, aa, gF, gG, bt, gH int32
	var gI, bu, gJ, gK, bv, gL, gM, bw, gN, gO, bx, gP, gQ, by, gR, gS int32
	var bz, gT, gU, bA, gV, gW, cR, bB, iL, iM, iN, bC, gX, gY, bD, gZ int32
	var g0, bE, g1, g2, bF, g3, g4, bG, g5, g6, bH, g7, g8, bI, g9, ha int32
	var bJ, hb, hc, hd, aY, aZ int32
	var bK, iO, iP, iQ, iR int64
	var iS float64
	_, _, _, _, _ = ht, hw, hG, ip, iN
	he = m.G0
	b = he - 192
	m.G0 = b
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	aq = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hf
	iO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto n
	}
	if bL == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 3894
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 29060
	ht = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a7
	}
	dk = as + 7696
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	if l2 < 3 {
		goto a9
	}
	dl = 8
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, as+106516, b)
	a = m.M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bD == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bE == 0 {
		goto p
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g1 {
		goto p
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g2
	if g2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g5 {
		goto r
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g6
	if g6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g7 {
		goto s
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g8
	if g8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bJ == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
u:
	hd = m.G1
	Fn8862(m, hd+3884, 522, hd+1770)
	a = m.M
	aY = 0
	aZ = b
i:
	m.G0 = aZ + 192
	return aY
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC == 0 {
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto h
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 3894
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29060
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bB+106516, b+64)
	a = m.M
	goto n
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	at = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dn + 1
bb:
	hz = m.G5
	hA = m.G14
	hB = m.G26
	do = base.B2i32(e == hB) | (base.B2i32(e == hA) | base.B2i32(e == hz))
	if do != 1 {
		goto bc
	}
	hC = m.G26
	dr = base.B2i32(e == hC)
bd:
	if dr != 0 {
		goto be
	}
	g = 0
	f = l
w:
	hS = m.G26
	if at == hS {
		goto an
	}
	hT = m.G14
	if at == hT {
		goto an
	}
	hU = m.G5
	if at != hU {
		goto bf
	}
an:
	hV = m.G26
	d2 = base.B2i32(at == hV)
bg:
	if d2 == 0 {
		goto bh
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	d4 = 0
	p = m.Env.PyList_New(m, d4)
	a = m.M
	if p != 0 {
		goto bj
	}
	d5 = 0
	aR = d4
	aS = d5
	aT = f
	aU = d5
	aV = c
	aW = g
	aX = 548
ao:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gq {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gr
	if gr != 0 {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	W = aR
	X = aS
	bm = aT
	Y = aU
	bn = aW
	bo = aX
x:
	if Y == 0 {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gs {
		goto y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gt
	if gt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	an = bn
	ao = bo
	ap = bm
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bp == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	gA = m.G1
	Fn8862(m, gA+3884, ao, gA+1770)
	a = m.M
	gB = 0
	gC = b
	gD = an
	cO = ap
bk:
	iK = *(*int32)(unsafe.Add(a, uint32(cO)))
	bq = gB
	br = gC
	cP = iK
	bs = gD
	cQ = cO
bl:
	if 1073741823 < cP {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	gE = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gE
	if gE != 0 {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	Z = bq
	h = br
	aa = bs
C:
	if aa == 0 {
		goto D
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gF {
		goto D
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gG
	if gG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if bt == 0 {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if bu == 0 {
		goto F
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto F
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if bv == 0 {
		goto G
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto G
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if bw == 0 {
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto H
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
H:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if bx == 0 {
		goto I
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gP {
		goto I
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gQ
	if gQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)+164))
	if by == 0 {
		goto J
	}
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gR {
		goto J
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gS
	if gS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if bz == 0 {
		goto K
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gT {
		goto K
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU
	if gU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bA == 0 {
		aY = Z
		aZ = h
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gV {
		aY = Z
		aZ = h
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gW
	if gW != 0 {
		aY = Z
		aZ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aY = Z
	aZ = h
	goto i
ae:
	switch l2 + -3 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto bm
	default:
		goto a6
	}
af:
	bU = 0
	hg = m.G1
	hh = Fn9023(m, l3, l1+l2<<2, b+96, bU, b+144, l2, bL, hg+3894, bU)
	a = m.M
	if hh < bU {
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hi != 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
bn:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hj != 0 {
		goto bp
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
bp:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hk != 0 {
		goto br
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
br:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hl != 0 {
		goto bt
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c3 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c4 != 0 {
		ar = c4
		goto bv
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	ar = a0
bv:
	if 2 < uint32(l2) {
		i = ar
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if hm != 0 {
		goto bx
	}
	cR = l2
	goto v
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cZ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	goto af
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	goto ag
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	goto ah
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	goto ai
ak:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cV + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	goto aj
al:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	goto ak
am:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	goto al
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	goto am
bx:
	bZ = l2 + 1
	if bZ == 3 {
		i = ar
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+144+bZ<<2)))
	if hn == 0 {
		cR = bZ
		goto v
	}
	b0 = l2 + 2
	if b0 == 3 {
		i = ar
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b+144+b0<<2)))
	if ho == 0 {
		cR = b0
		goto v
	}
	i = ar
	goto b
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < db {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = db + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dd + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	hp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hp != 0 {
		goto bJ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = de + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
bJ:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		goto bL
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = df + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hr != 0 {
		goto bN
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
bN:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hs != 0 {
		goto bP
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dh {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dh + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
bP:
	di = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if di != 0 {
		i = di
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	i = a1
	goto b
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < da {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = da + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b5
	goto ap
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c9 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c9 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	goto ar
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b2
	goto as
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto at
a7:
	dk = as + 8377
	goto a8
a9:
	dl = 3
	goto ba
c:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gp == 0 {
		W = Q
		X = R
		bm = S
		Y = T
		bn = U
		bo = V
		goto x
	}
	aR = Q
	aS = R
	aT = S
	aU = T
	aV = gp
	aW = U
	aX = V
	goto ao
a:
	gn = 0
	Q = gn
	R = gn
	S = s
	T = t
	U = u
	V = v
	goto c
au:
	s = l
	t = 0
	u = gl
	v = gm
	goto a
bc:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bd
	}
	gl = dp
	gm = 541
	goto au
L:
	cN = 0
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gk
	if gk != 0 {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	s = aO
	t = cN
	u = aP
	v = aQ
	goto a
be:
	ds = 0
	ab = m.Env.PySequence_List(m, l)
	a = m.M
	if ab == 0 {
		gl = ds
		gm = 542
		goto au
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto av
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	au = m.Env.PyNumber_InPlaceAdd(m, ab, hy)
	a = m.M
	if au == 0 {
		s = ab
		t = 0
		u = ds
		v = 543
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dx
	hD = m.G5
	if e == hD {
		dy = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dy + 21168
		hE = m.G4
		hF = *(*int32)(unsafe.Add(a, uint32(hE)))
		hG = m.Env.PyErr_Format(m, hF, dy+106776, b+48)
		a = m.M
		s = au
		t = 0
		u = dx
		v = 544
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G9
	hI = m.G1
	if dz == hH {
		goto bX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[128])))
	hJ = m.G10
	if dz != hJ {
		goto bY
	}
bX:
	hK = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hK
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		A = e
		ac = 1
		goto f
	}
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB + dC
	A = e
	ac = dC
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	if A != 0 {
		H = A
		dH = ac
		goto ax
	}
	an = 0
	ao = 544
	ap = au
	goto e
ax:
	o = 0
	j = au
M:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	hO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hP = Fn9090(m, H, hO, b+188, cg, cg, b+180, dH)
	a = m.M
	switch hP + 1 {
	case 0:
		aN = H
		aO = j
		aP = o
		aQ = 544
		goto L
	case 1:
		goto bZ
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if o == 0 {
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	aw = Fn9110(m, j, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	if aw != 0 {
		goto b0
	}
	aN = H
	aO = j
	aP = av
	aQ = 545
	goto L
ay:
	H = G
	dH = 0
	goto ax
bY:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	if dA == cd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dA, b+96, int32(-2147483647), int32(0))
	a = m.M
	if G != 0 {
		goto b2
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	an = dD
	ao = 544
	ap = au
	goto e
b1:
	hN = m.Env.PyObject_GetIter(m, e)
	a = m.M
	A = hN
	ac = cd
	goto f
b2:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hL = m.G13
	if dE == hL {
		goto ay
	}
	hM = m.G11
	if dE == hM {
		goto ay
	}
	ce = m.Env.PyObject_GetIter(m, G)
	a = m.M
	cf = 0
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		A = ce
		ac = cf
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		A = ce
		ac = cf
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = ce
	ac = cf
	goto f
bZ:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto az
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
b3:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G32
	if hQ == hR {
		goto b4
	}
	B = 0
	a2 = -2147483647
	I = c
	a3 = b + 100
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	a4 = Fn8850(m, I, a3, a2)
	a = m.M
	if B == 0 {
		goto P
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dW {
		goto aA
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dX
	if dX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	if a4 != 0 {
		goto b5
	}
	s = j
	t = dV
	u = o
	v = 546
	goto a
b0:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		o = av
		j = aw
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		o = av
		j = aw
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = av
	j = aw
	goto M
b4:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dP + 1
b6:
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ + 1
b7:
	ch = 2
	ci = b + 96
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = ad
	a2 = ch
	I = ax
	a3 = ci
	goto O
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		g = o
		f = a4
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		g = o
		f = a4
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	f = a4
	goto w
bf:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto bg
	}
	s = f
	t = d0
	u = g
	v = 547
	goto a
g:
	Q = aK
	R = p
	S = f
	T = aL
	U = g
	V = aM
	goto c
d:
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if gh <= 1073741823 {
		goto b8
	}
	Z = y
	h = b
	aa = g
	goto C
aB:
	a8 = b + 100
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = 0
	cp = h9
aC:
	if co != 0 {
		goto b9
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ib = m.G11
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ia != ib {
		goto ca
	}
	if eQ <= ah {
		goto aD
	}
	ic = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ic+ah<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eR < 1073741824 {
		cs = cq
		eT = eR
		goto aE
	}
	ct = ah
	cu = cq
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ct + 1
	aH = cu
cb:
	if q == 0 {
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f1 {
		goto Q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f2
	if f2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f3 + 1
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G32
	if iF == iG {
		goto cd
	}
	O = d
	F = 0
	bj = -2147483647
	bk = a8
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	P = Fn8850(m, O, bk, bj)
	a = m.M
	if F == 0 {
		goto S
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f8 {
		goto S
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f9
	if f9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	ga = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	if P == 0 {
		goto aH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH <= cK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cK + 1
	iI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cK<<2))) = P
	q = aH
	cp = 0
	goto aC
aI:
	Q = 0
	R = eN
	S = f
	T = eO
	U = g
	V = eP
	goto c
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
cf:
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h0 = m.G32
	if hZ == h0 {
		goto cg
	}
	eg = b + 100
	eh = -2147483647
	ae = 0
	ay = i
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	w = Fn8850(m, ay, eg, eh)
	a = m.M
	if ae == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	en = 551
	if w != 0 {
		goto ci
	}
	s = f
	t = ek
	u = g
	v = en
	goto a
bj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hW = m.G11
	if d6 == hW {
		goto cj
	}
	hX = m.G13
	if d6 != hX {
		goto ck
	}
cj:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d7 + 1
cl:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	n = l
	co = d8
	goto aB
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	d9 = 548
	cj = 0
	a5 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a5 == cj {
		eN = p
		eO = cj
		eP = d9
		goto aI
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	if ea != 0 {
		n = a5
		co = ea
		goto aB
	}
	aK = a5
	aL = cj
	aM = d9
	goto g
cg:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cm:
	ed = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ed {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ed + 1
cn:
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	eg = b + 96
	eh = 2
	ae = a6
	ay = ck
	goto ch
ci:
	h1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[129])))
	if w != eo {
		goto co
	}
	az = 1
j:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aL
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	if az == 0 {
		y = f
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	cl = 0
	aA = Fn9060(m, f, cl, cl)
	a = m.M
	if aA != 0 {
		goto cq
	}
	ev = 0
	aR = cl
	aS = ev
	aT = f
	aU = ev
	aV = d
	aW = g
	aX = 551
	goto ao
co:
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h2 = m.G27
	if ep != h2 {
		goto cr
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if h3&-6 != 8 {
		az = 0
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	az = base.B2i32(h6 == 1)
	goto j
cr:
	h4 = m.G25
	if ep == h4 {
		iS = *(*float64)(unsafe.Add(a, uint32(w)+8))
		az = base.F64_eq(iS, float64(1))
		goto j
	}
	eq = 0
	h5 = m.Env.PyObject_RichCompare(m, w, eo, int32(2))
	a = m.M
	er = Fn9087(m, h5)
	a = m.M
	if eq <= er {
		az = er
		goto j
	}
	Q = eq
	R = w
	S = f
	T = 0
	U = g
	V = en
	goto c
cq:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = m.G32
	if h7 == h8 {
		goto cs
	}
	eA = -2147483647
	eB = b + 100
	aB = d
	af = 0
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ag = Fn8850(m, aB, eB, eA)
	a = m.M
	if af == 0 {
		goto U
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto U
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	if ag != 0 {
		goto cu
	}
	an = g
	ao = 551
	ap = f
	goto e
cs:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ew {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ew + 1
cv:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ex + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto aO
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	eA = 2
	eB = b + 96
	aB = a7
	af = cm
	goto ct
cu:
	eJ = m.Env.PySequence_Contains(m, hx, ag)
	a = m.M
	if !(0 <= eJ) {
		eN = ag
		eO = eI
		eP = 551
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto aP
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	if eJ != 1 {
		y = f
		goto d
	}
	cn = 0
	eM = Fn9060(m, f, cn, cn)
	a = m.M
	if eM != 0 {
		gB = eM
		gC = b
		gD = g
		cO = f
		goto bk
	}
	s = f
	t = cn
	u = g
	v = 552
	goto a
aQ:
	cL = 548
	cM = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gf {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gg
	if gg != 0 {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aK = n
	aL = cM
	aM = cL
	goto g
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	bl = aH
	goto aQ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aj = Fn8850(m, J, ba, a9)
	a = m.M
	if C == 0 {
		goto V
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto V
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aR
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aj != 0 {
		goto cy
	}
	an = g
	ao = 548
	ap = f
	goto e
cz:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1 + 1
cA:
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e2 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = e2 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	cv = 2
	cw = b + 96
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a9 = cv
	J = ai
	C = aC
	ba = cw
	goto k
cC:
	if q != 0 {
		bl = q
		goto aQ
	}
	aK = n
	aL = 0
	aM = 548
	goto g
W:
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		goto aT
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	if q == 0 {
		goto X
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = m.G32
	if ii == ij {
		goto cz
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a9 = -2147483647
	J = ik
	C = 0
	ba = a8
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	goto W
b9:
	eU = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if eU != 0 {
		aH = eU
		goto cb
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == eV {
		goto W
	}
	ie = m.G15
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn8886(m, eW, ig)
	a = m.M
	if ih == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aE:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eT + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ct = id
	cu = cs
	goto aF
ca:
	if eQ <= ah {
		goto aD
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+ah<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eS {
		ct = ah
		cu = cr
		goto aF
	}
	cs = cr
	eT = eS
	goto aE
cy:
	r = Fn9110(m, f, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	if r == 0 {
		aN = aj
		aO = f
		aP = g
		aQ = 548
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto aU
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ff
	if do == ff {
		goto cD
	}
	il = m.G26
	fh = base.B2i32(e == il)
cE:
	if fh != 0 {
		goto cF
	}
	y = r
	goto d
cD:
	fg = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fg {
		fh = fg
		goto cE
	}
	an = g
	ao = 549
	ap = r
	goto e
cF:
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fi + 1
cG:
	bb = 550
	fj = 0
	k = m.Env.PyList_New(m, fj)
	a = m.M
	if k != 0 {
		goto cH
	}
	bh = fj
	bi = 0
Y:
	Q = bh
	R = c
	S = r
	T = bi
	U = g
	V = bb
	goto c
cH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fk
	im = m.G5
	if e == im {
		fl = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl + 23998
		in = m.G4
		io = *(*int32)(unsafe.Add(a, uint32(in)))
		ip = m.Env.PyErr_Format(m, io, fl+106776, b+32)
		a = m.M
		bh = fk
		bi = k
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iq = m.G9
	ir = m.G1
	if fm == iq {
		goto cI
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[130])))
	is = m.G10
	if fm != is {
		goto cJ
	}
cI:
	it = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = it
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fo {
		aD = 1
		z = e
		goto l
	}
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo + fp
	aD = fp
	z = e
l:
	K = 0
cK:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cz
	ix = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iy = Fn9090(m, z, ix, b+184, cz, b+176, cz, aD)
	a = m.M
	switch iy + 1 {
	case 0:
		al = K
		goto aW
	case 1:
		goto cL
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto Z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto Z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fx
	if fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fy {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fy + 1
cM:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G32
	if iz == iA {
		goto cN
	}
	E = 0
	L = d
	bd = -2147483647
	be = a8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	N = Fn8850(m, L, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	if E == 0 {
		goto ab
	}
	fD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fD {
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if N == 0 {
		al = bc
		goto aW
	}
	iB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB <= cC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cC + 1
	iC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(iC+cC<<2))) = N
	bf = 0
ac:
	if bf == 0 {
		K = bc
		goto cK
	}
	al = bc
aW:
	if al != 0 {
		goto cP
	}
ad:
	Q = z
	R = c
	S = r
	T = k
	U = g
	V = bb
	goto c
cJ:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fq
	if fn == fq {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	D = m.Env.PyObject_VectorcallMethod(m, fn, b+96, int32(-2147483647), int32(0))
	a = m.M
	if D != 0 {
		goto cR
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fr
	bh = fr
	bi = k
	goto Y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	cy = 0
	if ak == cy {
		bh = cy
		bi = k
		goto Y
	}
	aD = cy
	z = ak
	goto l
cQ:
	iw = m.Env.PyObject_GetIter(m, e)
	a = m.M
	ak = iw
	goto m
cR:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iu = m.G13
	if ft == iu {
		aD = fs
		z = D
		goto l
	}
	iv = m.G11
	if ft == iv {
		aD = fs
		z = D
		goto l
	}
	cx = m.Env.PyObject_GetIter(m, D)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		ak = cx
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		ak = cx
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cx
	goto m
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	am = Fn8850(m, aG, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	Fn8821(m, cG)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto aZ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fV {
		goto a0
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fW
	if fW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a0:
	cH = 0
	if am == cH {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	bg = Fn9110(m, r, am)
	a = m.M
	if bg == 0 {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		y = bg
		goto d
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		y = bg
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = bg
	goto d
cS:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fN + 1
cT:
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fO {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fO + 1
cU:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a2
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	fR = 2
	cG = cF
	aG = cE
	fS = b + 96
	goto aY
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto ad
cL:
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	Fn8821(m, K)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = m.G32
	if iD == iE {
		goto cS
	}
	fR = -2147483647
	cG = 0
	aG = c
	fS = a8
	goto aY
cN:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fz + 1
cV:
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA + 1
cW:
	cA = 2
	cB = b + 96
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fC
	if fC != 0 {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = aF
	L = aE
	bd = cA
	be = cB
	goto aa
cO:
	cD = m.Env.PyList_Append(m, k, N)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fH {
		bf = cD
		goto ac
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fI
	if fI != 0 {
		bf = cD
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bf = cD
	goto ac
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f4 + 1
cX:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
cY:
	cI = 2
	cJ = b + 96
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = aI
	F = aJ
	bj = cI
	bk = cJ
	goto R
aH:
	goto cx
ce:
	iJ = m.Env.PyList_Append(m, p, P)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gc {
		goto a4
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gd
	if gd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a4:
	ge = 0
	if iJ == ge {
		q = aH
		cp = ge
		goto aC
	}
	goto aH
b8:
	gi = gh + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = gi
	bq = y
	br = b
	cP = gi
	bs = g
	cQ = y
	goto bl
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, ea, je, b3, eb, cJ, ec, cK, ed, cL, jf, jg, cM, ee, cN int32
	var ef, b4, jh, ji, jj, cO, jk, jl, eg, cP, cQ, eh, jm, ei, ej, cR int32
	var aX, aY, jn, jo, jp, jq, ek, el, b5, cS, cT, em, jr, en, eo, aZ int32
	var js, cU, jt, ep, eq, er, es, et, e, eu, ev, ju, ew, cV, jv, ex int32
	var jw, jx, aQ, ey, ez, ad, eA, eB, eC, a6, jy, jz, jA, jB, g, eD int32
	var A, a7, eE, jC, jD, eF, eG, b6, X, jE, eH, eI, B, cW, r, ae int32
	var jF, jG, eJ, jH, cX, eK, cY, eL, cZ, eM, c0, eN, eO, jI, jJ, jK int32
	var eP, eQ, eR, eS, c1, eT, eU, eV, a8, jL, jM, jN, jO, f, eW, eX int32
	var s, a9, eY, jP, jQ, eZ, e0, b7, af, jR, e1, e2, t, c2, u, ag int32
	var jS, jT, e3, jU, c3, e4, c4, e5, c5, e6, c6, e7, e8, jV, jW, jX int32
	var e9, fa, fb, fc, c7, fd, fe, jY, i, ff, c8, d, ba, fg, jZ, j0 int32
	var fh, fi, b8, j1, fj, aR, j, c9, fk, b9, C, v, w, k, Y, j2 int32
	var j3, fl, j4, da, fm, db, fn, fo, dc, dd, fp, fq, j5, j6, j7, de int32
	var fr, fs, ft, j8, df, j9, bb, fu, fv, ka, kb, kc, fw, ah, kd, ke int32
	var dg, dh, fx, fy, fz, fA, a0, fB, aS, fC, kf, kg, aT, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, h, bc, fO, fP, di, c, fQ, fR int32
	var fS, fT, fU, kh, ki, D, fV, fW, fX, fY, kj, kk, fZ, f0, f1, f2 int32
	var f3, ca, f4, kl, f5, km, dj, cb, cc, cd, f6, n, ce, bd, p, I int32
	var kn, ko, f7, kp, dk, f8, dl, f9, ga, dm, dn, gb, gc, kq, kr, ks int32
	var gd, ge, kt, gf, cf, gg, ku, kv, gh, gi, kw, gj, kx, a1, gk, do int32
	var ky, kz, kA, kB, kC, kD, kE, aU, gl, kF, kG, cg, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, dp, gy, gz, kH, be, ch, dq, kI, q int32
	var gA, gB, gC, gD, kJ, kK, gE, gF, gG, gH, gI, ci, kL, gJ, E, dr int32
	var cj, gK, ai, Z, kM, kN, gL, kO, ds, gM, dt, gN, du, gO, dv, gP int32
	var gQ, kP, kQ, kR, gR, gS, kS, kT, aa, ck, gT, gU, gV, gW, gX, cl int32
	var gY, kU, kV, cm, dw, cn, gZ, g0, g1, g2, g3, g4, g5, a2, o, g6 int32
	var g7, g8, g9, ha, hb, hc, aV, hd, he, hf, hg, hh, l, kW, hi, kX int32
	var hj, kY, kZ, x, co, hk, k0, k1, hl, hm, hn, cp, k2, ho, k3, cq int32
	var cr, dx, cs, hp, ct, y, bf, aj, z, k4, k5, hq, k6, dy, hr, dz int32
	var hs, dA, ht, dB, hu, hv, k7, k8, k9, hw, hx, hy, hz, hA, cu, hB int32
	var la, lb, hC, hD, cv, F, hE, hF, hG, hH, hI, lc, dC, hJ, ld, le int32
	var bg, hK, hL, cw, cx, cy, cz, cA, dD, dE, dF, dG, hM, hN, G, cB int32
	var hO, hP, dH, ab, lf, lg, lh, li, hQ, hR, hS, hT, lj, dI, hU, lk int32
	var ll, a3, a4, dJ, dK, hV, hW, hX, hY, H, cC, hZ, h0, dL, ac, lm int32
	var ln, lo, lp, h1, h2, h3, h4, lq, dM, h5, lr, ls, a5, bh, h6, h7 int32
	var h8, h9, bi, bj, bk, bl, bm, bn, bo, dN, dO, dP, dQ, ia, ib, ic int32
	var id, ie, bp, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ir, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, is, it, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, iu, iv, aN, bC, bD, aO, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, aP, iw, ix, iy, iz, iA, iB, iC, iD, bN int32
	var bO, bP, bQ, iE, iF, iG, iH, iI, iJ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, iK, bR, bS, bT int32
	var aW, bU, bV, bW, cD, bX, bY, bZ, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cE, i3, i4, cF, i5, i6 int32
	var b0, cG, lt, lu, lv, cH, i7, i8, cI, i9, ja, jb, b1, b2 int32
	var lw, jc int64
	_, _, _, _, _ = jj, js, kx, kC, lv
	jd = m.G0
	b = jd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ea = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	lw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lw
	if l3 == 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto g
	}
	if b3 == 0 {
		goto af
	}
	eb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto ag
	case 2:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 46615
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4 + 29060
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, b4+106516, b+16)
	a = m.M
h:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cI == 0 {
		goto w
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i9 {
		goto w
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ja
	if ja != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	jb = m.G1
	Fn8862(m, jb+46605, 828, jb+1770)
	a = m.M
	b1 = b
	b2 = 0
i:
	m.G0 = b1 + 96
	return b2
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH == 0 {
		goto h
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i7 {
		goto h
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i8
	if i8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 46615
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 29060
	lt = m.G16
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cG+106516, b+48)
	a = m.M
	goto g
be:
	b0 = aX + 2
	goto c
bf:
	b0 = aX + 3
	goto c
j:
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[133])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[134])))
	if em < 1 {
		goto ah
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if jr != 20 {
		goto ah
	}
	en = m.G1
	eo = em + -1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[134]))) = eo
	aZ = *(*int32)(unsafe.Add(a, uint32(en+984196+eo<<2)+2832))
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(aZ))) = jc
	js = m.Env.PyObject_Init(m, aZ, b5)
	a = m.M
	m.Env.PyObject_GC_Track(m, aZ)
	a = m.M
	e = aZ
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cT
	eu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cS
	ev = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ev {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ev + 1
bi:
	ju = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[135])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ex == 0 {
		goto bj
	}
	jw = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, cV, ew)
	a = m.M
	aQ = jw
bk:
	if aQ != 0 {
		goto bl
	}
	ey = 0
	bN = ey
	bO = ey
	bP = e
	bQ = 835
k:
	iE = bN
	iF = bO
	iG = bP
	iH = bQ
	iI = 0
bm:
	iJ = 0
	dR = iJ
	dS = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	dX = iJ
ai:
	dY = 0
	dZ = dR
	d0 = dS
	d1 = dY
	d2 = b
	d3 = dT
	d4 = dY
	d5 = dU
	d6 = dV
	d7 = dW
	d8 = dX
	d9 = dY
aj:
	iK = m.G1
	Fn8862(m, iK+46605, d6, iK+1770)
	a = m.M
	bR = dZ
	bS = d0
	bT = d1
	aW = d2
	bU = d3
	bV = d4
	bW = 0
	cD = d5
	bX = d7
	bY = d8
	bZ = d9
bn:
	if bS == 0 {
		goto x
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		goto x
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bU == 0 {
		goto y
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iN {
		goto y
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iO
	if iO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
y:
	if bX == 0 {
		goto z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	if bY == 0 {
		goto A
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iR {
		goto A
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iS
	if iS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if bR == 0 {
		goto B
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iT {
		goto B
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iU
	if iU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
B:
	if bV == 0 {
		goto C
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iV {
		goto C
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iW
	if iW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iX {
		goto D
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iY
	if iY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bZ == 0 {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iZ {
		goto E
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i0
	if i0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
E:
	i1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i1 {
		goto ak
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i2
	if i2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if cE == 0 {
		goto F
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i3 {
		goto F
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = i4
	if i4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if cF == 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		b1 = aW
		b2 = bW
		goto i
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	b1 = aW
	b2 = bW
	goto i
al:
	eg = (2 - l2) & 3
	if eg == 0 {
		cR = l2
		goto bo
	}
	cP = l2
	cQ = b + 72 + l2<<2
	eh = eg
bp:
	jm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if jm == 0 {
		b0 = cP
		goto c
	}
	ei = cP + 1
	ej = eh + -1
	if ej != 0 {
		cP = ei
		cQ = cQ + 4
		eh = ej
		goto bp
	}
	cR = ei
bo:
	if uint32(l2+1) < 3 {
		goto j
	}
	aX = cR
	aY = b + 72 + cR<<2
bq:
	jn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if jn == 0 {
		b0 = aX
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if jo != 0 {
		goto br
	}
	b0 = aX + 1
	goto c
bb:
	cO = 0
	jk = m.G1
	jl = Fn9023(m, l3, eb, b+80, cO, b+72, l2, b3, jk+46615, cO)
	a = m.M
	if jl < cO {
		goto g
	}
	goto al
af:
	if l2 != 2 {
		goto bd
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ee {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ee + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ef {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ef + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	goto j
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ed {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ed + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = 0
	jf = m.G1
	jg = Fn9023(m, l3, eb, b+80, cL, b+72, l2, b3, jf+46615, cL)
	a = m.M
	if jg < cL {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto al
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ec {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ec + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	goto ag
br:
	jp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if jp == 0 {
		goto be
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if jq == 0 {
		goto bf
	}
	ek = aX + 4
	if ek != 2 {
		aX = ek
		aY = aY + 16
		goto bq
	}
	goto j
ah:
	cU = 0
	jt = *(*int32)(unsafe.Add(a, uint32(b5)+152))
	ep = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, b5, cU)
	a = m.M
	if ep != 0 {
		e = ep
		goto bg
	}
	eq = 828
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if !(es <= 1073741823) {
		bN = cU
		bO = 0
		bP = er
		bQ = eq
		goto k
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	bN = cU
	bO = 0
	bP = et
	bQ = eq
	goto k
bj:
	jx = m.Env.PyObject_GetAttr(m, cV, ew)
	a = m.M
	aQ = jx
	goto bk
bl:
	ez = m.Env.PySet_New(m, aQ)
	a = m.M
	if ez != 0 {
		goto bw
	}
	ad = 0
	ig = ad
	ih = aQ
	ii = 835
	ij = ad
	ik = ad
	il = ad
	im = ad
	in = ad
	io = ad
	ip = ad
	iq = ad
bx:
	bq = ig
	br = ih
	bs = ii
	bt = ij
	bu = ik
	bv = il
	bw = im
	bx = in
	by = io
	bz = ip
	bA = iq
	bB = 0
l:
	ir = 0
	az = ir
	aA = bq
	aB = ir
	aC = br
	aD = bs
	aE = bt
	aF = bu
	aG = bv
	aH = bw
	aI = bx
	aJ = by
	aK = bz
	aL = bA
	aM = bB
d:
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	J = az
	K = aA
	L = aB
	N = aD
	O = aE
	P = aF
	Q = aG
	R = aH
	S = aI
	T = aJ
	U = aK
	V = aL
	W = aM
a:
	if V == 0 {
		aN = J
		bC = K
		bD = b
		aO = L
		bE = e
		bF = N
		bG = O
		bH = P
		bI = Q
		bJ = R
		bK = S
		bL = T
		bM = U
		aP = W
		goto m
	}
	ak = J
	al = K
	am = b
	an = L
	ao = e
	ap = N
	aq = O
	ar = P
	as = Q
	at = R
	au = S
	av = T
	aw = U
	ax = V
	ay = W
b:
	iu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iu {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iv
	if iv != 0 {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aN = ak
	bC = al
	bD = am
	aO = an
	bE = ao
	bF = ap
	bG = aq
	bH = ar
	bI = as
	bJ = at
	bK = au
	bL = av
	bM = aw
	aP = ay
m:
	if aP == 0 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ix
	if ix != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if aO == 0 {
		goto H
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iy {
		goto H
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iz
	if iz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aN == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	dZ = bK
	d0 = bG
	d1 = bC
	d2 = bD
	d3 = bH
	d4 = bL
	d5 = bE
	d6 = bF
	d7 = bI
	d8 = bJ
	d9 = bM
	goto aj
am:
	bN = g
	bO = iC
	bP = e
	bQ = iD
	goto k
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ez
	eC = 0
	a6 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[136])))
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[137])))
	jA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[138])))
	jB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[139])))
	g = Fn8846(m, a6+854568, eC, jy, e, jz, jA, jB)
	a = m.M
	if g == 0 {
		bN = eC
		bO = 0
		bP = e
		bQ = 837
		goto k
	}
	eD = 0
	A = m.Env.PyList_New(m, eD)
	a = m.M
	if A == 0 {
		iC = eD
		iD = 841
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jC = m.G11
	if eE == jC {
		goto by
	}
	jD = m.G13
	if eE != jD {
		goto bz
	}
by:
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		eG = 0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
	eG = 0
bA:
	eI = 0
	B = a7
	cW = eG
bB:
	r = 0
	ae = eI
J:
	if cW != 0 {
		goto bC
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G11
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jF != jG {
		goto bD
	}
	if eJ <= ae {
		goto n
	}
	jH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(jH+ae<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if eK < 1073741824 {
		cZ = cX
		eM = eK
		goto ao
	}
	c0 = cX
ap:
	H = c0
	cC = ae + 1
bE:
	if r == 0 {
		goto K
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto K
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	dL = 0
	ac = Fn9135(m, g, H)
	a = m.M
	if ac == dL {
		a5 = H
		bh = dL
		goto o
	}
	lm = m.G26
	if ac == lm {
		goto aq
	}
	ln = m.G14
	if ac == ln {
		goto aq
	}
	lo = m.G5
	if ac != lo {
		goto bF
	}
aq:
	lp = m.G26
	h2 = base.B2i32(ac == lp)
bG:
	h3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h3 {
		goto ar
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h4
	if h4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	if h2 == 0 {
		r = H
		ae = cC
		goto J
	}
	lq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lq <= dM {
		goto bH
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dM + 1
	lr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lr+dM<<2))) = H
	r = H
	ae = cC
	goto J
as:
	bp = 0
	ig = bp
	ih = ia
	ii = ib
	ij = g
	ik = ic
	il = id
	im = bp
	in = bp
	io = bp
	ip = bp
	iq = ie
	goto bx
L:
	ia = dN
	ib = dO
	ic = dP
	id = 0
	ie = dQ
	goto as
bz:
	b6 = m.Env.PyObject_GetIter(m, a7)
	a = m.M
	if b6 == 0 {
		X = 0
		ak = X
		al = X
		am = b
		an = X
		ao = e
		ap = 841
		aq = g
		ar = X
		as = X
		at = X
		au = X
		av = X
		aw = X
		ax = A
		ay = X
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if eH != 0 {
		eI = -1
		B = b6
		cW = eH
		goto bB
	}
	dN = b6
	dO = 841
	dP = 0
	dQ = A
	goto L
e:
	bo = 0
	bq = bo
	br = bi
	bs = bj
	bt = g
	bu = bk
	bv = bl
	bw = bo
	bx = bo
	by = bo
	bz = bo
	bA = bm
	bB = bn
	goto l
o:
	h6 = 841
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h8 {
		goto at
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9
	if h9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
bJ:
	a5 = H
	bh = dL
	goto o
bK:
	eX = 0
	s = m.Env.PyList_New(m, eX)
	a = m.M
	if s != 0 {
		goto bL
	}
	hX = 849
	hY = eX
bM:
	iE = g
	iF = f
	iG = e
	iH = hX
	iI = hY
	goto bm
bN:
	eW = 0
	if r == eW {
		goto bO
	}
	a5 = r
	bh = 0
	goto o
n:
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto au
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	if r == 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	eT = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
av:
	eV = 0
	a8 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[137])))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[138])))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[141])))
	f = Fn8846(m, a8+854584, eV, jL, e, jM, jN, jO)
	a = m.M
	if f != 0 {
		goto bK
	}
	iC = eV
	iD = 844
	goto am
bC:
	eN = m.T0[cW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if eN != 0 {
		H = eN
		cC = ae
		goto bE
	}
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto n
	}
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn8886(m, eO, jJ)
	a = m.M
	if jK == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eM + 1
	c0 = cZ
	goto ap
bD:
	if eJ <= ae {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+16+ae<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eL {
		c0 = cY
		goto ap
	}
	cZ = cY
	eM = eL
	goto ao
bO:
	dN = B
	dO = 841
	dP = eW
	dQ = A
	goto L
bL:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jP = m.G11
	if eY == jP {
		goto bP
	}
	jQ = m.G13
	if eY != jQ {
		goto bQ
	}
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eZ {
		e0 = 0
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ + 1
	e0 = 0
bR:
	e2 = 0
	t = a9
	c2 = e0
bS:
	u = 0
	ag = e2
N:
	if c2 != 0 {
		goto bT
	}
	jS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jT = m.G11
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jS != jT {
		goto bU
	}
	if e3 <= ag {
		goto p
	}
	jU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(jU+ag<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if e4 < 1073741824 {
		c5 = c3
		e6 = e4
		goto aw
	}
	c6 = c3
ax:
	G = c6
	cB = ag + 1
bV:
	if u == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	dH = 0
	ab = Fn9134(m, f, G)
	a = m.M
	if ab == dH {
		a3 = G
		a4 = dH
		goto q
	}
	lf = m.G26
	if ab == lf {
		goto ay
	}
	lg = m.G14
	if ab == lg {
		goto ay
	}
	lh = m.G5
	if ab != lh {
		goto bW
	}
ay:
	li = m.G26
	hR = base.B2i32(ab == li)
bX:
	hS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	if hR != 0 {
		u = G
		ag = cB
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lj <= dI {
		goto bY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hU + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dI + 1
	lk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+dI<<2))) = G
	u = G
	ag = cB
	goto N
bQ:
	b7 = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	if b7 == 0 {
		af = 0
		ak = af
		al = af
		am = b
		an = af
		ao = e
		ap = 849
		aq = g
		ar = f
		as = af
		at = af
		au = af
		av = af
		aw = af
		ax = s
		ay = af
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jR)+112))
	if e1 != 0 {
		e2 = -1
		t = b7
		c2 = e1
		goto bS
	}
	dN = b7
	dO = 849
	dP = f
	dQ = s
	goto L
q:
	dJ = 849
	dK = 0
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bi = t
	bj = dJ
	bk = f
	bl = dK
	bm = s
	bn = a4
	goto e
b0:
	a3 = G
	a4 = dH
	goto q
b1:
	c8 = 0
	d = m.Env.PyList_New(m, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	dR = c8
	dS = g
	dT = f
	dU = e
	dV = 853
	dW = i
	dX = 0
	goto ai
b3:
	ff = 0
	if u == ff {
		goto b4
	}
	a3 = u
	a4 = 0
	goto q
p:
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	if u == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto aB
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = fe
	if fe != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aB:
	jY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = m.Env.PySet_New(m, jY)
	a = m.M
	if i != 0 {
		goto b1
	}
	hX = 852
	hY = 0
	goto bM
bT:
	e7 = m.T0[c2].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if e7 != 0 {
		G = e7
		cB = ag
		goto bV
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto p
	}
	jV = m.G15
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = Fn8886(m, e8, jW)
	a = m.M
	if jX == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aw:
	*(*int32)(unsafe.Add(a, uint32(c5))) = e6 + 1
	c6 = c5
	goto ax
bU:
	if e3 <= ag {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t+16+ag<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		c6 = c4
		goto ax
	}
	c5 = c4
	e6 = e5
	goto aw
b4:
	ia = t
	ib = 849
	ic = f
	id = ff
	ie = s
	goto as
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	jZ = m.G11
	if fg == jZ {
		goto b5
	}
	j0 = m.G13
	if fg != j0 {
		goto b6
	}
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fh {
		fi = 0
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fh + 1
	fi = 0
b7:
	j = ba
	c9 = fi
	fk = 0
b8:
	b9 = 0
	C = b9
	v = b9
	w = b9
	k = b9
	Y = fk
r:
	if c9 != 0 {
		goto b9
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j3 = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if j2 != j3 {
		goto ca
	}
	if fl <= Y {
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	da = *(*int32)(unsafe.Add(a, uint32(j4+Y<<2)))
	fm = *(*int32)(unsafe.Add(a, uint32(da)))
	if fm < 1073741824 {
		fo = fm
		dc = da
		goto aC
	}
	dd = da
aD:
	h = dd
	bc = Y + 1
cb:
	if C == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	di = 0
	c = m.Env.PyList_New(m, di)
	a = m.M
	if c != 0 {
		goto cc
	}
	fQ = 0
	ak = di
	al = v
	am = b
	an = fQ
	ao = e
	ap = 855
	aq = g
	ar = f
	as = i
	at = d
	au = h
	av = w
	aw = k
	ax = j
	ay = fQ
	goto b
b6:
	b8 = m.Env.PyObject_GetIter(m, ba)
	a = m.M
	if b8 == 0 {
		dR = c8
		dS = g
		dT = f
		dU = e
		dV = 854
		dW = i
		dX = d
		goto ai
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	if fj != 0 {
		j = b8
		c9 = fj
		fk = -1
		goto b8
	}
	aR = 0
	ak = aR
	al = aR
	am = b
	an = aR
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = aR
	av = aR
	aw = aR
	ax = b8
	ay = aR
	goto b
aE:
	J = 0
	K = o
	L = hM
	N = hN
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = n
	goto a
R:
	az = 0
	aA = o
	aB = dE
	aC = dF
	aD = dG
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
S:
	dD = 0
	if cy == dD {
		J = cw
		K = cx
		L = dD
		N = cz
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = k
		V = j
		W = cA
		goto a
	}
	az = cw
	aA = cx
	aB = dD
	aC = cy
	aD = cz
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = cA
	goto d
cd:
	hK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aF:
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
s:
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aG:
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[138])))
	df = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[142])))
	j9 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, j8, df, j9)
	a = m.M
	if bb == 0 {
		goto ce
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fu {
		ah = bb
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu + 1
	ah = bb
aH:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ke = m.G32
	if kd == ke {
		goto cf
	}
	a0 = ah
	fB = -2147483647
	aS = 0
	fC = b + 84
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kf
	kg = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[143])))
	if aT == 0 {
		fM = a0
		fN = aS
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fD + 1
ci:
	fE = m.Env.PyObject_Vectorcall(m, a0, fC, fB, aT)
	a = m.M
	if aS == 0 {
		goto T
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fF {
		goto T
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fG
	if fG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aI:
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	if fE != 0 {
		goto cj
	}
	fL = 0
	fM = fL
	fN = fL
ch:
	aN = 0
	bC = v
	bD = b
	aO = fM
	bE = e
	bF = 868
	bG = g
	bH = f
	bI = i
	bJ = d
	bK = C
	bL = w
	bM = k
	aP = fN
	goto m
b9:
	fp = m.T0[c9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fp != 0 {
		h = fp
		bc = Y
		goto cb
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto s
	}
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = Fn8886(m, fq, j6)
	a = m.M
	if j7 != 0 {
		goto ck
	}
	de = 0
	ak = de
	al = v
	am = b
	an = de
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = C
	av = w
	aw = k
	ax = j
	ay = de
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fo + 1
	dd = dc
	goto aD
ca:
	if fl <= Y {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(j+16+Y<<2)))
	fn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fn {
		dd = db
		goto aD
	}
	fo = fn
	dc = db
	goto aC
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aK:
	dZ = C
	d0 = g
	d1 = v
	d2 = b
	d3 = f
	d4 = w
	d5 = e
	d6 = 868
	d7 = i
	d8 = d
	d9 = k
	goto aj
ce:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cl
	}
	ka = m.G20
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fw = Fn8860(m, df)
	a = m.M
	if fw == 0 {
		goto aK
	}
	ah = fw
	goto aH
cf:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fx {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fx + 1
cm:
	fy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fy {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fy + 1
cn:
	fz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fz {
		goto aL
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fA
	if fA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aL:
	a0 = dg
	fB = 2
	aS = dh
	fC = b + 80
	goto cg
cj:
	bR = C
	bS = g
	bT = v
	aW = b
	bU = f
	bV = w
	bW = fE
	cD = e
	bX = i
	bY = d
	bZ = k
	goto bn
cc:
	if w == 0 {
		goto U
	}
	fR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fR {
		goto U
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fS
	if fS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fT + 1
co:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = m.Env.PyObject_VectorcallMethod(m, ki, b+80, int32(-2147483647), fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto aM
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	if D == 0 {
		fX = 0
		ak = di
		al = v
		am = b
		an = fX
		ao = e
		ap = 856
		aq = g
		ar = f
		as = i
		at = d
		au = h
		av = c
		aw = k
		ax = j
		ay = fX
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kj = m.G11
	if fY == kj {
		goto cp
	}
	kk = m.G13
	if fY != kk {
		goto cq
	}
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fZ <= 1073741823 {
		goto cr
	}
	n = D
	ce = 0
	bd = 0
V:
	p = v
	I = ce
f:
	if bd != 0 {
		goto cs
	}
	kn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ko = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if kn != ko {
		goto ct
	}
	if f7 <= I {
		goto t
	}
	kp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(kp+I<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if f8 < 1073741824 {
		ga = f8
		dm = dk
		goto aN
	}
	dn = dk
aO:
	a2 = I + 1
	o = dn
cu:
	if p == 0 {
		goto W
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		goto W
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g9 = m.Env.PySet_Contains(m, g8, o)
	a = m.M
	if -1 < g9 {
		hc = g9
		goto aP
	}
	ha = 0
	hb = Fn9057(m, g8, o)
	a = m.M
	if ha <= hb {
		hc = hb
		goto aP
	}
	hM = ha
	hN = 857
	goto aE
aQ:
	if 1073741823 < dj {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	f6 = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f6
	if f6 != 0 {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = cb
	ce = cc
	bd = cd
	goto V
cq:
	f2 = 856
	f3 = 0
	ca = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if ca != 0 {
		goto cv
	}
	f4 = 0
	az = f4
	aA = v
	aB = f3
	aC = D
	aD = f2
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = f4
	goto d
cr:
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	f1 = 0
	dj = f0
	cb = D
	cc = f1
	cd = f1
	goto aQ
cv:
	kl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	if f5 == 0 {
		az = 0
		aA = v
		aB = f3
		aC = D
		aD = f2
		aE = g
		aF = f
		aG = i
		aH = d
		aI = h
		aJ = c
		aK = k
		aL = j
		aM = ca
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(D)))
	dj = km
	cb = ca
	cc = -1
	cd = f5
	goto aQ
aR:
	g5 = 0
	J = g5
	K = p
	L = g5
	N = g3
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = g4
	goto a
t:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto aS
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kt != 0 {
		goto cw
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gf <= cf {
		goto aT
	}
	if cf <= gf>>1 {
		goto aT
	}
	gg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gg {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gg + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf + 1
	ku = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ku+cf<<2))) = h
	g1 = p
	g2 = k
cy:
	C = h
	v = g1
	w = c
	k = g2
	Y = bc
	goto r
cs:
	gb = m.T0[bd].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if gb != 0 {
		a2 = I
		o = gb
		goto cu
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto t
	}
	kq = m.G15
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = Fn8886(m, gc, kr)
	a = m.M
	if ks != 0 {
		goto cz
	}
	g3 = 856
	g4 = n
	goto aR
aN:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ga + 1
	dn = dm
	goto aO
ct:
	if f7 <= I {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n+16+I<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f9 {
		dn = dl
		goto aO
	}
	ga = f9
	dm = dl
	goto aN
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cA:
	gi = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[145])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[146])))
	kx = m.Env.PyObject_GetOptionalAttr(m, kw, gj, b+80)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto cB
	}
	gk = 863
	do = 0
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == do {
		goto cC
	}
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
aT:
	kv = m.Env.PyList_Append(m, d, h)
	a = m.M
	if kv != -1 {
		C = h
		v = p
		w = c
		Y = bc
		goto r
	}
	g3 = 860
	g4 = 0
	goto aR
cB:
	kD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kE = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[147])))
	if aU != 0 {
		goto cD
	}
	gu = a1
	gv = c
cE:
	cw = gu
	cx = p
	cy = gv
	cz = 863
	cA = 0
	goto S
cC:
	*(*int32)(unsafe.Add(a, uint32(b))) = gj
	kz = m.G1
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+77550, b)
	a = m.M
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
cF:
	gw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gw {
		goto aU
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gx
	if gx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		gz = dp
		goto cG
	}
	gy = dp + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	gz = gy
cG:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kH < 1 {
		cm = p
		dw = gz
		cn = k
		goto aV
	}
	be = p
	ch = k
	dq = 0
cH:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(kI+dq<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gA {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gA + 1
cI:
	if be == 0 {
		goto X
	}
	gB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	gD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G11
	if gD == kJ {
		goto cJ
	}
	kK = m.G13
	if gD != kK {
		goto cK
	}
cJ:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gF {
		E = q
		dr = gE
		cj = gE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gF + 1
	gG = 0
	E = q
	dr = gG
	cj = gG
aW:
	gK = dq + 1
	ai = dr
	Z = ch
Y:
	if cj != 0 {
		goto cL
	}
	kM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kN = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if kM != kN {
		goto cM
	}
	if gL <= ai {
		goto u
	}
	kO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(kO+ai<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gM < 1073741824 {
		du = ds
		gO = gM
		goto aX
	}
	dv = ds
aY:
	aa = dv
	ck = ai + 1
cN:
	if Z == 0 {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	gV = 0
	gW = m.Env.PySequence_Contains(m, d, aa)
	a = m.M
	if gV <= gW {
		goto cO
	}
	g0 = 866
cP:
	J = gV
	K = q
	L = E
	N = g0
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = aa
	V = j
	W = c
	goto a
cD:
	gl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gl + 1
cQ:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[148])))
	cg = m.Env.PyObject_VectorcallMethod(m, kG, b+80, int32(-2147483647), aU)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		goto aZ
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	if gn != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	gp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	gr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a1:
	if cg != 0 {
		goto cF
	}
	gt = 0
	gu = gt
	gv = gt
	goto cE
aV:
	if 1073741823 < dw {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	gZ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	if gZ != 0 {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g1 = cm
	g2 = cn
	goto cy
cR:
	g0 = 867
	goto cP
cK:
	gH = 865
	gI = 0
	ci = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if ci == 0 {
		J = gI
		K = q
		L = 0
		N = gH
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = ch
		V = j
		W = c
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if gJ != 0 {
		E = ci
		dr = -1
		cj = gJ
		goto aW
	}
	J = gI
	K = q
	L = ci
	N = gH
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = ch
	V = j
	W = c
	goto a
u:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto a2
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK < kS {
		be = q
		ch = Z
		dq = gK
		goto cH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = q
	dw = kT
	cn = Z
	goto aV
cL:
	gP = m.T0[cj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if gP != 0 {
		aa = gP
		ck = ai
		goto cN
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto u
	}
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn8886(m, gQ, kQ)
	a = m.M
	if kR != 0 {
		goto cS
	}
	J = 0
	K = q
	L = E
	N = 865
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = Z
	V = j
	W = c
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(du))) = gO + 1
	dv = du
	goto aY
cM:
	if gL <= ai {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(E+16+ai<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gN {
		dv = dt
		goto aY
	}
	du = dt
	gO = gN
	goto aX
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cO:
	if gW != 0 {
		ai = ck
		Z = aa
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gX <= cl {
		goto a3
	}
	if cl <= gX>>1 {
		goto a3
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl + 1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kU+cl<<2))) = aa
	ai = ck
	Z = aa
	goto Y
a3:
	kV = m.Env.PyList_Append(m, d, aa)
	a = m.M
	if kV != -1 {
		ai = ck
		Z = aa
		goto Y
	}
	goto cR
aP:
	if hc != 0 {
		p = o
		I = a2
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hd + 1
cU:
	he = m.Env.PyObject_IsSubclass(m, aV, o)
	a = m.M
	if he == -1 {
		dE = 0
		dF = aV
		dG = 857
		goto R
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hf {
		goto a4
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hg
	if hg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if he == 0 {
		p = o
		I = a2
		goto f
	}
	hh = 0
	l = m.Env.PyList_New(m, hh)
	a = m.M
	if l == 0 {
		hM = hh
		hN = 858
		goto aE
	}
	kW = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[135])))
	kX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if hj == 0 {
		goto cV
	}
	kY = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, o, hi)
	a = m.M
	x = kY
cW:
	co = 858
	if x != 0 {
		goto cX
	}
	bq = o
	br = l
	bs = co
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = n
	goto l
cV:
	kZ = m.Env.PyObject_GetAttr(m, o, hi)
	a = m.M
	x = kZ
	goto cW
cX:
	hk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k0 = m.G11
	if hk == k0 {
		goto cY
	}
	k1 = m.G13
	if hk != k1 {
		goto cZ
	}
cY:
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if hl <= 1073741823 {
		goto c0
	}
	ct = 0
	y = x
	bf = 0
aa:
	aj = ct
	z = 0
ab:
	if bf != 0 {
		goto c1
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k5 = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if k4 != k5 {
		goto c2
	}
	if hq <= aj {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(k6+aj<<2)))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if hr < 1073741824 {
		dA = dy
		ht = hr
		goto a5
	}
	dB = dy
a6:
	cv = aj + 1
	F = dB
c3:
	if z == 0 {
		goto ac
	}
	hE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hE {
		goto ac
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hF
	if hF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	hG = m.Env.PySet_Contains(m, i, F)
	a = m.M
	if -1 < hG {
		hI = hG
		goto c4
	}
	hH = Fn9057(m, i, F)
	a = m.M
	if hH < 0 {
		bg = F
		goto ad
	}
	hI = hH
c4:
	if hI != 1 {
		aj = cv
		z = F
		goto ab
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lc <= dC {
		goto c5
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hJ + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dC + 1
	ld = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(ld+dC<<2))) = F
	aj = cv
	z = F
	goto ab
a7:
	if 1073741823 < dx {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	hp = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ct = cq
	y = cr
	bf = cs
	goto aa
cZ:
	cp = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if cp == 0 {
		dE = x
		dF = l
		dG = co
		goto R
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	if ho != 0 {
		goto c7
	}
	az = cp
	aA = o
	aB = x
	aC = l
	aD = co
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
c0:
	hm = hl + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	hn = 0
	cq = hn
	cr = x
	dx = hm
	cs = hn
	goto a7
c7:
	k3 = *(*int32)(unsafe.Add(a, uint32(x)))
	cq = -1
	cr = cp
	dx = k3
	cs = ho
	goto a7
ad:
	goto cd
c8:
	bg = F
	goto ad
a8:
	hC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hC {
		p = o
		I = a2
		goto f
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hD
	if hD != 0 {
		p = o
		I = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
	I = a2
	goto f
c9:
	if z != 0 {
		bg = z
		goto ad
	}
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
v:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hw {
		goto a9
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hx
	if hx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	if z == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hA <= cu {
		goto ba
	}
	if cu <= hA>>1 {
		goto ba
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hB {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hB + 1
da:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+cu<<2))) = l
	goto a8
c1:
	hu = m.T0[bf].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hu != 0 {
		cv = aj
		F = hu
		goto c3
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto v
	}
	k7 = m.G15
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = Fn8886(m, hv, k8)
	a = m.M
	if k9 == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a5:
	*(*int32)(unsafe.Add(a, uint32(dA))) = ht + 1
	dB = dA
	goto a6
c2:
	if hq <= aj {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y+16+aj<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hs {
		dB = dz
		goto a6
	}
	dA = dz
	ht = hs
	goto a5
ba:
	lb = m.Env.PyList_Append(m, c, l)
	a = m.M
	if lb != -1 {
		goto a8
	}
	dE = 0
	dF = l
	dG = co
	goto R
c5:
	le = m.Env.PyList_Append(m, l, F)
	a = m.M
	if le == 0 {
		aj = cv
		z = F
		goto ab
	}
	goto c8
bW:
	hQ = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= hQ {
		hR = hQ
		goto bX
	}
	a3 = G
	a4 = ab
	goto q
bY:
	ll = m.Env.PyList_Append(m, s, G)
	a = m.M
	if ll == 0 {
		u = G
		ag = cB
		goto N
	}
	goto b0
bF:
	h1 = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if 0 <= h1 {
		h2 = h1
		goto bG
	}
	a5 = H
	bh = ac
	goto o
bH:
	ls = m.Env.PyList_Append(m, A, H)
	a = m.M
	if ls == 0 {
		r = H
		ae = cC
		goto J
	}
	goto bJ
at:
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
}
func Fn10002(m *base.Module) int32 {
	a := m.M
	var bU, b, aC, c, al, bV, bW, bX, bY, bZ, aD, w, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aE, am, b8, b9, ca, cb, cc, aF, D, cd, ce, cf int32
	var cg, ch, ci, cj, aG, E, ck, cl, cm, cn, co, cp, cq, aH, k, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, aI, x, cB, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, F, cJ, cK, cL, cM, cN, cO, cP, aK, y, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aL, q, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aM, r, c7, c8, c9, da, db, dc, dd, de, df, aN, f, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aO, G, dv int32
	var dw, dx, dy, dz, dA, dB, aP, W, dC, dD, dE, dF, dG, dH, aQ, an int32
	var dI, dJ, dK, dL, dM, aR, ao, dN, dO, dP, dQ, dR, aS, ap, dS, dT int32
	var dU, dV, dW, aT, aq, dX, dY, dZ, d0, d1, aU, H, d2, d3, d4, d5 int32
	var d6, d7, d8, aV, I, d9, ea, eb, ec, ed, ee, ef, aW, J, eg, eh int32
	var ei, ej, ek, el, em, aX, z, en, eo, ep, eq, er, es, et, eu, aY int32
	var X, ev, ew, ex, ey, ez, eA, aZ, s, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a0, i, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, a1 int32
	var t, eV, eW, eX, eY, eZ, e0, e1, e2, e3, a2, A, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, a3, K, fc, fd, fe, ff, fg, fh, fi, a4, Y, fj int32
	var fk, fl, fm, fn, fo, a5, L, fp, fq, fr, fs, ft, fu, fv, a6, B int32
	var fw, fx, fy, fz, fA, fB, fC, fD, a7, N, fE, fF, fG, fH, fI, fJ int32
	var fK, a8, ar, fL, fM, fN, fO, fP, a9, C, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, ba, as, fY, fZ, f0, f1, f2, bb, at, f3, f4, f5, f6, f7 int32
	var bc, au, f8, f9, ga, gb, gc, bd, av, gd, ge, gf, gg, gh, be, aw int32
	var gi, gj, gk, gl, gm, bf, Z, gn, gp, gq, gr, gs, gt, bg, ax, gu int32
	var gv, gw, gx, gy, bh, O, gz, gA, gB, gC, gD, gE, gF, bi, j, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, bj, l, gR, gS, gT, gU int32
	var gV, bk, gW, gX, gY, gZ, bl, u, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, bm, aa, g9, ha, hb, hc, hd, he, bn, ab, hf, hg, hh, hi, hj int32
	var hk, bo, g, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, bp, ay, hA, hB, hC, hD, hE, bq, ac, hF, hG, hH, hI, hJ int32
	var hK, br, P, hL, hM, hN, hO, hP, hQ, hR, bs, v, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, bt, ad, h1, h2, h3, h4, h5, h6, bu, n, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, bv, d, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, bw, ae, iy, iz, iA int32
	var iB, iC, iD, bx, Q, iE, iF, iG, iH, iI, iJ, iK, by, R, iL, iM int32
	var iN, iO, iP, iQ, iR, bz, S, iS, iT, iU, iV, iW, iX, iY, bA, o int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, bB, T, i9, ja, jb, jc int32
	var jd, je, jf, bC, p, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bD int32
	var e, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bE, jB, jC, jD int32
	var jE, bF, af, jF, jG, jH, jI, jJ, jK, bG, h, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, bH, ag, jX, jY, jZ, j0, j1, j2, bI int32
	var ah, j3, j4, j5, j6, j7, j8, bJ, U, j9, ka, kb, kc, kd, ke, kf int32
	var bK, ai, kg, kh, ki, kj, kk, kl, bL, aj, km, kn, ko, kp, kq, kr int32
	var bM, ak, ks, kt, ku, kv, kw, kx, bN, V, ky, kz, kA, kB, kC, kD int32
	var kE, bO, bP, bQ, aA, bR, aB, bS, bT, az int32
	bU = m.G0
	b = bU - 352
	m.G0 = b
	aC = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aC
		goto b
	}
	al = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
	bY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[152])))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[153])))
	aD = Fn10031(m, b+284, b+288, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[154]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161])))
	aE = Fn10031(m, b+280, b+288, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	cb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[165])))
	aF = Fn10031(m, b+276, b+288, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[166]))) = aF
	if aF == 0 {
		goto a
	}
	D = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	aG = Fn10031(m, b+272, b+288, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	aH = Fn10031(m, b+268, b+288, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	aI = Fn10031(m, b+264, b+288, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	aJ = Fn10031(m, b+260, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195]))) = aJ
	if aJ == 0 {
		goto a
	}
	F = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[151])))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[201])))
	aK = Fn10031(m, b+256, b+288, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[202]))) = aK
	if aK == 0 {
		goto a
	}
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	aL = Fn10031(m, b+252, b+288, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))) = aL
	if aL == 0 {
		goto a
	}
	q = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	aM = Fn10031(m, b+248, b+288, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	aN = Fn10031(m, b+244, b+288, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = aN
	if aN == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	aO = Fn10031(m, b+240, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	aP = Fn10031(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151])))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[239])))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[240])))
	aQ = Fn10031(m, b+232, b+288, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[241]))) = aQ
	if aQ == 0 {
		goto a
	}
	an = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[151])))
	dL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[243])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[244])))
	aR = Fn10031(m, b+228, b+288, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[245]))) = aR
	if aR == 0 {
		goto a
	}
	ao = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[247])))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[248])))
	aS = Fn10031(m, b+224, b+288, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[249]))) = aS
	if aS == 0 {
		goto a
	}
	ap = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[156])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[251])))
	aT = Fn10031(m, b+220, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[252]))) = aT
	if aT == 0 {
		goto a
	}
	aq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[151])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[254])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
	aU = Fn10031(m, b+216, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[256]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[260])))
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[261])))
	aV = Fn10031(m, b+212, b+288, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151])))
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[265])))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	aW = Fn10031(m, b+208, b+288, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[267]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[151])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[270])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[271])))
	aX = Fn10031(m, b+204, b+288, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[276])))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[277])))
	aY = Fn10031(m, b+200, b+288, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278]))) = aY
	if aY == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[281])))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[282])))
	aZ = Fn10031(m, b+196, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[283]))) = aZ
	if aZ == 0 {
		goto a
	}
	s = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	a0 = Fn10031(m, b+192, b+288, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[289]))) = a0
	if a0 == 0 {
		goto a
	}
	i = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eU
	a1 = Fn10031(m, b+188, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296]))) = a1
	if a1 == 0 {
		goto a
	}
	t = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	a2 = Fn10031(m, b+184, b+288, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302]))) = a2
	if a2 == 0 {
		goto a
	}
	A = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[305])))
	a3 = Fn10031(m, b+180, b+288, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[306]))) = a3
	if a3 == 0 {
		goto a
	}
	K = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[309])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[310])))
	a4 = Fn10031(m, b+176, b+288, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[311]))) = a4
	if a4 == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[151])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[313])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	a5 = Fn10031(m, b+172, b+288, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315]))) = a5
	if a5 == 0 {
		goto a
	}
	L = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[319])))
	a6 = Fn10031(m, b+168, b+288, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[320]))) = a6
	if a6 == 0 {
		goto a
	}
	B = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[322])))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[323])))
	a7 = Fn10031(m, b+164, b+288, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[324]))) = a7
	if a7 == 0 {
		goto a
	}
	N = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	a8 = Fn10031(m, b+160, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[328]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[151])))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[330])))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[331])))
	a9 = Fn10031(m, b+156, b+288, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[332]))) = a9
	if a9 == 0 {
		goto a
	}
	C = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[335])))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[336])))
	ba = Fn10031(m, b+152, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[151])))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[339])))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[340])))
	bb = Fn10031(m, b+148, b+288, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[341]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[151])))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[343])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[344])))
	bc = Fn10031(m, b+144, b+288, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[345]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[151])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[347])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[348])))
	bd = Fn10031(m, b+140, b+288, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[349]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[151])))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[351])))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[352])))
	be = Fn10031(m, b+136, b+288, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[353]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[355])))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[356])))
	bf = Fn10031(m, b+132, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[357]))) = bf
	if bf == 0 {
		goto a
	}
	Z = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[151])))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[361])))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[362])))
	bg = Fn10031(m, b+128, b+288, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[363]))) = bg
	if bg == 0 {
		goto a
	}
	ax = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[151])))
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[366])))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[367])))
	bh = Fn10031(m, b+124, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[368]))) = bh
	if bh == 0 {
		goto a
	}
	O = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[372])))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[373])))
	bi = Fn10031(m, b+120, b+288, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[374]))) = bi
	if bi == 0 {
		goto a
	}
	j = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	bj = Fn10031(m, b+116, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[383]))) = bj
	if bj == 0 {
		goto a
	}
	l = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gV
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bk
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[386])))
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[387])))
	bl = Fn10031(m, b+112, b+288, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[388]))) = bl
	if bl == 0 {
		goto a
	}
	u = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[391])))
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[392])))
	bm = Fn10031(m, b+108, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[393]))) = bm
	if bm == 0 {
		goto a
	}
	aa = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[396])))
	he = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[397])))
	bn = Fn10031(m, b+104, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[398]))) = bn
	if bn == 0 {
		goto a
	}
	ab = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[401])))
	hk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[402])))
	bo = Fn10031(m, b+100, b+288, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[403]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	bp = Fn10031(m, b+96, b+288, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413]))) = bp
	if bp == 0 {
		goto a
	}
	ay = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[151])))
	hD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[415])))
	hE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[416])))
	bq = Fn10031(m, b+92, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[417]))) = bq
	if bq == 0 {
		goto a
	}
	ac = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[404])))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[420])))
	br = Fn10031(m, b+88, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[421]))) = br
	if br == 0 {
		goto a
	}
	P = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151])))
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[243])))
	hR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[423])))
	bs = Fn10031(m, b+84, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[424]))) = bs
	if bs == 0 {
		goto a
	}
	v = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[427])))
	h0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[428])))
	bt = Fn10031(m, b+80, b+288, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[429]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[431])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[432])))
	bu = Fn10031(m, b+76, b+288, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[433]))) = bu
	if bu == 0 {
		goto a
	}
	n = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[440])))
	ih = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[441])))
	bv = Fn10031(m, b+72, b+288, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[442]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[451])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[452])))
	bw = Fn10031(m, b+68, b+288, iv, iw, ix, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[453]))) = bw
	if bw == 0 {
		goto a
	}
	ae = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[151])))
	iC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[455])))
	iD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[456])))
	bx = Fn10031(m, b+64, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[457]))) = bx
	if bx == 0 {
		goto a
	}
	Q = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[460])))
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[461])))
	by = Fn10031(m, b+60, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[462]))) = by
	if by == 0 {
		goto a
	}
	R = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[464])))
	iR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[465])))
	bz = Fn10031(m, b+56, b+288, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[466]))) = bz
	if bz == 0 {
		goto a
	}
	S = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	iX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[468])))
	iY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[465])))
	bA = Fn10031(m, b+52, b+288, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[469]))) = bA
	if bA == 0 {
		goto a
	}
	o = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[473])))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[474])))
	bB = Fn10031(m, b+48, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[475]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[477])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[478])))
	bC = Fn10031(m, b+44, b+288, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[479]))) = bC
	if bC == 0 {
		goto a
	}
	p = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	jo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[445])))
	jp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[481])))
	bD = Fn10031(m, b+40, b+288, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[482]))) = bD
	if bD == 0 {
		goto a
	}
	e = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jA
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bE
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[487])))
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[488])))
	bF = Fn10031(m, b+36, b+288, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[489]))) = bF
	if bF == 0 {
		goto a
	}
	af = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[151])))
	jJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[491])))
	jK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[492])))
	bG = Fn10031(m, b+32, b+288, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[493]))) = bG
	if bG == 0 {
		goto a
	}
	h = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	jU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[494])))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jW
	bH = Fn10031(m, b+28, b+288, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[496]))) = bH
	if bH == 0 {
		goto a
	}
	ag = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[404])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[499])))
	bI = Fn10031(m, b+24, b+288, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[500]))) = bI
	if bI == 0 {
		goto a
	}
	ah = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[151])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[213])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[502])))
	bJ = Fn10031(m, b+20, b+288, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[503]))) = bJ
	if bJ == 0 {
		goto a
	}
	U = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
	ke = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[507])))
	bK = Fn10031(m, b+16, b+288, kd, ke, kf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[508]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[510])))
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[511])))
	bL = Fn10031(m, b+12, b+288, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[512]))) = bL
	if bL == 0 {
		goto a
	}
	aj = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	kq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[213])))
	kr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[514])))
	bM = Fn10031(m, b+8, b+288, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[515]))) = bM
	if bM == 0 {
		goto a
	}
	ak = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	kw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[518])))
	bN = Fn10031(m, b+4, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[519]))) = bN
	if bN == 0 {
		goto a
	}
	V = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	kD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[213])))
	kE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[523])))
	bO = Fn10031(m, b, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[524]))) = bO
	if bO == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		az = 0
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	aA = 0
	if bQ == aA {
		bT = aA
		goto c
	}
	az = aA
b:
	m.G0 = b + 352
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bT
	goto b
a:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		az = aC
		goto b
	}
	aB = -1
	bS = bR + aB
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		az = aB
		goto b
	}
	bT = aB
	goto c
}
