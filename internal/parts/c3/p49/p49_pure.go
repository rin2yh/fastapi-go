//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p48"
	"unsafe"
)

func Fn240(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	c = Fn236(m, f, b+596060, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, hQ, b, c, cA, cB, d, cC, cD, hR, bL, bM, cE, cF, cG, hS int32
	var hT, F, cH, cI, cJ, cK, cL, cM, cN, cO, bc, cP, o, aN, hU, bd int32
	var hV, cQ, cR, be, hW, hX, hY, cS, cT, hZ, h0, cU, h1, h2, bf, cV int32
	var cW, cX, cY, cZ, c0, e, h3, c1, R, h4, h5, h6, c2, c3, c4, c5 int32
	var bg, bN, h7, h8, h9, c6, c7, ia, ib, G, c8, c9, bO, ic, da, id int32
	var db, ie, ig, H, dc, dd, de, ih, bP, ii, aO, df, dg, ij, ik, il int32
	var dh, bQ, di, dj, af, im, in, io, dk, dl, dm, bh, bR, ip, iq, ir int32
	var dn, do, is, it, I, dp, dq, dr, ds, iu, dt, iv, du, iw, ix, s int32
	var dv, dw, dx, dy, iy, bS, iz, aP, dz, dA, iA, iB, iC, dB, z, dC int32
	var dD, iD, iE, dE, aw, dF, dG, bT, iF, iG, bU, bV, dH, dI, dJ, dK int32
	var ag, dL, ax, dM, iH, iI, ah, dN, iJ, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, bW, dX, dY, dZ, aQ, iK, iL, iM, bi, bX, d0, d1, d2, d3 int32
	var aR, d4, d5, d6, bj, bk, d7, d8, bY, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ai, iN, iO, iP, ei, ej, ek, bl, bZ, iQ, iR, iS, el, em int32
	var iT, iU, J, en, eo, ep, iV, eq, iW, er, iX, iY, t, es, et, eu int32
	var A, iZ, ev, b0, b1, i0, i1, ew, i2, i3, i4, i5, ex, bm, ey, ez int32
	var eA, eB, eC, eD, aS, aT, aU, aV, eE, S, i6, i7, bn, b2, eF, eG int32
	var eH, eI, aj, eJ, aW, eK, i8, i9, ak, eL, ay, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, az, ja, jb, jc, aA, aX, eV, eW, b3, b4, eX, eY int32
	var T, al, bo, bp, bq, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, b5, fb, p, jd, fc, je, fd, jf, jg, u, fe, ff, jh, ji, fg int32
	var fh, fi, br, jj, fj, w, b6, fk, fl, fm, x, y, jk, jl, fn, aB int32
	var jm, b7, fo, b8, fp, b9, fq, jn, ca, cb, fr, fs, jo, jp, jq, ft int32
	var fu, fv, fw, fx, fy, fz, jr, fA, js, fB, jt, ju, fC, fD, fE, fF int32
	var q, fG, fH, jv, fI, jw, fJ, jx, jy, r, bs, aY, jz, fK, jA, jB int32
	var jC, fL, jD, jE, fM, jF, fN, fO, fP, fQ, am, cc, fR, jG, jH, cd int32
	var ce, fS, fT, jI, bt, bu, aZ, cf, cg, K, fU, fV, fW, fX, ch, B int32
	var C, jJ, D, fY, fZ, f0, E, f1, f2, jK, jL, f3, ci, f4, f5, jM int32
	var f6, jN, f7, jO, jP, f8, f9, ga, gb, gc, gd, ge, a0, jQ, jR, gf int32
	var cj, a1, jS, gg, gh, gi, gj, bv, bw, gk, gl, an, gm, ck, gn, gp int32
	var gq, gr, bx, by, bz, g, gs, jT, jU, gt, gu, cl, gv, jV, gw, cm int32
	var gx, gy, a2, jW, jX, jY, jZ, cn, gz, gA, j0, j1, j2, co, gB, cp int32
	var gC, gD, gE, v, gF, gG, j3, cq, cr, gH, gI, j4, j5, gJ, gK, gL int32
	var L, gM, gN, gO, N, gP, gQ, j6, j7, gR, gS, bA, j8, j9, gT, cs int32
	var gU, O, ka, ct, kb, kc, gV, gW, gX, gY, gZ, g0, kd, g1, g2, ke int32
	var kf, kg, U, V, a3, a4, a5, a6, g3, g4, a7, ao, a8, g5, g6, g7 int32
	var aC, aD, aE, aF, aG, g8, g9, ha, hb, hc, hd, he, W, X, Y, Z int32
	var hf, hg, hh, ap, aq, ar, as, hi, bB, cu, cv, cw, cx, cy, hj, hk int32
	var hl, cz, bC, bD, bE, bF, bG, hm, hn, aa, ab, ac, ad, ho, hp, f int32
	var h, i, j, k, l, n, bH, hq, hr, hs, at, aH, aI, P, Q, aJ int32
	var aK, bI, ht, hu, hv, hw, hx, hy, hz, aL, a9, ba, bb, aM, hA, hB int32
	var bJ, hC, hD, hE, hF, hG, hH, hI, hJ, hK, bK, kh, ki, kj, hL, hM int32
	var hN, hO, hP, au, av int32
	var kk int64
	_, _, _, _, _, _ = hY, jC, jZ, j2, kg, kj
	ae = 0
	hQ = m.G0
	b = hQ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ae {
		au = b
		av = ae
		goto g
	}
	cA = 1
	if cA < l2 {
		goto a5
	}
	cB = cA
a6:
	d = m.Env.PyTuple_FromArray(m, l1+4, cB+-1)
	a = m.M
	if d != 0 {
		goto a7
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		au = b
		av = ae
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD == 0 {
		hI = b
		hJ = ae
		hK = c
		goto O
	}
	au = b
	av = ae
g:
	m.G0 = au + 144
	return av
b:
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hL {
		goto P
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hM
	if hM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hN {
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hO
	if hO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	hP = m.G1
	Fn4649(m, hP+64089, 407, hP+1526)
	a = m.M
	au = b
	av = ae
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 89434
	kh = m.G13
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bK+88888, b+96)
	a = m.M
	goto b
O:
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	au = hI
	av = hJ
	goto g
a7:
	hR = m.G1
	kk = *(*int64)(unsafe.Add(a, uint32(hR)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kk
	if l3 == 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto b
	}
	if bL == 0 {
		goto S
	}
	if l2 == 0 {
		goto a8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
a8:
	cF = 1
	if l2 < cF {
		goto ba
	}
	cG = cF
bb:
	hS = m.G1
	hT = Fn4767(m, l3, l1+l2<<2, b+120, c, b+116, cG, bL, hS+68419, 1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hT < 0 {
		goto bc
	}
	if 0 < l2 {
		o = F
		goto r
	}
	cH = (1 - l2) & 7
	if cH == 0 {
		cM = l2
		goto bd
	}
	cI = l2
	cJ = cH
be:
	if F == 0 {
		goto R
	}
	cK = cI + 1
	cL = cJ + -1
	if cL != 0 {
		cI = cK
		cJ = cL
		goto be
	}
	cM = cK
bd:
	if uint32(l2+6) < 7 {
		o = F
		goto r
	}
	cN = cM + -1
bf:
	if F == 0 {
		goto R
	}
	cO = cN + 8
	if cO != 0 {
		cN = cO
		goto bf
	}
	o = F
r:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	hU = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[3])))
	if hV == aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	cQ = 412
	if bd != -1 {
		goto bg
	}
	cR = 0
	f = b
	h = c
	i = d
	j = aN
	k = cR
	l = cQ
	n = cR
a:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if bH == 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hq {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hr
	if hr != 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	at = f
	aH = h
	aI = i
	P = j
	Q = k
	aJ = l
	aK = n
h:
	bI = *(*int32)(unsafe.Add(a, uint32(at)+132))
	if bI == 0 {
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ht {
		goto s
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hu
	if hu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	if P == 0 {
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hv {
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hw
	if hw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hx {
		goto u
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy
	if hy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	hz = m.G1
	Fn4649(m, hz+64089, aJ, hz+1526)
	a = m.M
	aL = at
	a9 = 0
	ba = aH
	bb = aI
	aM = aK
U:
	if aM == 0 {
		goto v
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hA {
		goto v
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hB
	if hB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)+116))
	if bJ == 0 {
		goto w
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto w
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
w:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto V
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hF
	if hF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
V:
	hG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hG {
		au = aL
		av = a9
		goto g
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hH
	if hH != 0 {
		au = aL
		av = a9
		goto g
	}
	hI = aL
	hJ = a9
	hK = ba
	goto O
a5:
	cB = l2
	goto a6
W:
	at = b
	aH = c
	aI = d
	P = hs
	Q = 0
	aJ = 417
	aK = e
	goto h
x:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if c1&268435456 == 0 {
		goto bh
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	if R != 0 {
		goto bi
	}
	h4 = m.G1
	h5 = m.G6
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+36336)
	a = m.M
	c2 = 0
	at = b
	aH = c
	aI = d
	P = c2
	Q = c2
	aJ = 417
	aK = e
	goto h
X:
	c0 = 0
	f = b
	h = c
	i = d
	j = c0
	k = cY
	l = cZ
	n = c0
	goto a
T:
	if bd == 0 {
		goto bj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cV {
		e = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV + 1
	e = bf
	goto x
bg:
	if bd < 2 {
		goto T
	}
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[4])))
	cU = 0
	h1 = m.G50
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	Fn4683(m, h2, h0, cU)
	a = m.M
	cY = cU
	cZ = cQ
	goto X
bc:
	if F == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 89434
	hW = m.G13
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, be+88888, b)
	a = m.M
	goto b
S:
	if l2 < 1 {
		goto bk
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	o = bc
	goto r
ba:
	cG = l2
	goto bb
bj:
	cW = 0
	cX = m.Env.PyList_New(m, cW)
	a = m.M
	if cX != 0 {
		e = cX
		goto x
	}
	cY = cW
	cZ = 414
	goto X
i:
	if aa == 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ho {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hp
	if hp != 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = b
	h = c
	i = d
	j = ab
	k = ac
	l = ad
	n = e
	goto a
Y:
	hm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hm {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hn
	if hn != 0 {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aa = bC
	ab = bE
	ac = bF
	ad = bG
	goto i
Z:
	cz = 0
	bC = cz
	bD = hl
	bE = cz
	bF = cz
	bG = 417
	goto Y
aa:
	hj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if cv == 0 {
		aa = cu
		ab = cw
		ac = cx
		ad = cy
		goto i
	}
	bC = cu
	bD = cv
	bE = cw
	bF = cx
	bG = cy
	goto Y
c:
	hi = 0
	bB = ap
	cu = hi
	cv = hi
	cw = aq
	cx = ar
	cy = as
	goto aa
ac:
	hh = 0
	ap = hf
	aq = hh
	ar = hh
	as = hg
	goto c
d:
	if W == 0 {
		f = b
		h = c
		i = d
		j = X
		k = Y
		l = Z
		n = e
		goto a
	}
	ap = W
	aq = X
	ar = Y
	as = Z
	goto c
ad:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	W = ha
	X = hc
	Y = hd
	Z = he
	goto d
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g8 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g9
	if g9 != 0 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	ha = aC
	hb = aD
	hc = aE
	hd = aF
	he = aG
	goto ad
e:
	fb = 0
	p = m.Env.PyList_New(m, fb)
	a = m.M
	if p != 0 {
		goto bm
	}
	f = b
	h = c
	i = d
	j = 0
	k = fb
	l = 422
	n = e
	goto a
y:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
ae:
	i6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i7 = m.G28
	if i6 == i7 {
		goto bn
	}
	aj = 0
	eJ = b + 124
	aW = S
	eK = -2147483647
bo:
	i8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[5])))
	if ak == 0 {
		eT = aj
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
bq:
	ay = m.Env.PyObject_Vectorcall(m, aW, eJ, eK, ak)
	a = m.M
	if aj == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eO {
		goto af
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eP
	if eP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	if ay != 0 {
		goto br
	}
	eT = eS
bp:
	eU = 0
	aa = eT
	ab = eU
	ac = eU
	ad = 417
	goto i
bh:
	if c1&134217728 == 0 {
		goto bs
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto bt
	}
	im = m.G1
	in = m.G6
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+36336)
	a = m.M
	ef = dj
bu:
	f = b
	h = c
	i = d
	j = 0
	k = ef
	l = 419
	n = e
	goto a
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c4 = b + 124
	c5 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[6])))
	bN = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[7])))
	if bN != h7 {
		goto bw
	}
	c6 = 24
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(bg+c6)))
	if c7 == 0 {
		goto ah
	}
	ia = m.T0[c7].(func(*base.Module, int32, int32, int32, int32) int32)(m, bg, c4, -2147483646, 0)
	a = m.M
	G = ia
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if G == bO {
		hs = bO
		goto W
	}
	ic = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[8])))
	id = *(*int32)(unsafe.Add(a, uint32(G)+4))
	db = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if db == 0 {
		goto bz
	}
	ie = m.T0[db].(func(*base.Module, int32, int32) int32)(m, G, da)
	a = m.M
	H = ie
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H == 0 {
		hl = G
		goto Z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	de = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[9])))
	bP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[10])))
	ii = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bP, ii)
	a = m.M
	if aO == 0 {
		goto bB
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	S = aO
	goto ae
ah:
	ib = m.Env.PyObject_VectorcallDict(m, bg, c4, int32(-2147483646), int32(0))
	a = m.M
	G = ib
	goto by
bw:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+85)))
	if h8&8 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	c6 = h9
	goto bx
bz:
	ig = m.Env.PyObject_GetAttr(m, G, da)
	a = m.M
	H = ig
	goto bA
bB:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ak
	}
	ij = m.G15
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dg, ik)
	a = m.M
	if il != 0 {
		goto bD
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = dh
bE:
	f = b
	h = c
	i = d
	j = 0
	k = di
	l = 417
	n = e
	goto a
ak:
	bQ = Fn4652(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	if bQ != 0 {
		S = bQ
		goto ae
	}
	di = 0
	goto bE
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
al:
	eE = 0
	ap = s
	aq = eE
	ar = eE
	as = 419
	goto c
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 0 {
		goto bF
	}
	iN = m.G1
	iO = m.G6
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.Env.PyErr_SetString(m, iP, iN+36336)
	a = m.M
	f = b
	h = c
	i = d
	j = aN
	k = 0
	l = 421
	n = e
	goto a
bG:
	eg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eg {
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eh
	if eh == 0 {
		b5 = bj
		goto y
	}
	goto e
bt:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dk + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = b + 124
	dm = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[6])))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[7])))
	if bR != ip {
		goto bI
	}
	dn = 24
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(bh+dn)))
	if do == 0 {
		goto am
	}
	is = m.T0[do].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, dl, -2147483646, 0)
	a = m.M
	I = is
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	dr = 0
	ds = 419
	if I != 0 {
		goto bL
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
am:
	it = m.Env.PyObject_VectorcallDict(m, bh, dl, int32(-2147483646), int32(0))
	a = m.M
	I = it
	goto bK
bI:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+85)))
	if iq&8 == 0 {
		goto am
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	dn = ir
	goto bJ
bL:
	iu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[8])))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if du == 0 {
		goto bM
	}
	iw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, I, dt)
	a = m.M
	s = iw
bN:
	if s != 0 {
		goto bO
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
bM:
	ix = m.Env.PyObject_GetAttr(m, I, dt)
	a = m.M
	s = ix
	goto bN
bO:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[9])))
	bS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[10])))
	iz = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bS, iz)
	a = m.M
	if aP == dx {
		goto bP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dz {
		z = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dz + 1
	z = aP
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dC + 1
bQ:
	dD = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	dE = 0
	aw = m.Env.PyObject_VectorcallMethod(m, iE, b+120, int32(-2147483646), dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	bT = 419
	if aw == 0 {
		ap = s
		aq = z
		ar = dE
		as = bT
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iG = m.G28
	if iF == iG {
		goto bR
	}
	ag = 0
	dL = b + 124
	ax = z
	dM = -2147483647
bS:
	iH = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	iI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[5])))
	if ah == 0 {
		dX = aw
		dY = ag
		dZ = ax
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN + 1
bU:
	iJ = m.Env.PyObject_Vectorcall(m, ax, dL, dM, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iJ
	if ag == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dW != 0 {
		goto bV
	}
	bW = 0
	dX = bW
	dY = bW
	dZ = bW
bT:
	bB = s
	cu = dX
	cv = dY
	cw = dZ
	cx = 0
	cy = bT
	goto aa
bP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bW
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dA, iB)
	a = m.M
	if iC == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dB = Fn4652(m, bS)
	a = m.M
	if dB == 0 {
		goto al
	}
	z = dB
	goto ap
bR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dH + 1
bX:
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dI + 1
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ag = bV
	dL = b + 120
	ax = bU
	dM = 2
	goto bS
bV:
	aQ = m.Env.PyDict_Copy(m, c)
	a = m.M
	if aQ == 0 {
		hf = s
		hg = bT
		goto ac
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iL = m.G28
	if iK == iL {
		goto bZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aR = s
	d4 = iM
	d5 = b + 124
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	bj = m.Env.PyObject_VectorcallDict(m, aR, d5, d6, aQ)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d7 {
		goto B
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d8
	if d8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if bj != 0 {
		goto bG
	}
	ef = 0
	goto bu
bZ:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
b2:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto ay
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	aR = bX
	d4 = bi
	d5 = b + 120
	d6 = 2
	goto b0
bF:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ej = b + 124
	ek = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[6])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[7])))
	if bZ != iQ {
		goto b4
	}
	el = 24
b5:
	em = *(*int32)(unsafe.Add(a, uint32(bl+el)))
	if em == 0 {
		goto az
	}
	iT = m.T0[em].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, ej, -2147483646, 0)
	a = m.M
	J = iT
b6:
	en = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	if J != 0 {
		goto b7
	}
	ep = 0
	f = b
	h = c
	i = d
	j = ep
	k = ep
	l = 421
	n = e
	goto a
az:
	iU = m.Env.PyObject_VectorcallDict(m, bl, ej, int32(-2147483646), int32(0))
	a = m.M
	J = iU
	goto b6
b4:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if iR&8 == 0 {
		goto az
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	el = iS
	goto b5
b7:
	iV = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[8])))
	iW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if er == 0 {
		goto b8
	}
	iX = m.T0[er].(func(*base.Module, int32, int32) int32)(m, J, eq)
	a = m.M
	t = iX
b9:
	if t != 0 {
		goto ca
	}
	es = 0
	aS = es
	aT = J
	aU = es
	aV = 421
k:
	aC = aS
	aD = aT
	aE = aU
	aF = 0
	aG = aV
	goto j
b8:
	iY = m.Env.PyObject_GetAttr(m, J, eq)
	a = m.M
	t = iY
	goto b9
ca:
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	A = m.Env.PyDict_Copy(m, c)
	a = m.M
	if A == 0 {
		f = b
		h = c
		i = d
		j = t
		k = 0
		l = 421
		n = e
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+64))
	if ev == 0 {
		goto cb
	}
	b0 = 421
	b1 = 0
	i0 = m.G1
	i1 = m.Env.Py_EnterRecursiveCall(m, i0+9520)
	a = m.M
	if i1 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, t, d, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ew != 0 {
		bm = ew
		goto aC
	}
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	i3 = m.G1
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+36487)
	a = m.M
	aS = b1
	aT = A
	aU = t
	aV = b0
	goto k
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eD
	if eD != 0 {
		goto e
	}
	b5 = bm
	goto y
cb:
	ex = m.Env.PyObject_Call(m, t, d, A)
	a = m.M
	if ex != 0 {
		bm = ex
		goto aC
	}
	aS = 0
	aT = A
	aU = t
	aV = 421
	goto k
bn:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eF + 1
cc:
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eG + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	aj = b2
	eJ = b + 120
	aW = bn
	eK = 2
	goto bo
br:
	az = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	if az == 0 {
		hl = ay
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G28
	if ja == jb {
		goto ce
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	T = 0
	al = jc
	bo = b + 124
	bp = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	bq = m.Env.PyObject_VectorcallDict(m, al, bo, bp, az)
	a = m.M
	if T == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	if bq == e8 {
		hs = e5
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e9 {
		goto e
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fa
	if fa != 0 {
		goto e
	}
	b5 = bq
	goto y
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV + 1
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eW {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	b3 = 2
	b4 = b + 120
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = aX
	al = aA
	bo = b4
	bp = b3
	goto C
bm:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[13])))
	je = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto ch
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, o, fc)
	a = m.M
	u = jf
ci:
	fe = 422
	if u == 0 {
		hf = p
		hg = fe
		goto ac
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jh = m.G20
	if ff == jh {
		goto cj
	}
	ji = m.G21
	if ff != ji {
		goto ck
	}
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fg + 1
cl:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	w = u
	b6 = fh
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto aJ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fl
	if fl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	fm = 0
	x = fm
	y = fm
cn:
	if b6 != 0 {
		goto co
	}
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jl = m.G20
	fn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jk != jl {
		goto cp
	}
	if fn <= aB {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(jm+aB<<2)))
	fo = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fo < 1073741824 {
		b9 = b7
		fq = fo
		goto aK
	}
	ca = aB
	cb = b7
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca + 1
	g = cb
cq:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jT = m.G21
	if gs == jT {
		goto cr
	}
	jU = m.G20
	if gs != jU {
		goto cs
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gt != 2 {
		a2 = gt
		goto aM
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gv {
		gw = gu
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gv + 1
	jV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gw = jV
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE == 0 {
		gL = g
		goto aO
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto E
	}
	gM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gM {
		goto E
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gN
	if gN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gO
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == gO {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto F
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j7 = m.G10
	if j6 != j7 {
		goto cv
	}
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gR {
		bA = L
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gR + 1
	bA = L
aP:
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j9 = m.G10
	if j8 != j9 {
		goto cw
	}
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gT + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	gU = N
cy:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = gU
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ka <= ct {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ct + 1
	kb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+ct<<2))) = O
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	x = N
	y = L
	goto cn
ch:
	jg = m.Env.PyObject_GetAttr(m, o, fc)
	a = m.M
	u = jg
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	fi = 0
	br = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if br == 0 {
		aC = p
		aD = u
		aE = 0
		aF = fi
		aG = 422
		goto j
	}
	jj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if fj != 0 {
		w = br
		b6 = fj
		goto cm
	}
	aC = p
	aD = u
	aE = br
	aF = fi
	aG = 422
	goto j
n:
	if ao == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	g7 = 422
	if a7 == 0 {
		W = p
		X = w
		Y = a8
		Z = g7
		goto d
	}
	aC = p
	aD = a7
	aE = w
	aF = a8
	aG = g7
	goto j
H:
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g3 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g4
	if g4 != 0 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a7 = a3
	ao = a4
	a8 = a6
	goto n
f:
	if y == 0 {
		a7 = U
		ao = x
		a8 = V
		goto n
	}
	a3 = U
	a4 = x
	a5 = y
	a6 = V
	goto H
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	kd = Fn4776(m)
	a = m.M
	if kd != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g1 = m.G1
	if cr != 0 {
		goto cC
	}
	g2 = 18628
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	ke = m.G38
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, g1+37992, b+64)
	a = m.M
cB:
	U = 0
	V = 0
	goto f
cE:
	gX = 0
	a3 = gX
	a4 = N
	a5 = L
	a6 = gX
	goto H
l:
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		goto aT
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fv
	if fv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	if y == 0 {
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto I
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto J
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	jr = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[13])))
	js = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(js)+76))
	if fB == 0 {
		goto cF
	}
	jt = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, o, fA, p)
	a = m.M
	fC = jt
cG:
	fD = 0
	if fC < fD {
		bx = p
		by = fD
		bz = fe
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fE {
		goto aU
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fF
	if fF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto cH
	}
	fG = 0
	f = b
	h = c
	i = d
	j = fG
	k = fG
	l = 423
	n = e
	goto a
co:
	fr = m.T0[b6].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if fr != 0 {
		g = fr
		goto cq
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto l
	}
	jo = m.G37
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = Fn4684(m, fs, jp)
	a = m.M
	if jq != 0 {
		goto cI
	}
	ft = 0
	U = ft
	V = ft
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq + 1
	jn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ca = jn
	cb = b9
	goto aL
cp:
	if fn <= aB {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w+16+aB<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fp {
		ca = aB
		cb = b8
		goto aL
	}
	b9 = b8
	fq = fp
	goto aK
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cF:
	ju = m.Env.PyObject_SetAttr(m, o, fA, p)
	a = m.M
	fC = ju
	goto cG
o:
	ap = bx
	aq = 0
	ar = by
	as = bz
	goto c
cH:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fH
	jv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[14])))
	jw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fJ == fH {
		goto cJ
	}
	jx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, o, fI)
	a = m.M
	r = jx
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bs = 0
	aY = 423
	if r == bs {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	jz = m.G5
	if r != jz {
		goto cL
	}
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK + 13808
	jA = m.G4
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, fK+89139, b+80)
	a = m.M
	ap = q
	aq = 0
	ar = bs
	as = aY
	goto c
cJ:
	jy = m.Env.PyObject_GetAttr(m, o, fI)
	a = m.M
	r = jy
	goto cK
cL:
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jD = m.G9
	jE = m.G1
	if fL == jD {
		goto cM
	}
	fM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[15])))
	jF = m.G22
	if fL != jF {
		goto cN
	}
cM:
	fN = m.Env.PyDict_Size(m, r)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if fO <= 1073741823 {
		goto cO
	}
	aZ = r
	cf = 1
	cg = fN
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ == 0 {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	K = aZ
	fU = cf
	fV = cg
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aW
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aW:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jJ = Fn4806(m, K, fV, b+140, b+136, b+132, fU)
	a = m.M
	switch jJ + 1 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto L
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fY {
		goto L
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	if fZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f0
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == f0 {
		goto M
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f1 {
		goto M
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f2
	if f2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G10
	if jK != jL {
		goto cS
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	a0 = D
cU:
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jR = m.G10
	if jQ != jR {
		goto cV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	a1 = E
cX:
	jS = m.Env.PyDict_SetItem(m, q, a0, a1)
	a = m.M
	if jS != 0 {
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gi {
		B = E
		C = D
		goto K
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gj
	if gj != 0 {
		B = E
		C = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	B = E
	C = D
	goto K
aY:
	K = am
	fU = fQ
	fV = 0
	goto cP
cN:
	if fM == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	fQ = 0
	am = m.Env.PyObject_VectorcallMethod(m, fM, b+120, int32(-2147483647), fQ)
	a = m.M
	if am != 0 {
		goto cZ
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	ap = q
	aq = cc
	ar = cc
	as = aY
	goto c
cO:
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fO + fP
	aZ = r
	cf = fP
	cg = fN
	goto aV
p:
	aZ = bt
	cf = 0
	cg = bu
	goto aV
cY:
	jI = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bt = jI
	bu = 0
	goto p
cZ:
	fR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jG = m.G21
	if fR == jG {
		goto aY
	}
	jH = m.G20
	if fR == jH {
		goto aY
	}
	cd = m.Env.PyObject_GetIter(m, am)
	a = m.M
	ce = 0
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		bt = cd
		bu = ce
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		bt = cd
		bu = ce
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bt = cd
	bu = ce
	goto p
q:
	gm = 423
	ck = 0
	if an == ck {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gn {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gp
	gq = 423
	gr = 0
	if gp != 0 {
		W = q
		X = K
		Y = gr
		Z = gq
		goto d
	}
	ha = q
	hb = an
	hc = K
	hd = gr
	he = gq
	goto ad
aZ:
	gk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gk {
		an = bv
		goto q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gl
	if gl != 0 {
		an = bv
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	an = bv
	goto q
N:
	bv = E
	bw = D
	goto aZ
cQ:
	if C == 0 {
		an = B
		goto q
	}
	bv = B
	bw = C
	goto aZ
cR:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	Fn4624(m, C)
	a = m.M
	Fn4624(m, B)
	a = m.M
	jM = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[14])))
	jN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+76))
	if f7 == 0 {
		goto c0
	}
	jO = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, o, f6, q)
	a = m.M
	f8 = jO
c1:
	f9 = 0
	if f8 < f9 {
		bx = q
		by = f9
		bz = aY
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto a1
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		aL = b
		a9 = gc
		ba = c
		bb = d
		aM = e
		goto U
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	aL = b
	a9 = ge
	ba = c
	bb = d
	aM = e
	goto U
cS:
	ci = m.Env.PyObject_Str(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if ci != 0 {
		a0 = ci
		goto cU
	}
	goto N
c0:
	jP = m.Env.PyObject_SetAttr(m, o, f6, q)
	a = m.M
	f8 = jP
	goto c1
cV:
	cj = m.Env.PyObject_Str(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	if cj == 0 {
		goto N
	}
	a1 = cj
	goto cX
aO:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	goto m
cs:
	v = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if v != 0 {
		goto c2
	}
	U = g
	V = 0
	goto f
c3:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	gB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gB {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gB + 1
c4:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	gC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gC + 1
	goto aN
aM:
	if a2 < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jW = m.G1
	jX = m.G38
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, jW+88972, b+32)
	a = m.M
	U = g
	V = 0
	goto f
cr:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gy == 2 {
		goto c3
	}
	a2 = gy
	goto aM
c5:
	cn = 0
	if a2 < cn {
		U = g
		V = cn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	gz = m.G1
	if a2 == 1 {
		goto c6
	}
	gA = 18628
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	j0 = m.G38
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_Format(m, j1, gz+37992, b+48)
	a = m.M
	U = g
	V = cn
	goto f
c6:
	gA = 89434
	goto c7
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	if cr == 0 {
		gY = 0
		goto aR
	}
	gH = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	if gH == 0 {
		gY = 1
		goto aR
	}
	gI = 0
	j4 = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j5 = Fn4773(m, j4, 2)
	a = m.M
	if j5 < gI {
		U = gI
		V = v
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto m
	}
	gL = v
	goto aO
a3:
	goto cE
cv:
	gS = m.Env.PyObject_Str(m, L)
	a = m.M
	if gS == 0 {
		goto a3
	}
	bA = gS
	goto aP
cz:
	kc = m.Env.PyList_Append(m, p, O)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	if kc != 0 {
		goto a3
	}
	goto cA
aQ:
	a3 = bA
	a4 = N
	a5 = L
	a6 = 0
	goto H
cw:
	cs = m.Env.PyObject_Str(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	if cs == 0 {
		goto aQ
	}
	gU = cs
	goto cy
cC:
	g2 = 89434
	goto cD
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gs, b, S, gt, aE, bd, be, cg, bf, ch, bg, ci, bh, cj, bi, ck int32
	var bj, cl, bk, cm, bl, cn, bm, co, bn, cp, gu, gv, gw, gx, bo, cq int32
	var gy, gz, bp, cr, gA, gB, bq, cs, gC, gD, ct, gE, gF, gG, gH, cu int32
	var gI, gJ, gK, gL, cv, gM, gN, gO, gP, br, cw, cx, gQ, aF, cy, aG int32
	var gR, bs, gS, bt, cz, bu, cA, bv, cB, bw, cC, bx, cD, by, cE, bz int32
	var cF, bA, cG, bB, cH, bC, cI, gT, gU, bD, cJ, gV, gW, bE, cK, gX int32
	var gY, bF, cL, gZ, g0, cM, g1, g2, g3, g4, cN, g5, g6, g7, g8, cO int32
	var g9, ha, hb, hc, bG, cP, cQ, hd, aH, cR, ag, he, cS, cT, hf, hg int32
	var hh, B, T, cU, cV, u, e, bH, cW, c, K, cX, cY, cZ, hi, hj int32
	var c0, c1, hk, bI, hl, ah, c2, c3, hm, hn, ho, c4, ai, c5, c6, I int32
	var hp, c7, hq, c8, c9, hr, bJ, hs, aj, da, db, ht, hu, hv, hw, hx int32
	var dc, C, hy, dd, hz, de, hA, hB, J, aI, df, hC, hD, bK, bL, dg int32
	var dh, di, dj, ak, U, dk, dl, dm, dn, do, dp, dq, hE, hF, dr, hG int32
	var ds, hH, V, dt, hI, hJ, aJ, al, hK, hL, i, du, O, hM, hN, bM int32
	var bN, hO, hP, f, dv, dw, dx, hQ, dy, dz, dA, am, dB, bO, hR, dC int32
	var bP, aK, dD, hS, hT, hU, hV, g, j, hW, hX, hY, dE, hZ, dF, h0 int32
	var bQ, bR, dG, h1, h2, dH, dI, h3, h4, h5, h6, h7, h8, h9, dJ, dK int32
	var ia, ib, W, dL, ic, id, ie, dM, dN, d, bS, dO, ig, ih, ii, dP int32
	var ij, ik, il, im, dQ, dR, dS, in, io, ip, k, bT, iq, ir, X, dT int32
	var is, it, iu, dU, dV, iv, iw, dW, dX, P, dY, ix, iy, iz, dZ, d0 int32
	var iA, aL, iB, aM, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bU, Q, d1 int32
	var d2, d3, iL, iM, iN, aN, d4, d5, d6, aO, d7, bV, iO, iP, iQ, d8 int32
	var d9, iR, iS, iT, y, ea, eb, ec, ed, ee, ef, iU, bW, iV, an, eg int32
	var eh, iW, iX, iY, ei, L, Y, Z, ej, ek, el, em, h, en, eo, ep int32
	var iZ, eq, er, i0, i1, i2, i3, es, et, i4, i5, aa, eu, i6, i7, i8 int32
	var ev, ew, i9, ex, ey, ez, ja, jb, jc, jd, eA, je, eB, jf, jg, eC int32
	var jh, eD, ji, eE, jj, jk, eF, jl, eG, jm, eH, jn, jo, eI, v, eJ int32
	var jp, jq, eK, eL, eM, bX, eN, aP, jr, eO, t, bY, aQ, w, N, js int32
	var jt, eP, ju, bZ, eQ, b0, eR, b1, eS, b2, eT, eU, jv, jw, jx, eV int32
	var eW, eX, eY, jy, eZ, jz, e0, jA, jB, e1, e2, b3, e3, e4, jC, e5 int32
	var jD, e6, jE, jF, e7, jG, e8, jH, e9, jI, jJ, fa, jK, fb, jL, fc int32
	var jM, jN, fd, jO, fe, jP, ff, jQ, jR, fg, jS, fh, jT, fi, jU, jV int32
	var fj, jW, fk, jX, fl, jY, jZ, fm, j0, fn, j1, fo, j2, j3, fp, j4 int32
	var fq, j5, fr, j6, j7, fs, ft, fu, fv, fw, aR, z, b4, fx, fy, fz int32
	var fA, j8, j9, R, fB, fC, ka, b5, kb, kc, fD, fE, ao, ap, b6, fF int32
	var fG, aq, ar, as, fH, fI, x, at, au, av, aw, D, E, A, F, G int32
	var H, fJ, fK, aS, aT, aU, aV, aW, fL, fM, ax, ay, az, aA, aX, aY int32
	var aZ, a0, fN, fO, a1, a2, a3, l, n, o, p, q, r, s, fP, b7 int32
	var a4, a5, a6, a7, fQ, fR, fS, fT, fU, fV, fW, fX, fY, b8, ab, b9 int32
	var ac, ad, ca, cb, aB, ae, af, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, cc, gb, aC, cd, a8, gc, gd, ge, gf, gg, ce, a9, gh int32
	var gi, gj, gk, ba, kd, ke, kf, bb, cf, bc, gl, gm, gn, gp, gq, gr int32
	var aD, kg, kh, ki, kj, kk int64
	_, _, _ = he, hh, kf
	gs = m.G0
	b = gs - 160
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	S = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gt
	kg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	if l3 == 0 {
		goto F
	}
	aE = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < aE {
		bb = aE
		goto o
	}
	if bd == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 18628
	he = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cS = ag + 4318
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 2 {
		goto a0
	}
	cT = 10
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, ag+88888, b)
	a = m.M
	bb = 0
o:
	cf = bb
a2:
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+cf)))
	if bc == 0 {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gm
	if gm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	gn = cf + 4
	if gn != 40 {
		cf = gn
		goto a2
	}
	gp = m.G1
	Fn5422(m, gp+67227, 16, gp+1140)
	a = m.M
	gq = b
	gr = 0
a3:
	m.G0 = gq + 160
	return gr
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 18628
	kd = m.G13
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, ba+88888, b+32)
	a = m.M
	bb = aE
	goto o
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cX + 1
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
a5:
	cZ = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[22])))
	c0 = m.Env.PySequence_Contains(m, K, hj)
	a = m.M
	if cZ <= c0 {
		goto a6
	}
	cc = 28
R:
	gb = m.G1
	Fn5422(m, gb+67227, cc, gb+1140)
	a = m.M
	aC = e
	cd = b
	a8 = K
	gc = cZ
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gd {
		goto S
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ge
	if ge != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
S:
	if aC == 0 {
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		goto q
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gg
	if gg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	ce = 0
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(cd+112+ce)))
	if a9 == 0 {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gh {
		goto r
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gi
	if gi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	gj = ce + 4
	if gj != 40 {
		ce = gj
		goto a8
	}
	gq = cd
	gr = gc
	goto a3
F:
	switch l2 + -2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto a9
	default:
		goto aX
	}
G:
	gu = m.G1
	gv = Fn5522(m, l3, l1+l2<<2, b+64, b+112, l2, bd, gu+68419)
	a = m.M
	if gv < 0 {
		bb = aE
		goto o
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		goto ba
	}
	gx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[23])))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
ba:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gy != 0 {
		goto bc
	}
	gz = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[24])))
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cr + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
bc:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gA != 0 {
		goto be
	}
	gB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[23])))
	cs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
be:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gC != 0 {
		goto bg
	}
	gD = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ct {
		goto bh
	}
	gE = m.G12
	*(*int32)(unsafe.Add(a, uint32(gE))) = ct + 1
bh:
	gF = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gF
bg:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gG != 0 {
		goto bi
	}
	gH = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < cu {
		goto bj
	}
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(gI))) = cu + 1
bj:
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
bi:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gK != 0 {
		goto bk
	}
	gL = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bl
	}
	gM = m.G12
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bl:
	gN = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
bk:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gO != 0 {
		goto bm
	}
	gP = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[23])))
	cw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cw + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cx != 0 {
		aG = cx
		goto bo
	}
	gQ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[25])))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	aG = aF
bo:
	if 1 < uint32(l2) {
		B = aG
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gR == 0 {
		gk = l2
		goto Q
	}
	bs = l2 + 1
	if bs == 2 {
		B = aG
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b+112+bs<<2)))
	if gS == 0 {
		gk = bs
		goto Q
	}
	B = aG
	goto e
H:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto G
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < co {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = co + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto H
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	goto I
K:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	goto J
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ck {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ck + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto L
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cj + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto M
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	goto N
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	goto O
aW:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	goto P
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	gT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gT != 0 {
		goto bC
	}
	gU = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[23])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cJ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
bC:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gV != 0 {
		goto bE
	}
	gW = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[24])))
	cK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
bE:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gX != 0 {
		goto bG
	}
	gY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[23])))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gZ != 0 {
		goto bI
	}
	g0 = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < cM {
		goto bJ
	}
	g1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g1))) = cM + 1
bJ:
	g2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g2
bI:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g3 != 0 {
		goto bK
	}
	g4 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cN {
		goto bL
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = cN + 1
bL:
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g6
bK:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g7 != 0 {
		goto bM
	}
	g8 = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cO {
		goto bN
	}
	g9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g9))) = cO + 1
bN:
	ha = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ha
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hb != 0 {
		goto bO
	}
	hc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[23])))
	cP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cP + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cQ != 0 {
		B = cQ
		goto e
	}
	hd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[25])))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	B = aH
	goto e
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	goto T
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	goto U
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cE {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cE + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	goto V
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cD + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	goto W
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cC + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	goto X
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	goto Y
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cA + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	goto Z
a9:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cz {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	goto aa
aY:
	cS = ag + 5029
	goto aZ
a0:
	cT = 2
	goto a1
a6:
	if c0 == 1 {
		goto bZ
	}
	I = K
s:
	hp = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < c7 {
		goto b0
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = c7 + 1
b0:
	c8 = m.G5
	if cV == c8 {
		V = c8
		goto b1
	}
	c9 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[26])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[27])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aj == 0 {
		goto b2
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		C = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	C = aj
ab:
	hy = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[28])))
	hz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if de == 0 {
		goto b3
	}
	hA = m.T0[de].(func(*base.Module, int32, int32) int32)(m, C, dd)
	a = m.M
	J = hA
b4:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if J == 0 {
		goto b5
	}
	if 1073741823 < aI {
		goto ac
	}
	df = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	hC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hD = m.G28
	if hC == hD {
		goto b6
	}
	ak = J
	U = 0
	dk = b + 68
	dl = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	dm = Fn5420(m, ak, dk, dl)
	a = m.M
	if U == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	hE = m.G5
	if dm == 0 {
		b7 = hE
		goto u
	}
	hF = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < dr {
		goto ae
	}
	hG = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ds
	if ds != 0 {
		goto ae
	}
	hH = m.G5
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ae:
	V = dm
b1:
	dt = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[22])))
	aJ = m.Env.PySequence_Contains(m, bH, hJ)
	a = m.M
	if dt <= aJ {
		goto b8
	}
	al = 0
	l = e
	n = al
	o = al
	p = al
	q = al
	r = 35
	s = al
a:
	fP = m.G1
	Fn5422(m, fP+67227, r, fP+1140)
	a = m.M
	b8 = l
	ab = n
	b9 = b
	ac = o
	ad = p
	ca = dt
	cb = I
	aB = V
	ae = q
	af = s
af:
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fZ {
		goto ag
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0
	if f0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ag:
	if ae == 0 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto v
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if af == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		goto w
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ab == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f5 {
		goto x
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f6
	if f6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f9 {
		goto z
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ga
	if ga != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	aC = b8
	cd = b9
	a8 = cb
	gc = ca
	goto a7
bZ:
	c1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[26])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
	hl = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bI, hl)
	a = m.M
	if ah == 0 {
		goto b9
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c2 {
		ai = ah
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2 + 1
	ai = ah
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		I = ai
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		I = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	I = ai
	goto s
b9:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, c3, hn)
	a = m.M
	if ho != 0 {
		goto ca
	}
	cc = 29
	goto R
ai:
	c4 = Fn5463(m, bI)
	a = m.M
	if c4 != 0 {
		ai = c4
		goto ah
	}
	cc = 29
	goto R
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	fY = m.G1
	Fn5422(m, fY+67227, fR, fY+1140)
	a = m.M
	b8 = fQ
	ab = fS
	b9 = b
	ac = fT
	ad = fU
	ca = 0
	cb = I
	aB = fV
	ae = fW
	af = fX
	goto af
h:
	a7 = 0
	fQ = e
	fR = a4
	fS = a7
	fT = a5
	fU = a7
	fV = a6
	fW = a7
	fX = a7
	goto aj
u:
	a4 = 33
	a5 = 0
	a6 = b7
	goto h
ak:
	if dH == 0 {
		goto al
	}
	dI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[30])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[31])))
	h5 = m.Env.PyDict_SetItem(m, j, h3, h4)
	a = m.M
	if 0 <= h5 {
		goto al
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 43
	s = f
	goto a
b5:
	h0 = m.G5
	bQ = 0
	bR = 33
	if 1073741823 < aI {
		a4 = bR
		a5 = bQ
		a6 = h0
		goto h
	}
	dG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	h1 = m.G5
	if dG != 0 {
		a4 = bR
		a5 = bQ
		a6 = h1
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h2 = m.G5
	a4 = bR
	a5 = bQ
	a6 = h2
	goto h
b2:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cb
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, db, hu)
	a = m.M
	if hw == 0 {
		b7 = hv
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	hx = m.G5
	dc = Fn5463(m, bJ)
	a = m.M
	if dc == 0 {
		b7 = hx
		goto u
	}
	C = dc
	goto ab
b3:
	hB = m.Env.PyObject_GetAttr(m, C, dd)
	a = m.M
	J = hB
	goto b4
b6:
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dg + 1
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dh + 1
cd:
	di = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	ak = bK
	U = bL
	dk = b + 64
	dl = 2
	goto b7
b8:
	hK = m.G12
	hL = m.G11
	if aJ == 1 {
		goto ce
	}
	i = hK
cf:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = du + 1
cg:
	O = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[22])))
	bM = m.Env.PySequence_Contains(m, e, hN)
	a = m.M
	if O <= bM {
		goto ch
	}
	bN = 0
	l = e
	n = bN
	o = O
	p = bN
	q = i
	r = 36
	s = bN
	goto a
ce:
	i = hL
	goto cf
ch:
	hO = m.G12
	hP = m.G11
	if bM == 1 {
		goto ci
	}
	f = hO
cj:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
ck:
	if aJ == 1 {
		goto cl
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx < 1073741824 {
		am = dw
		dB = dx
		goto an
	}
	hQ = m.G12
	dy = m.G11
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz != 0 {
		g = dy
		j = dz
		goto A
	}
	l = e
	n = dy
	o = O
	p = 0
	q = hQ
	r = 39
	s = f
	goto a
ci:
	f = hP
	goto cj
A:
	hW = m.G5
	hX = m.G12
	hY = m.G11
	dE = base.B2i32(u == hY) | (base.B2i32(u == hX) | base.B2i32(u == hW))
	if dE != 1 {
		goto cm
	}
	hZ = m.G11
	dH = base.B2i32(u == hZ)
	goto ak
ao:
	dD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[32])))
	hT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[22])))
	hU = m.Env.PyDict_SetItem(m, aK, hS, hT)
	a = m.M
	hV = m.G11
	if 0 <= hU {
		g = bP
		j = aK
		goto A
	}
	l = e
	n = bP
	o = 0
	p = aK
	q = hV
	r = 41
	s = f
	goto a
cn:
	if aJ != 1 {
		g = am
		j = bO
		goto A
	}
	bP = am
	aK = bO
	goto ao
co:
	hR = m.G11
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC != 0 {
		bP = u
		aK = dC
		goto ao
	}
	l = e
	n = u
	o = O
	p = 0
	q = hR
	r = 39
	s = f
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO != 0 {
		goto cn
	}
	l = e
	n = am
	o = O
	p = 0
	q = i
	r = 39
	s = f
	goto a
cl:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto co
	}
	am = u
	dB = dA
	goto an
cm:
	dF = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dF {
		dH = dF
		goto ak
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 42
	s = f
	goto a
al:
	h6 = m.G11
	if T == h6 {
		goto ap
	}
	h7 = m.G12
	if T == h7 {
		goto ap
	}
	h8 = m.G5
	if T != h8 {
		goto cp
	}
ap:
	h9 = m.G11
	dK = base.B2i32(T == h9)
cq:
	if dK == 0 {
		goto i
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[33])))
	W = m.Env.PyUnicode_Join(m, ib, T)
	a = m.M
	if W != 0 {
		goto cr
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 45
	s = f
	goto a
cp:
	dJ = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto cq
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 44
	s = f
	goto a
j:
	l = a1
	n = g
	o = a3
	p = j
	q = i
	r = a2
	s = f
	goto a
aq:
	fN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fN {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO
	if fO != 0 {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a1 = aX
	a2 = aZ
	a3 = a0
	goto j
k:
	if ay == 0 {
		a1 = ax
		a2 = az
		a3 = aA
		goto j
	}
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	goto aq
ar:
	fL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fL {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fM
	if fM != 0 {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ax = aS
	ay = aT
	az = aV
	aA = aW
	goto k
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	if F == 0 {
		ax = D
		ay = E
		az = G
		aA = H
		goto k
	}
	aS = D
	aT = E
	aU = F
	aV = G
	aW = H
	goto ar
f:
	D = e
	E = at
	A = au
	F = 0
	G = av
	H = aw
	goto c
i:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto cs
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 48
	s = f
	goto a
cr:
	dL = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[34])))
	ie = m.Env.PyDict_SetItem(m, j, id, W)
	a = m.M
	if !(dL <= ie) {
		at = 0
		au = W
		av = 45
		aw = dL
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
cs:
	bS = 0
	dO = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[35])))
	ih = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[36])))
	ii = m.Env.PyDict_SetItem(m, d, ig, ih)
	a = m.M
	if !(bS <= ii) {
		dP = 0
		D = e
		E = bS
		A = d
		F = dP
		G = 48
		H = dP
		goto c
	}
	ij = m.G11
	if g == ij {
		goto at
	}
	ik = m.G12
	if g == ik {
		goto at
	}
	il = m.G5
	if g != il {
		goto ct
	}
at:
	im = m.G11
	dR = base.B2i32(g == im)
cu:
	if dR != 0 {
		goto au
	}
	dS = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[32])))
	io = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[22])))
	ip = m.Env.PyDict_SetItem(m, d, in, io)
	a = m.M
	if 0 <= ip {
		goto au
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 51
	s = f
	goto a
ct:
	dQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cu
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 50
	s = f
	goto a
au:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = e
		n = g
		o = d
		p = j
		q = i
		r = 54
		s = f
		goto a
	}
	bT = 54
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[33])))
	X = m.Env.PyUnicode_Join(m, ir, I)
	a = m.M
	if X == 0 {
		at = bS
		au = k
		av = bT
		aw = d
		goto f
	}
	dT = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[37])))
	iu = m.Env.PyDict_SetItem(m, k, it, X)
	a = m.M
	if !(dT <= iu) {
		D = e
		E = X
		A = k
		F = dT
		G = bT
		H = d
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	iv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iw = m.G10
	if iv != iw {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		P = B
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
	P = B
aw:
	dY = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[38])))
	iz = m.Env.PyDict_SetItem(m, k, iy, P)
	a = m.M
	if dY <= iz {
		goto cw
	}
	D = e
	E = P
	A = k
	F = dY
	G = bT
	H = d
	goto c
cv:
	dX = m.Env.PyObject_Str(m, B)
	a = m.M
	if dX != 0 {
		P = dX
		goto aw
	}
	at = 0
	au = k
	av = 55
	aw = d
	goto f
cw:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	iA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[39])))
	if aL == 0 {
		goto cx
	}
	iB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[40])))
	switch aM + -128 {
	case 0:
		goto cy
	case 1:
		bU = aM
		goto B
	case 2:
		goto cz
	default:
	}
	if aM != 8 {
		bU = aM
		goto B
	}
	iC = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	y = iC
d:
	ea = 0
	if y != 0 {
		goto cA
	}
	D = e
	E = 0
	A = k
	F = ea
	G = 52
	H = d
	goto c
cy:
	iT = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, d, b+156, 1)
	a = m.M
	y = iT
	goto d
ay:
	at = 0
	au = k
	av = 52
	aw = d
	goto f
C:
	d6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d7 = b + 68
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	if bV != iO {
		goto cB
	}
	d8 = 24
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aO+d8)))
	if d9 == 0 {
		goto az
	}
	iR = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, aO, d7, -2147483646, 0)
	a = m.M
	y = iR
	goto d
B:
	if bU&1 == 0 {
		goto C
	}
	Q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if Q == 0 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[39])))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[40]))))
	if iL&2 == 0 {
		goto cE
	}
	iM = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	aN = iM
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		y = aN
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		y = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = aN
	goto d
cx:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[41])))
	if iF != 0 {
		goto C
	}
	iG = Fn5523(m)
	a = m.M
	if iG < 0 {
		goto ay
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[39])))
	if iI == 0 {
		goto C
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[40])))
	bU = iK
	goto B
cz:
	iD = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+156, 1, 0)
	a = m.M
	y = iD
	goto d
cE:
	iN = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	aN = iN
	goto cF
az:
	iS = m.Env.PyObject_VectorcallDict(m, aO, d7, int32(-2147483646), int32(0))
	a = m.M
	y = iS
	goto d
cB:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+85)))
	if iP&8 == 0 {
		goto az
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	d8 = iQ
	goto cC
cA:
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto aA
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ec
	if ec != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	ef = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[26])))
	bW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[43])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if an == 0 {
		goto cG
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		L = an
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
	L = an
aC:
	Y = m.Env.PySet_New(m, e)
	a = m.M
	if Y != 0 {
		goto cH
	}
	aX = e
	aY = L
	aZ = 58
	a0 = d
	goto aq
aD:
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 58
	s = f
	goto a
cG:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto cI
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eh, iX)
	a = m.M
	if iY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	ei = Fn5463(m, bW)
	a = m.M
	if ei == 0 {
		goto aD
	}
	L = ei
	goto aC
cH:
	Z = m.Env.PyNumber_Or(m, L, Y)
	a = m.M
	if Z == 0 {
		D = e
		E = L
		A = Y
		F = ea
		G = 58
		H = d
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	h = m.Env.PySequence_List(m, Z)
	a = m.M
	if h == 0 {
		aS = e
		aT = 0
		aU = Z
		aV = 58
		aW = d
		goto ar
	}
	en = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < en {
		goto aG
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eo
	if eo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	ep = 0
	iZ = m.Env.PyList_Sort(m, h)
	a = m.M
	if !(ep <= iZ) {
		at = ep
		au = h
		av = 58
		aw = d
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	i0 = m.G11
	if h == i0 {
		goto aI
	}
	i1 = m.G12
	if h == i1 {
		goto aI
	}
	i2 = m.G5
	if h != i2 {
		goto cJ
	}
aI:
	i3 = m.G11
	et = base.B2i32(h == i3)
cK:
	if bM == 1 {
		goto g
	}
	if et == 0 {
		goto g
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[33])))
	aa = m.Env.PyUnicode_Join(m, i5, h)
	a = m.M
	if aa != 0 {
		goto cL
	}
	x = 60
b:
	l = h
	n = g
	o = d
	p = j
	q = i
	r = x
	s = f
	goto a
cJ:
	es = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= es {
		et = es
		goto cK
	}
	x = 59
	goto b
g:
	if dE == 0 {
		goto cM
	}
	i9 = m.G11
	ey = base.B2i32(u == i9)
cN:
	if ey == 0 {
		goto aJ
	}
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[30])))
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[31])))
	jc = m.Env.PyDict_SetItem(m, d, ja, jb)
	a = m.M
	if 0 <= jc {
		goto aJ
	}
	x = 62
	goto b
cL:
	eu = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[44])))
	i8 = m.Env.PyDict_SetItem(m, d, i7, aa)
	a = m.M
	if !(eu <= i8) {
		D = h
		E = eu
		A = aa
		F = 0
		G = 60
		H = d
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
cM:
	ex = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ex {
		ey = ex
		goto cN
	}
	x = 61
	goto b
aJ:
	jd = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[45])))
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(je)+76))
	if eB == 0 {
		goto cO
	}
	jf = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, cW)
	a = m.M
	eC = jf
cP:
	if 0 <= eC {
		goto cQ
	}
	x = 64
	goto b
cO:
	jg = m.Env.PyObject_SetAttr(m, c, eA, cW)
	a = m.M
	eC = jg
	goto cP
cQ:
	jh = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[46])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ji)+76))
	if eE == 0 {
		goto cR
	}
	jj = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, bH)
	a = m.M
	eF = jj
cS:
	if 0 <= eF {
		goto cT
	}
	x = 65
	goto b
cR:
	jk = m.Env.PyObject_SetAttr(m, c, eD, bH)
	a = m.M
	eF = jk
	goto cS
cT:
	jl = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[47])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jm)+76))
	if eH == 0 {
		goto cU
	}
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, I)
	a = m.M
	eI = jn
cV:
	if 0 <= eI {
		goto cW
	}
	x = 66
	goto b
cU:
	jo = m.Env.PyObject_SetAttr(m, c, eG, I)
	a = m.M
	eI = jo
	goto cV
cW:
	v = m.Env.PyList_New(m, int32(0))
	a = m.M
	if v == 0 {
		x = 67
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jp = m.G20
	if eJ == jp {
		goto cX
	}
	jq = m.G21
	if eJ != jq {
		goto cY
	}
cX:
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		t = h
		bY = eK
		aQ = eK
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
	eM = 0
	t = h
	bY = eM
	aQ = eM
aK:
	w = 0
	N = bY
aL:
	if aQ != 0 {
		goto cZ
	}
	js = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jt = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if js != jt {
		goto c0
	}
	if eP <= N {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(ju+N<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if eQ < 1073741824 {
		b1 = bZ
		eS = eQ
		goto aM
	}
	b2 = bZ
aN:
	z = b2
	b4 = N + 1
c1:
	if w == 0 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fx {
		goto D
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fy
	if fy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
c2:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	R = m.Env.PyObject_VectorcallMethod(m, j9, b+64, int32(-2147483647), fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	if R != 0 {
		goto c3
	}
	ao = z
	ap = 0
aP:
	b6 = 67
	fF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fF {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fG
	if fG != 0 {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aq = ap
	ar = t
	as = b6
m:
	D = h
	E = aq
	A = v
	F = ar
	G = as
	H = d
	goto c
aQ:
	D = h
	E = fH
	A = v
	F = 0
	G = fI
	H = d
	goto c
cY:
	bX = 0
	eN = 67
	aP = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aP == bX {
		fH = bX
		fI = eN
		goto aQ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jr)+112))
	if eO == 0 {
		aq = bX
		ar = aP
		as = eN
		goto m
	}
	t = aP
	bY = -1
	aQ = eO
	goto aK
aR:
	ao = z
	ap = R
	goto aP
n:
	fQ = h
	fR = aR
	fS = g
	fT = d
	fU = j
	fV = V
	fW = i
	fX = f
	goto aj
aS:
	b8 = h
	ab = g
	b9 = b
	ac = d
	ad = j
	ca = fw
	cb = I
	aB = V
	ae = i
	af = f
	goto af
c4:
	aq = b3
	ar = t
	as = 67
	goto m
c5:
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	jC = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[49])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jD)+76))
	if e6 == 0 {
		goto c6
	}
	jE = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, c, e5, i)
	a = m.M
	e7 = jE
c7:
	if 0 <= e7 {
		goto c8
	}
	x = 68
	goto b
c9:
	b3 = 0
	if w == b3 {
		goto c4
	}
	ao = w
	ap = b3
	goto aP
l:
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	if w == 0 {
		goto E
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto E
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	jy = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[50])))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jz)+76))
	if e0 == 0 {
		goto da
	}
	jA = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, v)
	a = m.M
	e1 = jA
db:
	e2 = 0
	if e2 <= e1 {
		goto c5
	}
	fH = e2
	fI = 67
	goto aQ
cZ:
	eT = m.T0[aQ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if eT != 0 {
		z = eT
		b4 = N
		goto c1
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto l
	}
	jv = m.G37
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn5454(m, eU, jw)
	a = m.M
	if jx == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aM:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eS + 1
	b2 = b1
	goto aN
c0:
	if eP <= N {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t+16+N<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eR {
		b2 = b0
		goto aN
	}
	b1 = b0
	eS = eR
	goto aM
da:
	jB = m.Env.PyObject_SetAttr(m, c, eZ, v)
	a = m.M
	e1 = jB
	goto db
c6:
	jF = m.Env.PyObject_SetAttr(m, c, e5, i)
	a = m.M
	e7 = jF
	goto c7
c8:
	jG = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[51])))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jH)+76))
	if e9 == 0 {
		goto dc
	}
	jI = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, e8, f)
	a = m.M
	fa = jI
dd:
	if 0 <= fa {
		goto de
	}
	x = 69
	goto b
dc:
	jJ = m.Env.PyObject_SetAttr(m, c, e8, f)
	a = m.M
	fa = jJ
	goto dd
de:
	jK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[52])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fc == 0 {
		goto df
	}
	jM = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, c, fb, u)
	a = m.M
	fd = jM
dg:
	if 0 <= fd {
		goto dh
	}
	x = 70
	goto b
df:
	jN = m.Env.PyObject_SetAttr(m, c, fb, u)
	a = m.M
	fd = jN
	goto dg
dh:
	jO = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[53])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jP)+76))
	if ff == 0 {
		goto di
	}
	jQ = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, g)
	a = m.M
	fg = jQ
dj:
	if 0 <= fg {
		goto dk
	}
	x = 71
	goto b
di:
	jR = m.Env.PyObject_SetAttr(m, c, fe, g)
	a = m.M
	fg = jR
	goto dj
dk:
	jS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[54])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jT)+76))
	if fi == 0 {
		goto dl
	}
	jU = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, fh, V)
	a = m.M
	fj = jU
dm:
	if 0 <= fj {
		goto dn
	}
	aR = 72
	goto n
dl:
	jV = m.Env.PyObject_SetAttr(m, c, fh, V)
	a = m.M
	fj = jV
	goto dm
dn:
	jW = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[55])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jX)+76))
	if fl == 0 {
		goto do
	}
	jY = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, fk, cU)
	a = m.M
	fm = jY
dp:
	if 0 <= fm {
		goto dq
	}
	aR = 73
	goto n
do:
	jZ = m.Env.PyObject_SetAttr(m, c, fk, cU)
	a = m.M
	fm = jZ
	goto dp
dq:
	j0 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[56])))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	if fo == 0 {
		goto dr
	}
	j2 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, j)
	a = m.M
	fp = j2
ds:
	if 0 <= fp {
		goto dt
	}
	aR = 74
	goto n
dr:
	j3 = m.Env.PyObject_SetAttr(m, c, fn, j)
	a = m.M
	fp = j3
	goto ds
dt:
	j4 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[57])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if fr == 0 {
		goto du
	}
	j6 = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, d)
	a = m.M
	fs = j6
dv:
	if 0 <= fs {
		goto dw
	}
	aR = 75
	goto n
du:
	j7 = m.Env.PyObject_SetAttr(m, c, fq, d)
	a = m.M
	fs = j7
	goto dv
dw:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		fw = ft
		goto aS
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	fw = fv
	goto aS
c3:
	ka = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if !(ka <= b5) {
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = b5 + 1
		kb = *(*int32)(unsafe.Add(a, uint32(v)+12))
		*(*int32)(unsafe.Add(a, uint32(kb+b5<<2))) = R
		w = z
		N = b4
		goto aL
	}
	kc = m.Env.PyList_Append(m, v, R)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	if kc == 0 {
		w = z
		N = b4
		goto aL
	}
	goto aR
	goto aR
}
func Fn5550(m *base.Module, l0 int32) int32 {
	a := m.M
	var fB, i, fC, bC, fD, fE, fF, bD, bE, aG, aY, bF, bG, bH, bI, bJ int32
	var bK, aZ, fG, fH, fI, fJ, a0, bL, a1, bM, fK, bN, a2, fL, bO, fM int32
	var bP, bQ, bR, bS, bT, bU, bV, a3, n, al, bW, bX, a4, fN, fO, Q int32
	var aH, I, fP, fQ, bY, bZ, fR, b0, b1, a5, am, fS, fT, a6, aI, a7 int32
	var a8, aJ, aK, a9, aL, ba, bb, fU, fV, b2, b3, aM, fW, aN, b4, b5 int32
	var fX, b6, b7, fY, w, b8, fZ, b9, f0, ca, f1, cb, f2, cc, f3, cd int32
	var f4, ce, f5, cf, f6, cg, f7, ch, ci, cj, bc, ck, f8, f9, ga, cl int32
	var F, gb, cm, R, gc, cn, gd, co, ge, cp, gf, cq, gg, cr, gh, gi int32
	var cs, an, ct, cu, cv, cw, gj, gk, bd, gl, gm, gn, cx, cy, cz, cA int32
	var cB, cC, cD, gp, gq, gr, be, gs, cE, gt, gu, gv, bf, gw, gx, gy int32
	var gz, bg, gA, gB, cF, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, G int32
	var bh, gM, gN, S, cG, gO, gP, gQ, cH, cI, bi, gR, gS, T, cJ, gT int32
	var gU, gV, cK, cL, bj, gW, gX, U, cM, gY, gZ, g0, cN, cO, aO, g1 int32
	var g2, V, cP, g3, g4, g5, cQ, cR, cS, g6, g7, J, cT, g8, cU, W int32
	var cV, g9, ha, hb, cW, cX, cY, cZ, c0, hc, hd, K, c1, he, c2, X int32
	var c3, hf, hg, hh, c4, c5, c6, c7, c8, hi, hj, L, c9, hk, da, Y int32
	var db, hl, hm, hn, dc, dd, de, df, aP, ho, hp, hq, hr, q, bk, dg int32
	var dh, Z, di, aa, dj, hs, ht, hu, dk, dl, ab, dm, hv, hw, hx, dn int32
	var do, ac, dp, hy, hz, hA, dq, dr, ds, dt, ad, hB, hC, hD, hE, hF int32
	var ae, ao, hG, hH, hI, hJ, bl, du, af, hK, hL, hM, dv, dw, dx, dy int32
	var dz, bm, hN, hO, hP, hQ, bn, hR, hS, hT, hU, bo, hV, hW, hX, hY int32
	var bp, hZ, h0, h1, h2, bq, h3, h4, h5, h6, br, h7, h8, h9, ia, bs int32
	var ib, ic, id, b, N, k, dA, dB, ie, ig, ih, dC, dD, ii, ij, ik int32
	var dE, dF, il, im, in, dG, dH, io, ip, iq, aQ, ap, ir, is, it, iu int32
	var x, iv, iw, bt, dI, aq, ix, iy, iz, dJ, iA, iB, dK, dL, dM, dN int32
	var O, l, dO, dP, iC, iD, iE, dQ, dR, iF, iG, iH, dS, dT, iI, iJ int32
	var iK, dU, dV, iL, iM, iN, bu, ar, iO, iP, iQ, iR, z, iS, as, iT int32
	var iU, iV, dW, iW, iX, dX, dY, dZ, d0, H, j, d1, d2, iY, iZ, i0 int32
	var d3, d4, i1, i2, i3, d5, d6, i4, i5, i6, d7, d8, i7, i8, i9, d9 int32
	var ea, ja, jb, jc, aR, at, jd, je, jf, jg, A, jh, au, ji, jj, jk int32
	var eb, jl, jm, ec, ed, ee, ef, ag, r, eg, eh, jn, jo, jp, ei, ej int32
	var jq, jr, js, ek, el, jt, ju, jv, aS, av, jw, jx, jy, jz, B, jA int32
	var aw, jB, jC, jD, em, jE, jF, en, eo, ep, eq, ah, s, er, es, jG int32
	var jH, jI, et, eu, jJ, jK, jL, ev, ew, jM, jN, jO, aT, ax, jP, jQ int32
	var jR, jS, y, jT, jU, bv, ex, ay, jV, jW, jX, ey, jY, jZ, ez, eA int32
	var eB, eC, az, v, eD, eE, j0, j1, j2, eF, eG, j3, j4, j5, aU, aA int32
	var j6, j7, j8, j9, C, ka, aB, kb, kc, kd, eH, ke, kf, eI, eJ, eK int32
	var eL, ai, t, eM, eN, kg, kh, ki, eO, eP, kj, kk, kl, eQ, eR, km int32
	var kn, ko, aV, aC, kp, kq, kr, ks, D, kt, aD, ku, kv, kw, eS, kx int32
	var ky, eT, eU, eV, eW, aj, u, eX, eY, kz, kA, kB, eZ, e0, kC, kD int32
	var kE, e1, e2, kF, kG, kH, aW, aE, kI, kJ, kK, kL, E, kM, aF, kN int32
	var kO, kP, e3, kQ, kR, e4, e5, e6, e7, e8, e9, kS, kT, P, kU, fa int32
	var fb, kV, kW, kX, fc, fd, fe, ff, ak, fg, fh, kY, kZ, k0, fi, fj int32
	var o, p, fk, c, f, d, e, fl, fm, fn, fo, fp, fq, fr, bw, bx int32
	var fs, ft, k1, k2, k3, by, bz, fu, fv, g, h, k4, fw, k5, k6, bA int32
	var fx, aX, k7, fy, fz, k8, k9, la, lb, lc, ld, fA, bB int32
	var le, lf int64
	_, _, _, _, _, _, _, _, _, _ = fK, iv, iS, jh, jA, jT, ka, kt, kM, kU
	fB = m.G0
	i = fB - 256
	m.G0 = i
	fC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[58])))
	if bC == 0 {
		goto X
	}
	if bC != l0 {
		goto Y
	}
	bB = 0
p:
	m.G0 = i + 256
	return bB
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD + 1
Z:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59]))) = aG
	aY = 0
	if aG != 0 {
		goto aa
	}
	g = aY
	h = 1
b:
	k4 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[58])))
	if fw == 0 {
		goto ab
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[59])))
	if g^1|base.B2i32(k6 == 0) != 0 {
		aX = fw
		goto ac
	}
	bA = m.G1
	Fn5565(m, bA+12241, h, bA+1102)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	if fx == 0 {
		goto f
	}
	aX = fx
ac:
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[58]))) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz
	if fz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
f:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[58])))
	if ld != 0 {
		goto ad
	}
	fA = -1
ae:
	bB = fA
	goto p
Y:
	fD = m.G1
	fE = m.G6
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	m.Env.PyErr_SetString(m, fF, fD+85006)
	a = m.M
	bB = -1
	goto p
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF + 1
af:
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[60]))) = bH
	if bH == 0 {
		g = aY
		h = 1
		goto b
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61]))) = bJ
	if bJ == 0 {
		g = aY
		h = 1
		goto b
	}
	bK = 0
	aZ = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[58])))
	fH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	fI = m.Env.PyObject_SetAttrString(m, fG, aZ+71284, fH)
	a = m.M
	if !(bK <= fI) {
		g = bK
		h = 1
		goto b
	}
	fJ = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if a0&-65536 == 51314688 {
		goto ag
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(a0)>>(uint(bL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a1 + 12246
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a1 + 38923
	bM = i + 48
	fK = m.Env.PyOS_snprintf(m, bM, int32(200), a1+58098, i+bL)
	a = m.M
	bN = 1
	a2 = 0
	fL = m.Env.PyErr_WarnEx(m, a2, bM, bN)
	a = m.M
	if fL < a2 {
		g = a2
		h = bN
		goto b
	}
ag:
	bO = 0
	fM = m.G1
	bP = m.Env.PyTuple_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[62]))) = bP
	if bP == 0 {
		g = bO
		h = 1
		goto b
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+89434, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[63]))) = bS
	if bS == 0 {
		g = bQ
		h = 1
		goto b
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+89434, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[64]))) = bV
	if bV == 0 {
		g = bT
		h = 1
		goto b
	}
	a3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, a3, int32(5014))
	a = m.M
	if n == a3 {
		g = a3
		h = 1
		goto b
	}
	al = n + 16
	bW = 0
	bX = bW
	a4 = bW
ah:
	fN = m.G1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN+384672+a4))))
	Q = bX
	aH = fO | 65280
	I = a4 + 1
ai:
	if aH&1 == 0 {
		goto aj
	}
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+384672+I))))
	*(*uint8)(unsafe.Add(a, uint32(al+Q))) = uint8(fQ)
	bY = 1
	aJ = Q + bY
	aK = I + bY
ak:
	if 5014 <= uint32(aJ) {
		goto al
	}
	if aH&512 == 0 {
		bX = aJ
		a4 = aK
		goto ah
	}
	Q = aJ
	aH = int32(uint32(aH) >> 1)
	I = aK
	goto ai
al:
	if aK != 2992 {
		goto am
	}
	a9 = 0
	aL = a9
	ba = a9
	bb = a9
an:
	fU = m.G1
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU+384032+aL))))
	b2 = fV & 1023
	b3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, al+ba, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aM
	if aM == b3 {
		aN = aM
		goto q
	}
	if uint32(bb) < 25 {
		aN = aM
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aN = fW
q:
	if aN != 0 {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	g = 0
	h = 1
	goto b
aj:
	bZ = I + 2
	fR = m.G1
	b0 = fR + 384672 + I
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	a5 = b1 & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if b1 <= -1 {
		goto ap
	}
	a6 = bZ
	aI = am
	a7 = a5
s:
	a8 = aI + 3
	if a8 == 0 {
		goto aq
	}
	base.MemoryCopy(m, al+Q, al+(Q-(a7+aI))+-3, a8)
aq:
	aJ = a8 + Q
	aK = a6
	goto ak
ap:
	if !(base.I32_extend8_s(am) < 0) {
		a6 = bZ
		aI = am & 31
		a7 = am<<2&384 + a5
		goto s
	}
	fS = m.G1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS+384672+I+2))))
	a6 = I + 3
	aI = fT
	a7 = am<<7&16256 + a5
	goto s
am:
	k1 = m.G1
	k2 = m.G6
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.Env.PyErr_SetString(m, k3, k1+57320)
	a = m.M
	by = 1
	bz = 0
	fu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fu {
		g = bz
		h = by
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fv
	if fv != 0 {
		g = bz
		h = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bz
	h = by
	goto b
ar:
	fY = m.G1
	w = al + b6
	b8 = m.Env.PyBytes_FromStringAndSize(m, w, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[65]))) = b8
	if b8 == 0 {
		goto e
	}
	fZ = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, w+39, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[66]))) = b9
	if b9 == 0 {
		goto e
	}
	f0 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, w+41, int32(185))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[67]))) = ca
	if ca == 0 {
		goto e
	}
	f1 = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, w+226, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[68]))) = cb
	if cb == 0 {
		goto e
	}
	f2 = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, w+311, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[69]))) = cc
	if cc == 0 {
		goto e
	}
	f3 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, w+335, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[70]))) = cd
	if cd == 0 {
		goto e
	}
	f4 = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, w+418, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[71]))) = ce
	if ce == 0 {
		goto e
	}
	f5 = m.G1
	cf = m.Env.PyBytes_FromStringAndSize(m, w+453, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[72]))) = cf
	if cf == 0 {
		goto e
	}
	f6 = m.G1
	cg = m.Env.PyBytes_FromStringAndSize(m, w+554, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[73]))) = cg
	if cg == 0 {
		goto e
	}
	f7 = m.G1
	ch = m.Env.PyBytes_FromStringAndSize(m, w+566, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[74]))) = ch
	if ch == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bc = 188
as:
	ck = 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+801908+bc)))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		goto at
	}
	cl = bc + 4
	if cl == 860 {
		goto au
	}
	bc = cl
	goto as
ao:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX+801908+aL+188))) = aN
	b6 = ba + b2
	b7 = bb + 1
	if b7 != 158 {
		aL = aL + 4
		ba = b6
		bb = b7
		goto an
	}
	goto ar
e:
	bw = 1
	bx = 0
	fs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fs {
		g = bx
		h = bw
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ft
	if ft != 0 {
		g = bx
		h = bw
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bx
	h = bw
	goto b
au:
	F = 0
	gb = m.G1
	cm = m.Env.PyLong_FromLong(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[75]))) = cm
	if cm == F {
		g = F
		h = ck
		goto b
	}
	R = 1
	gc = m.G1
	cn = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[76]))) = cn
	if cn == 0 {
		g = F
		h = R
		goto b
	}
	gd = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[77]))) = co
	if co == 0 {
		g = F
		h = R
		goto b
	}
	ge = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[78]))) = cp
	if cp == 0 {
		g = F
		h = R
		goto b
	}
	gf = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[79]))) = cq
	if cq == 0 {
		g = F
		h = R
		goto b
	}
	gg = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[80]))) = cr
	if cr == 0 {
		g = F
		h = R
		goto b
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto c
	}
	gi = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = gi
	cs = 1
	an = m.Env.PyTuple_Pack(m, cs, i)
	a = m.M
	if an == 0 {
		goto av
	}
	ct = m.G1
	cu = Fn5551(m, 0, ct+675632, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[81]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cv {
		bd = cu
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cw
	if cw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[81])))
	bd = gk
aw:
	if bd != 0 {
		cx = bd
		goto u
	}
av:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto ay
	}
	g = cs
	h = 1
	goto b
at:
	g = 0
	h = ck
	goto b
c:
	fr = 1
	g = fr
	h = fr
	goto b
u:
	cy = m.G1
	cz = 0
	cA = Fn5551(m, cx, cy+675720, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[82]))) = cA
	if cA == cz {
		goto az
	}
	cB = m.G1
	cC = 0
	cD = Fn5551(m, cC, cB+675740, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[83]))) = cD
	if cD != 0 {
		goto aA
	}
az:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto c
	}
aA:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr != 0 {
		goto c
	}
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	cE = Fn5551(m, gs, be+676304, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84]))) = cE
	if cE != 0 {
		goto aB
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto c
	}
aB:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[85])))
	if gv == 0 {
		goto aC
	}
	bf = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	gx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	gy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	gz = m.Env.PyObject_SetAttr(m, gw, gx, gy)
	a = m.M
	if gz < 0 {
		goto c
	}
aC:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto c
	}
	gA = m.G1
	gB = m.Env.PyDict_GetItemString(m, bg, gA+12246)
	a = m.M
	if gB != 0 {
		goto aD
	}
	cF = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	gD = m.Env.PyDict_SetItemString(m, bg, cF+12246, gC)
	a = m.M
	if gD < 0 {
		goto c
	}
aD:
	gE = Fn5552(m)
	a = m.M
	if gE < 0 {
		goto c
	}
	gF = Fn5553(m)
	a = m.M
	if gF < 0 {
		goto c
	}
	gG = Fn5554(m)
	a = m.M
	if gG < 0 {
		goto c
	}
	gH = Fn5555(m)
	a = m.M
	if gH < 0 {
		goto c
	}
	gI = Fn5556(m)
	a = m.M
	if gI < 0 {
		goto c
	}
	gJ = Fn5557(m)
	a = m.M
	if gJ < 0 {
		goto c
	}
	gK = Fn5558(m)
	a = m.M
	if gK < 0 {
		goto c
	}
	gL = Fn5559(m)
	a = m.M
	if gL < 0 {
		goto c
	}
	G = 1
	bh = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[88])))
	S = Fn5560(m, gN, bh, bh)
	a = m.M
	if S != 0 {
		goto aE
	}
	g = G
	h = 3
	goto b
ay:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[81])))
	cx = gn
	goto u
aE:
	cG = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[59])))
	gP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[88])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, S)
	a = m.M
	if 0 <= gQ {
		goto aF
	}
	c = 3
	f = S
	d = 0
	e = bh
a:
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		goto v
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		g = G
		h = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		g = G
		h = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		g = G
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	h = c
	goto b
aF:
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	bi = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[89])))
	T = Fn5560(m, gS, bi, bi)
	a = m.M
	if T == 0 {
		g = G
		h = 4
		goto b
	}
	cJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[59])))
	gU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[89])))
	gV = m.Env.PyDict_SetItem(m, gT, gU, T)
	a = m.M
	if !(0 <= gV) {
		c = 4
		f = T
		d = 0
		e = bi
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	bj = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[90])))
	U = Fn5560(m, gX, bj, bj)
	a = m.M
	if U == 0 {
		g = G
		h = 5
		goto b
	}
	cM = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[59])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[90])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, U)
	a = m.M
	if !(0 <= g0) {
		c = 5
		f = U
		d = 0
		e = bj
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	aO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[91])))
	V = Fn5560(m, g2, aO, aO)
	a = m.M
	if V == 0 {
		g = G
		h = 6
		goto b
	}
	cP = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[59])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[91])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, V)
	a = m.M
	if !(0 <= g5) {
		c = 6
		f = V
		d = 0
		e = aO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[93])))
	J = Fn5560(m, g7, i+48, 1)
	a = m.M
	if J == 0 {
		g = 1
		h = 8
		goto b
	}
	cT = 8
	g8 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[92])))
	W = Fn5561(m, J, cU)
	a = m.M
	if W == 0 {
		c = cT
		f = J
		d = 0
		e = aO
		goto a
	}
	cV = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[59])))
	hb = m.Env.PyDict_SetItem(m, ha, cU, W)
	a = m.M
	if hb < cV {
		c = cT
		f = J
		d = W
		e = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	c0 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
	K = Fn5560(m, hd, i+48, 1)
	a = m.M
	if K == 0 {
		g = 1
		h = 9
		goto b
	}
	c1 = 9
	he = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[94])))
	X = Fn5561(m, K, c2)
	a = m.M
	if X == 0 {
		o = c1
		p = K
		goto d
	}
	c3 = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[59])))
	hh = m.Env.PyDict_SetItem(m, hg, c2, X)
	a = m.M
	if hh < c3 {
		c = c1
		f = K
		d = X
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	c8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[97])))
	L = Fn5560(m, hj, i+48, 1)
	a = m.M
	if L != 0 {
		goto aG
	}
	g = 1
	h = 10
	goto b
d:
	fk = 0
	c = o
	f = p
	d = fk
	e = fk
	goto a
aG:
	c9 = 10
	hk = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[96])))
	Y = Fn5561(m, L, da)
	a = m.M
	if Y == 0 {
		o = c9
		p = L
		goto d
	}
	db = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[59])))
	hn = m.Env.PyDict_SetItem(m, hm, da, Y)
	a = m.M
	if hn < db {
		c = c9
		f = L
		d = Y
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	aP = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	q = Fn5560(m, hr, i+48, 3)
	a = m.M
	if q == 0 {
		g = 1
		h = 11
		goto b
	}
	bk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[100])))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[99])))
	Z = 11
	di = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[98])))
	aa = Fn5561(m, q, di)
	a = m.M
	if aa == 0 {
		o = Z
		p = q
		goto d
	}
	dj = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[59])))
	hu = m.Env.PyDict_SetItem(m, ht, di, aa)
	a = m.M
	if hu < dj {
		c = Z
		f = q
		d = aa
		e = dj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ab = Fn5561(m, q, dh)
	a = m.M
	if ab == 0 {
		o = Z
		p = q
		goto d
	}
	dm = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[59])))
	hx = m.Env.PyDict_SetItem(m, hw, dh, ab)
	a = m.M
	if hx < dm {
		c = Z
		f = q
		d = ab
		e = dm
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	ac = Fn5561(m, q, dg)
	a = m.M
	if ac == 0 {
		o = Z
		p = q
		goto d
	}
	dp = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[59])))
	hA = m.Env.PyDict_SetItem(m, hz, dg, ac)
	a = m.M
	if hA < dp {
		c = Z
		f = q
		d = ac
		e = dp
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	ad = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hE
	le = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = le
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	ae = Fn5560(m, hF, i+48, 6)
	a = m.M
	if ae == 0 {
		g = 1
		h = 12
		goto b
	}
	ao = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hJ
	lf = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = lf
	bl = 0
aH:
	du = *(*int32)(unsafe.Add(a, uint32(i+48+bl)))
	af = Fn5561(m, ae, du)
	a = m.M
	if af == 0 {
		goto K
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[59])))
	hM = m.Env.PyDict_SetItem(m, hL, du, af)
	a = m.M
	if hM < 0 {
		goto K
	}
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	dx = bl + 4
	if dx != 24 {
		bl = dx
		goto aH
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto M
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	bm = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[59])))
	hO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[108])))
	hP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[109])))
	hQ = m.Env.PyDict_SetItem(m, hN, hO, hP)
	a = m.M
	if 0 <= hQ {
		goto aI
	}
	g = 1
	h = 14
	goto b
K:
	c = 12
	f = ae
	d = af
	e = 0
	goto a
aI:
	bn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	hS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	hT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	hU = m.Env.PyDict_SetItem(m, hR, hS, hT)
	a = m.M
	if !(0 <= hU) {
		g = 1
		h = 68
		goto b
	}
	bo = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[59])))
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[112])))
	hX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	hY = m.Env.PyDict_SetItem(m, hV, hW, hX)
	a = m.M
	if !(0 <= hY) {
		g = 1
		h = 85
		goto b
	}
	bp = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115])))
	h2 = m.Env.PyDict_SetItem(m, hZ, h0, h1)
	a = m.M
	if !(0 <= h2) {
		g = 1
		h = 105
		goto b
	}
	bq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[116])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	h6 = m.Env.PyDict_SetItem(m, h3, h4, h5)
	a = m.M
	if !(0 <= h6) {
		g = 1
		h = 116
		goto b
	}
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[59])))
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[118])))
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[119])))
	ia = m.Env.PyDict_SetItem(m, h7, h8, h9)
	a = m.M
	if !(0 <= ia) {
		g = 1
		h = 121
		goto b
	}
	bs = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	ic = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	id = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[122])))
	b = Fn5562(m, ib, ic, id)
	a = m.M
	if b == 0 {
		g = 1
		h = 127
		goto b
	}
	N = 139
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = N
		p = b
		goto d
	}
	dA = 0
	dB = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[123])))
	ig = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[102])))
	ih = m.Env.PyDict_SetItem(m, k, ie, ig)
	a = m.M
	if ih < dA {
		c = N
		f = b
		d = k
		e = dA
		goto a
	}
	dC = 0
	dD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[124])))
	ij = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[125])))
	ik = m.Env.PyDict_SetItem(m, k, ii, ij)
	a = m.M
	if ik < dC {
		c = N
		f = b
		d = k
		e = dC
		goto a
	}
	dE = 0
	dF = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[126])))
	im = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[127])))
	in = m.Env.PyDict_SetItem(m, k, il, im)
	a = m.M
	if in < dE {
		c = N
		f = b
		d = k
		e = dE
		goto a
	}
	dG = 0
	dH = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[128])))
	ip = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[129])))
	iq = m.Env.PyDict_SetItem(m, k, io, ip)
	a = m.M
	if iq < dG {
		c = N
		f = b
		d = k
		e = dG
		goto a
	}
	aQ = 0
	ap = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130])))
	is = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	it = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[59])))
	iu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[131])))
	x = Fn5563(m, ap+675504, aQ, ir, aQ, is, it, iu)
	a = m.M
	if x == aQ {
		c = N
		f = b
		d = k
		e = aQ
		goto a
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	iw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bt
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dI + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	if aq == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = m.G9
	iz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[133])))
	if ix != iy {
		goto aK
	}
	iA = m.Env.PyDict_SetItem(m, b, dJ, x)
	a = m.M
	dK = iA
aL:
	dL = 0
	if dL <= dK {
		goto aM
	}
	c = N
	f = b
	d = dL
	e = x
	goto a
aK:
	iB = m.Env.PyObject_SetItem(m, b, dJ, x)
	a = m.M
	dK = iB
	goto aL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = 149
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = O
		p = b
		goto d
	}
	dO = 0
	dP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[134])))
	iD = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[106])))
	iE = m.Env.PyDict_SetItem(m, l, iC, iD)
	a = m.M
	if iE < dO {
		c = O
		f = b
		d = dO
		e = l
		goto a
	}
	dQ = 0
	dR = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[135])))
	iG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[105])))
	iH = m.Env.PyDict_SetItem(m, l, iF, iG)
	a = m.M
	if iH < dQ {
		c = O
		f = b
		d = dQ
		e = l
		goto a
	}
	dS = 0
	dT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[136])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[137])))
	iK = m.Env.PyDict_SetItem(m, l, iI, iJ)
	a = m.M
	if iK < dS {
		c = O
		f = b
		d = dS
		e = l
		goto a
	}
	dU = 0
	dV = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[128])))
	iM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[129])))
	iN = m.Env.PyDict_SetItem(m, l, iL, iM)
	a = m.M
	if iN < dU {
		c = O
		f = b
		d = dU
		e = l
		goto a
	}
	bu = 0
	ar = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	iP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[121])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	z = Fn5563(m, ar+675520, 8, iO, bu, iP, iQ, iR)
	a = m.M
	if z == bu {
		c = O
		f = b
		d = bu
		e = l
		goto a
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = l
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iU = m.G9
	iV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[140])))
	if iT != iU {
		goto aN
	}
	iW = m.Env.PyDict_SetItem(m, b, dW, z)
	a = m.M
	dX = iW
aO:
	dY = 0
	if dY <= dX {
		goto aP
	}
	c = O
	f = b
	d = z
	e = dY
	goto a
aN:
	iX = m.Env.PyObject_SetItem(m, b, dW, z)
	a = m.M
	dX = iX
	goto aO
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	H = 188
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		o = H
		p = b
		goto d
	}
	d1 = 0
	d2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[141])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[142])))
	i0 = m.Env.PyDict_SetItem(m, j, iY, iZ)
	a = m.M
	if i0 < d1 {
		c = H
		f = b
		d = j
		e = d1
		goto a
	}
	d3 = 0
	d4 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[143])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[144])))
	i3 = m.Env.PyDict_SetItem(m, j, i1, i2)
	a = m.M
	if i3 < d3 {
		c = H
		f = b
		d = j
		e = d3
		goto a
	}
	d5 = 0
	d6 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[145])))
	i5 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[142])))
	i6 = m.Env.PyDict_SetItem(m, j, i4, i5)
	a = m.M
	if i6 < d5 {
		c = H
		f = b
		d = j
		e = d5
		goto a
	}
	d7 = 0
	d8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[146])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[142])))
	i9 = m.Env.PyDict_SetItem(m, j, i7, i8)
	a = m.M
	if i9 < d7 {
		c = H
		f = b
		d = j
		e = d7
		goto a
	}
	d9 = 0
	ea = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[128])))
	jb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[144])))
	jc = m.Env.PyDict_SetItem(m, j, ja, jb)
	a = m.M
	if jc < d9 {
		c = H
		f = b
		d = j
		e = d9
		goto a
	}
	aR = 0
	at = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[147])))
	je = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	jf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	jg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[148])))
	A = Fn5563(m, at+675536, aR, jd, aR, je, jf, jg)
	a = m.M
	if A == aR {
		c = H
		f = b
		d = j
		e = aR
		goto a
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = j
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	if au == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jj = m.G9
	jk = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[149])))
	if ji != jj {
		goto aQ
	}
	jl = m.Env.PyDict_SetItem(m, b, eb, A)
	a = m.M
	ec = jl
aR:
	ed = 0
	if ed <= ec {
		goto aS
	}
	c = H
	f = b
	d = ed
	e = A
	goto a
aQ:
	jm = m.Env.PyObject_SetItem(m, b, eb, A)
	a = m.M
	ec = jm
	goto aR
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ag = 199
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = ag
		p = b
		goto d
	}
	eg = 0
	eh = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[150])))
	jo = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[151])))
	jp = m.Env.PyDict_SetItem(m, r, jn, jo)
	a = m.M
	if jp < eg {
		c = ag
		f = b
		d = eg
		e = r
		goto a
	}
	ei = 0
	ej = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[152])))
	jr = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[127])))
	js = m.Env.PyDict_SetItem(m, r, jq, jr)
	a = m.M
	if js < ei {
		c = ag
		f = b
		d = ei
		e = r
		goto a
	}
	ek = 0
	el = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[128])))
	ju = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[144])))
	jv = m.Env.PyDict_SetItem(m, r, jt, ju)
	a = m.M
	if jv < ek {
		c = ag
		f = b
		d = ek
		e = r
		goto a
	}
	aS = 0
	av = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[153])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	jy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	jz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[154])))
	B = Fn5563(m, av+675552, aS, jw, aS, jx, jy, jz)
	a = m.M
	if B == aS {
		c = ag
		f = b
		d = aS
		e = r
		goto a
	}
	jA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	if aw == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G9
	jD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[155])))
	if jB != jC {
		goto aT
	}
	jE = m.Env.PyDict_SetItem(m, b, em, B)
	a = m.M
	en = jE
aU:
	eo = 0
	if eo <= en {
		goto aV
	}
	c = ag
	f = b
	d = B
	e = eo
	goto a
aT:
	jF = m.Env.PyObject_SetItem(m, b, em, B)
	a = m.M
	en = jF
	goto aU
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ah = 224
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = ah
		p = b
		goto d
	}
	er = 0
	es = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[156])))
	jH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	jI = m.Env.PyDict_SetItem(m, s, jG, jH)
	a = m.M
	if jI < er {
		c = ah
		f = b
		d = s
		e = er
		goto a
	}
	et = 0
	eu = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[158])))
	jK = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[142])))
	jL = m.Env.PyDict_SetItem(m, s, jJ, jK)
	a = m.M
	if jL < et {
		c = ah
		f = b
		d = s
		e = et
		goto a
	}
	ev = 0
	ew = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[128])))
	jN = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[144])))
	jO = m.Env.PyDict_SetItem(m, s, jM, jN)
	a = m.M
	if jO < ev {
		c = ah
		f = b
		d = s
		e = ev
		goto a
	}
	aT = 0
	ax = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[159])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	jS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[160])))
	y = Fn5563(m, ax+675568, aT, jP, aT, jQ, jR, jS)
	a = m.M
	if y == aT {
		c = ah
		f = b
		d = s
		e = aT
		goto a
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	jU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bv
	ex = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ex {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ex + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jW = m.G9
	jX = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[162])))
	if jV != jW {
		goto aX
	}
	jY = m.Env.PyDict_SetItem(m, b, ey, y)
	a = m.M
	ez = jY
aY:
	eA = 0
	if eA <= ez {
		goto aZ
	}
	c = ah
	f = b
	d = eA
	e = y
	goto a
aX:
	jZ = m.Env.PyObject_SetItem(m, b, ey, y)
	a = m.M
	ez = jZ
	goto aY
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eB {
		goto R
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eC
	if eC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	az = 246
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = az
		p = b
		goto d
	}
	eD = 0
	eE = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[156])))
	j1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[157])))
	j2 = m.Env.PyDict_SetItem(m, v, j0, j1)
	a = m.M
	if j2 < eD {
		c = az
		f = b
		d = eD
		e = v
		goto a
	}
	eF = 0
	eG = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[128])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[144])))
	j5 = m.Env.PyDict_SetItem(m, v, j3, j4)
	a = m.M
	if j5 < eF {
		c = az
		f = b
		d = eF
		e = v
		goto a
	}
	aU = 0
	aA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[163])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[164])))
	C = Fn5563(m, aA+675584, aU, j6, aU, j7, j8, j9)
	a = m.M
	if C == aU {
		c = az
		f = b
		d = aU
		e = v
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	if aB == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G9
	kd = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[165])))
	if kb != kc {
		goto a0
	}
	ke = m.Env.PyDict_SetItem(m, b, eH, C)
	a = m.M
	eI = ke
a1:
	eJ = 0
	if eJ <= eI {
		goto a2
	}
	c = az
	f = b
	d = C
	e = eJ
	goto a
a0:
	kf = m.Env.PyObject_SetItem(m, b, eH, C)
	a = m.M
	eI = kf
	goto a1
a2:
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	ai = 249
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		o = ai
		p = b
		goto d
	}
	eM = 0
	eN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[166])))
	kh = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[96])))
	ki = m.Env.PyDict_SetItem(m, t, kg, kh)
	a = m.M
	if ki < eM {
		c = ai
		f = b
		d = t
		e = eM
		goto a
	}
	eO = 0
	eP = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[156])))
	kk = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[157])))
	kl = m.Env.PyDict_SetItem(m, t, kj, kk)
	a = m.M
	if kl < eO {
		c = ai
		f = b
		d = t
		e = eO
		goto a
	}
	eQ = 0
	eR = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[128])))
	kn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[100])))
	ko = m.Env.PyDict_SetItem(m, t, km, kn)
	a = m.M
	if ko < eQ {
		c = ai
		f = b
		d = t
		e = eQ
		goto a
	}
	aV = 0
	aC = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[167])))
	kq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	kr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	ks = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[168])))
	D = Fn5563(m, aC+675600, aV, kp, aV, kq, kr, ks)
	a = m.M
	if D == aV {
		c = ai
		f = b
		d = t
		e = aV
		goto a
	}
	kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = t
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G9
	kw = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[169])))
	if ku != kv {
		goto a3
	}
	kx = m.Env.PyDict_SetItem(m, b, eS, D)
	a = m.M
	eT = kx
a4:
	eU = 0
	if eU <= eT {
		goto a5
	}
	c = ai
	f = b
	d = eU
	e = D
	goto a
a3:
	ky = m.Env.PyObject_SetItem(m, b, eS, D)
	a = m.M
	eT = ky
	goto a4
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	aj = 258
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		o = aj
		p = b
		goto d
	}
	eX = 0
	eY = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[166])))
	kA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[96])))
	kB = m.Env.PyDict_SetItem(m, u, kz, kA)
	a = m.M
	if kB < eX {
		c = aj
		f = b
		d = eX
		e = u
		goto a
	}
	eZ = 0
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[156])))
	kD = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[157])))
	kE = m.Env.PyDict_SetItem(m, u, kC, kD)
	a = m.M
	if kE < eZ {
		c = aj
		f = b
		d = eZ
		e = u
		goto a
	}
	e1 = 0
	e2 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[128])))
	kG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[100])))
	kH = m.Env.PyDict_SetItem(m, u, kF, kG)
	a = m.M
	if kH < e1 {
		c = aj
		f = b
		d = e1
		e = u
		goto a
	}
	aW = 0
	aE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[170])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[121])))
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[171])))
	E = Fn5563(m, aE+675616, aW, kI, aW, kJ, kK, kL)
	a = m.M
	if E == aW {
		c = aj
		f = b
		d = aW
		e = u
		goto a
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G9
	kP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[172])))
	if kN != kO {
		goto a6
	}
	kQ = m.Env.PyDict_SetItem(m, b, e3, E)
	a = m.M
	e4 = kQ
a7:
	e5 = 0
	if e5 <= e4 {
		goto a8
	}
	c = aj
	f = b
	d = E
	e = e5
	goto a
a6:
	kR = m.Env.PyObject_SetItem(m, b, e3, E)
	a = m.M
	e4 = kR
	goto a7
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	e8 = 127
	e9 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[120])))
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[62])))
	P = Fn5564(m, kS, kT, b)
	a = m.M
	if P == 0 {
		o = e8
		p = b
		goto d
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fa = 0
	fb = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[59])))
	kW = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[120])))
	kX = m.Env.PyDict_SetItem(m, kV, kW, P)
	a = m.M
	if kX < fa {
		c = e8
		f = b
		d = P
		e = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fc {
		goto V
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fd
	if fd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fe {
		goto W
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ff
	if ff != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		goto c
	}
	fg = 0
	fh = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[59])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[173])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ak)
	a = m.M
	if !(fg <= k0) {
		c = 1
		f = ak
		d = 0
		e = fg
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fj
	if fj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
ab:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto f
	}
	k9 = m.G1
	la = m.G3
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.Env.PyErr_SetString(m, lb, k9+12241)
	a = m.M
	goto f
ad:
	fA = 0
	goto ae
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c2, ig, b, c, ih, ii, c3, ij, ik, il, im, c4, bY, in, c5, io int32
	var ip, p, c6, iq, ir, is, it, c7, c8, c9, da, db, bZ, dc, iu, iv int32
	var aK, iw, ix, iy, iz, aL, iA, iB, dd, de, iC, iD, iE, iF, iG, h int32
	var iH, aM, iI, iJ, b0, iK, iL, iM, iN, df, w, iO, iP, iQ, iR, iS int32
	var b1, dg, dh, di, dj, iT, aN, iU, iV, b2, iW, iX, iY, dk, x, iZ int32
	var i0, i1, i2, i3, b3, dl, dm, dn, i4, aO, do, dp, ar, dq, i5, i6 int32
	var i7, i8, i9, aP, dr, ds, dt, du, dv, dw, b4, dx, dy, dz, dA, ja int32
	var bm, dB, dC, dD, dE, dF, dG, dH, jb, b5, jc, aQ, dI, dJ, jd, je int32
	var jf, dK, y, jg, jh, b6, b7, dL, dM, dN, dO, Z, dP, dQ, as, ji int32
	var jj, aa, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, b8, jk, jl int32
	var z, bn, d2, d3, jm, d4, jn, aR, jo, jp, b9, ca, d5, d6, d7, d8 int32
	var d9, cb, ea, aS, at, eb, ec, ed, ee, jq, cc, jr, js, F, jt, ju int32
	var cd, ce, ef, eg, eh, ei, ej, au, ek, bo, cf, jv, jw, ab, el, G int32
	var em, en, eo, ep, eq, er, es, et, jx, jy, cg, ch, eu, ev, ew, ex int32
	var ci, aT, ey, ez, jz, jA, jB, aU, eA, eB, eC, eD, eE, cj, eF, eG int32
	var eH, eI, jC, jD, eJ, jE, eK, jF, jG, q, eL, eM, eN, jH, jI, eO int32
	var eP, ck, eQ, eR, eS, cl, jJ, eT, cm, jK, eU, jL, jM, j, eV, jN int32
	var jO, eW, eX, eY, eZ, cn, bp, jP, e0, jQ, co, bq, br, bs, e1, aV int32
	var i, bt, cp, H, jR, jS, e2, jT, cq, e3, cr, e4, cs, e5, ct, e6 int32
	var e7, jU, jV, jW, e8, e9, fa, fb, cu, bu, fc, fd, fe, ff, jX, jY int32
	var fg, bv, fh, fi, jZ, fj, j0, t, j1, j2, j3, j4, fk, fl, fm, fn int32
	var fo, aW, fp, fq, fr, fs, ft, j5, j6, j7, j8, j9, ka, kb, aX, cv int32
	var kc, kd, u, fu, fv, fw, ke, kf, kg, kh, fx, fy, fz, fA, fB, fC int32
	var fD, ki, kj, kk, av, fE, fF, kl, fG, fH, fI, km, bw, fJ, kn, ko int32
	var kp, kq, kr, fK, aY, fL, fM, fN, fO, cw, fP, fQ, ks, kt, fR, cx int32
	var ku, fS, kv, kw, r, kx, ky, kz, kA, fT, fU, fV, fW, fX, kB, kC int32
	var I, kD, kE, cy, cz, fY, fZ, f0, f1, bx, aw, f2, f3, kF, kG, ac int32
	var f4, v, f5, f6, f7, f8, f9, ga, gb, gc, kH, by, kI, gd, kJ, ge int32
	var kK, kL, ad, kM, kN, ax, cA, gf, gg, kO, ae, gh, kP, kQ, gi, gj int32
	var gk, gl, gm, gn, gp, gq, kR, kS, A, ay, kT, kU, gr, gs, gt, kV int32
	var kW, J, kX, kY, cB, cC, gu, gv, gw, gx, bz, gy, az, gz, cD, kZ int32
	var k0, af, gA, gB, gC, gD, gE, gF, gG, gH, gI, ag, k1, k2, cE, cF int32
	var gJ, gK, gL, gM, bA, aA, gN, gO, k3, ah, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cG, gX, gY, gZ, g0, aZ, g1, k4, K, k5, k6, cH, cI, g2 int32
	var g3, g4, g5, cJ, g6, a0, g7, k7, k8, k9, a1, g8, g9, ha, hb, hc int32
	var hd, cK, he, hf, hg, hh, hi, la, hj, hk, hl, cL, cM, cN, a2, a3 int32
	var a4, a5, hm, bB, bC, bD, bE, hn, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, cO, ho, hp, aB, aC, aD, aE, aF, aG, a6, a7, a8 int32
	var a9, ba, bb, hq, hr, L, N, O, P, Q, hs, ht, ai, aj, ak, al int32
	var R, S, T, U, V, W, X, hu, hv, bc, bd, be, bf, bg, bh, bR int32
	var bS, bT, bU, bV, bW, hw, hx, am, an, ao, ap, aq, hy, hz, e, f int32
	var d, g, lb, bi, cP, lc, k, ld, l, le, lf, lg, lh, hA, li, hB int32
	var cQ, hC, cR, cS, hD, hE, cT, hF, lj, bj, hG, cU, cV, hH, lk, hI int32
	var cW, aH, ll, lm, ln, bX, cX, hJ, cY, hK, lo, hL, cZ, hM, lp, hN int32
	var bk, c0, lq, c1, lr, n, hO, hP, ls, hQ, o, hR, s, hS, hT, hU int32
	var hV, bl, hW, hX, hY, hZ, B, C, D, h0, h1, h2, h3, h4, h5, h6 int32
	var lt, lu, aI, h7, h8, lv, lw, h9, ia, ib, ic, E, Y, aJ, lx, id int32
	var ie int32
	_ = j9
	c2 = 0
	ig = m.G0
	b = ig - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ih {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	default:
		id = b
		ie = c2
	}
be:
	m.G0 = id + 80
	return ie
g:
	lx = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	id = aJ
	ie = lx
	goto be
b:
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = -1
	Fn6191(m, E)
	a = m.M
	aJ = Y
	goto g
a:
	lb = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if lb == 0 {
		E = e
		Y = d
		goto b
	}
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	if cP != 0 {
		goto bf
	}
	k = 0
bg:
	ld = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(ld)))
	if k == l {
		n = cP
		goto bh
	}
	le = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+84))
	if -1 < lf {
		goto B
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if lg&64 == 0 {
		goto B
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if -1 < hA {
		goto O
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if li&64 == 0 {
		goto O
	}
	hB = 1
	if k == l {
		bj = hB
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cQ == 0 {
		goto bi
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if 1 <= hC {
		goto bj
	}
	hG = 0
bk:
	c1 = hG
P:
	if c1 == 0 {
		goto d
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	n = lr
bh:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = hO
	if n != 0 {
		goto bl
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	ls = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	B = ls
	C = hQ
	D = hO
i:
	if B == 0 {
		goto C
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h0 {
		goto C
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h1
	if h1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if D == 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h2 {
		goto D
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h3
	if h3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	h6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = h6 + 33445
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	aI = m.Env.PyObject_CallFunction(m, lu, h6+18628, d)
	a = m.M
	if aI != 0 {
		goto bm
	}
	if n == 0 {
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h7 {
		goto d
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h8
	if h8 == 0 {
		ib = n
		goto Q
	}
d:
	ic = m.G1
	Fn6182(m, ic+79869, g, ic+698)
	a = m.M
	E = e
	Y = d
	goto b
p:
	if aq == 0 {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hy {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hz
	if hz != 0 {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = am
	f = an
	d = ao
	g = ap
	goto a
R:
	hw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hw {
		am = bR
		an = bS
		ao = bT
		ap = bU
		aq = bV
		goto p
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if hx != 0 {
		am = bR
		an = bS
		ao = bT
		ap = bU
		aq = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	am = bR
	an = bS
	ao = bT
	ap = bU
	aq = bV
	goto p
q:
	if bh == 0 {
		am = bc
		an = bd
		ao = be
		ap = bf
		aq = bg
		goto p
	}
	bR = bc
	bS = bd
	bT = be
	bU = bf
	bV = bg
	bW = bh
	goto R
e:
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		bh = W
		goto q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		bh = W
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	bh = W
	goto q
f:
	if al == 0 {
		bc = l0
		bd = l1
		be = b
		bf = ai
		bg = aj
		bh = ak
		goto q
	}
	R = l0
	S = l1
	T = b
	U = ai
	V = aj
	W = ak
	X = al
	goto e
j:
	if Q == 0 {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hs {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht
	if ht != 0 {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ai = L
	aj = N
	ak = O
	al = P
	goto f
F:
	hq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hq {
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hr
	if hr != 0 {
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	L = a7
	N = a8
	O = a9
	P = ba
	Q = bb
	goto j
k:
	if aB == 0 {
		L = aC
		N = aD
		O = aE
		P = aF
		Q = aG
		goto j
	}
	a6 = aB
	a7 = aC
	a8 = aD
	a9 = aE
	ba = aF
	bb = aG
	goto F
S:
	cO = 0
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		aB = bL
		aC = bN
		aD = bO
		aE = bP
		aF = bQ
		aG = cO
		goto k
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		aB = bL
		aC = bN
		aD = bO
		aE = bP
		aF = bQ
		aG = cO
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	aB = bL
	aC = bN
	aD = bO
	aE = bP
	aF = bQ
	aG = cO
	goto k
G:
	if bG != 0 {
		bL = bF
		bM = bG
		bN = bH
		bO = bI
		bP = bJ
		bQ = bK
		goto S
	}
	aB = bF
	aC = bH
	aD = bI
	aE = bJ
	aF = bK
	aG = 0
	goto k
r:
	hn = 0
	bF = hn
	bG = bB
	bH = bC
	bI = bD
	bJ = bE
	bK = hn
	goto G
l:
	hm = 0
	bL = a2
	bM = a3
	bN = a4
	bO = hm
	bP = hm
	bQ = a5
	goto S
H:
	a2 = cL
	a3 = cM
	a4 = cN
	a5 = 0
	goto l
T:
	hl = 0
	bF = hl
	bG = hj
	bH = 50
	bI = hk
	bJ = hl
	bK = i
	goto G
c:
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = l0
		Y = b
		goto b
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = hi + 1
	E = l0
	Y = b
	goto b
bn:
	jD = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[174])))
	jE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eK == 0 {
		goto bo
	}
	jF = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, at, eJ)
	a = m.M
	q = jF
bp:
	eL = 45
	if q == 0 {
		e = l0
		f = l1
		d = b
		g = eL
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eM + 1
bq:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	eO = m.Env.PyObject_VectorcallMethod(m, jI, b+48, int32(-2147483647), eN)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto I
	}
	ck = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		eR = ck
		goto br
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eQ {
		goto I
	}
	eR = eQ
br:
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if eO == 0 {
		e = l0
		f = l1
		d = b
		g = eL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eO
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	jJ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[176])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jK = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eU == cl {
		goto bs
	}
	jL = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cm, eT)
	a = m.M
	j = jL
bt:
	if j != 0 {
		goto bu
	}
	e = l0
	f = l1
	d = b
	g = 49
	goto a
bv:
	Fn6201(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aJ = b
	goto g
s:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		E = l0
		Y = b
		goto b
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = eI + 1
	E = l0
	Y = b
	goto b
t:
	dH = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[177])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[178])))
	jc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jb, b5, jc)
	a = m.M
	if aQ == 0 {
		goto bw
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dI {
		y = aQ
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dI + 1
	y = aQ
U:
	jg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jh = m.G28
	if jg == jh {
		goto bx
	}
	Z = 0
	dP = b + 52
	dQ = -2147483648
	as = y
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	ji = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ji
	jj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[179])))
	if aa == 0 {
		d0 = Z
		d1 = as
		goto bz
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dR + 1
bA:
	dS = m.Env.PyObject_Vectorcall(m, as, dP, dQ, aa)
	a = m.M
	if Z == 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dT {
		goto J
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dU
	if dU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto V
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dW
	if dW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dX {
		goto W
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	if dY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	if dS != 0 {
		goto bB
	}
	dZ = 0
	d0 = dZ
	d1 = dZ
bz:
	b8 = 0
	aB = d0
	aC = 40
	aD = b8
	aE = b8
	aF = b8
	aG = d1
	goto k
u:
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
X:
	dE = 0
	a2 = dE
	a3 = h
	a4 = dD
	a5 = dE
	goto l
bC:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bm == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dB {
		goto K
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dC
	if dC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aJ = b
	goto g
v:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < dA {
		E = l0
		Y = b
		goto b
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = dA + 1
	E = l0
	Y = b
	goto b
Y:
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if c9 != 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	iu = m.G9
	iv = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[180])))
	if dc == iu {
		goto bD
	}
	iw = m.G22
	if dc != iw {
		goto bE
	}
bD:
	ix = m.Env.PyDict_GetItemRef(m, bZ, aK, b+48)
	a = m.M
	if ix != 0 {
		goto m
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+87)))
	if iz&4 == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if aL == 0 {
		goto m
	}
	iA = m.G46
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetObject(m, iB, aL)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dd {
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = de
	if de != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h = iC
ab:
	if h == 0 {
		e = l0
		f = l1
		d = b
		g = c6
		goto a
	}
	iH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[181])))
	iI = m.G5
	if aM != iI {
		goto bG
	}
	iJ = m.G5
	if h != iJ {
		goto w
	}
	goto u
bd:
	if l2 != 0 {
		goto c
	}
	e = l0
	f = l1
	d = b
	g = 66
	goto a
bc:
	if l2 != 0 {
		goto c
	}
	e = l0
	f = l1
	d = b
	g = 57
	goto a
bb:
	if l2 != 0 {
		goto s
	}
	e = l0
	f = l1
	d = b
	g = 43
	goto a
ba:
	if l2 != 0 {
		goto v
	}
	e = l0
	f = l1
	d = b
	g = 37
	goto a
a9:
	ii = m.G5
	if l2 == ii {
		goto bH
	}
	c3 = 32
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = c3
		goto a
	}
	ij = m.G1
	ik = m.G13
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+48817)
	a = m.M
	e = l0
	f = l1
	d = b
	g = c3
	goto a
bH:
	im = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[182])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	in = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if c5 == 0 {
		goto bI
	}
	io = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, bY, c4)
	a = m.M
	p = io
bJ:
	c6 = 33
	if p == 0 {
		e = l0
		f = l1
		d = b
		g = c6
		goto a
	}
	iq = m.G11
	if p == iq {
		goto ac
	}
	ir = m.G12
	if p == ir {
		goto ac
	}
	is = m.G5
	if p != is {
		goto bK
	}
ac:
	it = m.G11
	c9 = base.B2i32(p == it)
	goto Y
bI:
	ip = m.Env.PyObject_GetAttr(m, bY, c4)
	a = m.M
	p = ip
	goto bJ
bK:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto Y
	}
	bB = p
	bC = 33
	bD = c7
	bE = 0
	goto r
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq + 1
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i7
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	aP = m.Env.PyObject_VectorcallMethod(m, i9, b+48, int32(-2147483644), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto ad
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	dt = 37
	if aP == 0 {
		e = l0
		f = l1
		d = b
		g = dt
		goto a
	}
	du = Fn6280(m, l0, aP, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	if du == 1 {
		goto bC
	}
	if du != 0 {
		e = l0
		f = l1
		d = b
		g = dt
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto v
bE:
	iG = m.Env.PyObject_GetItem(m, bZ, aK)
	a = m.M
	h = iG
	goto ab
m:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h = iF
	goto ab
bF:
	iD = m.G46
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetObject(m, iE, aK)
	a = m.M
	goto m
af:
	if dj == 0 {
		goto u
	}
	iT = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[184])))
	iU = m.G5
	if aN != iU {
		goto bM
	}
	iV = m.G5
	if h != iV {
		goto x
	}
	aO = 0
y:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if aO == 0 {
		goto t
	}
	goto aa
w:
	df = 33
	w = m.Env.PyObject_RichCompare(m, h, aM, int32(3))
	a = m.M
	if w == 0 {
		dD = df
		goto X
	}
	iO = m.G11
	if w == iO {
		goto ah
	}
	iP = m.G12
	if w == iP {
		goto ah
	}
	iQ = m.G5
	if w != iQ {
		goto bN
	}
ah:
	iR = m.G11
	b1 = base.B2i32(w == iR)
bO:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	di = 0
	if b1 < di {
		cL = di
		cM = h
		cN = df
		goto H
	}
	dj = b1
	goto af
bG:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iK = m.G27
	if b0 == iK {
		goto w
	}
	iL = m.G26
	if b0 != iL {
		goto bP
	}
	if h == aM {
		goto u
	}
	goto w
bP:
	iM = m.G10
	if b0 != iM {
		goto w
	}
	if h == aM {
		goto u
	}
	iN = m.Env.PyUnicode_Equal(m, h, aM)
	a = m.M
	dj = base.B2i32(iN == 0)
	goto af
bN:
	iS = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	b1 = iS
	goto bO
bQ:
	i4 = m.Env.PyUnicode_Equal(m, h, aN)
	a = m.M
	aO = base.B2i32(i4 == 0)
	goto y
x:
	dk = 33
	x = m.Env.PyObject_RichCompare(m, h, aN, int32(3))
	a = m.M
	if x == 0 {
		dD = dk
		goto X
	}
	iZ = m.G11
	if x == iZ {
		goto aj
	}
	i0 = m.G12
	if x == i0 {
		goto aj
	}
	i1 = m.G5
	if x != i1 {
		goto bR
	}
aj:
	i2 = m.G11
	b3 = base.B2i32(x == i2)
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	dn = 0
	if b3 < dn {
		cL = dn
		cM = h
		cN = dk
		goto H
	}
	aO = b3
	goto y
bM:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G27
	if b2 == iW {
		goto x
	}
	iX = m.G26
	if b2 != iX {
		goto bT
	}
	if h != aN {
		goto x
	}
	aO = 0
	goto y
bT:
	iY = m.G10
	if b2 != iY {
		goto x
	}
	if h != aN {
		goto bQ
	}
	aO = 0
	goto y
bR:
	i3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b3 = i3
	goto bS
bw:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto al
	}
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dJ, je)
	a = m.M
	if jf != 0 {
		goto bU
	}
	e = l0
	f = l1
	d = b
	g = 40
	goto a
al:
	dK = Fn6224(m, b5)
	a = m.M
	if dK != 0 {
		y = dK
		goto U
	}
	e = l0
	f = l1
	d = b
	g = 40
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bx:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dL + 1
bV:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM + 1
bW:
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	Z = b7
	dP = b + 48
	dQ = 1
	as = b6
	goto by
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[185])))
	z = Fn6272(m, jl)
	a = m.M
	if z == 0 {
		e = l0
		f = l1
		d = b
		g = 41
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d2 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	d3 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jm
	d4 = 0
	jn = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[186])))
	aR = m.Env.PyObject_VectorcallMethod(m, jn, b+48, int32(-2147483646), d4)
	a = m.M
	Fn6170(m, bn)
	a = m.M
	if aR == 0 {
		R = l0
		S = l1
		T = b
		U = 41
		V = d4
		W = 0
		X = z
		goto e
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jp = m.G28
	if jo == jp {
		goto bY
	}
	d9 = b + 52
	cb = 0
	ea = -2147483647
	aS = z
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	at = Fn6208(m, aS, d9, ea)
	a = m.M
	Fn6170(m, cb)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
an:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ao:
	if at != 0 {
		goto b0
	}
	e = l0
	f = l1
	d = b
	g = 41
	goto a
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d5 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d5 + 1
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d6 + 1
b2:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	d9 = b + 48
	cb = ca
	ea = 2
	aS = b9
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	jq = m.G5
	if at != jq {
		goto bn
	}
	cc = 43
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[187])))
	F = Fn6272(m, js)
	a = m.M
	if F == 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ju = m.G28
	if jt == ju {
		goto b3
	}
	ej = -2147483647
	au = F
	ek = b + 52
	bo = 0
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	cf = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	ab = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[190])))
	if ab == 0 {
		er = au
		es = bo
		goto b5
	}
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = el + 1
b6:
	G = m.Env.PyObject_Vectorcall(m, au, ek, ej, ab)
	a = m.M
	Fn6170(m, bo)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	eo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eo {
		goto ar
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ep
	if ep != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	if G != 0 {
		goto b7
	}
	eq = 0
	er = eq
	es = eq
b5:
	et = 0
	L = 43
	N = et
	O = er
	P = et
	Q = es
	goto j
b3:
	cd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ef {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ef + 1
b8:
	eg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eg + 1
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	ej = 2
	au = cd
	ek = b + 48
	bo = ce
	goto b4
b7:
	jx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jy = m.G28
	if jx == jy {
		goto ca
	}
	ci = 0
	aT = G
	ey = -2147483645
	ez = b + 48 | 4
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	jz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jB
	aU = Fn6208(m, aT, ez, ey)
	a = m.M
	Fn6170(m, ci)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
at:
	if aU == 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	eC = Fn6280(m, l0, aU, b+76)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eD {
		goto au
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE
	if eE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
au:
	if eC == 1 {
		goto bv
	}
	if eC != 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto s
ca:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eu {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eu + 1
cc:
	ev = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ev {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ev + 1
cd:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	ci = ch
	aT = cg
	ey = 4
	ez = b + 48
	goto cb
bo:
	jG = m.Env.PyObject_GetAttr(m, at, eJ)
	a = m.M
	q = jG
	goto bp
bs:
	jM = m.Env.PyObject_GetAttr(m, cm, eT)
	a = m.M
	j = jM
	goto bt
bu:
	eV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jN = m.G20
	if eV == jN {
		goto ce
	}
	jO = m.G21
	if eV != jO {
		goto cf
	}
ce:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if eW <= 1073741823 {
		goto cg
	}
	aV = 0
	i = j
	bt = 0
L:
	cp = b + 52
	H = bt
aw:
	if aV != 0 {
		goto ch
	}
	jR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jS = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jR != jS {
		goto ci
	}
	if e2 <= H {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jT+H<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if e3 < 1073741824 {
		cs = cq
		e5 = e3
		goto ax
	}
	ct = cq
ay:
	fb = ct
	cu = H + 1
cj:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fb
	if bu == 0 {
		goto M
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fc {
		goto M
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fd
	if fd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	fe = 0
	ff = 50
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fg = Fn6281(m, jX, jY)
	a = m.M
	if fe <= fg {
		goto ck
	}
	R = l0
	S = l1
	T = b
	U = ff
	V = fe
	W = 0
	X = i
	goto e
az:
	if 1073741823 < co {
		aV = bq
		i = br
		bt = bs
		goto L
	}
	e1 = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e1
	if e1 != 0 {
		aV = bq
		i = br
		bt = bs
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aV = bq
	i = br
	bt = bs
	goto L
cf:
	eZ = 49
	cn = 0
	bp = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bp == cn {
		cL = cn
		cM = j
		cN = eZ
		goto H
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jP)+112))
	if e0 == 0 {
		a2 = cn
		a3 = j
		a4 = eZ
		a5 = bp
		goto l
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(j)))
	co = jQ
	bq = e0
	br = bp
	bs = -1
	goto az
cg:
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eX
	eY = 0
	co = eX
	bq = eY
	br = j
	bs = eY
	goto az
aA:
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
	goto c
cl:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ks == 0 {
		goto aB
	}
	kt = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[191])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ku = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if fS == 0 {
		goto cm
	}
	kv = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, cx, fR)
	a = m.M
	r = kv
cn:
	if r != 0 {
		goto co
	}
	e = l0
	f = l1
	d = b
	g = 60
	goto a
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fJ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	kn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kp
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[183])))
	fK = 0
	aY = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483644), fK)
	a = m.M
	Fn6170(m, bw)
	a = m.M
	fL = 57
	if aY == fK {
		e = l0
		f = l1
		d = b
		g = fL
		goto a
	}
	fM = Fn6280(m, l0, aY, b+76)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fN {
		goto aD
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO
	if fO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aD:
	if fM == 1 {
		goto cq
	}
	if fM != 0 {
		e = l0
		f = l1
		d = b
		g = fL
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fP {
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fQ
	if fQ != 0 {
		goto c
	}
	hg = cw
	goto aA
A:
	km = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if km == 0 {
		goto cl
	}
	goto aC
aE:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto A
z:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto A
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto A
	}
	goto aE
ch:
	e6 = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if e6 != 0 {
		fb = e6
		cu = H
		goto cj
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto z
	}
	jU = m.G37
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = Fn6215(m, e7, jV)
	a = m.M
	if jW != 0 {
		goto cr
	}
	e8 = 0
	R = l0
	S = l1
	T = b
	U = 49
	V = e8
	W = e8
	X = i
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(cs))) = e5 + 1
	ct = cs
	goto ay
ci:
	if e2 <= H {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+16+H<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e4 {
		ct = cr
		goto ay
	}
	cs = cr
	e5 = e4
	goto ax
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ck:
	if fg != 0 {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fh + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	fi = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jZ
	fj = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[193])))
	t = m.Env.PyObject_VectorcallMethod(m, j0, b+48, int32(-2147483646), fj)
	a = m.M
	Fn6170(m, bv)
	a = m.M
	if t != 0 {
		goto ct
	}
	R = l0
	S = l1
	T = b
	U = ff
	V = fj
	W = 0
	X = i
	goto e
aG:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[194])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = m.Env.PyNumber_Add(m, kj, kk)
	a = m.M
	if av != 0 {
		goto cu
	}
	fE = 0
	ai = 53
	aj = fE
	ak = fE
	al = i
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto aC
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD == 0 {
		goto aE
	}
	goto A
ct:
	j1 = m.G11
	if t == j1 {
		goto aH
	}
	j2 = m.G12
	if t == j2 {
		goto aH
	}
	j3 = m.G5
	if t != j3 {
		goto cv
	}
aH:
	j4 = m.G11
	fm = base.B2i32(t == j4)
cw:
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	if fm == 0 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp + 1
cx:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+56))
	if fs == 0 {
		goto cy
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if ft != 0 {
		goto cz
	}
cy:
	j5 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j5
	j6 = m.G1
	j7 = m.G13
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, j6+52105, b+16)
	a = m.M
cA:
	cv = 0
	a6 = aW
	a7 = 50
	a8 = cv
	a9 = cv
	ba = i
	bb = cv
	goto F
cv:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fl < fk {
		hj = t
		hk = fk
		goto T
	}
	fm = fl
	goto cw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	u = m.Env.PyObject_VectorcallMethod(m, kd, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn6170(m, aW)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aJ:
	if u != 0 {
		goto cC
	}
	fw = 0
	R = l0
	S = l1
	T = b
	U = 50
	V = fw
	W = fw
	X = i
	goto e
cz:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[196])))
	aX = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, fq, kb)
	a = m.M
	if aX != 0 {
		goto cB
	}
	goto cA
cC:
	ke = m.G11
	if u == ke {
		goto aK
	}
	kf = m.G12
	if u == kf {
		goto aK
	}
	kg = m.G5
	if u != kg {
		goto cD
	}
aK:
	kh = m.G11
	fz = base.B2i32(u == kh)
cE:
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	if fz == 0 {
		goto aG
	}
	goto aF
cD:
	fx = 0
	fy = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if fy < fx {
		hj = u
		hk = fx
		goto T
	}
	fz = fy
	goto cE
cu:
	fF = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = Fn6281(m, av, kl)
	a = m.M
	if !(fF <= fG) {
		a2 = fF
		a3 = av
		a4 = 53
		a5 = i
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	if fG == 0 {
		H = cu
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	H = cu
	goto aw
cq:
	Fn6201(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aJ = b
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aZ
	g1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g1 {
		K = aZ
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g1 + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = k4
cF:
	k5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k6 = m.G28
	if k5 == k6 {
		goto cG
	}
	cJ = 0
	g6 = -2147483645
	a0 = K
	g7 = b + 48 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k9
	a1 = Fn6208(m, a0, g7, g6)
	a = m.M
	Fn6170(m, cJ)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g8 {
		goto aO
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g9
	if g9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	ha = 66
	if a1 == 0 {
		e = l0
		f = l1
		d = b
		g = ha
		goto a
	}
	hb = Fn6280(m, l0, a1, b+76)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hc {
		goto aP
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hd
	if hd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aP:
	if hb == 1 {
		goto cI
	}
	if hb != 0 {
		e = l0
		f = l1
		d = b
		g = ha
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	he = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < he {
		goto c
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = hf
	if hf == 0 {
		hg = cK
		goto aA
	}
	goto c
N:
	k1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k2 = m.G28
	if k1 == k2 {
		goto cJ
	}
	bA = 0
	aA = A
	gN = -2147483648
	gO = cp
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	k3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[197])))
	if ah == 0 {
		gX = bA
		gY = aA
		gZ = ag
		goto cL
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gP + 1
cM:
	gQ = m.Env.PyObject_Vectorcall(m, aA, gO, gN, ah)
	a = m.M
	Fn6170(m, bA)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aQ:
	gT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aR:
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto aS
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	if gQ != 0 {
		aZ = gQ
		goto aN
	}
	cG = 0
	gX = cG
	gY = cG
	gZ = cG
cL:
	g0 = 0
	bF = gX
	bG = gY
	bH = 63
	bI = g0
	bJ = gZ
	bK = g0
	goto G
aB:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[187])))
	J = Fn6272(m, kW)
	a = m.M
	if J != 0 {
		goto cN
	}
	e = l0
	f = l1
	d = b
	g = 65
	goto a
cm:
	kw = m.Env.PyObject_GetAttr(m, cx, fR)
	a = m.M
	r = kw
	goto cn
co:
	kx = m.G11
	if r == kx {
		goto aT
	}
	ky = m.G12
	if r == ky {
		goto aT
	}
	kz = m.G5
	if r != kz {
		goto cO
	}
aT:
	kA = m.G11
	fV = base.B2i32(r == kA)
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	if fV == 0 {
		goto aB
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[198])))
	I = Fn6272(m, kC)
	a = m.M
	if I != 0 {
		goto cQ
	}
	e = l0
	f = l1
	d = b
	g = 61
	goto a
cO:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fT <= fU {
		fV = fU
		goto cP
	}
	ai = 60
	aj = 0
	ak = fT
	al = r
	goto f
cQ:
	kD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kE = m.G28
	if kD == kE {
		goto cR
	}
	bx = 0
	aw = I
	f2 = -2147483648
	f3 = cp
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	kF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	kG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[179])))
	if ac != 0 {
		goto cT
	}
	ga = bx
	gb = aw
cU:
	bB = ga
	bC = 61
	bD = 0
	bE = gb
	goto r
cR:
	cy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fY + 1
cV:
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fZ + 1
cW:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f0 {
		goto aV
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f1
	if f1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	bx = cz
	aw = cy
	f2 = 1
	f3 = b + 48
	goto cS
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gc {
		by = v
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gc + 1
	kH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	by = kH
cY:
	kI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[199])))
	kJ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if ge == 0 {
		goto cZ
	}
	kK = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, by, gd)
	a = m.M
	ad = kK
c0:
	if ad != 0 {
		goto c1
	}
	bR = l0
	bS = l1
	bT = b
	bU = 62
	bV = 0
	bW = v
	goto R
cT:
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f4 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4 + 1
c2:
	v = m.Env.PyObject_Vectorcall(m, aw, f3, f2, ac)
	a = m.M
	Fn6170(m, bx)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f5 {
		goto aW
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f6
	if f6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f7 {
		goto aX
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f8
	if f8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aX:
	if v != 0 {
		goto cX
	}
	f9 = 0
	ga = f9
	gb = f9
	goto cU
cZ:
	kL = m.Env.PyObject_GetAttr(m, by, gd)
	a = m.M
	ad = kL
	goto c0
c1:
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[194])))
	ax = m.Env.PyNumber_Add(m, kN, ad)
	a = m.M
	if ax == 0 {
		cA = 0
		a6 = ad
		a7 = 62
		a8 = cA
		a9 = v
		ba = cA
		bb = cA
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gf {
		goto aY
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gg
	if gg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	kO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[200])))
	if ae == 0 {
		gp = ax
		gq = v
		goto c3
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gh + 1
c4:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[201])))
	gi = m.Env.PyObject_VectorcallMethod(m, kQ, b+48, int32(-2147483647), ae)
	a = m.M
	Fn6170(m, v)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gj {
		goto aZ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gk
	if gk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gl {
		goto a0
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gm
	if gm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a0:
	if gi != 0 {
		goto c5
	}
	gn = 0
	gp = gn
	gq = gn
c3:
	bB = gp
	bC = 62
	bD = 0
	bE = gq
	goto r
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gi
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[202])))
	A = Fn6272(m, kS)
	a = m.M
	if A == 0 {
		e = l0
		f = l1
		d = b
		g = 63
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kU = m.G10
	if kT != kU {
		goto c6
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		ag = ay
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gr + 1
	ag = ay
	goto N
c6:
	gs = m.Env.PyObject_Str(m, ay)
	a = m.M
	if gs != 0 {
		ag = gs
		goto N
	}
	gt = 0
	a2 = gt
	a3 = A
	a4 = 63
	a5 = gt
	goto l
cN:
	kX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kY = m.G28
	if kX == kY {
		goto c7
	}
	bz = 0
	gy = -2147483647
	az = J
	gz = cp
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	cD = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k0
	af = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[190])))
	if af == 0 {
		gH = bz
		gI = az
		goto c9
	}
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gA + 1
da:
	gB = m.Env.PyObject_Vectorcall(m, az, gz, gy, af)
	a = m.M
	Fn6170(m, bz)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gC {
		goto a1
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gD
	if gD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a1:
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto a2
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a2:
	if gB != 0 {
		aZ = gB
		goto aN
	}
	gG = 0
	gH = gG
	gI = gG
c9:
	bB = gH
	bC = 65
	bD = gI
	bE = 0
	goto r
c7:
	cB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gu {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gu + 1
db:
	gv = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gv {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gv + 1
dc:
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	bz = cC
	gy = 2
	az = cB
	gz = b + 48
	goto c8
cJ:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gJ + 1
dd:
	gK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gK {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gK + 1
de:
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gL {
		goto a4
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gM
	if gM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a4:
	bA = cF
	aA = cE
	gN = 1
	gO = b + 48
	goto cK
cG:
	cH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g2 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g2 + 1
df:
	g3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < g3 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = g3 + 1
dg:
	g4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g4 {
		goto a5
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g5
	if g5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a5:
	cJ = cI
	g6 = 4
	a0 = cH
	g7 = b + 48
	goto cH
cI:
	Fn6201(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aJ = b
	goto g
bf:
	lc = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	k = lc
	goto bg
B:
	lq = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	c1 = lq
	goto P
O:
	if hA&67108864 == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cU {
		goto dh
	}
	c0 = 0
a6:
	c1 = c0
	goto P
h:
	hG = bj
	goto bk
bi:
	cT = k
di:
	if cT == 0 {
		goto dj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if hF != l {
		cT = hF
		goto di
	}
	bj = hB
	goto h
bj:
	cR = cQ + 16
	cS = hC + -1
dk:
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	hE = base.B2i32(hD == l)
	if hD == l {
		bj = hE
		goto h
	}
	if cS != 0 {
		cR = cR + 4
		cS = cS + -1
		goto dk
	}
	bj = hE
	goto h
dj:
	lj = m.G18
	bj = base.B2i32(l == lj)
	goto h
dh:
	cV = l + 16
	hH = cU
dl:
	lk = *(*int32)(unsafe.Add(a, uint32(cV)))
	if k == lk {
		goto dm
	}
	hI = hH + -1
	if hI != 0 {
		cV = cV + 4
		hH = hI
		goto dl
	}
	cW = 0
dn:
	aH = *(*int32)(unsafe.Add(a, uint32(l+16+cW<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+84))
	if -1 < lm {
		goto n
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if ln&64 == 0 {
		goto n
	}
	bX = 1
	if k == aH {
		bk = bX
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cX == 0 {
		goto do
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if hJ < 1 {
		goto n
	}
	cY = cX + 16
	hK = hJ
dp:
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if lo == aH {
		bk = bX
		goto o
	}
	hL = hK + -1
	if hL == 0 {
		goto n
	}
	cY = cY + 4
	hK = hL
	goto dp
dm:
	c0 = 1
	goto a6
o:
	c0 = bk
	goto a6
dq:
	bk = 0
	goto o
n:
	hN = cW + 1
	if hN != cU {
		cW = hN
		goto dn
	}
	goto dq
do:
	cZ = k
dr:
	if cZ == 0 {
		goto ds
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if hM != aH {
		cZ = hM
		goto dr
	}
	bk = bX
	goto o
ds:
	lp = m.G18
	if aH == lp {
		bk = bX
		goto o
	}
	goto n
bl:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hR {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hR + 1
dt:
	s = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if s == 0 {
		goto a7
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hS + 1
a7:
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hT + 1
du:
	hU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hU {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hU + 1
dv:
	hV = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = n
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hW {
		goto a8
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hX
	if hX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if s == 0 {
		B = bl
		C = 0
		D = o
		goto i
	}
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hY {
		B = bl
		C = s
		D = o
		goto i
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hZ
	if hZ != 0 {
		B = bl
		C = s
		D = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = bl
	C = s
	D = o
	goto i
a8:
	if s != 0 {
		goto dw
	}
	B = bl
	C = 0
	D = o
	goto i
Q:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	goto d
bm:
	m.Env.PyException_SetCause(m, aI, n)
	a = m.M
	lv = m.G6
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	m.Env.PyErr_SetObject(m, lw, aI)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h9 {
		goto d
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ia
	if ia != 0 {
		goto d
	}
	ib = aI
	goto Q
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, cu, he, aR, cv, bp, cw, bq, cx, hf, hg, br, cy, bs, cz int32
	var aS, hh, hi, hj, hk, hl, cA, bt, bu, cB, hm, cC, cD, bv, ak, al int32
	var hn, ho, hp, hq, cE, am, L, cF, cG, cH, hr, hs, G, cI, cJ, cK int32
	var ht, hu, hv, hw, cL, cM, cN, cO, cP, cQ, hx, bw, hy, as, cR, cS int32
	var hz, hA, hB, cT, N, hC, cU, hD, cV, hE, hF, t, cW, cX, hG, at int32
	var hH, hI, bx, hJ, hK, hL, hM, cY, O, hN, hO, hP, hQ, hR, by, cZ int32
	var c0, au, av, c1, c2, bz, hS, hT, c3, hU, bA, c4, hV, hW, hX, c5 int32
	var hY, c6, hZ, h0, u, c7, h1, h2, c8, c9, da, aT, h3, db, h4, aU int32
	var bB, aV, aW, dc, c, aX, aw, aY, A, g, v, B, h5, h6, dd, h7 int32
	var bC, de, bD, df, dg, bE, aZ, bF, dh, h8, h9, ia, di, dj, ib, bG int32
	var dk, ic, id, dl, an, h, dm, dn, do, dp, ie, bH, ig, ax, dq, dr int32
	var ih, ii, ij, ds, bI, ac, ik, dt, il, du, im, in, C, dv, H, dw int32
	var dx, dy, io, ip, d, dz, bJ, dA, dB, dC, dD, dE, iq, dF, ir, dG int32
	var is, it, D, dH, iu, iv, iw, ix, dI, dJ, dK, dL, dM, dN, iy, a0 int32
	var iz, I, dO, dP, iA, iB, iC, dQ, bK, dR, dS, dT, iD, iE, iF, dU int32
	var bL, dV, ad, iG, dW, iH, dX, iI, iJ, E, dY, dZ, d0, d1, iK, iL int32
	var ae, d2, bM, d3, d4, d5, d6, d7, d8, d9, iM, bN, iN, ay, ea, eb int32
	var iO, iP, iQ, ec, bO, af, iR, ed, iS, ee, iT, iU, w, ef, bP, bQ int32
	var eg, eh, ei, iV, iW, az, ej, bR, ek, el, em, en, eo, ep, ag, iX int32
	var eq, iY, er, iZ, i0, x, es, et, eu, ev, i1, i2, Z, ew, bS, ex int32
	var ey, ez, eA, eB, eC, eD, eE, i3, bT, i4, aA, eF, eG, i5, i6, i7 int32
	var eH, P, i8, eI, i9, eJ, ja, jb, y, eK, eL, eM, eN, jc, jd, aB int32
	var eO, bU, eP, eQ, eR, eS, eT, eU, eV, eW, bV, bW, e, f, eX, eY int32
	var je, bX, jf, aC, eZ, e0, jg, jh, ji, e1, Q, jj, e2, jk, e3, jl int32
	var jm, q, ao, e4, e5, e6, ah, e7, e8, e9, jn, fa, jo, jp, aa, fb int32
	var fc, fd, fe, ff, fg, aD, jq, jr, fh, bY, ap, js, jt, bZ, ju, jv int32
	var jw, R, jx, jy, jz, jA, jB, b0, fi, fj, fk, jC, aE, b1, fl, fm int32
	var b2, fn, fo, aq, jD, b3, ai, jE, fp, b4, fq, b5, fr, jF, a1, r int32
	var s, fs, ft, jG, b6, jH, aF, fu, fv, jI, jJ, jK, fw, J, jL, fx int32
	var jM, fy, jN, jO, K, a2, fz, jP, jQ, a3, a4, fA, fB, fC, fD, aG int32
	var ar, fE, fF, b7, fG, fH, fI, fJ, fK, ab, fL, fM, fN, fO, fP, a5 int32
	var fQ, fR, fS, fT, fU, fV, fW, a6, fX, fY, fZ, a7, f0, f1, f2, a8 int32
	var f3, f4, b8, f5, jR, i, jS, aj, jT, F, jU, jV, jW, aH, b9, ca int32
	var f6, f7, cb, cc, f8, cd, jX, ce, f9, jY, ga, cf, gb, cg, ch, gc int32
	var gd, ci, ge, jZ, z, a9, j0, j1, gf, gg, cj, gh, gi, ck, gj, gk int32
	var gl, ba, gm, gn, gp, bb, gq, gr, gs, gt, gu, gv, gw, gx, bc, gy int32
	var gz, gA, gB, bd, aI, gC, gD, S, T, cl, cm, gE, be, bf, bg, cn int32
	var gF, gG, co, cp, cq, cr, cs, j, k, l, n, o, p, gH, gI, aJ int32
	var aK, aL, aM, aN, bh, gJ, gK, gL, gM, ct, gN, gO, aO, gP, gQ, bi int32
	var gR, gS, bj, gT, gU, gV, gW, gX, U, V, W, X, gY, gZ, g0, g1 int32
	var g2, g3, Y, bk, g4, g5, bl, g6, g7, aP, bm, j2, j3, j4, bn, g8 int32
	var g9, bo, ha, hb, hc, aQ int32
	var j5 int64
	_, _ = hj, j4
	hd = m.G0
	b = hd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = he
	j5 = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	if l3 == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto i
	}
	if aR == 0 {
		goto ad
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto a5
	case 1:
		goto ae
	case 2:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 38674
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 18628
	hh = m.G13
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aS+88888, b)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	hc = m.G1
	Fn6677(m, hc+38640, 160, hc+1615)
	a = m.M
	aQ = 0
k:
	m.G0 = b + 96
	return aQ
i:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bn == 0 {
		goto j
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto j
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 38674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 18628
	j2 = m.G13
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, bm+88888, b+32)
	a = m.M
	goto i
a8:
	aP = ak + 2
	goto e
a9:
	aP = ak + 3
	goto e
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
ba:
	cH = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	G = m.Env.PyObject_VectorcallMethod(m, hs, b+72, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if G != 0 {
		goto bb
	}
	gL = cK
	gM = 162
bc:
	ct = 0
	gN = ct
	gO = ct
	aO = gL
	gP = ct
	gQ = gM
bd:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gR {
		goto v
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gS
	if gS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
v:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gT {
		goto w
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gU
	if gU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	if aO == 0 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gV {
		goto x
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW
	if gW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	gX = m.G1
	Fn6677(m, gX+38640, gQ, gX+1615)
	a = m.M
	U = 0
	V = gN
	W = gO
	X = gP
f:
	if V == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g0 {
		goto z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g1
	if g1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		Y = U
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g2 {
		Y = U
		goto g
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g3
	if g3 != 0 {
		Y = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	Y = U
g:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		aQ = Y
		goto k
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g6 {
		aQ = Y
		goto k
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g7
	if g7 != 0 {
		aQ = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aQ = Y
	goto k
ag:
	cA = (2 - l2) & 3
	if cA == 0 {
		bv = l2
		goto be
	}
	bt = l2
	bu = b + 64 + l2<<2
	cB = cA
bf:
	hm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hm == 0 {
		aP = bt
		goto e
	}
	cC = bt + 1
	cD = cB + -1
	if cD != 0 {
		bt = cC
		bu = bu + 4
		cB = cD
		goto bf
	}
	bv = cC
be:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = bv
	al = b + 64 + bv<<2
bg:
	hn = *(*int32)(unsafe.Add(a, uint32(al)))
	if hn == 0 {
		aP = ak
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if ho != 0 {
		goto bh
	}
	aP = ak + 1
	goto e
a5:
	hk = m.G1
	hl = Fn6784(m, l3, cv, b+72, b+64, l2, aR, hk+38674)
	a = m.M
	if hl < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 2 {
		goto a7
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	goto l
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	hf = m.G1
	hg = Fn6784(m, l3, cv, b+72, b+64, l2, aR, hf+38674)
	a = m.M
	if hg < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	goto ae
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if hp == 0 {
		goto a8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if hq == 0 {
		goto a9
	}
	cE = ak + 4
	if cE != 2 {
		ak = cE
		al = al + 16
		goto bg
	}
	goto l
bb:
	ht = m.G11
	if G == ht {
		goto ah
	}
	hu = m.G12
	if G == hu {
		goto ah
	}
	hv = m.G5
	if G != hv {
		goto bm
	}
ah:
	hw = m.G11
	cN = base.B2i32(G == hw)
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	if cN != 0 {
		goto aj
	}
	cQ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[207])))
	bw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[208])))
	hy = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bw, hy)
	a = m.M
	if as == 0 {
		goto bo
	}
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		N = as
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cR + 1
	N = as
ak:
	hC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[209])))
	hD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cV == 0 {
		goto bp
	}
	hE = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, N, cU)
	a = m.M
	t = hE
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto br
	}
	cp = N
	cq = 0
	cr = 162
al:
	cs = 0
	j = cp
	k = cq
	l = cs
	n = cs
	o = cr
	p = cs
a:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bh == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	gN = aJ
	gO = aK
	aO = aL
	gP = aN
	gQ = aM
	goto bd
bm:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bn
	}
	cp = G
	cq = cL
	cr = 162
	goto al
am:
	co = 0
	aJ = gF
	aK = co
	aL = co
	aM = gG
	aN = co
	goto m
C:
	gF = 0
	gG = cn
	goto am
an:
	cn = 162
	goto C
ao:
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[210])))
	hY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bs
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, am, c5)
	a = m.M
	u = hZ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u != 0 {
		goto bu
	}
	gL = 0
	gM = 164
	goto bc
aj:
	hU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[211])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c4 {
		Y = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c4 + 1
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[211])))
	Y = hW
	goto g
bo:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bv
	}
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cS, hA)
	a = m.M
	if hB == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cT = Fn6680(m, bw)
	a = m.M
	if cT == 0 {
		goto an
	}
	N = cT
	goto ak
bp:
	hF = m.Env.PyObject_GetAttr(m, N, cU)
	a = m.M
	t = hF
	goto bq
br:
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	hG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[212])))
	hH = m.G5
	if at != hH {
		goto bw
	}
	hI = m.G5
	if t != hI {
		goto n
	}
	av = 1
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto aq
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if av == bz {
		goto ao
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[213])))
	c3 = m.Env.PySequence_Contains(m, L, hT)
	a = m.M
	if 0 <= c3 {
		goto bx
	}
	gF = bz
	gG = 162
	goto am
n:
	cY = 162
	O = m.Env.PyObject_RichCompare(m, t, at, int32(2))
	a = m.M
	if O == 0 {
		cn = cY
		goto C
	}
	hN = m.G11
	if O == hN {
		goto ar
	}
	hO = m.G12
	if O == hO {
		goto ar
	}
	hP = m.G5
	if O != hP {
		goto by
	}
ar:
	hQ = m.G11
	by = base.B2i32(O == hQ)
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	au = 0
	if by < au {
		aJ = au
		aK = au
		aL = au
		aM = cY
		aN = au
		goto m
	}
	av = by
	goto o
bw:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hJ = m.G27
	if bx == hJ {
		goto n
	}
	hK = m.G26
	if bx != hK {
		goto bA
	}
	if t != at {
		goto n
	}
	av = 1
	goto o
bA:
	hL = m.G10
	if bx != hL {
		goto n
	}
	if t == at {
		av = 1
		goto o
	}
	hM = m.Env.PyUnicode_Equal(m, t, at)
	a = m.M
	av = base.B2i32(hM != 0)
	goto o
by:
	hR = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	by = hR
	goto bz
bx:
	if c3 != 1 {
		goto ao
	}
	goto aj
bs:
	h0 = m.Env.PyObject_GetAttr(m, am, c5)
	a = m.M
	u = h0
	goto bt
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h1 = m.G20
	if c7 == h1 {
		goto bB
	}
	h2 = m.G21
	if c7 != h2 {
		goto bC
	}
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c8 <= 1073741823 {
		goto bD
	}
	c = u
	aX = 0
	aw = 0
D:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	A = aY
	g = aY
	v = aY
	B = aX
h:
	if aw != 0 {
		goto bE
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h5 != h6 {
		goto bF
	}
	if dd <= B {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h7+B<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if de < 1073741824 {
		dg = de
		bE = bC
		goto at
	}
	aZ = bC
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	an = B + 1
	h = aZ
bG:
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = do
	dp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[207])))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[208])))
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bH, ig)
	a = m.M
	if ax == do {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ac = ax
bJ:
	ik = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[214])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	du = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if du == 0 {
		goto bK
	}
	im = m.T0[du].(func(*base.Module, int32, int32) int32)(m, ac, dt)
	a = m.M
	C = im
bL:
	dv = 165
	H = 0
	if C == H {
		bf = H
		bg = dv
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto av
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dx
	if dx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dy + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	d = m.Env.PyObject_VectorcallMethod(m, ip, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if dz < 1073741824 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
F:
	if d == 0 {
		bf = H
		bg = dv
		goto q
	}
	if v == 0 {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	iq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[216])))
	ir = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dG == 0 {
		goto bO
	}
	is = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, am, dF)
	a = m.M
	D = is
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	dH = 166
	if D == 0 {
		be = dH
		goto r
	}
	iu = m.G11
	if D == iu {
		goto aw
	}
	iv = m.G12
	if D == iv {
		goto aw
	}
	iw = m.G5
	if D != iw {
		goto bQ
	}
aw:
	ix = m.G11
	dJ = base.B2i32(D == ix)
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dM
	dN = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[207])))
	a0 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[208])))
	iz = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, iy, a0, iz)
	a = m.M
	if dJ == dM {
		goto bS
	}
	if I == 0 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	ag = I
bV:
	iX = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[214])))
	iY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if er == 0 {
		goto bW
	}
	iZ = m.T0[er].(func(*base.Module, int32, int32) int32)(m, ag, eq)
	a = m.M
	x = iZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	es = 167
	if x == 0 {
		be = es
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ev {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ev + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	Z = m.Env.PyObject_VectorcallMethod(m, i2, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto H
	}
	bS = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	if bS != 0 {
		ey = bS
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex
bZ:
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	if Z == eA {
		gE = es
		goto az
	}
	if g == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	eE = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[207])))
	bT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[208])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bT, i4)
	a = m.M
	if aA == eD {
		goto b0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		P = aA
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF + 1
	P = aA
aA:
	i8 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[214])))
	i9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eJ == 0 {
		goto b1
	}
	ja = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, P, eI)
	a = m.M
	y = ja
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eK = 168
	if y != 0 {
		goto b3
	}
	j = c
	k = h
	l = Z
	n = P
	o = eK
	p = d
	goto a
aB:
	if 1073741823 < bB {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	dc = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = aU
	aX = aV
	aw = aW
	goto D
bC:
	aT = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aT != 0 {
		goto b4
	}
	cn = 164
	goto C
bD:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	da = 0
	aU = u
	bB = c9
	aV = da
	aW = da
	goto aB
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	db = *(*int32)(unsafe.Add(a, uint32(h3)+112))
	if db == 0 {
		cp = aT
		cq = 0
		cr = 164
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = aT
	bB = h4
	aV = -1
	aW = db
	goto aB
q:
	j = c
	k = h
	l = g
	n = bf
	o = bg
	p = v
	goto a
r:
	j = c
	k = h
	l = g
	n = H
	o = be
	p = d
	goto a
az:
	j = c
	k = h
	l = g
	n = 0
	o = gE
	p = d
	goto a
J:
	j = c
	k = h
	l = cm
	n = 0
	o = cl
	p = d
	goto a
aC:
	cl = 168
	cm = Z
	goto J
aD:
	j = c
	k = e
	l = f
	n = H
	o = 172
	p = d
	goto a
c:
	j = c
	k = e
	l = f
	n = S
	o = T
	p = d
	goto a
b5:
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = a1
	if bc == 0 {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto K
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bd = 176
	aI = 0
	if s == aI {
		S = aI
		T = bd
		goto c
	}
	gC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gC {
		S = aI
		T = bd
		goto c
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gD
	if gD != 0 {
		S = aI
		T = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = aI
	T = bd
	goto c
p:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aE
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	ib = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[211])))
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		dl = bG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[211])))
	dl = id
b6:
	U = dl
	V = A
	W = g
	X = v
	goto f
bE:
	bF = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if bF != 0 {
		an = B
		h = bF
		goto bG
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto p
	}
	h8 = m.G37
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = Fn6714(m, dh, h9)
	a = m.M
	if ia != 0 {
		goto b7
	}
	j = c
	k = A
	l = g
	n = 0
	o = 164
	p = v
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	aZ = bE
	goto au
bF:
	if dd <= B {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+16+B<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < df {
		aZ = bD
		goto au
	}
	dg = df
	bE = bD
	goto at
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aF
	}
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, dr, ii)
	a = m.M
	if ij != 0 {
		goto b8
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	bf = ds
	bg = 165
	goto q
aF:
	bI = Fn6680(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if bI != 0 {
		ac = bI
		goto bJ
	}
	bf = 0
	bg = 165
	goto q
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bK:
	in = m.Env.PyObject_GetAttr(m, ac, dt)
	a = m.M
	C = in
	goto bL
bN:
	bJ = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dB = bJ
ca:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto F
b9:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA
	goto ca
bO:
	it = m.Env.PyObject_GetAttr(m, am, dF)
	a = m.M
	D = it
	goto bP
bQ:
	dI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dI < 0 {
		gE = dH
		goto az
	}
	dJ = dI
	goto bR
M:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	eY = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[207])))
	bX = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[208])))
	jf = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, je, bX, jf)
	a = m.M
	if aC == eX {
		goto cb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		Q = aC
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eZ + 1
	Q = aC
aG:
	jj = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[214])))
	jk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e3 == 0 {
		goto cc
	}
	jl = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, Q, e2)
	a = m.M
	q = jl
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	ao = 172
	if q != 0 {
		goto ce
	}
	j = c
	k = e
	l = f
	n = Q
	o = ao
	p = d
	goto a
N:
	e = bV
	f = bW
	goto M
aH:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bV = eV
	bW = eW
	goto N
bS:
	if I == 0 {
		goto cf
	}
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dS + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ad = I
ch:
	iG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[214])))
	iH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dX == 0 {
		goto ci
	}
	iI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	E = iI
cj:
	dY = 170
	if E == 0 {
		be = dY
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ae = m.Env.PyObject_VectorcallMethod(m, iL, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d2 < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	if ae == 0 {
		be = dY
		goto r
	}
	if g == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d8
	d9 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[207])))
	bN = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[208])))
	iN = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bN, iN)
	a = m.M
	if ay == d8 {
		goto cm
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	af = ay
co:
	iR = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[214])))
	iS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if ee == 0 {
		goto cp
	}
	iT = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, af, ed)
	a = m.M
	w = iT
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ef = 171
	if w != 0 {
		goto cr
	}
	bP = H
	bQ = ef
aJ:
	j = c
	k = h
	l = ae
	n = bP
	o = bQ
	p = d
	goto a
bT:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dP, iB)
	a = m.M
	if iC != 0 {
		goto cs
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
	dR = dQ
ct:
	j = c
	k = h
	l = g
	n = dR
	o = 167
	p = d
	goto a
aK:
	bK = Fn6680(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bK != 0 {
		ag = bK
		goto bV
	}
	dR = H
	goto ct
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cf:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aL
	}
	iD = m.G15
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dT, iE)
	a = m.M
	if iF != 0 {
		goto cu
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	dV = dU
cv:
	j = c
	k = h
	l = g
	n = dV
	o = 170
	p = d
	goto a
aL:
	bL = Fn6680(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if bL != 0 {
		ad = bL
		goto ch
	}
	dV = H
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ci:
	iJ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	E = iJ
	goto cj
cl:
	bM = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d4 = bM
cx:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3
	goto cx
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ei + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	az = m.Env.PyObject_VectorcallMethod(m, iW, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto Q
	}
	bR = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		el = bR
		goto cz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek
cz:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	if az == en {
		cl = ef
		cm = ae
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		bV = az
		bW = ae
		goto N
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		e = az
		f = ae
		goto M
	}
	eV = az
	eW = ae
	goto aH
cm:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aN
	}
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, eb, iP)
	a = m.M
	if iQ != 0 {
		goto cA
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	bP = ec
	bQ = 171
	goto aJ
aN:
	bO = Fn6680(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	if bO != 0 {
		af = bO
		goto co
	}
	bP = H
	bQ = 171
	goto aJ
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cp:
	iU = m.Env.PyObject_GetAttr(m, af, ed)
	a = m.M
	w = iU
	goto cq
bW:
	i0 = m.Env.PyObject_GetAttr(m, ag, eq)
	a = m.M
	x = i0
	goto bX
b0:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto cB
	}
	i5 = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eG, i6)
	a = m.M
	if i7 == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	eH = Fn6680(m, bT)
	a = m.M
	if eH == 0 {
		goto aC
	}
	P = eH
	goto aA
b1:
	jb = m.Env.PyObject_GetAttr(m, P, eI)
	a = m.M
	y = jb
	goto b2
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eN + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aB = m.Env.PyObject_VectorcallMethod(m, jd, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if eO < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eS
	if aB == eS {
		cl = eK
		cm = Z
		goto J
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		bV = aB
		bW = Z
		goto N
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		e = aB
		f = Z
		goto M
	}
	eV = aB
	eW = Z
	goto aH
cD:
	bU = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eQ = bU
cF:
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto R
cE:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP
	goto cF
cb:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cG
	}
	jg = m.G15
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, e0, jh)
	a = m.M
	if ji == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	e1 = Fn6680(m, bX)
	a = m.M
	if e1 == 0 {
		goto aD
	}
	Q = e1
	goto aG
cc:
	jm = m.Env.PyObject_GetAttr(m, Q, e2)
	a = m.M
	q = jm
	goto cd
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e4 {
		goto aP
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e5
	if e5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e6 + 1
cH:
	ah = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ah == 0 {
		S = H
		T = ao
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(e8))) = f
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		fa = e8
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	jn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fa = jn
cJ:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, jp, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto aR
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aR:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aa == aD {
		S = aD
		T = ao
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jr = m.G10
	if jq != jr {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fh + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = e
cM:
	js = m.G5
	if ap != js {
		goto cN
	}
	jt = m.G5
	if aa != jt {
		goto s
	}
	aE = 0
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fl {
		goto aT
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fm
	if fm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fn {
		goto aU
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fo
	if fo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aE != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	b3 = jD
cO:
	ai = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ai == 0 {
		goto cP
	}
	jE = m.G5
	if ai != jE {
		goto cQ
	}
cP:
	fp = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if fp != 0 {
		b3 = fp
		goto cO
	}
	b4 = 0
	a1 = b4
	r = b4
	s = b4
cR:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fs
	ft = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[207])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[208])))
	jH = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jG, b6, jH)
	a = m.M
	if aF == fs {
		goto cS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		J = aF
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu + 1
	J = aF
aV:
	jL = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[220])))
	jM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fy == 0 {
		goto cT
	}
	jN = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	K = jN
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto cV
	}
	if 1073741823 < a2 {
		goto aW
	}
	fz = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aW:
	jP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jQ = m.G28
	if jP == jQ {
		goto cW
	}
	aG = K
	ar = 0
	fE = -2147483647
	fF = b + 76
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	b7 = Fn6683(m, aG, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	if ar == 0 {
		goto S
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fG {
		goto S
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH
	if fH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto aX
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ
	if fJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fK
	if b7 == fK {
		goto d
	}
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fL + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = f
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aY
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = a1
	if a5 == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
T:
	if r == 0 {
		goto U
	}
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if s == 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fU {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = ab
	V = e
	W = f
	X = d
	goto f
cK:
	bY = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	if bY == 0 {
		S = aD
		T = ao
		goto c
	}
	ap = bY
	goto cM
cZ:
	jC = m.Env.PyUnicode_Equal(m, aa, ap)
	a = m.M
	aE = base.B2i32(jC == 0)
	goto t
s:
	R = m.Env.PyObject_RichCompare(m, aa, ap, int32(3))
	a = m.M
	if R == 0 {
		S = aD
		T = ao
		goto c
	}
	jx = m.G11
	if R == jx {
		goto aZ
	}
	jy = m.G12
	if R == jy {
		goto aZ
	}
	jz = m.G5
	if R != jz {
		goto c0
	}
aZ:
	jA = m.G11
	b0 = base.B2i32(R == jA)
c1:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto a0
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	fk = 0
	if fk <= b0 {
		aE = b0
		goto t
	}
	S = fk
	T = ao
	goto c
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ju = m.G27
	if bZ == ju {
		goto s
	}
	jv = m.G26
	if bZ != jv {
		goto c2
	}
	if aa != ap {
		goto s
	}
	aE = 0
	goto t
c2:
	jw = m.G10
	if bZ != jw {
		goto s
	}
	if aa != ap {
		goto cZ
	}
	aE = 0
	goto t
c0:
	jB = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	b0 = jB
	goto c1
cQ:
	fq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fq {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq + 1
c3:
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fr {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fr + 1
c4:
	jF = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	a1 = ai
	r = b5
	s = jF
	goto cR
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto V
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fX {
		goto V
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fY
	if fY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fZ
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == fZ {
		goto W
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == f2 {
		goto X
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f3 {
		goto X
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f4
	if f4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if f5 == b8 {
		i = b8
		goto c5
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	i = jR
c5:
	jS = m.G62
	aj = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = m.G67
	if i == aj {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(jT)))
	if i == F {
		goto Y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto a1
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jW&64 == 0 {
		goto a1
	}
	if aj == 0 {
		goto c6
	}
	aH = 1
	if i == aj {
		z = aH
		goto b
	}
	if i == F {
		z = aH
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if b9 != 0 {
		goto c7
	}
	ca = i
c8:
	if ca == 0 {
		goto c9
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if f6 != aj {
		ca = f6
		goto c8
	}
	z = aH
b:
	a9 = z
Z:
	gf = a9
da:
	if gf == 0 {
		goto b5
	}
Y:
	gg = m.G1
	Fn6677(m, gg+38640, 176, gg+1615)
	a = m.M
	Fn6804(m, aq, b+84, b+88, b+92)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gh {
		goto a2
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gi
	if gi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gj {
		goto a3
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gk
	if gk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gl
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba == gl {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = a1
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	if bb == gq {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	if r == 0 {
		goto ac
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if s == 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = e
	g = f
	v = d
	B = an
	goto h
cS:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto db
	}
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, fv, jJ)
	a = m.M
	if jK == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	fw = Fn6680(m, b6)
	a = m.M
	if fw == 0 {
		goto d
	}
	J = fw
	goto aV
cT:
	jO = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	K = jO
	goto cU
cV:
	if 1073741823 < a2 {
		goto d
	}
	fW = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fW
	if fW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
cW:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	aG = a4
	ar = a3
	fE = 2
	fF = b + 72
	goto cX
a1:
	j0 = m.Env.PyErr_GivenExceptionMatches(m, i, aj)
	a = m.M
	if j0 != 0 {
		goto Y
	}
	j1 = m.Env.PyErr_GivenExceptionMatches(m, i, F)
	a = m.M
	gf = j1
	goto da
c6:
	ga = 1
	if i == F {
		z = ga
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cf == 0 {
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if 1 <= gb {
		goto df
	}
	a9 = 0
	goto Z
c9:
	jX = m.G18
	if aj == jX {
		z = aH
		goto b
	}
	ce = i
dg:
	if ce == 0 {
		goto dh
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if f9 != F {
		ce = f9
		goto dg
	}
	z = aH
	goto b
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if !(1 <= f7) {
		a9 = 0
		goto Z
	}
	cb = b9 + 16
	cc = f7 + -1
di:
	f8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = base.B2i32(f8 == aj) | base.B2i32(f8 == F)
	if cd != 0 {
		z = cd
		goto b
	}
	if cc != 0 {
		cb = cb + 4
		cc = cc + -1
		goto di
	}
	z = cd
	goto b
dh:
	jY = m.G18
	a9 = base.B2i32(F == jY)
	goto Z
de:
	ci = i
dj:
	if ci == 0 {
		goto dk
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if ge != F {
		ci = ge
		goto dj
	}
	z = ga
	goto b
df:
	cg = cf + 16
	ch = gb + -1
dl:
	gc = *(*int32)(unsafe.Add(a, uint32(cg)))
	gd = base.B2i32(gc == F)
	if gc == F {
		z = gd
		goto b
	}
	if ch != 0 {
		cg = cg + 4
		ch = ch + -1
		goto dl
	}
	z = gd
	goto b
dk:
	jZ = m.G18
	z = base.B2i32(F == jZ)
	goto b
}
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, gG, b, bj, bk, bl, b7, bm, b8, bn, b9, bo, ca, bp, cb, gH int32
	var gI, cc, gJ, cd, gK, ce, al, cf, gL, cg, gM, ch, am, gN, bq, gO int32
	var br, gP, aG, ci, cj, aH, ck, bs, bt, bu, cl, bv, cm, bw, cn, gQ int32
	var co, gR, cp, bx, gS, cq, gT, cr, an, gU, cs, ct, gV, gW, gX, x int32
	var y, U, d, h, cu, by, cv, bz, gY, gZ, cw, g0, g1, cx, ao, cy int32
	var cz, cA, cB, cC, e, cD, g2, bA, g3, ap, cE, cF, g4, g5, g6, aI int32
	var bB, bC, aq, cG, cH, cI, cJ, cK, cL, g7, bD, g8, ar, cM, cN, g9 int32
	var ha, hb, cO, bE, z, hc, hd, aJ, bF, cP, cQ, cR, cS, as, V, cT int32
	var cU, p, cV, cW, cX, cY, bG, cZ, c0, he, hf, bH, c1, bI, c2, c3 int32
	var c4, at, au, c5, c, hg, c6, hh, c7, hi, hj, l, c8, hk, hl, hm int32
	var hn, c9, da, db, dc, dd, bJ, ho, hp, hq, hr, W, aK, X, de, df int32
	var hs, dg, ht, dh, hu, hv, n, hw, hx, hy, hz, di, dj, dk, dl, dm int32
	var bK, dn, hA, hB, hC, hD, Y, aL, Z, do, dp, hE, hF, dq, hG, dr int32
	var hH, hI, ds, dt, hJ, hK, du, hL, dv, hM, hN, dw, dx, dy, B, hO int32
	var dz, hP, dA, hQ, hR, dB, dC, dD, dE, hS, dF, hT, dG, hU, hV, q int32
	var hW, dH, dI, C, hX, dJ, dK, hY, hZ, dL, f, dM, h0, dN, dO, D int32
	var dP, dQ, dR, aM, h1, E, dS, h2, aN, aO, dT, dU, dV, dW, av, aa int32
	var dX, dY, dZ, aP, d0, d1, d2, d3, d4, d5, d6, d7, d8, aQ, h3, bL int32
	var F, h4, d9, bM, ea, bN, eb, h5, G, i, j, ec, ed, h6, A, ee int32
	var h7, h8, u, ef, eg, eh, ei, bO, h9, ej, ek, H, ia, el, em, ib int32
	var ic, en, id, ie, bP, bQ, eo, ep, r, s, k, ig, eq, er, I, es int32
	var et, eu, aR, ih, J, ev, ii, aS, bR, ew, ex, ey, ez, aw, ab, eA int32
	var eB, eC, g, eD, eE, eF, eG, eH, eI, eJ, aT, ij, bS, K, ik, eK int32
	var bT, eL, bU, eM, il, aU, aV, aW, eN, im, in, aX, eO, eP, eQ, eR int32
	var eS, bV, io, ip, aY, eT, eU, eV, eW, eX, bW, bX, bY, ax, v, eY int32
	var eZ, e0, e1, iq, ir, is, it, iu, bZ, e2, e3, iv, b0, iw, ix, b1 int32
	var e4, e5, L, ac, N, aZ, e6, e7, e8, a0, e9, fa, fb, fc, fd, a1 int32
	var fe, ff, fg, w, ad, ae, af, iy, fh, iz, iA, iB, fi, iC, iD, iE int32
	var iF, o, fj, fk, fl, fm, iG, iH, iI, iJ, iK, b2, fn, fo, iL, a2 int32
	var a3, fp, a4, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a5, fF, fG, fH, fI, fJ, fK, fL, b3, fM, fN, fO, fP, fQ int32
	var fR, iM, fS, iN, fT, iO, iP, iQ, fU, iR, iS, iT, iU, ag, fV, fW int32
	var fX, fY, fZ, f0, O, f1, f2, f3, f4, f5, P, ah, b4, b5, ay, az int32
	var aA, aB, aC, a6, f6, f7, Q, R, S, t, T, a7, f8, f9, ga, gb int32
	var gc, ai, aj, ak, aD, gd, ge, gf, gg, gh, gi, a8, gj, gk, a9, gl int32
	var gm, ba, gn, gp, bb, gq, gr, bc, gs, gt, b6, bd, iV, iW, iX, be int32
	var gu, gv, bf, gw, gx, bg, gy, gz, bh, gA, gB, bi, gC, gD, gE, aE int32
	var gF, iY, iZ, i0 int64
	_, _, _ = gU, gX, iX
	aF = 0
	gG = m.G0
	b = gG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	bj = m.G1
	iY = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i0
	if l3 == aF {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 18744
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 18628
	gU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a3
	}
	cs = an + 4318
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 3 {
		goto a5
	}
	ct = 5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gV = m.G13
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, an+88888, b)
	a = m.M
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == 0 {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gw {
		goto m
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gx
	if gx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gy {
		goto n
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gz
	if gz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gA {
		goto o
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gB
	if gB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto p
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gC {
		goto p
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gD
	if gD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
p:
	gE = m.G1
	Fn9467(m, gE+18728, 2033, gE+2593)
	a = m.M
	aE = 0
h:
	m.G0 = b + 128
	return aE
l:
	be = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if be == 0 {
		goto g
	}
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto g
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 18744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 18628
	iV = m.G13
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, bd+88888, b+32)
	a = m.M
	goto l
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		bz = by
		goto a7
	}
	cv = by + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	bz = cv
a7:
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+87)))
	if gZ&16 != 0 {
		goto a8
	}
	e = h
r:
	cD = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[224])))
	bA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[225])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bA, g3)
	a = m.M
	if ap == 0 {
		goto a9
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = ap
bb:
	cG = m.Env.PyObject_IsInstance(m, U, aq)
	a = m.M
	if cG != -1 {
		goto bc
	}
	at = 0
	au = 2042
i:
	c5 = 0
	ay = e
	az = c5
	aA = c5
	aB = at
	aC = au
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto s
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	Q = az
	R = aA
	S = ay
	t = aB
	T = aC
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f8 {
		goto t
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f9
	if f9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto u
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gb
	if gb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	gc = m.G1
	Fn9467(m, gc+18728, T, gc+2593)
	a = m.M
	ai = 0
	aj = Q
	ak = R
	aD = S
ah:
	if aj == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto x
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gj {
		goto x
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		aE = ai
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gs {
		aE = ai
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt
	if gt != 0 {
		aE = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = ai
	goto h
ab:
	switch l2 + -3 {
	case 0:
		bs = aF
		bt = 0
		goto aj
	case 1:
		cj = aF
		goto ak
	case 2:
		goto bd
	default:
		goto a2
	}
ac:
	gH = m.G1
	gI = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, bk, gH+18744)
	a = m.M
	if gI < 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cc != 0 {
		al = cc
		goto be
	}
	gJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cd {
		goto bf
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = cd + 1
bf:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	al = ce
be:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf != 0 {
		am = cf
		goto bg
	}
	gL = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cg {
		goto bh
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cg + 1
bh:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	am = ch
bg:
	if 2 < uint32(l2) {
		x = am
		y = al
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gN != 0 {
		goto bi
	}
	b6 = l2
	goto q
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	goto ac
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	goto ad
af:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	goto ae
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b8 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	goto af
a1:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b7 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	goto ag
bi:
	bq = l2 + 1
	if bq == 3 {
		x = am
		y = al
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bq<<2)))
	if gO == 0 {
		b6 = bq
		goto q
	}
	br = l2 + 2
	if br == 3 {
		x = am
		y = al
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gP == 0 {
		b6 = br
		goto q
	}
	x = am
	y = al
	goto c
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cl + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cm + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		bx = bt
		goto br
	}
	gQ = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < co {
		goto bs
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = co + 1
bs:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bx = cp
br:
	if bs != 0 {
		x = bs
		y = bx
		goto c
	}
	gS = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < cq {
		goto bt
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = cq + 1
bt:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	x = cr
	y = bx
	goto c
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ck {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ck + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	bs = cj
	bt = aH
	goto aj
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ci {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ci + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cj = aG
	goto ak
a3:
	cs = an + 5029
	goto a4
a5:
	ct = 3
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	if 1073741823 < bz {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
bw:
	cw = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cx = 0
	ao = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ao == 0 {
		cA = 0
		ay = h
		az = cA
		aA = cA
		aB = cx
		aC = 2041
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		e = ao
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		e = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ao
	goto r
a9:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto am
	}
	g4 = m.G15
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, cF, g5)
	a = m.M
	if g6 != 0 {
		goto bx
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	Q = aI
	R = aI
	S = e
	t = aI
	T = 2042
	goto d
am:
	bB = Fn9486(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bB != 0 {
		aq = bB
		goto bb
	}
	bC = 0
	Q = bC
	R = bC
	S = e
	t = bC
	T = 2042
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
B:
	hg = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[228])))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if c7 == 0 {
		goto by
	}
	hi = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, d, c6)
	a = m.M
	l = hi
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	c8 = 0
	if l != 0 {
		goto bA
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2047
	goto d
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
an:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if cG == cJ {
		goto bB
	}
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		c = U
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cK + 1
	c = U
	goto B
bB:
	cL = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[224])))
	bD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[225])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bD, g8)
	a = m.M
	if ar == 0 {
		goto bC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	z = ar
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hd = m.G28
	if hc == hd {
		goto bF
	}
	as = z
	V = 0
	cT = b + 68
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn9476(m, as, cT, cU)
	a = m.M
	if V == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	cZ = 2045
	if p == bG {
		at = bG
		au = cZ
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c0 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1 < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
D:
	if bH != 0 {
		c = bH
		goto B
	}
	at = 0
	au = cZ
	goto i
bC:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto ap
	}
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, cN, ha)
	a = m.M
	if hb != 0 {
		goto bJ
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	at = cO
	au = 2045
	goto i
ap:
	bE = Fn9486(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE != 0 {
		z = bE
		goto bE
	}
	at = 0
	au = 2045
	goto i
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cP + 1
bK:
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	as = aJ
	V = bF
	cT = b + 64
	cU = 2
	goto bG
bI:
	bI = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c3 = bI
bN:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto D
bM:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2
	goto bN
by:
	hj = m.Env.PyObject_GetAttr(m, d, c6)
	a = m.M
	l = hj
	goto bz
bA:
	hk = m.G11
	if l == hk {
		goto ar
	}
	hl = m.G12
	if l == hl {
		goto ar
	}
	hm = m.G5
	if l != hm {
		goto bO
	}
ar:
	hn = m.G11
	db = base.B2i32(l == hn)
bP:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if db != 0 {
		goto bQ
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	hq = m.G38
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	W = Fn9476(m, hr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	aK = 2048
	if W == bJ {
		b4 = bJ
		b5 = aK
		goto at
	}
	X = 0
	Fn9517(m, W, X, X, X)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		P = X
		ah = aK
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		P = X
		ah = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = X
	ah = aK
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	b4 = P
	b5 = ah
at:
	Q = c
	R = 0
	S = e
	t = b4
	T = b5
	goto d
au:
	f5 = 0
	Q = c
	R = f5
	S = e
	t = f5
	T = f4
	goto d
e:
	f1 = m.G5
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < f2 {
		ai = f1
		aj = c
		ak = O
		aD = e
		goto ah
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = f2 + 1
	ai = f3
	aj = c
	ak = O
	aD = e
	goto ah
av:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	O = fZ
	goto e
k:
	if i == 0 {
		goto E
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto E
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto F
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	iM = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[231])))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(iN)+64))
	if fT != 0 {
		goto bR
	}
	iO = m.Env.PyObject_Call(m, f, fS, int32(0))
	a = m.M
	ag = iO
aw:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if ag != 0 {
		goto bS
	}
	ay = e
	az = c
	aA = g
	aB = 0
	aC = 2062
	goto j
bT:
	Fn9445(m, bW)
	a = m.M
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn9445(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	Fn9445(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	Fn9469(m, aT, aV, aU, aW)
	a = m.M
	goto k
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == e8 {
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto J
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fb
	if ac == fb {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto K
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 == 0 {
		goto L
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fg = m.G1
	Fn9467(m, fg+18728, 2063, fg+2593)
	a = m.M
	Fn9468(m, aQ, b+116, b+124, b+120)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if af == 0 {
		a3 = w
		goto M
	}
	iy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iy)+64))
	if fh != 0 {
		goto bU
	}
	iz = m.Env.PyObject_Call(m, f, af, int32(0))
	a = m.M
	o = iz
ay:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	fl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	if o == 0 {
		a3 = w
		goto M
	}
	iG = m.G11
	if o == iG {
		goto aB
	}
	iH = m.G12
	if o == iH {
		goto aB
	}
	iI = m.G5
	if o != iI {
		goto bV
	}
aB:
	iJ = m.G11
	b2 = base.B2i32(o == iJ)
bW:
	fn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	if b2 < 0 {
		a3 = w
		goto M
	}
	if b2 != 0 {
		goto bX
	}
	iL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, iL, w, ad, ae)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = a2
M:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = G
	if a4 == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto O
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	fu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fu {
		goto P
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fv
	if fv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ay = e
	az = c
	aA = N
	aB = a3
	aC = 2062
	goto j
b:
	ac = L
	N = 0
	goto H
Q:
	ig = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[232])))
	I = m.Env.X_PyType_Lookup(m, eq, er)
	a = m.M
	if I == 0 {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+136))
	if et != 0 {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eu + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	ev = es
b1:
	ii = m.G28
	if ev == ii {
		goto b2
	}
	aw = J
	ab = 0
	eA = b + 68
	eB = -2147483648
b3:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	g = Fn9476(m, aw, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if ab == eC {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	if g == eH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aE
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bS = ij
b4:
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	if K == 0 {
		goto b5
	}
	ik = m.G5
	if K != ik {
		goto b6
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eK != 0 {
		bS = eK
		goto b4
	}
	bT = 0
	aU = bT
	aV = bT
	aW = bT
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eN + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aX = m.Env.PyObject_VectorcallMethod(m, in, b+64, int32(-2147483646), int32(0))
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	if aX == eQ {
		goto b9
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aG:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn9445(m, aV)
	a = m.M
	Fn9445(m, aU)
	a = m.M
	Fn9445(m, aW)
	a = m.M
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[231])))
	aY = Fn9518(m, k, ip, bV)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	if aY == 0 {
		ac = bV
		N = g
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
a:
	ay = e
	az = c
	aA = 0
	aB = r
	aC = s
	goto j
bO:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if c9 <= da {
		db = da
		goto bP
	}
	r = c9
	s = 2047
	goto a
bQ:
	hs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[234])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dh == 0 {
		goto ca
	}
	hu = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	n = hu
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto cc
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2050
	goto d
ca:
	hv = m.Env.PyObject_GetAttr(m, d, dg)
	a = m.M
	n = hv
	goto cb
cc:
	hw = m.G11
	if n == hw {
		goto aI
	}
	hx = m.G12
	if n == hx {
		goto aI
	}
	hy = m.G5
	if n != hy {
		goto cd
	}
aI:
	hz = m.G11
	dk = base.B2i32(n == hz)
ce:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto aJ
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if dk == bK {
		goto cf
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hB
	hC = m.G38
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	Y = Fn9476(m, hD, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	aL = 2051
	if Y == dn {
		b4 = bK
		b5 = aL
		goto at
	}
	Z = 0
	Fn9517(m, Y, Z, Z, Z)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < do {
		P = Z
		ah = aL
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dp
	if dp != 0 {
		P = Z
		ah = aL
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	ah = aL
	goto f
cd:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if di <= dj {
		dk = dj
		goto ce
	}
	r = di
	s = 2050
	goto a
cf:
	hE = m.G5
	if y == hE {
		goto cg
	}
	hF = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[236])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hG)+76))
	if dr == 0 {
		goto ch
	}
	hH = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, c, dq, y)
	a = m.M
	ds = hH
ci:
	dt = 0
	if !(dt <= ds) {
		r = dt
		s = 2056
		goto a
	}
cg:
	hJ = m.G5
	if x == hJ {
		goto aK
	}
	hK = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[237])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hL)+76))
	if dv == 0 {
		goto cj
	}
	hM = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, x)
	a = m.M
	dw = hM
ck:
	dx = 0
	if dx <= dw {
		goto aK
	}
	r = dx
	s = 2059
	goto a
ch:
	hI = m.Env.PyObject_SetAttr(m, c, dq, y)
	a = m.M
	ds = hI
	goto ci
aK:
	dy = m.Env.PyObject_Size(m, e)
	a = m.M
	if dy != -1 {
		goto cl
	}
	r = 0
	s = 2061
	goto a
cj:
	hN = m.Env.PyObject_SetAttr(m, c, du, x)
	a = m.M
	dw = hN
	goto ck
cl:
	B = m.Env.PyLong_FromSsize_t(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		f4 = 2061
		goto au
	}
	hO = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[238])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if dA == 0 {
		goto cm
	}
	hQ = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, B)
	a = m.M
	dB = hQ
cn:
	dC = 0
	if dC <= dB {
		goto co
	}
	r = dC
	s = 2061
	goto a
cm:
	hR = m.Env.PyObject_SetAttr(m, c, dz, B)
	a = m.M
	dB = hR
	goto cn
co:
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto aL
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	hS = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[239])))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dG == 0 {
		goto cp
	}
	hU = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	q = hU
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto cr
	}
	f4 = 2062
	goto au
cp:
	hV = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	q = hV
	goto cq
cr:
	hW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[240])))
	C = m.Env.X_PyType_Lookup(m, dH, dI)
	a = m.M
	if C == 0 {
		goto cs
	}
	hX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hX)+136))
	if dJ != 0 {
		goto ct
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		f = C
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dK + 1
	f = C
aM:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	h0 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[232])))
	D = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if D == dM {
		goto cu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cv
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = D
	dS = dP
cx:
	h2 = m.G28
	if dS == h2 {
		goto cy
	}
	av = E
	aa = 0
	dX = b + 68
	dY = -2147483648
cz:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aP = Fn9476(m, av, dX, dY)
	a = m.M
	if aa == dZ {
		goto T
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto aN
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	if aP == d4 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto aO
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto aP
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	bL = h3
cA:
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	if F == 0 {
		goto cB
	}
	h4 = m.G5
	if F != h4 {
		goto cC
	}
cB:
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if d9 != 0 {
		bL = d9
		goto cA
	}
	bM = 0
	G = bM
	i = bM
	j = bM
cD:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ed = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h6
	A = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A == 0 {
		L = d
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ee + 1
cF:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[243])))
	u = m.Env.PyObject_VectorcallMethod(m, h8, b+64, int32(-2147483646), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto aQ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if u == bO {
		L = bO
		goto b
	}
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[240])))
	H = m.Env.X_PyType_Lookup(m, ej, ek)
	a = m.M
	if H == 0 {
		goto cG
	}
	ia = *(*int32)(unsafe.Add(a, uint32(H)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ia)+136))
	if el != 0 {
		goto cH
	}
	em = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < em {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = em + 1
	k = H
	goto Q
aS:
	r = 0
	s = 2062
	goto a
ct:
	dL = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, C, q, dH)
	a = m.M
	if dL != 0 {
		f = dL
		goto aM
	}
	goto aS
cs:
	hY = m.G4
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	m.Env.PyErr_SetObject(m, hZ, dI)
	a = m.M
	goto aS
U:
	bP = 2062
	bQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		r = bQ
		s = bP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		r = bQ
		s = bP
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = bQ
	s = bP
	goto a
cu:
	id = m.G4
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetObject(m, ie, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto U
cv:
	aM = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, D, q, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM == 0 {
		goto U
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = aM
	dS = h1
	goto cx
cy:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dT {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT + 1
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dU {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dU + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto aT
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	av = aO
	aa = aN
	dX = b + 64
	dY = 1
	goto cz
cC:
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ea + 1
cK:
	bN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eb + 1
cL:
	h5 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = bN
	j = h5
	goto cD
cH:
	en = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, H, u, ej)
	a = m.M
	if en != 0 {
		k = en
		goto Q
	}
	L = 0
	goto b
cG:
	ib = m.G4
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetObject(m, ic, ek)
	a = m.M
	L = 0
	goto b
S:
	b1 = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		L = b1
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 != 0 {
		L = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = b1
	goto b
bY:
	iw = m.G4
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetObject(m, ix, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto S
bZ:
	aR = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, I, u, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if aR == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	J = aR
	ev = ih
	goto b1
b2:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ew {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ew + 1
cM:
	ex = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto aU
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	aw = aS
	ab = bR
	eA = b + 64
	eB = 1
	goto b3
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eL + 1
cO:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cP:
	il = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aU = K
	aV = bU
	aW = il
	goto b7
b9:
	eX = m.G1
	Fn9467(m, eX+18728, 2064, eX+2593)
	a = m.M
	Fn9468(m, aT, b+120, b+124, b+116)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	ax = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ax == 0 {
		goto V
	}
	v = Fn9518(m, k, ax, 0)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto aV
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e0 {
		goto aW
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1
	if e1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if v == 0 {
		goto V
	}
	iq = m.G11
	if v == iq {
		goto aX
	}
	ir = m.G12
	if v == ir {
		goto aX
	}
	is = m.G5
	if v != is {
		goto cQ
	}
aX:
	it = m.G11
	bZ = base.B2i32(v == it)
cR:
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e2 {
		goto aY
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e3
	if e3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	if bZ < 0 {
		goto V
	}
	if bZ != 0 {
		goto bT
	}
	iv = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, iv, bW, bX, bY)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
V:
	Fn9469(m, aT, aV, aU, aW)
	a = m.M
	ac = 0
	N = g
	goto H
cQ:
	iu = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bZ = iu
	goto cR
bX:
	if w == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fy
	if ad == fy {
		goto X
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB
	if ae == fB {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto Y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = G
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fF
	if a5 == fF {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		O = N
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		O = N
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL == 0 {
		fZ = N
		f0 = j
		goto av
	}
	O = N
	goto e
bU:
	iA = m.G1
	iB = m.Env.Py_EnterRecursiveCall(m, iA+9520)
	a = m.M
	if iB != 0 {
		goto aZ
	}
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, f, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fi != 0 {
		o = fi
		goto ay
	}
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC != 0 {
		goto aZ
	}
	iD = m.G1
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+36487)
	a = m.M
aZ:
	o = 0
	goto ay
bV:
	iK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	b2 = iK
	goto bW
bR:
	iP = m.G1
	iQ = m.Env.Py_EnterRecursiveCall(m, iP+9520)
	a = m.M
	if iQ != 0 {
		goto a0
	}
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, f, fS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fU != 0 {
		ag = fU
		goto aw
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto a0
	}
	iS = m.G1
	iT = m.G16
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+36487)
	a = m.M
a0:
	ag = 0
	goto aw
bS:
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		O = g
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		O = g
		goto e
	}
	fZ = g
	f0 = ag
	goto av
}
func Fn9842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gF, b, cu, a5, cv, bD, cw, bE, cx, bF, cy, gG, gH, bG, cz int32
	var bH, cA, bI, cB, a6, gI, gJ, gK, gL, gM, cC, cD, bJ, bK, gN, bL int32
	var bM, al, am, gO, gP, gQ, gR, cE, an, cF, bN, C, gS, gT, av, D int32
	var O, gU, gV, e, G, cG, cH, gW, gX, f, H, gY, gZ, j, K, cI int32
	var cJ, g0, bO, g1, aw, cK, cL, g2, g3, g4, cM, L, g5, cN, g6, cO int32
	var g7, g8, B, bP, a7, cP, cQ, cR, g9, ha, cS, ao, cT, bQ, cU, cV int32
	var cW, cX, bR, k, cY, cZ, bS, hb, c0, hc, c1, hd, he, E, c2, c3 int32
	var hf, hg, c, c4, bT, c5, c6, c7, c8, hh, hi, c9, l, da, db, ap int32
	var ax, hj, bU, U, hk, dc, bV, dd, bW, de, hl, V, I, J, hm, df int32
	var hn, dg, ho, hp, n, hq, hr, hs, ht, dh, di, dj, dk, bX, hu, dl int32
	var a8, bY, hv, hw, hx, dm, dn, hy, hz, ay, do, dp, dq, hA, hB, aq int32
	var dr, ds, dt, hC, hD, du, o, dv, dw, dx, hE, dy, hF, dz, hG, hH int32
	var i, dA, a9, dB, dC, hI, hJ, dD, hK, hL, hM, W, dE, hN, hO, dF int32
	var hP, hQ, hR, X, hS, hT, bZ, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, b0, dY, dZ, b1, b2, b3, d0 int32
	var d1, ar, b4, d2, hU, Y, P, hV, d3, hW, hX, hY, hZ, h0, b5, d4 int32
	var b6, d5, h1, d6, b7, d7, h2, h3, b8, d8, p, d9, ea, h4, h5, eb int32
	var Z, ec, ed, h6, h7, d, ee, az, ef, eg, eh, h8, h9, aA, aB, ei int32
	var ej, b9, ca, ek, el, aa, ba, bb, aC, ia, Q, em, en, cb, cc, ib int32
	var eo, ic, ep, id, ie, as, eq, er, cd, ig, ih, bc, es, et, eu, ev int32
	var bd, ii, ij, R, ik, ew, il, ex, im, in, F, ey, ez, eA, io, ip int32
	var eB, at, eC, ce, eD, eE, eF, cf, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var iq, eO, eP, eQ, cg, ir, be, ab, bf, bg, ac, is, it, iu, iv, eR int32
	var eS, eT, iw, aD, eU, ix, iy, iz, ch, ad, iA, aE, eV, iB, iC, iD int32
	var ci, ae, iE, iF, eW, iG, iH, eX, eY, eZ, e0, e1, aF, e2, e3, e4 int32
	var e5, e6, e7, S, cj, e8, e9, iI, bh, fa, bi, bj, fb, ck, cl, cm int32
	var aG, aH, aI, aJ, aK, fc, aL, fd, aM, aN, bk, fe, ff, fg, fh, fi int32
	var fj, fk, N, cn, iJ, fl, fm, co, fn, aO, fo, cp, fp, fq, aP, aQ int32
	var fr, fs, ft, bl, fu, fv, fw, fx, fy, fz, au, bm, bn, iK, iL, bo int32
	var fA, fB, fC, fD, fE, fF, bp, fG, fH, fI, cq, af, ag, ah, ai, aj int32
	var ak, fJ, bq, fK, fL, fM, fN, aR, fO, fP, T, cr, cs, br, fQ, fR int32
	var fS, fT, fU, fV, bs, g, q, r, s, t, u, h, v, w, x, y int32
	var z, A, bt, fW, fX, fY, fZ, f0, f1, bu, f2, f3, bv, f4, f5, f6 int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, bw int32
	var gs, gt, bx, gu, gv, by, gw, gx, a3, bz, iM, iN, iO, bA, gy, gz int32
	var bB, gA, gB, bC, gC, gD, gE, a4 int32
	var iP, iQ int64
	_, _, _ = gK, iL, iO
	ct = 0
	gF = m.G0
	b = gF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	if l3 == ct {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto c
	}
	if a5 == 0 {
		goto ae
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aU
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 53580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 18628
	gI = m.G13
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a6+88888, b)
	a = m.M
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gA {
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gB
	if gB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == 0 {
		goto m
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gC {
		goto m
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gD
	if gD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
m:
	gE = m.G1
	Fn9467(m, gE+53562, 2328, gE+2593)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 128
	return a4
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bA == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gy {
		goto d
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gz
	if gz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 53580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz + 18628
	iM = m.G13
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bz+88888, b+32)
	a = m.M
	goto c
aX:
	a3 = am + 2
	goto b
aY:
	a3 = am + 3
	goto b
aZ:
	a3 = l2 + bK
	goto b
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[246])))
	av = Fn9463(m, gT, C, C, C, C)
	a = m.M
	if av != 0 {
		goto a0
	}
	D = 0
	g = D
	q = C
	r = D
	s = D
	t = D
	u = D
	h = D
	v = 2335
	w = D
	x = D
	y = D
	z = D
	A = D
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	f6 = m.G1
	Fn9467(m, f6+53562, v, f6+2593)
	a = m.M
	aS = 0
	aT = q
	aU = r
	aV = s
	aW = t
	aX = u
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
a1:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aV == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if aU == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if a1 == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
x:
	if a0 == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	if aT == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gn {
		goto A
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gp
	if gp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto B
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto C
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto C
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		a4 = aS
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gw {
		a4 = aS
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gx
	if gx != 0 {
		a4 = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = aS
	goto e
ah:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bM = l2
		goto a2
	}
	bJ = b + 64 + l2<<2
	bK = 0
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gN == 0 {
		goto aZ
	}
	bL = bK + 1
	if cD^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto a3
	}
	bM = l2 + bL
a2:
	if uint32(l2) < 3 {
		goto f
	}
	al = b + 64 + bM<<2
	am = bM
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(al)))
	if gO == 0 {
		a3 = am
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gP != 0 {
		goto a5
	}
	a3 = am + 1
	goto b
aU:
	gL = m.G1
	gM = Fn9620(m, l3, cv, b+80, b+64, l2, a5, gL+53580)
	a = m.M
	if gM < 0 {
		goto c
	}
	goto ah
ae:
	if l2 != 3 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	goto f
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	gG = m.G1
	gH = Fn9620(m, l3, cv, b+80, b+64, l2, a5, gG+53580)
	a = m.M
	if gH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto ah
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	goto af
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	goto ag
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if gQ == 0 {
		goto aX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if gR == 0 {
		goto aY
	}
	cE = am + 4
	if cE != 3 {
		al = al + 16
		am = cE
		goto a4
	}
	goto f
a0:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[247])))
	e = Fn9463(m, gV, O, O, O, O)
	a = m.M
	if e == 0 {
		G = 0
		g = G
		q = O
		r = G
		s = G
		t = G
		u = av
		h = G
		v = 2336
		w = G
		x = G
		y = G
		z = G
		A = G
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[248])))
	f = m.Env.PyNumber_Add(m, cF, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		H = 0
		g = H
		q = O
		r = H
		s = H
		t = H
		u = e
		h = H
		v = 2338
		w = H
		x = H
		y = H
		z = H
		A = H
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[249])))
	j = m.Env.PyNumber_Add(m, cF, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j == 0 {
		K = 0
		g = K
		q = O
		r = K
		s = f
		t = K
		u = e
		h = K
		v = 2339
		w = K
		x = K
		y = K
		z = K
		A = K
		goto a
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	cJ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[224])))
	bO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[250])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bO, g1)
	a = m.M
	if aw == cI {
		goto bc
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		L = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	L = aw
aj:
	g5 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[251])))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cO == 0 {
		goto bd
	}
	g7 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, L, cN)
	a = m.M
	B = g7
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	bP = 2340
	if B != 0 {
		goto bf
	}
	a7 = 0
	fQ = L
	fR = a7
	fS = a7
	fT = bP
	fU = a7
	fV = a7
bg:
	bs = 0
	g = fQ
	q = fR
	r = bs
	s = f
	t = j
	u = e
	h = fS
	v = fT
	w = fU
	x = fV
	y = bs
	z = bs
	A = bs
	goto a
E:
	br = 0
	fQ = br
	fR = cr
	fS = br
	fT = cs
	fU = br
	fV = br
	goto bg
ak:
	cr = 0
	cs = 2340
	goto E
bc:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bh
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cL, g3)
	a = m.M
	if g4 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cM = Fn9486(m, bO)
	a = m.M
	if cM == 0 {
		goto ak
	}
	L = cM
	goto aj
bd:
	g8 = m.Env.PyObject_GetAttr(m, L, cN)
	a = m.M
	B = g8
	goto be
bf:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto al
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cS = 0
	ao = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483646), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto F
	}
	bQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		cV = bQ
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU
bj:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	if ao == cX {
		cr = cS
		cs = bP
		goto E
	}
	bR = 0
	k = Fn9657(m, ao, 1, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == bR {
		cr = bR
		cs = bP
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		goto am
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[253])))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c1 == bS {
		goto bk
	}
	hd = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, e, c0)
	a = m.M
	E = hd
bl:
	if E == 0 {
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c2 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	c3 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c4 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
G:
	if c == 0 {
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c9 = 0
	l = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if l != 0 {
		goto bp
	}
	ap = 0
	g = ap
	q = c9
	r = c
	s = f
	t = j
	u = e
	h = ap
	v = 2343
	w = ap
	x = ap
	y = ap
	z = ap
	A = k
	goto a
bk:
	he = m.Env.PyObject_GetAttr(m, e, c0)
	a = m.M
	E = he
	goto bl
an:
	T = 0
	g = T
	q = T
	r = T
	s = f
	t = j
	u = e
	h = T
	v = 2342
	w = T
	x = T
	y = T
	z = T
	A = k
	goto a
bn:
	bT = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c6 = bT
br:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto G
bq:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5
	goto br
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bU = hj
bs:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bt
	}
	hk = m.G5
	if U != hk {
		goto bu
	}
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dc != 0 {
		bU = dc
		goto bs
	}
	bV = 0
	V = bV
	I = bV
	J = bV
bv:
	hm = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[257])))
	hn = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dg == 0 {
		goto bw
	}
	ho = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, bN, df)
	a = m.M
	n = ho
bx:
	if n != 0 {
		goto by
	}
	d1 = 2345
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = d1
g:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	hU = m.G15
	if d2 == b4 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	if Y == P {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if d3&67108864 == 0 {
		goto bA
	}
	hW = Fn9487(m, Y, P)
	a = m.M
	b8 = hW
ap:
	if b8 == 0 {
		goto h
	}
H:
	d8 = m.G1
	Fn9467(m, d8+53562, ar, d8+2593)
	a = m.M
	Fn9468(m, ax, b+120, b+124, b+116)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
bB:
	ea = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[259])))
	eb = 0
	Z = Fn9463(m, h5, b+80, 1, eb, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	ec = 2351
	if Z != 0 {
		goto bC
	}
	ed = 0
	ck = ed
	cl = ec
	cm = ed
aq:
	aG = 0
	aH = ck
	aI = cl
	aJ = cm
i:
	aK = aG
	fc = aH
	aL = 0
	fd = aI
	aM = aJ
bD:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if aL == bk {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto K
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	N = *(*int32)(unsafe.Add(a, uint32(fk)))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(fk))) = cn
	if N == cn {
		goto bE
	}
	iJ = m.G5
	if N != iJ {
		goto bF
	}
bE:
	if N == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	fp = 0
	fq = cn
	aP = fp
	aQ = fp
bG:
	Fn9468(m, aN, b+112, b+108, b+104)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fr {
		goto ar
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fs
	if fs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fq
	if bl == 0 {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	if aQ == 0 {
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fw {
		goto N
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx
	if fx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if aP == 0 {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if iK == au {
		goto as
	}
	iL = m.Env.PyException_SetTraceback(m, bn, au)
	a = m.M
as:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bn
	if bo == 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fA {
		goto P
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fB
	if fB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	if bm == 0 {
		goto Q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Q:
	if au == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fE {
		goto R
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fF
	if fF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	fG = fc
	fH = fd
	fI = bp
bH:
	cq = 0
	af = cq
	ag = fG
	ah = cq
	ai = fH
	aj = fI
	ak = cq
S:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V
	if bq == 0 {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
T:
	if I == 0 {
		goto U
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aR = 0
	if J == aR {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = af
	q = ag
	r = c
	s = f
	t = j
	u = e
	h = ah
	v = ai
	w = aR
	x = aj
	y = ak
	z = l
	A = k
	goto a
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bI:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = de + 1
bJ:
	hl = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	V = U
	I = bW
	J = hl
	goto bv
bw:
	hp = m.Env.PyObject_GetAttr(m, bN, df)
	a = m.M
	n = hp
	goto bx
h:
	fG = b4
	fH = ar
	fI = 0
	goto bH
at:
	aG = cd
	aH = d
	aI = fb
	aJ = 0
	goto i
au:
	is = m.G11
	if an == is {
		goto av
	}
	it = m.G12
	if an == it {
		goto av
	}
	iu = m.G5
	if an != iu {
		goto bK
	}
av:
	iv = m.G11
	eT = base.B2i32(an == iv)
bL:
	if eT != 0 {
		goto bM
	}
	S = ac
V:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	if cj != 0 {
		goto bN
	}
	e8 = 0
	g = e8
	q = be
	r = c
	s = f
	t = j
	u = e
	h = e8
	v = 2366
	w = ab
	x = bf
	y = bg
	z = l
	A = S
	goto a
by:
	hq = m.G11
	if n == hq {
		goto aw
	}
	hr = m.G12
	if n == hr {
		goto aw
	}
	hs = m.G5
	if n != hs {
		goto bO
	}
aw:
	ht = m.G11
	di = base.B2i32(n == ht)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto ax
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if di == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hu
	dl = b + 84
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[261])))
	bY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[262])))
	if bY != hv {
		goto bQ
	}
	dm = 24
bR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8+dm)))
	if dn == 0 {
		goto az
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, dl, -2147483646, 0)
	a = m.M
	ay = hy
bS:
	if ay != 0 {
		goto bT
	}
	d1 = 2346
	goto bz
W:
	d0 = 0
	af = d0
	ag = b1
	ah = d0
	ai = b2
	aj = b3
	ak = aq
	goto S
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b0 = 2345
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		ar = b0
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		ar = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ar = b0
	goto g
bO:
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dh < 0 {
		goto bU
	}
	di = dh
	goto bP
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = 2347
	goto g
az:
	hz = m.Env.PyObject_VectorcallDict(m, a8, dl, int32(-2147483646), int32(0))
	a = m.M
	ay = hz
	goto bS
bQ:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+85)))
	if hw&8 == 0 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	dm = hx
	goto bR
bT:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
bW:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	du = 0
	o = m.Env.PyObject_VectorcallMethod(m, hD, b+80, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if o == 0 {
		b1 = du
		b2 = 2359
		b3 = 0
		goto W
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	hE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[265])))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dz == dx {
		goto bY
	}
	hG = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, e, dy)
	a = m.M
	i = hG
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dA = 2360
	a9 = 0
	if i == a9 {
		b1 = a9
		b2 = dA
		b3 = o
		goto W
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hI = m.G9
	hJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[266])))
	if dC == hI {
		goto b1
	}
	hK = m.G22
	if dC != hK {
		goto b2
	}
b1:
	hL = Fn9792(m, o, dD)
	a = m.M
	W = hL
b3:
	if W != 0 {
		goto b4
	}
	af = 0
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
bY:
	hH = m.Env.PyObject_GetAttr(m, e, dy)
	a = m.M
	i = hH
	goto bZ
b2:
	hM = m.Env.PyObject_GetItem(m, o, dD)
	a = m.M
	W = hM
	goto b3
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hN = m.G9
	hO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[267])))
	if dE == hN {
		goto b5
	}
	hP = m.G22
	if dE != hP {
		goto b6
	}
b5:
	hQ = Fn9792(m, o, dF)
	a = m.M
	X = hQ
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if X != 0 {
		goto b8
	}
	af = W
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
b6:
	hR = m.Env.PyObject_GetItem(m, o, dF)
	a = m.M
	X = hR
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bZ = m.Env.PyObject_VectorcallMethod(m, hT, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aG
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	if bZ == dP {
		b1 = dM
		b2 = dA
		b3 = o
		goto W
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	if I == dQ {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dV = 0
	if J == dV {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	be = dV
	ab = bZ
	bf = o
	bg = aq
	ac = k
	goto au
bA:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if -1 < hY {
		goto j
	}
	if -1 < d3 {
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hZ&1073741824 == 0 {
		goto j
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if h0&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if b5 == 0 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if d4 < 1 {
		goto h
	}
	b6 = b5 + 16
	d5 = d4
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if h1 == P {
		goto H
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto h
	}
	b6 = b6 + 4
	d5 = d6
	goto ca
j:
	h3 = m.Env.PyErr_GivenExceptionMatches(m, Y, P)
	a = m.M
	b8 = h3
	goto ap
b9:
	b7 = Y
cb:
	if b7 == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if d7 != P {
		b7 = d7
		goto cb
	}
	goto H
cc:
	h2 = m.G18
	b8 = base.B2i32(P == h2)
	goto ap
bC:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[258])))
	d = Fn9470(m, Z, h7)
	a = m.M
	if d == 0 {
		ee = 0
		aG = Z
		aH = ee
		aI = ec
		aJ = ee
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	if az == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G28
	if h8 == h9 {
		goto ce
	}
	aa = d
	ba = -2147483645
	bb = b + 80 | 4
	aC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	ia = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ia
	Q = Fn9476(m, aa, bb, ba)
	a = m.M
	Fn9445(m, aC)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	cb = 2352
	cc = 0
	if Q == cc {
		ck = d
		cl = cb
		cm = cc
		goto aq
	}
	ib = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[269])))
	ic = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if ep == 0 {
		goto cf
	}
	id = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Q, eo)
	a = m.M
	as = id
cg:
	if as != 0 {
		goto ch
	}
	aK = 0
	fc = d
	aL = Q
	fd = cb
	aM = cc
	goto bD
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei + 1
ci:
	ej = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ej {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej + 1
cj:
	b9 = 4
	ca = b + 80
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = aA
	ba = b9
	bb = ca
	aC = aB
	goto ab
cf:
	ie = m.Env.PyObject_GetAttr(m, Q, eo)
	a = m.M
	as = ie
	goto cg
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bc = Fn9476(m, ih, b+84, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	if bc == 0 {
		fb = cb
		goto at
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aL:
	bd = 2354
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[250])))
	R = Fn9465(m, ij)
	a = m.M
	if R == 0 {
		fb = bd
		goto at
	}
	ik = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[251])))
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ex == 0 {
		goto ck
	}
	im = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, R, ew)
	a = m.M
	F = im
cl:
	if F == 0 {
		aG = cd
		aH = d
		aI = bd
		aJ = R
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eA + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	eB = 0
	at = m.Env.PyObject_VectorcallMethod(m, ip, b+80, int32(-2147483646), eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ac
	}
	ce = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		eE = ce
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD
cn:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if at == 0 {
		ck = d
		cl = bd
		cm = eB
		goto aq
	}
	cf = 0
	eG = Fn9657(m, at, 1, cf)
	a = m.M
	if eG == cf {
		aG = at
		aH = d
		aI = bd
		aJ = cf
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eL + 1
co:
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9445(m, iq)
	a = m.M
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ir = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9445(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	Fn9469(m, ax, I, V, J)
	a = m.M
	be = d
	ab = l
	bf = eO
	bg = cg
	ac = eG
	goto au
ck:
	in = m.Env.PyObject_GetAttr(m, R, ew)
	a = m.M
	F = in
	goto cl
k:
	g = 0
	q = be
	r = c
	s = f
	t = j
	u = e
	h = bi
	v = bj
	w = ab
	x = bf
	y = bg
	z = l
	A = ac
	goto a
bK:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bL
	}
	bi = eR
	bj = 2363
	goto k
ad:
	bi = 0
	bj = 2364
	goto k
bM:
	iw = m.G1
	aD = m.Env.PyObject_Str(m, an)
	a = m.M
	if aD == 0 {
		eU = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
		bi = eU
		bj = 2364
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[270])))
	iy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iz = m.G10
	if iy != iz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	ad = aD
cq:
	iA = m.G1
	aE = m.Env.PyObject_Str(m, ac)
	a = m.M
	if aE != 0 {
		goto cr
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	bi = eV
	bj = 2364
	goto k
cp:
	ch = Fn9702(m, aD, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch == 0 {
		goto ad
	}
	ad = ch
	goto cq
cr:
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[270])))
	iC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iD = m.G10
	if iC != iD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	ae = aE
ct:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eY = 25
	eZ = 31
	e0 = 2
	e1 = 7
	aF = Fn9703(m, b+80, 3, iG+iH+1, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(e0)%32))&e1|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(e0)%32))&e1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if aF == 0 {
		goto ad
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		S = aF
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		S = aF
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aF
	goto V
cs:
	ci = Fn9702(m, aE, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	if ci == 0 {
		goto ad
	}
	ae = ci
	goto ct
bN:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		bh = cj
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = iI
cu:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = S
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aS = bh
	aT = be
	aU = c
	aV = f
	aW = j
	aX = e
	aY = ab
	aZ = bf
	a0 = bg
	a1 = l
	a2 = S
	goto a1
bF:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cw:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aO != 0 {
		goto cx
	}
	cp = 0
aT:
	fq = N
	aP = cp
	aQ = co
	goto bG
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fo {
		cp = aO
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo + 1
	cp = aO
	goto aT
}
