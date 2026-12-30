//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p46"
	"unsafe"
)

func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, hi, b, hj, bH, bI, cN, hk, cO, hl, ah, bJ, cP, bK, cQ, ai int32
	var hm, cR, cS, hn, ho, hp, cT, cU, bL, cV, bM, a2, aA, cW, k, cX int32
	var hq, bN, hr, aB, cY, cZ, hs, ht, hu, c0, bO, A, hv, hw, a3, a4 int32
	var c1, c2, c3, c4, aj, aC, c5, c6, j, c7, c8, a5, c9, da, db, B int32
	var dc, hx, hy, dd, de, aD, df, hz, dg, bP, dh, di, aE, hA, hB, hC int32
	var hD, bQ, dj, dk, hE, hF, hG, aF, dl, bR, dm, bS, dn, do, aG, aH int32
	var dp, l, dq, dr, bT, hH, bU, ak, aI, ds, dt, du, bV, hI, dv, dw int32
	var hJ, hK, hL, aJ, hM, hN, dx, dy, dz, dA, dB, dC, dD, dE, dF, d int32
	var c, aK, a6, hO, dG, hP, dH, hQ, hR, q, hS, hT, hU, hV, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, hW, bW, hX, aL, dQ, dR, hY, hZ, h0, dS int32
	var bX, dT, h1, dU, h2, dV, h3, h4, N, dW, dX, h5, dY, dZ, h6, bY int32
	var h7, aM, d0, d1, h8, h9, ia, d2, bZ, d3, ib, d4, ic, d5, id, ie int32
	var O, d6, d7, ig, d8, d9, ih, b0, ii, aN, ea, eb, ij, ik, il, ec int32
	var b1, ed, im, ee, in, ef, io, ip, r, iq, ir, is, it, eg, eh, ei int32
	var ej, ek, a7, iu, iv, C, b2, iw, el, ix, em, iy, iz, P, iA, iB int32
	var iC, iD, al, am, en, eo, b3, b4, ep, eq, Q, aO, a8, a9, aP, er int32
	var es, et, eu, ev, ew, ex, b5, iE, b6, ey, iF, iG, iH, ez, iI, eA int32
	var iJ, iK, D, eB, eC, eD, iL, ba, iM, bb, iN, iO, R, b7, n, eE int32
	var eF, an, iP, iQ, b8, eG, eH, eI, iR, iS, b9, bc, eJ, iT, iU, E int32
	var iV, iW, bd, be, eK, eL, eM, eN, eO, aQ, ca, eP, iX, iY, eQ, eR int32
	var eS, eT, eU, o, cb, eV, aR, iZ, i0, i1, i2, eW, aS, i3, i4, eX int32
	var bf, i5, i6, i7, eY, i8, i9, F, eZ, e0, e1, e2, cc, ja, jb, G int32
	var cd, jc, e3, jd, e4, je, jf, S, jg, jh, ji, jj, ao, ap, e5, e6 int32
	var ce, cf, e7, e8, T, aT, bg, bh, cg, e9, fa, fb, fc, fd, fe, jk int32
	var jl, jm, ff, H, fg, fh, ch, jn, jo, s, fi, jp, jq, bi, ci, fj int32
	var fk, fl, fm, fn, aU, cj, fo, jr, js, bj, fp, fq, ck, cl, fr, fs int32
	var cm, ft, fu, cn, fv, fw, fx, p, bk, co, jt, aq, ju, jv, jw, jx int32
	var cp, cq, jy, t, fy, fz, jz, jA, aV, fA, fB, jB, jC, cr, cs, fC int32
	var fD, fE, fF, fG, aW, ct, fH, bl, fI, fJ, fK, fL, bm, bn, jD, jE int32
	var jF, fM, fN, fO, jG, jH, jI, cu, fP, fQ, cv, fR, fS, cw, fT, fU int32
	var cx, fV, fW, cy, fX, fY, cz, fZ, f0, f1, f2, f3, f4, f5, aX, aY int32
	var aZ, jJ, jK, jL, jM, jN, jO, f6, f7, f8, U, jP, f9, jQ, ga, jR int32
	var jS, V, gb, jT, jU, jV, jW, ar, as, gc, gd, cA, cB, ge, gf, I int32
	var W, bo, bp, jX, jY, cC, gg, gh, gi, gj, gk, gl, gm, X, jZ, gn int32
	var j0, gp, j1, j2, Y, gq, j3, j4, j5, j6, at, au, gr, gs, cD, cE int32
	var gt, gu, J, Z, bq, br, j7, j8, cF, gv, gw, gx, gy, gz, gA, gB int32
	var aa, j9, gC, ka, gD, kb, kc, ab, gE, cG, gF, kd, ke, kf, kg, av int32
	var aw, gG, gH, cH, cI, gI, gJ, K, ac, bs, bt, cJ, gK, gL, gM, gN int32
	var gO, gP, gQ, bu, gR, ad, gS, u, v, cK, e, f, g, h, i, gT int32
	var bv, bw, bx, by, bz, bA, gU, gV, ax, ay, L, az, a0, bB, gW, gX int32
	var bC, gY, gZ, bD, g0, g1, bE, g2, g3, bF, g4, g5, g6, g7, g8, cL int32
	var w, x, y, z, g9, ha, ae, af, ag, hb, hc, hd, he, bG, hf, hg int32
	var hh, a1 int32
	var kh int64
	_, _, _, _ = hp, hD, hG, hL
	cM = 0
	hi = m.G0
	b = hi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cM
	hj = m.G1
	kh = *(*int64)(unsafe.Add(a, uint32(hj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kh
	if l3 == cM {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH <= -1 {
		goto e
	}
	if bH == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 34960
	hm = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	if -1 < l2 {
		goto aO
	}
	cR = ai + 5029
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	if -1 < l2 {
		goto aQ
	}
	cS = ai + 18628
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	hn = m.G13
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, ai+88888, b)
	a = m.M
e:
	hh = m.G1
	Fn2755(m, hh+34918, 1047, hh+1948)
	a = m.M
	a1 = 0
g:
	m.G0 = b + 144
	return a1
J:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	cX = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	bN = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	hr = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bN, hr)
	a = m.M
	if aB == k {
		goto aS
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	A = aB
aU:
	hv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hw = m.G28
	if hv == hw {
		goto aV
	}
	aj = 0
	aC = A
	c5 = b + 84
	c6 = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	j = Fn2741(m, aC, c5, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if aj == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	B = 1048
	if j == db {
		u = a5
		v = B
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G21
	if dc == hx {
		goto aX
	}
	hy = m.G20
	if dc != hy {
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dd != 2 {
		aE = dd
		goto L
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		dg = de
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = df + 1
	hz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dg = hz
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dh <= 1073741823 {
		bS = bP
		dn = aD
		do = dh
		goto M
	}
	aG = bP
	aH = aD
N:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if dp <= 1073741823 {
		goto a0
	}
	d = aG
	c = aH
	aK = b + 140
h:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	hO = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dH == a6 {
		goto a1
	}
	hQ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	q = hQ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	if q != 0 {
		goto a3
	}
	ad = 1051
c:
	gS = 0
	ax = d
	ay = c
	L = gS
	az = gS
	a0 = ad
i:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == 0 {
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gW {
		goto m
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gX
	if gX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
m:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bC == 0 {
		goto n
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gY {
		goto n
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gZ
	if gZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD == 0 {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g0 {
		goto o
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g1
	if g1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE == 0 {
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g2 {
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g3
	if g3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF == 0 {
		goto q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g6 {
		goto r
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g7
	if g7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	g8 = m.G1
	Fn2755(m, g8+34918, a0, g8+1948)
	a = m.M
	cL = 0
	if ay == cL {
		ae = ax
		af = cL
		ag = az
		goto s
	}
	w = ax
	x = ay
	y = cL
	z = az
d:
	g9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g9 {
		ae = w
		af = y
		ag = z
		goto s
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ha
	if ha != 0 {
		ae = w
		af = y
		ag = z
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = w
	af = y
	ag = z
s:
	if ae == 0 {
		goto t
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hb {
		goto t
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hc
	if hc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if ag == 0 {
		goto u
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG == 0 {
		a1 = af
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hf {
		a1 = af
		goto g
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hg
	if hg != 0 {
		a1 = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	a1 = af
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	cW = aA
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
	aA = a2
	goto j
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= cV {
		aA = bL
		goto j
	}
	bM = cV
	a2 = bL
	goto v
a5:
	if ah == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
H:
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto a4
	default:
		goto aN
	}
I:
	hk = m.G1
	cO = 0
	hl = Fn2840(m, l3, l1+l2<<2, b+80, b+76, l2, bH, hk+34960, cO)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hl < cO {
		goto a5
	}
	if ah != 0 {
		cW = ah
		goto J
	}
	bJ = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cP < 1073741824 {
		bM = cP
		a2 = bJ
		goto v
	}
	aA = bJ
	goto j
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	goto I
a6:
	bK = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if cQ < 1073741824 {
		bM = cQ
		a2 = bK
		goto v
	}
	aA = bK
	goto j
aO:
	cR = ai + 4318
	goto aP
aQ:
	cS = ai + 89434
	goto aR
O:
	gU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gU {
		ax = bv
		ay = bw
		L = by
		az = bz
		a0 = bA
		goto i
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gV
	if gV != 0 {
		ax = bv
		ay = bw
		L = by
		az = bz
		a0 = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ax = bv
	ay = bw
	L = by
	az = bz
	a0 = bA
	goto i
a:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gT == 0 {
		ax = e
		ay = f
		L = g
		az = h
		a0 = i
		goto i
	}
	bv = e
	bw = f
	bx = gT
	by = g
	bz = h
	bA = i
	goto O
b:
	cK = 0
	e = cK
	f = cK
	g = u
	h = cK
	i = v
	goto a
aS:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto P
	}
	hs = m.G15
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cZ, ht)
	a = m.M
	if hu != 0 {
		goto a8
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	u = c0
	v = 1048
	goto b
P:
	bO = Fn2758(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	if bO != 0 {
		A = bO
		goto aU
	}
	u = 0
	v = 1048
	goto b
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aV:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1 + 1
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c2 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	aj = a3
	aC = a4
	c5 = b + 80
	c6 = 2
	goto aW
R:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	d = dC
	c = dD
	aK = dF
	goto h
a0:
	dA = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	dB = b + 140
	if dA != 0 {
		d = aG
		c = aH
		aK = dB
		goto h
	}
	dC = aG
	dD = aH
	dE = j
	dF = dB
	goto R
aY:
	l = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	if l == 0 {
		u = a5
		v = B
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	hH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	ak = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	if ak == bT {
		ds = bT
		goto bb
	}
	aI = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if aI != 0 {
		goto bc
	}
	ds = 1
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	hI = Fn2867(m)
	a = m.M
	if hI != 0 {
		u = bV
		v = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if ak != 0 {
		goto bd
	}
	dw = 18628
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	hJ = m.G38
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, dv+37992, b+64)
	a = m.M
	u = bV
	v = B
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(bS))) = do + 1
	aG = bS
	aH = dn
	goto N
bf:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	dl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl + 1
bg:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= dm {
		aG = bR
		aH = aF
		goto N
	}
	bS = bR
	dn = aF
	do = dm
	goto M
L:
	if aE < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hA = m.G1
	hB = m.G38
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+88972, b+32)
	a = m.M
	u = a5
	v = B
	goto b
aX:
	di = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if di == 2 {
		goto bf
	}
	aE = di
	goto L
bh:
	bQ = 0
	if aE < bQ {
		u = bQ
		v = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	dj = m.G1
	if aE == 1 {
		goto bi
	}
	dk = 18628
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj + dk
	hE = m.G38
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dj+37992, b+48)
	a = m.M
	u = bQ
	v = B
	goto b
bi:
	dk = 89434
	goto bj
bc:
	aJ = 0
	hM = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hN = Fn2862(m, hM, 2)
	a = m.M
	if hN < aJ {
		e = aJ
		f = aJ
		g = aJ
		h = aJ
		i = B
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if dx <= 1073741823 {
		goto bk
	}
	d = aI
	c = ak
	aK = b + 128
	goto h
bd:
	dw = 89434
	goto be
bk:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	dz = b + 128
	if dy == 0 {
		dC = aI
		dD = ak
		dE = l
		dF = dz
		goto R
	}
	d = aI
	c = ak
	aK = dz
	goto h
a1:
	hR = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	q = hR
	goto a2
a3:
	hS = m.G11
	if q == hS {
		goto U
	}
	hT = m.G12
	if q == hT {
		goto U
	}
	hU = m.G5
	if q != hU {
		goto bl
	}
U:
	hV = m.G11
	dK = base.B2i32(q == hV)
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dN
	if dK == dN {
		goto bn
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	dP = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	bW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[3])))
	hX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bW, hX)
	a = m.M
	if aL == dO {
		goto bo
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	aa = aL
bq:
	j9 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[3])))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if gD == 0 {
		goto br
	}
	kb = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	ab = kb
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	gE = 1052
	if ab != 0 {
		goto bt
	}
	cG = gE
W:
	gF = 0
	e = d
	f = c
	g = gF
	h = gF
	i = cG
	goto a
bl:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bm
	}
	e = d
	f = c
	g = dI
	h = 0
	i = 1051
	goto a
k:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gR
	w = d
	x = c
	y = bu
	z = gR
	goto d
bt:
	kd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ke = m.G28
	if kd == ke {
		goto bu
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	K = kg
	ac = kf
	bs = b + 84
	bt = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	cJ = Fn2741(m, ac, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	if K == 0 {
		goto x
	}
	gK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gK {
		goto x
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gL
	if gL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gM {
		goto X
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gN
	if gN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gP
	if gP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gQ
	if cJ != 0 {
		bu = cJ
		goto k
	}
	e = d
	f = c
	g = gQ
	h = 0
	i = gE
	goto a
bn:
	h1 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[4])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dV == 0 {
		goto bv
	}
	h3 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	N = h3
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	if N != 0 {
		goto bx
	}
	ad = 1054
	goto c
bo:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto Z
	}
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dR, hZ)
	a = m.M
	if h0 != 0 {
		goto by
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = dS
bz:
	e = d
	f = c
	g = dT
	h = 0
	i = 1052
	goto a
Z:
	bX = Fn2758(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	if bX != 0 {
		aa = bX
		goto bq
	}
	dT = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bv:
	h4 = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	N = h4
	goto bw
bx:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h5 = m.G5
	if N == h5 {
		goto bA
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bY, h7)
	a = m.M
	if aM == dY {
		goto bB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d0 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	X = aM
bD:
	jZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[4])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if gp == 0 {
		goto bE
	}
	j1 = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	Y = j1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	gq = 1055
	if Y == 0 {
		cG = gq
		goto W
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j4 = m.G28
	if j3 == j4 {
		goto bG
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	J = j6
	Z = j5
	bq = b + 84
	br = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j8
	cF = Fn2741(m, Z, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if J == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gx {
		goto ab
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gy
	if gy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gA
	if gA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB
	if cF != 0 {
		bu = cF
		goto k
	}
	e = d
	f = c
	g = gB
	h = 0
	i = gq
	goto a
bA:
	ib = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[5])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if d5 == 0 {
		goto bH
	}
	id = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	O = id
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	if O != 0 {
		goto bJ
	}
	ad = 1057
	goto c
bB:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ad
	}
	h8 = m.G15
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, d1, h9)
	a = m.M
	if ia != 0 {
		goto bK
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	d3 = d2
bL:
	e = d
	f = c
	g = d3
	h = 0
	i = 1055
	goto a
ad:
	bZ = Fn2758(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	if bZ != 0 {
		X = bZ
		goto bD
	}
	d3 = 0
	goto bL
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bH:
	ie = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	O = ie
	goto bI
bJ:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ig = m.G5
	if O == ig {
		goto bM
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d8
	d9 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	ii = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ih, b0, ii)
	a = m.M
	if aN == d8 {
		goto bN
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	U = aN
bP:
	jP = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[5])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if ga == 0 {
		goto bQ
	}
	jR = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	V = jR
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	gb = 1058
	if V == 0 {
		cG = gb
		goto W
	}
	jT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jU = m.G28
	if jT == jU {
		goto bS
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	I = jW
	W = jV
	bo = b + 84
	bp = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jY
	cC = Fn2741(m, W, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	if I == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gi {
		goto af
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gj
	if gj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gm
	if cC != 0 {
		bu = cC
		goto k
	}
	e = d
	f = c
	g = gm
	h = 0
	i = gb
	goto a
bM:
	im = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[6])))
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if ef == 0 {
		goto bT
	}
	io = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	r = io
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	if r != 0 {
		goto bV
	}
	ad = 1060
	goto c
bN:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto ah
	}
	ij = m.G15
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, eb, ik)
	a = m.M
	if il != 0 {
		goto bW
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = ec
bX:
	e = d
	f = c
	g = ed
	h = 0
	i = 1058
	goto a
ah:
	b1 = Fn2758(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	if b1 != 0 {
		U = b1
		goto bP
	}
	ed = 0
	goto bX
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bT:
	ip = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	r = ip
	goto bU
bV:
	iq = m.G11
	if r == iq {
		goto ai
	}
	ir = m.G12
	if r == ir {
		goto ai
	}
	is = m.G5
	if r != is {
		goto bY
	}
ai:
	it = m.G11
	ei = base.B2i32(r == it)
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	if ei == a7 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[12])))
	C = Fn2740(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	b2 = 1061
	if C != 0 {
		goto b1
	}
	e = d
	f = c
	g = a7
	h = 0
	i = b2
	goto a
bY:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eg <= eh {
		ei = eh
		goto bZ
	}
	e = d
	f = c
	g = eg
	h = 0
	i = 1060
	goto a
b0:
	iH = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[7])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eA == 0 {
		goto b2
	}
	iJ = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	D = iJ
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto b4
	}
	ad = 1065
	goto c
b1:
	iw = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[6])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if em == 0 {
		goto b5
	}
	iy = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	P = iy
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	if P != 0 {
		goto b7
	}
	e = d
	f = c
	g = a7
	h = 0
	i = b2
	goto a
b5:
	iz = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	P = iz
	goto b6
b7:
	iA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iB = m.G28
	if iA == iB {
		goto b8
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = iC
	aO = iD
	a8 = b + 84
	a9 = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aP = Fn2741(m, Q, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	Fn2728(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	if aP != 0 {
		goto b9
	}
	e = d
	f = c
	g = ev
	h = 0
	i = b2
	goto a
b8:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = en + 1
ca:
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eo + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	b3 = 2
	b4 = b + 80
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		Q = am
		aO = al
		a8 = b4
		a9 = b3
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		Q = am
		aO = al
		a8 = b4
		a9 = b3
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	Q = am
	aO = al
	a8 = b4
	a9 = b3
	goto C
b9:
	ew = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	iE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[13])))
	ey = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ey {
		w = d
		x = c
		y = b6
		z = b5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ey + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[13])))
	w = d
	x = c
	y = iG
	z = b5
	goto d
b2:
	iK = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	D = iK
	goto b3
b4:
	eB = m.Env.PyObject_Size(m, D)
	a = m.M
	if eB != -1 {
		goto cc
	}
	f6 = D
	f7 = 1065
cd:
	f8 = 0
	bv = d
	bw = c
	bx = f6
	by = f8
	bz = f8
	bA = f7
	goto O
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto an
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	iL = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[7])))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if eB != 1 {
		goto ce
	}
	if bb == 0 {
		goto cf
	}
	iN = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	R = iN
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	if R != 0 {
		goto ch
	}
	ad = 1066
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2851(m, aS, jJ, jK, jL)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2851(m, an, jM, jN, jO)
	a = m.M
	w = d
	x = c
	y = aX
	z = aZ
	goto d
ao:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	aX = f2
	aY = f3
	aZ = f4
	goto f
ci:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fP {
		goto ap
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fQ
	if fQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fR {
		goto aq
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fS
	if fS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fT {
		goto ar
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fU
	if fU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto as
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fW
	if fW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fX {
		goto at
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY
	if fY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fZ <= 1073741823 {
		goto cj
	}
	aX = bl
	aY = b + 96
	aZ = p
	goto f
au:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2851(m, an, jG, jH, jI)
	a = m.M
	e = d
	f = c
	g = fM
	h = fN
	i = fO
	goto a
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2728(m, jt)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ju = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2728(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn2728(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	jv = m.G38
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn2857(m, aS, jw)
	a = m.M
	if jx == aq {
		bm = aq
		bn = bk
		goto E
	}
	cp = m.G1
	Fn2755(m, cp+34918, bk, cp+1948)
	a = m.M
	Fn2850(m, aS, b+136, b+96, b+100)
	a = m.M
	cq = 1078
	jy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	t = Fn2740(m, jy)
	a = m.M
	if t == 0 {
		bm = aq
		bn = cq
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fy {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fy + 1
ck:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, jA, b+80, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto av
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	if aV != 0 {
		goto cl
	}
	bm = t
	bn = cq
E:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2851(m, aS, jD, jE, jF)
	a = m.M
	fM = bm
	fN = p
	fO = bn
	goto au
F:
	fg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fg {
		goto aw
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fh
	if fh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[10])))
	s = Fn2740(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	fi = 1075
	if s == ch {
		p = H
		bk = fi
		co = ch
		goto D
	}
	jp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = m.G28
	if jp == jq {
		goto cm
	}
	fn = b + 84
	aU = s
	cj = 0
	fo = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = js
	bj = Fn2741(m, aU, fn, fo)
	a = m.M
	Fn2728(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fp {
		goto ax
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fq
	if fq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ax:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	if bj == ck {
		p = H
		bk = fi
		co = ck
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ft = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if fv <= 1073741823 {
		goto co
	}
	aX = bj
	aY = b + 128
	aZ = H
	goto f
aA:
	p = o
	bk = 1074
	co = ff
	goto D
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2851(m, an, jk, jl, jm)
	a = m.M
	w = d
	x = c
	y = eQ
	z = bc
	goto d
ce:
	if bb == 0 {
		goto cq
	}
	i8 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	F = i8
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	if F != 0 {
		goto cs
	}
	ad = 1080
	goto c
cf:
	iO = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	R = iO
	goto cg
ch:
	b7 = 0
	n = Fn2847(m, R, b7, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n == 0 {
		e = d
		f = c
		g = b7
		h = 0
		i = 1066
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aB
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2856(m, an, b+124, b+120, b+116)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iQ = m.G26
	if iP != iQ {
		goto ct
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		eH = b8
		goto cu
	}
	eG = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	eH = eG
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	b9 = eH
	bc = n
cv:
	if 1073741823 < b9 {
		goto aC
	}
	eJ = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[8])))
	E = Fn2740(m, iU)
	a = m.M
	if E != 0 {
		goto cw
	}
	eU = 0
cx:
	o = bc
	cb = 1070
	eV = eU
cy:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2728(m, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn2728(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	i0 = m.G38
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = Fn2857(m, an, i1)
	a = m.M
	if i2 != 0 {
		goto cz
	}
	fM = aR
	fN = o
	fO = cb
	goto au
ct:
	eI = m.Env.PyNumber_Long(m, n)
	a = m.M
	if eI == 0 {
		iR = *(*int32)(unsafe.Add(a, uint32(b)+128))
		o = n
		cb = 1069
		eV = iR
		goto cy
	}
	iS = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = iS
	bc = eI
	goto cv
cw:
	iV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iW = m.G28
	if iV == iW {
		goto cA
	}
	eO = b + 84
	aQ = E
	ca = 0
	eP = -2147483646
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	eQ = Fn2741(m, aQ, eO, eP)
	a = m.M
	Fn2728(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	if eQ != 0 {
		goto cp
	}
	eU = eT
	goto cx
cA:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK + 1
cC:
	eL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eL + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	eO = b + 80
	aQ = be
	ca = bd
	eP = 3
	goto cB
cz:
	eW = m.G1
	Fn2755(m, eW+34918, cb, eW+1948)
	a = m.M
	Fn2850(m, an, b+132, b+128, b+140)
	a = m.M
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2856(m, aS, b+112, b+108, b+104)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i4 = m.G27
	if i3 != i4 {
		goto cE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eX + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	H = o
	goto F
cE:
	bf = Fn2965(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	if bf == 0 {
		ff = 0
		goto aA
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	i6 = m.G27
	if i5 == i6 {
		H = bf
		goto F
	}
	i7 = Fn2966(m, b+136)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 0 <= i7 {
		H = eY
		goto F
	}
	ff = eY
	goto aA
cq:
	i9 = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	F = i9
	goto cr
cs:
	eZ = m.Env.PyObject_Size(m, F)
	a = m.M
	if eZ == -1 {
		f6 = F
		f7 = 1080
		goto cd
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto aF
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if eZ < 2 {
		goto cG
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[3])))
	G = Fn2740(m, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	cd = 1081
	if G != 0 {
		goto cH
	}
	e = d
	f = c
	g = cc
	h = 0
	i = cd
	goto a
cG:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
cI:
	w = d
	x = c
	y = d
	z = e2
	goto d
cH:
	jc = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[7])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if e4 == 0 {
		goto cJ
	}
	je = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	S = je
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S != 0 {
		goto cL
	}
	e = d
	f = c
	g = cc
	h = 0
	i = cd
	goto a
cJ:
	jf = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	S = jf
	goto cK
cL:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G28
	if jg == jh {
		goto cM
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	T = ji
	aT = jj
	bg = b + 84
	bh = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	cg = Fn2741(m, T, bg, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	Fn2728(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fd
	if cg != 0 {
		bu = cg
		goto k
	}
	e = d
	f = c
	g = fd
	h = 0
	i = cd
	goto a
cM:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5 + 1
cN:
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	ce = 2
	cf = b + 80
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		T = ap
		aT = ao
		bg = cf
		bh = ce
		goto G
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		T = ap
		aT = ao
		bg = cf
		bh = ce
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	T = ap
	aT = ao
	bg = cf
	bh = ce
	goto G
cm:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fj {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fj + 1
cP:
	fk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fk {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	fl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fl {
		goto aI
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fm
	if fm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	fn = b + 80
	aU = bi
	cj = ci
	fo = 3
	goto cn
co:
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fw
	fx = b + 128
	if fw != 0 {
		aX = bj
		aY = fx
		aZ = H
		goto f
	}
	f2 = bj
	f3 = fx
	f4 = H
	f5 = cn
	goto ao
cl:
	jB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jC = m.G28
	if jB == jC {
		goto cR
	}
	fG = b + 84
	aW = t
	ct = 0
	fH = -2147483647
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	bl = Fn2741(m, aW, fG, fH)
	a = m.M
	Fn2728(m, ct)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fI {
		goto aJ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fJ
	if fJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	fK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aK:
	if bl != 0 {
		goto ci
	}
	bm = 0
	bn = cq
	goto E
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fC {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC + 1
cT:
	fD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fD + 1
cU:
	fE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fG = b + 80
	aW = cr
	ct = cs
	fH = 2
	goto cS
cj:
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	f1 = b + 96
	if f0 != 0 {
		aX = bl
		aY = f1
		aZ = p
		goto f
	}
	f2 = bl
	f3 = f1
	f4 = p
	f5 = cz
	goto ao
bQ:
	jS = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	V = jS
	goto bR
bS:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gc {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gc + 1
cV:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gd + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	cA = 3
	cB = b + 80
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ge {
		I = ar
		W = as
		bo = cB
		bp = cA
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gf
	if gf != 0 {
		I = ar
		W = as
		bo = cB
		bp = cA
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = ar
	W = as
	bo = cB
	bp = cA
	goto A
bE:
	j2 = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	Y = j2
	goto bF
bG:
	at = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	au = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gr + 1
cX:
	gs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gs {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gs + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	cD = 3
	cE = b + 80
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		J = at
		Z = au
		bq = cE
		br = cD
		goto y
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		J = at
		Z = au
		bq = cE
		br = cD
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = at
	Z = au
	bq = cE
	br = cD
	goto y
br:
	kc = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	ab = kc
	goto bs
bu:
	av = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gG {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gG + 1
cZ:
	gH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gH {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gH + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	cH = 2
	cI = b + 80
	gI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gI {
		K = av
		ac = aw
		bs = cI
		bt = cH
		goto w
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gJ
	if gJ != 0 {
		K = av
		ac = aw
		bs = cI
		bt = cH
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = av
	ac = aw
	bs = cI
	bt = cH
	goto w
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, hu, hv, hw, hx, cx, cy, hy, hz, cz, cA int64
	var hA, b, bD, hB, bE, bF, cB, bG, cC, bH, cD, bI, cE, hC, hD, cF int32
	var hE, cG, hF, cH, as, hG, bJ, hH, bK, hI, aO, cI, bL, bM, cJ, bN int32
	var cK, bO, cL, hJ, cM, hK, cN, at, hL, cO, cP, hM, hN, hO, af, bP int32
	var cQ, c, aP, T, hP, hQ, hR, cR, cS, cT, aQ, bQ, hS, hT, hU, cU int32
	var cV, hV, hW, n, cW, cX, cY, cZ, c0, hX, hY, c1, f, c2, bR, c3 int32
	var c4, c5, bS, c6, bT, hZ, bU, U, h0, c7, bV, c8, bW, c9, h1, ag int32
	var y, z, da, h2, bX, h3, au, db, dc, h4, h5, h6, bY, av, w, dd int32
	var de, df, h7, h8, h9, ia, ah, dg, dh, di, dj, bZ, dk, dl, ib, b0 int32
	var ic, aw, dm, dn, id, ie, ig, do, A, ih, dp, ii, dq, ij, ik, i int32
	var aR, aS, dr, ds, il, dt, im, du, in, io, B, b1, b2, dv, ip, b3 int32
	var iq, ax, dw, dx, ir, is, it, b4, V, iu, dy, iv, dz, iw, ix, I int32
	var dA, dB, dC, iy, b5, iz, ay, dD, dE, iA, iB, iC, b6, W, iD, dF int32
	var iE, dG, iF, iG, ai, dH, dI, iH, iI, aj, az, dJ, dK, b7, b8, dL int32
	var dM, X, aT, aU, aV, dN, iJ, aW, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, j, dY, iK, dZ, iL, d0, iM, iN, k, b9, ca, d1, ak, d2 int32
	var iO, d3, d4, iP, aA, d5, d6, d7, d8, d9, ea, aX, eb, ec, iQ, ed int32
	var iR, ee, iS, iT, g, cb, ef, iU, iV, al, cc, eg, eh, ei, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, ej, ek, i4, am, J, el, em, en, i5, eo int32
	var i6, ep, i7, i8, eq, er, es, et, d, eu, i9, cd, ja, aB, ev, ew int32
	var jb, jc, jd, ex, Y, x, ey, ez, eA, eB, je, jf, jg, jh, eC, eD int32
	var eE, eF, eG, eH, ji, ce, jj, aC, eI, eJ, jk, jl, jm, eK, C, jn int32
	var eL, jo, eM, jp, jq, e, aD, eN, eO, jr, eP, js, eQ, jt, ju, o int32
	var aE, eR, jv, cf, jw, aF, eS, eT, jx, jy, jz, eU, D, jA, eV, jB int32
	var eW, jC, jD, aY, eX, eY, eZ, e0, jE, cg, jF, aG, e1, e2, jG, jH int32
	var jI, e3, E, jJ, e4, jK, e5, jL, jM, aZ, e6, e7, jN, jO, aH, aI int32
	var e8, e9, ch, ci, fa, fb, K, a0, Z, a1, fc, jP, fd, fe, ff, fg int32
	var cj, fh, fi, ck, fj, fk, fl, fm, aa, fn, fo, fp, jQ, fq, jR, fr int32
	var jS, jT, l, fs, an, ft, jU, fu, fv, jV, aJ, fw, fx, fy, fz, a2 int32
	var fA, fB, fC, fD, jW, fE, jX, fF, jY, jZ, h, cl, fG, j0, j1, ao int32
	var cm, fH, fI, fJ, j2, j3, j4, j5, j6, j7, j8, j9, fK, fL, ka, ab int32
	var ap, fM, fN, fO, kb, fP, kc, fQ, kd, ke, fR, fS, fT, fU, cn, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, a3, a4, f3, f4, f5, f6, F, G, H int32
	var f7, L, N, O, P, Q, f8, f9, ga, co, cp, aK, p, q, r, s int32
	var t, u, a5, gb, gc, gd, a6, a7, a8, a9, ba, bb, ge, gf, ac, ad int32
	var bc, bd, be, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, aL, bf, gr int32
	var gs, gt, bg, gu, gv, gw, gx, gy, gz, ae, kf, kg, kh, gA, gB, gC int32
	var bh, cq, ki, kj, kk, gD, gE, kl, km, v, gF, gG, gH, gI, kn, ko int32
	var bi, gJ, cr, gK, gL, gM, gN, gO, gP, aq, bj, bk, kp, kq, bl, gQ int32
	var gR, gS, gT, gU, gV, cs, bm, gW, bn, gX, gY, gZ, g0, g1, g2, aM int32
	var ar, bo, bp, g3, g4, bq, g5, g6, br, g7, g8, g9, kr, bs, ct, bt int32
	var cu, ha, R, S, hb, hc, bu, hd, he, bv, hf, hg, bw, hh, hi, bx int32
	var hj, hk, cv, by, ks, kt, ku, bz, hl, hm, bA, hn, ho, bB, hp, hq int32
	var bC, hr, hs, ht, aN int32
	var kv, kw float64
	_, _, _, _ = hL, hO, kq, ku
	cw = 0
	hA = m.G0
	b = hA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	bD = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hu = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hv
	if l3 == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto l
	}
	if bE == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 18628
	hL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a9
	}
	cO = at + 4318
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	if l2 < 3 {
		goto bb
	}
	cP = 4
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	hM = m.G13
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, at+88888, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA == 0 {
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hn {
		goto m
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ho
	if ho != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bB == 0 {
		goto n
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hp {
		goto n
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hq
	if hq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC == 0 {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hr {
		goto o
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hs
	if hs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	ht = m.G1
	Fn3185(m, ht+26695, 499, ht+1049)
	a = m.M
	aN = 0
h:
	m.G0 = b + 128
	return aN
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == 0 {
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hl {
		goto g
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm
	if hm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 18628
	ks = m.G13
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, by+88888, b+32)
	a = m.M
	goto l
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto bd
	}
	hP = m.G1
	hQ = m.G6
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+36336)
	a = m.M
	aM = aP
	ar = 0
	bo = 500
q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto r
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g3 {
		goto r
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g4
	if g4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto s
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto s
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g6
	if g6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if br == 0 {
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto t
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
t:
	g9 = m.G1
	Fn3185(m, g9+26695, bo, g9+1049)
	a = m.M
	if ar != 0 {
		goto be
	}
	R = aM
	S = 0
i:
	if R == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto w
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		goto w
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto x
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hh {
		goto x
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hi
	if hi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		aN = S
		goto h
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		aN = S
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		aN = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aN = S
	goto h
X:
	switch l2 + -3 {
	case 0:
		bL = 0
		goto ac
	case 1:
		goto bf
	default:
		goto a8
	}
Y:
	hC = m.G1
	hD = Fn3225(m, l3, l1+l2<<2, b+64, b+96, l2, bE, hC+26826)
	a = m.M
	if hD < 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cF != 0 {
		as = cF
		goto bg
	}
	hE = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cG {
		goto bh
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cG + 1
bh:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	as = cH
bg:
	if 2 < uint32(l2) {
		af = as
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hG != 0 {
		goto bi
	}
	cv = l2
	goto p
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cE + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	goto Y
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	goto Z
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	goto aa
a7:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto ab
bi:
	bJ = l2 + 1
	if bJ == 3 {
		af = as
		goto d
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+96+bJ<<2)))
	if hH == 0 {
		cv = bJ
		goto p
	}
	bK = l2 + 2
	if bK == 3 {
		af = as
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+96+bK<<2)))
	if hI == 0 {
		cv = bK
		goto p
	}
	af = as
	goto d
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	if bL != 0 {
		af = bL
		goto d
	}
	hJ = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < cM {
		goto bq
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = cM + 1
bq:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	af = cN
	goto d
bf:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bL = aO
	goto ac
a9:
	cO = at + 5029
	goto ba
bb:
	cP = 3
	goto bc
ad:
	if 1073741823 < ct {
		R = bs
		S = bt
		goto i
	}
	ha = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ha
	if ha != 0 {
		R = bs
		S = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	R = bs
	S = bt
	goto i
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cR + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cS = b + 68
	cT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[18])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[19])))
	if bQ != hS {
		goto bt
	}
	cU = 24
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(aQ+cU)))
	if cV == 0 {
		goto ae
	}
	hV = m.T0[cV].(func(*base.Module, int32, int32, int32, int32) int32)(m, aQ, cS, -2147483646, 0)
	a = m.M
	n = hV
bv:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	cZ = 500
	if n != 0 {
		goto bw
	}
	aM = cW
	ar = 0
	bo = cZ
	goto q
ae:
	hW = m.Env.PyObject_VectorcallDict(m, aQ, cS, int32(-2147483646), int32(0))
	a = m.M
	n = hW
	goto bv
bt:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if hT&8 == 0 {
		goto ae
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	cU = hU
	goto bu
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c1 = 0
	f = m.Env.PyObject_VectorcallMethod(m, hY, b+64, int32(-2147483644), c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto y
	}
	bR = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		c4 = bR
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3
by:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	if f == bS {
		aM = c1
		ar = bS
		bo = cZ
		goto q
	}
	c6 = b + 64 | 4
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bU = hZ
bz:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bA
	}
	h0 = m.G5
	if U != h0 {
		goto bB
	}
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if c7 != 0 {
		bU = c7
		goto bz
	}
	bV = 0
	ag = bV
	y = bV
	z = bV
bC:
	da = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[21])))
	bX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[22])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bX, h3)
	a = m.M
	if au == 0 {
		goto bD
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = db + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	av = au
bF:
	w = Fn3265(m, bP, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	dd = 502
	if w == 0 {
		cp = dd
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h7 = m.G11
	if w == h7 {
		goto ah
	}
	h8 = m.G12
	if w == h8 {
		goto ah
	}
	h9 = m.G5
	if w != h9 {
		goto bG
	}
ah:
	ia = m.G11
	dh = base.B2i32(w == ia)
bH:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ai
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	if dh == bZ {
		d = bZ
		goto j
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[21])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23])))
	ic = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, ib, b0, ic)
	a = m.M
	if aw == dk {
		goto bI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		A = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm + 1
	A = aw
aj:
	ih = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[24])))
	ii = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if dq == 0 {
		goto bJ
	}
	ij = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, A, dp)
	a = m.M
	i = ij
bK:
	aR = 503
	if i != 0 {
		goto bL
	}
	aS = 0
	p = aS
	q = A
	r = aS
	s = aR
	t = aS
	u = aS
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a5 == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gd
	if r == gd {
		ac = p
		ad = q
		bc = s
		bd = t
		be = u
		goto B
	}
	a6 = p
	a7 = q
	a8 = r
	a9 = s
	ba = t
	bb = u
bM:
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ge {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gf
	if gf != 0 {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ac = a6
	ad = a7
	bc = a9
	bd = ba
	be = bb
B:
	if ac == 0 {
		goto C
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ad == 0 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto D
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	gp = be
	gq = bc
	aL = bd
bN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
E:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gt
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg == gt {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gw
	if aL == gw {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto G
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	gz = m.G1
	Fn3185(m, gz+26695, gq, gz+1049)
	a = m.M
	Fn3228(m, bT, b+116, b+120, b+124)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		goto bO
	}
	kf = m.G1
	kg = m.G6
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+36336)
	a = m.M
	bm = 513
H:
	gW = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = ag
	if bn == 0 {
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gX {
		goto I
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gY
	if gY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if y == 0 {
		goto J
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto J
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g1 {
		goto K
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g2
	if g2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	aM = gp
	ar = f
	bo = bm
	goto q
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c8 + 1
bP:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bQ:
	h1 = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ag = U
	y = bW
	z = h1
	goto bC
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gp = gl
	gq = gm
	aL = gn
	goto bN
al:
	gk = 0
	gl = gk
	gm = 502
	gn = gk
	goto ak
bD:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bR
	}
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dc, h5)
	a = m.M
	if h6 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bY = Fn3191(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	if bY == 0 {
		goto al
	}
	av = bY
	goto bF
z:
	aK = 0
	p = aK
	q = aK
	r = aK
	s = cp
	t = aK
	u = aK
	goto a
bG:
	ah = 0
	dg = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dg < ah {
		p = ah
		q = ah
		r = ah
		s = dd
		t = ah
		u = ah
		goto a
	}
	dh = dg
	goto bH
am:
	cp = 503
	goto z
an:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	p = co
	q = B
	r = f9
	s = ga
	t = i
	u = co
	goto a
ao:
	f8 = 0
	p = b1
	q = B
	r = f8
	s = aR
	t = i
	u = f8
	goto a
ap:
	p = b1
	q = B
	r = I
	s = 504
	t = i
	u = 0
	goto a
c:
	p = L
	q = 0
	r = N
	s = O
	t = P
	u = Q
	goto a
b:
	f7 = 0
	L = f7
	N = F
	O = G
	P = f7
	Q = H
	goto c
j:
	eu = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[21])))
	cd = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[25])))
	ja = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cd, ja)
	a = m.M
	if aB == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ev {
		Y = aB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ev + 1
	Y = aB
aq:
	x = Fn3265(m, bP, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	ey = 507
	if x != 0 {
		goto bT
	}
	ez = 0
	L = Y
	N = ez
	O = ey
	P = ez
	Q = d
	goto c
bI:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bU
	}
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dn, ie)
	a = m.M
	if ig == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	do = Fn3191(m, b0)
	a = m.M
	if do == 0 {
		goto am
	}
	A = do
	goto aj
bJ:
	ik = m.Env.PyObject_GetAttr(m, A, dp)
	a = m.M
	i = ik
	goto bK
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	il = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[26])))
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if du == 0 {
		goto bV
	}
	in = m.T0[du].(func(*base.Module, int32, int32) int32)(m, f, dt)
	a = m.M
	B = in
bW:
	b1 = 0
	if B != 0 {
		goto bX
	}
	b2 = 0
	p = b1
	q = b2
	r = b2
	s = aR
	t = i
	u = b2
	goto a
bV:
	io = m.Env.PyObject_GetAttr(m, f, dt)
	a = m.M
	B = io
	goto bW
bX:
	dv = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[21])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[23])))
	iq = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ip, b3, iq)
	a = m.M
	if ax == 0 {
		goto bY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dw + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	V = ax
b0:
	iu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[27])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dz == 0 {
		goto b1
	}
	iw = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, V, dy)
	a = m.M
	I = iw
b2:
	if I == 0 {
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	dC = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[21])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	iz = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b5, iz)
	a = m.M
	if ay == 0 {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	W = ay
b5:
	iD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[28])))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dG == 0 {
		goto b6
	}
	iF = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, W, dF)
	a = m.M
	ai = iF
b7:
	if ai == 0 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iI = m.G28
	if iH == iI {
		goto b8
	}
	X = i
	aT = 0
	aU = c6
	aV = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	dN = 0
	iJ = Fn3178(m, X, aU, aV, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == dN {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		cp = aR
		goto z
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[29])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if d0 == dY {
		goto b9
	}
	iM = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	k = iM
ca:
	b9 = 505
	ca = 0
	if k == ca {
		F = ca
		G = b9
		H = j
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cb:
	ak = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ak != 0 {
		goto cc
	}
	L = k
	N = ca
	O = b9
	P = k
	Q = j
	goto c
bY:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ay
	}
	ir = m.G15
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, dx, is)
	a = m.M
	if it != 0 {
		goto cd
	}
	f9 = 0
	ga = 503
	goto an
ay:
	b4 = Fn3191(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	if b4 == 0 {
		goto ao
	}
	V = b4
	goto b0
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	ix = m.Env.PyObject_GetAttr(m, V, dy)
	a = m.M
	I = ix
	goto b2
b3:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto az
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dE, iB)
	a = m.M
	if iC != 0 {
		goto ce
	}
	f9 = I
	ga = 504
	goto an
az:
	b6 = Fn3191(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if b6 == 0 {
		goto ap
	}
	W = b6
	goto b5
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b6:
	iG = m.Env.PyObject_GetAttr(m, W, dF)
	a = m.M
	ai = iG
	goto b7
b8:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ + 1
cf:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
cg:
	b7 = 4
	b8 = b + 64
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	X = az
	aT = aj
	aU = b8
	aV = b7
	goto L
b9:
	iN = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	k = iN
	goto ca
cc:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d2 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d2 + 1
ch:
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(iO))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	iP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aA = m.Env.PyObject_VectorcallMethod(m, iP, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto aB
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	aX = 0
	if aA == aX {
		F = aX
		G = b9
		H = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto aD
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	iQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[32])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ee == 0 {
		goto ci
	}
	iS = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	g = iS
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cb = 506
	if g == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iU = m.G26
	iV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[33])))
	if ef != iU {
		goto ck
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cc&1 == 0 {
		goto cl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eg {
		J = al
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eg + 1
	J = al
aE:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	i5 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[32])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if ep == en {
		goto cm
	}
	i7 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, J)
	a = m.M
	eq = i7
cn:
	er = 0
	if er <= eq {
		goto co
	}
	L = J
	N = er
	O = cb
	P = 0
	Q = j
	goto c
ci:
	iT = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	g = iT
	goto cj
e:
	if am == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	J = am
	goto aE
cp:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eh != 0 {
		goto cq
	}
	ek = ej
cr:
	i4 = m.Env.PyLong_FromLong(m, ek+1)
	a = m.M
	am = i4
	goto e
ck:
	i1 = m.G27
	if ef != i1 {
		goto cs
	}
	kv = *(*float64)(unsafe.Add(a, uint32(g)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kv, float64(1)))
	a = m.M
	am = i2
	goto e
cl:
	eh = cc & 2
	ei = int32(uint32(cc) >> 3)
	if ei == 1 {
		goto cp
	}
	if ei != 2 {
		goto ct
	}
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cx = hw<<30 | hx
	if eh != 0 {
		goto cu
	}
	cy = cx
cv:
	iW = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	am = iW
	goto e
ct:
	iX = m.G26
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	am = i0
	goto e
cu:
	cy = 0 - cx
	goto cv
cs:
	i3 = m.Env.PyNumber_InPlaceAdd(m, g, al)
	a = m.M
	am = i3
	goto e
cq:
	ek = 0 - ej
	goto cr
cm:
	i8 = m.Env.PyObject_SetAttr(m, c, eo, J)
	a = m.M
	eq = i8
	goto cn
co:
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		d = j
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		d = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = j
	goto j
aG:
	F = 0
	G = 507
	H = d
	goto b
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, ew, jc)
	a = m.M
	if jd == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn3191(m, cd)
	a = m.M
	if ex == 0 {
		goto aG
	}
	Y = ex
	goto aq
bT:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	je = m.G11
	if x == je {
		goto aI
	}
	jf = m.G12
	if x == jf {
		goto aI
	}
	jg = m.G5
	if x != jg {
		goto cx
	}
aI:
	jh = m.G11
	eE = base.B2i32(x == jh)
cy:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if eE != 0 {
		goto cz
	}
	cn = d
cA:
	if y == 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fV {
		goto N
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fW
	if fW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ag == 0 {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if z == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f1 <= 1073741823 {
		goto cB
	}
	R = cn
	S = f
	goto i
cx:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eD < eC {
		F = eC
		G = ey
		H = d
		goto b
	}
	eE = eD
	goto cy
aK:
	F = 0
	G = 508
	H = d
	goto b
aL:
	L = aE
	N = o
	O = 509
	P = e
	Q = d
	goto c
aM:
	f6 = 0
	p = f3
	q = f6
	r = f4
	s = f5
	t = f6
	u = aa
	goto a
k:
	f3 = 0
	f4 = a3
	f5 = a4
	goto aM
cz:
	eH = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[21])))
	ce = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[23])))
	jj = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ji, ce, jj)
	a = m.M
	if aC == 0 {
		goto cC
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eI {
		C = aC
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI + 1
	C = aC
aN:
	jn = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[24])))
	jo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if eM == 0 {
		goto cD
	}
	jp = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, C, eL)
	a = m.M
	e = jp
cE:
	aD = 508
	if e == 0 {
		F = C
		G = aD
		H = d
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	jr = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[26])))
	js = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if eQ == 0 {
		goto cF
	}
	jt = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	o = jt
cG:
	aE = 0
	if o != 0 {
		goto cH
	}
	L = aE
	N = 0
	O = aD
	P = e
	Q = d
	goto c
cC:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cI
	}
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eJ, jl)
	a = m.M
	if jm == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	eK = Fn3191(m, ce)
	a = m.M
	if eK == 0 {
		goto aK
	}
	C = eK
	goto aN
cD:
	jq = m.Env.PyObject_GetAttr(m, C, eL)
	a = m.M
	e = jq
	goto cE
cF:
	ju = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	o = ju
	goto cG
cH:
	eR = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[21])))
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[23])))
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cf, jw)
	a = m.M
	if aF == 0 {
		goto cJ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		D = aF
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	D = aF
aP:
	jA = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[34])))
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto cK
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, D, eV)
	a = m.M
	aY = jC
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if aY != 0 {
		goto cM
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	a6 = eX
	a7 = D
	a8 = o
	a9 = 508
	ba = e
	bb = d
	goto bM
cJ:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto cN
	}
	jx = m.G15
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eT, jy)
	a = m.M
	if jz == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eU = Fn3191(m, cf)
	a = m.M
	if eU == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	D = eU
	goto aP
cK:
	jD = m.Env.PyObject_GetAttr(m, D, eV)
	a = m.M
	aY = jD
	goto cL
cM:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aQ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	e0 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[21])))
	cg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cg, jF)
	a = m.M
	if aG == 0 {
		goto cO
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e1 {
		E = aG
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1 + 1
	E = aG
aR:
	jJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[28])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e5 == 0 {
		goto cP
	}
	jL = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, E, e4)
	a = m.M
	aZ = jL
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ != 0 {
		goto cR
	}
	p = aE
	q = E
	r = o
	s = 509
	t = e
	u = d
	goto a
cO:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	jG = m.G15
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, e2, jH)
	a = m.M
	if jI == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn3191(m, cg)
	a = m.M
	if e3 == 0 {
		goto aL
	}
	E = e3
	goto aR
cP:
	jM = m.Env.PyObject_GetAttr(m, E, e4)
	a = m.M
	aZ = jM
	goto cQ
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto aS
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G28
	if jN == jO {
		goto cT
	}
	K = 0
	a0 = -2147483645
	Z = e
	a1 = c6
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	fc = 0
	jP = Fn3178(m, Z, a1, a0, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jP
	if K == fc {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aT
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fh {
		goto aU
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fi
	if fi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fj {
		goto aV
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fk
	if fk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa != 0 {
		goto cU
	}
	F = 0
	G = aD
	H = d
	goto b
cT:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e8 + 1
cV:
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9 + 1
cW:
	ch = 4
	ci = b + 64
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = aI
	a0 = ch
	Z = aH
	a1 = ci
	goto Q
cU:
	if d == 0 {
		goto S
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	jQ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[29])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fr == fp {
		goto cX
	}
	jS = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	l = jS
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	if l != 0 {
		goto cZ
	}
	a3 = 0
	a4 = 510
	goto k
cX:
	jT = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	l = jT
	goto cY
cZ:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fs + 1
c0:
	an = m.Env.PyList_New(m, int32(1))
	a = m.M
	if an == 0 {
		gl = aa
		gm = 510
		gn = l
		goto ak
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ft + 1
c1:
	jU = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(jU))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fv
	jV = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aX:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aZ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aJ == 0 {
		a3 = a2
		a4 = 510
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fC {
		goto a0
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fD
	if fD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	jW = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[32])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fF == 0 {
		goto c2
	}
	jY = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, fE)
	a = m.M
	h = jY
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	cl = 511
	if h == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j0 = m.G26
	j1 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[33])))
	if fG != j0 {
		goto c4
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cm&1 == 0 {
		goto c5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = ao
c7:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	kb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[32])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fQ == fO {
		goto c8
	}
	kd = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, c, fP, ap)
	a = m.M
	fR = kd
c9:
	fS = 0
	if fS <= fR {
		goto da
	}
	f3 = fS
	f4 = 0
	f5 = cl
	goto aM
c2:
	jZ = m.Env.PyObject_GetAttr(m, c, fE)
	a = m.M
	h = jZ
	goto c3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	if ab == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	ap = ab
	goto c7
db:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fI != 0 {
		goto dc
	}
	fL = fK
dd:
	ka = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	ab = ka
	goto f
c4:
	j7 = m.G27
	if fG != j7 {
		goto de
	}
	kw = *(*float64)(unsafe.Add(a, uint32(h)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	ab = j8
	goto f
c5:
	fI = cm & 2
	fJ = int32(uint32(cm) >> 3)
	if fJ == 1 {
		goto db
	}
	if fJ != 2 {
		goto df
	}
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cz = hy<<30 | hz
	if fI != 0 {
		goto dg
	}
	cA = cz
dh:
	j2 = m.Env.PyLong_FromLongLong(m, cA+1)
	a = m.M
	ab = j2
	goto f
df:
	j3 = m.G26
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	ab = j6
	goto f
dg:
	cA = 0 - cz
	goto dh
de:
	j9 = m.Env.PyNumber_InPlaceAdd(m, h, ao)
	a = m.M
	ab = j9
	goto f
dc:
	fL = 0 - fK
	goto dd
c8:
	ke = m.Env.PyObject_SetAttr(m, c, fP, ap)
	a = m.M
	fR = ke
	goto c9
da:
	fT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cn = aa
	goto cA
cB:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	bs = cn
	ct = f2
	bt = f
	cu = f
	goto ad
bO:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gB = b + 68
	gC = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[18])))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[19])))
	if cq != ki {
		goto dj
	}
	gD = 24
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(bh+gD)))
	if gE == 0 {
		goto a3
	}
	kl = m.T0[gE].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, gB, -2147483646, 0)
	a = m.M
	v = kl
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gF {
		goto a4
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gG
	if gG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	gH = 513
	if v == 0 {
		bm = gH
		goto H
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gI + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bi = m.Env.PyObject_VectorcallMethod(m, ko, b+64, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto T
	}
	cr = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		gL = cr
		goto dn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
dn:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if bi == 0 {
		bm = gH
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gN {
		goto a5
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gO
	if gO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	gP = m.Env.PyThreadState_Get(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto a6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kp == aq {
		goto a6
	}
	kq = m.Env.PyException_SetTraceback(m, bk, aq)
	a = m.M
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(gP)+88))
	*(*int32)(unsafe.Add(a, uint32(gP)+88)) = bk
	if bl == 0 {
		goto U
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gQ {
		goto U
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR
	if gR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
U:
	if bj == 0 {
		goto V
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gS {
		goto V
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gT
	if gT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
V:
	if aq == 0 {
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto W
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	bm = 514
	goto H
a3:
	km = m.Env.PyObject_VectorcallDict(m, bh, gB, int32(-2147483646), int32(0))
	a = m.M
	v = km
	goto dl
dj:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kj&8 == 0 {
		goto a3
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	gD = kk
	goto dk
be:
	kr = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = aM
	ct = kr
	bt = 0
	cu = ar
	goto ad
}
func Fn3763(m *base.Module, l0 int32) int32 {
	a := m.M
	var gN, b, gO, b6, gP, gQ, gR, b7, b8, bm, bD, b9, ca, cb, cc, cd int32
	var ce, bE, gS, gT, gU, gV, bF, cf, bG, cg, gW, ch, bH, gX, ci, gY int32
	var cj, ck, cl, cm, bI, cn, co, bJ, bK, bn, bL, cp, gZ, cq, cr, bo int32
	var g0, bp, g1, cs, ct, bM, bq, bN, g2, cu, cv, cw, bO, cx, bP, g3 int32
	var g4, g5, cy, g6, cz, aO, cA, cB, cC, cD, g7, g8, cE, g9, ha, bQ int32
	var hb, cF, hc, hd, he, bR, hf, hg, hh, hi, bS, hj, hk, cG, hl, hm int32
	var i, bT, hn, ho, hp, hq, br, hr, hs, S, cH, ht, hu, hv, cI, cJ int32
	var cK, hw, cL, hx, T, bU, hy, cM, cN, cO, hz, G, hA, H, cP, hB int32
	var hC, U, cQ, hD, hE, hF, cR, cS, cT, cU, hG, j, cV, hH, hI, cW int32
	var cX, hJ, hK, hL, cY, cZ, hM, hN, k, hO, c0, hP, c1, hQ, hR, l int32
	var c2, c3, hS, hT, V, c4, aP, hU, hV, hW, hX, W, hY, hZ, h0, bs int32
	var c5, c6, c7, c8, c9, da, db, dc, h1, h2, n, h3, dd, h4, de, h5 int32
	var h6, o, df, dg, dh, h7, h8, X, di, aQ, h9, ia, ib, ic, Y, id int32
	var ie, ig, bt, dj, dk, dl, dm, dn, do, dp, dq, ih, ii, Z, dr, ij int32
	var ik, ds, dt, du, h, il, im, p, in, dv, io, dw, ip, iq, q, dx int32
	var dy, dz, ir, is, aa, dA, dB, aR, it, iu, iv, iw, ab, ix, iy, iz int32
	var bu, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aS, iA, iB, iC, iD, I int32
	var iE, dL, iF, iG, iH, dM, dN, dO, aT, iI, iJ, iK, iL, J, iM, dP int32
	var iN, iO, iP, dQ, dR, dS, aU, iQ, iR, iS, iT, K, iU, dT, iV, iW int32
	var iX, dU, dV, iY, iZ, L, dW, dX, i0, i1, r, dY, i2, dZ, i3, d0 int32
	var i4, i5, ac, d1, d2, ad, d3, d4, d5, d6, d7, bv, d8, i6, i7, ae int32
	var i8, af, d9, ea, eb, ec, ed, ee, i9, ja, jb, ef, eg, jc, jd, N int32
	var je, jf, s, jg, eh, jh, ei, ji, jj, ag, ej, ek, el, ah, em, en int32
	var eo, ep, eq, aV, jk, jl, jm, jn, ai, bV, bW, bX, er, jo, aj, es int32
	var et, eu, ev, ew, ex, jp, jq, jr, ey, ez, js, jt, ak, eA, ju, jv int32
	var eB, eC, eD, aW, jw, jx, O, jy, jz, t, jA, eE, jB, eF, jC, jD int32
	var al, eG, eH, am, eI, eJ, eK, eL, aX, jE, jF, jG, jH, an, jI, ao int32
	var eM, eN, eO, eP, eQ, eR, jJ, jK, jL, eS, eT, jM, jN, ap, eU, jO int32
	var jP, eV, eW, eX, aY, jQ, jR, P, eY, eZ, jS, jT, u, jU, e0, jV int32
	var e1, jW, jX, aq, e2, e3, ar, e4, e5, e6, e7, e8, aZ, jY, jZ, j0 int32
	var j1, as, j2, at, e9, fa, fb, fc, fd, fe, j3, j4, j5, ff, fg, j6 int32
	var j7, au, fh, j8, j9, fi, fj, fk, a0, ka, kb, Q, kc, kd, v, fl int32
	var ke, fm, kf, fn, kg, kh, av, fo, fp, fq, aw, fr, fs, ft, fu, fv int32
	var a1, ki, kj, kk, kl, ax, km, ay, fw, fx, fy, fz, fA, fB, kn, ko int32
	var kp, fC, fD, kq, kr, az, fE, ks, kt, fF, fG, fH, bw, ku, kv, R int32
	var fI, fJ, kw, kx, w, bY, bZ, b0, fK, ky, fL, kz, fM, kA, kB, aA int32
	var fN, fO, aB, fP, fQ, fR, fS, fT, a2, kC, kD, kE, kF, aC, kG, aD int32
	var fU, fV, fW, fX, fY, fZ, kH, kI, kJ, f0, f1, f2, f3, b1, kK, f4 int32
	var kL, kM, f5, f6, f7, f8, f9, b2, kN, ga, kO, kP, gb, aE, gc, gd int32
	var kQ, kR, kS, ge, gf, x, y, z, A, B, gg, gh, gi, gj, gk, e int32
	var f, g, gl, gm, gn, aF, aG, aH, aI, bx, by, bz, bA, bB, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aJ, aK, aL, aM, aN, a3, a4, a5, a6 int32
	var a7, gy, gz, a8, a9, ba, bb, C, D, E, F, gA, gB, bc, bd, be int32
	var bf, bg, bh, gC, gD, bi, bj, gE, bk, bl, b3, gF, gG, gH, c, d int32
	var kT, gI, kU, kV, b4, gJ, bC, kW, gK, gL, kX, kY, kZ, k0, k1, k2 int32
	var gM, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gW, hY, id, ix, iE, iM, iU, i8, jo, jI, j2, km, kG
	gN = m.G0
	b = gN - 256
	m.G0 = b
	gO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[36])))
	if b6 == 0 {
		goto aK
	}
	if b6 != l0 {
		goto aL
	}
	b5 = 0
u:
	m.G0 = b + 256
	return b5
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7 + 1
aM:
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37]))) = bm
	bD = 0
	if bm != 0 {
		goto aN
	}
	c = bD
	d = 1
a:
	kT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[36])))
	if gI == 0 {
		goto aO
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[37])))
	if c^1|base.B2i32(kV == 0) != 0 {
		bC = gI
		goto aP
	}
	b4 = m.G1
	Fn3775(m, b4+36828, d, b4+1996)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[36])))
	if gJ == 0 {
		goto d
	}
	bC = gJ
aP:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[36]))) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
d:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[36])))
	if k2 != 0 {
		goto aQ
	}
	gM = -1
aR:
	b5 = gM
	goto u
aL:
	gP = m.G1
	gQ = m.G6
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+87033)
	a = m.M
	b5 = -1
	goto u
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
aS:
	ca = m.G1
	cb = m.Env.PyImport_AddModuleRef(m, ca+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[38]))) = cb
	if cb == 0 {
		c = bD
		d = 1
		goto a
	}
	cc = m.G1
	cd = m.Env.PyImport_AddModuleRef(m, cc+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[39]))) = cd
	if cd == 0 {
		c = bD
		d = 1
		goto a
	}
	ce = 0
	bE = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[36])))
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
	gU = m.Env.PyObject_SetAttrString(m, gS, bE+71284, gT)
	a = m.M
	if !(ce <= gU) {
		c = ce
		d = 1
		goto a
	}
	gV = m.G7
	bF = *(*int32)(unsafe.Add(a, uint32(gV)))
	if bF&-65536 == 51314688 {
		goto aT
	}
	cf = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bF)>>(uint(cf)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG + 36833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + 38923
	cg = b + 48
	gW = m.Env.PyOS_snprintf(m, cg, int32(200), bG+58098, b+cf)
	a = m.M
	ch = 1
	bH = 0
	gX = m.Env.PyErr_WarnEx(m, bH, cg, ch)
	a = m.M
	if gX < bH {
		c = bH
		d = ch
		goto a
	}
aT:
	ci = 0
	gY = m.G1
	cj = m.Env.PyTuple_New(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[40]))) = cj
	if cj == 0 {
		c = ci
		d = 1
		goto a
	}
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+89434, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[41]))) = cm
	if cm == 0 {
		c = ck
		d = 1
		goto a
	}
	bI = 0
	cn = m.G1
	co = m.Env.PyUnicode_FromStringAndSize(m, cn+89434, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[42]))) = co
	if co == bI {
		c = bI
		d = 1
		goto a
	}
	bJ = 0
	bK = bJ
	bn = bJ
	bL = bJ
aU:
	cp = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp+336096+bn))))
	cq = gZ & 63
	cr = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, cp+336464+bK, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	if bo == cr {
		bp = bo
		goto v
	}
	if uint32(bL) < 7 {
		bp = bo
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = g0
v:
	if bp != 0 {
		goto aV
	}
	c = 0
	d = 1
	goto a
aW:
	bM = cs
	bq = -56
aX:
	bN = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+336400+bq+56))))
	cu = g2 & 63
	cv = m.Env.PyBytes_FromStringAndSize(m, bN+336464+bM, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN+788260+bq+508))) = cv
	cw = 1
	bO = 0
	if cv == bO {
		c = bO
		d = cw
		goto a
	}
	cx = bq + 4
	if cx != 0 {
		bM = bM + cu
		bq = cx
		goto aX
	}
	bP = 156
aY:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+788260+bP)))
	g5 = m.Env.PyObject_Hash(m, g4)
	a = m.M
	if g5 == -1 {
		c = bO
		d = cw
		goto a
	}
	cy = bP + 4
	if cy != 508 {
		bP = cy
		goto aY
	}
	g6 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	cz = 1
	aO = m.Env.PyTuple_Pack(m, cz, b)
	a = m.M
	if aO == 0 {
		goto aZ
	}
	cA = m.G1
	cB = Fn3764(m, 0, cA+649360, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[43]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		cE = cB
		goto a0
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cD
	if cD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a1:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[43])))
	cE = g8
a0:
	if cE != 0 {
		goto w
	}
aZ:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto w
	}
	c = cz
	d = 1
	goto a
aV:
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g1+788260+bn+156))) = bp
	cs = bK + cq
	ct = bL + 1
	if ct != 74 {
		bK = cs
		bn = bn + 4
		bL = ct
		goto aU
	}
	goto aW
w:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha != 0 {
		goto c
	}
	bQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	cF = Fn3764(m, hb, bQ+649448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[44]))) = cF
	if cF != 0 {
		goto a2
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		goto c
	}
a2:
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[45])))
	if he == 0 {
		goto a3
	}
	bR = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	hg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[46])))
	hh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	hi = m.Env.PyObject_SetAttr(m, hf, hg, hh)
	a = m.M
	if hi < 0 {
		goto c
	}
a3:
	bS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bS == 0 {
		goto c
	}
	hj = m.G1
	hk = m.Env.PyDict_GetItemString(m, bS, hj+36833)
	a = m.M
	if hk != 0 {
		goto a4
	}
	cG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
	hm = m.Env.PyDict_SetItemString(m, bS, cG+36833, hl)
	a = m.M
	if hm < 0 {
		goto c
	}
a4:
	i = m.G1
	bT = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = i + 788696
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))) = i + 788632
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))) = i + 788616
	hn = Fn3765(m)
	a = m.M
	if hn < 0 {
		goto c
	}
	ho = Fn3766(m)
	a = m.M
	if ho < 0 {
		goto c
	}
	hp = Fn3767(m)
	a = m.M
	if hp < 0 {
		goto c
	}
	hq = Fn3768(m)
	a = m.M
	if hq < 0 {
		goto c
	}
	br = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[54])))
	S = Fn3769(m, hs, br, br)
	a = m.M
	if S == br {
		goto c
	}
	cH = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[37])))
	hu = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, S)
	a = m.M
	if hv < 0 {
		gj = S
		gk = br
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	cK = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	cL = 1
	hx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[54])))
	T = Fn3769(m, hx, b+48, cL)
	a = m.M
	if T != 0 {
		goto a5
	}
	c = cL
	d = 2
	goto a
c:
	gH = 1
	c = gH
	d = gH
	goto a
q:
	b3 = 1
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gF {
		c = b3
		d = bk
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gG
	if gG != 0 {
		c = b3
		d = bk
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	c = b3
	d = bk
	goto a
z:
	c = 1
	d = gE
	goto a
i:
	if bj != 0 {
		bk = bi
		bl = bj
		goto q
	}
	gE = bi
	goto z
r:
	gC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gC {
		bi = bf
		bj = bh
		goto i
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gD
	if gD != 0 {
		bi = bf
		bj = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = bf
	bj = bh
	goto i
j:
	if bd == 0 {
		bi = bc
		bj = be
		goto i
	}
	bf = bc
	bg = bd
	bh = be
	goto r
e:
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gA {
		bc = C
		bd = E
		be = F
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gB
	if gB != 0 {
		bc = C
		bd = E
		be = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bc = C
	bd = E
	be = F
	goto j
k:
	if a9 == 0 {
		bc = a8
		bd = ba
		be = bb
		goto j
	}
	C = a8
	D = a9
	E = ba
	F = bb
	goto e
s:
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gy {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gz
	if gz != 0 {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	a8 = a3
	a9 = a4
	ba = a5
	bb = a7
	goto k
g:
	if aM == 0 {
		a8 = aJ
		a9 = aK
		ba = aL
		bb = aN
		goto k
	}
	a3 = aJ
	a4 = aK
	a5 = aL
	a6 = aM
	a7 = aN
	goto s
A:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	aJ = gt
	aK = gu
	aL = gv
	aM = gw
	aN = gx
	goto g
B:
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gp {
		aJ = by
		aK = bz
		aL = 0
		aM = bA
		aN = bB
		goto g
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gq
	gr = 0
	if gq != 0 {
		aJ = by
		aK = bz
		aL = gr
		aM = bA
		aN = bB
		goto g
	}
	gs = bx
	gt = by
	gu = bz
	gv = gr
	gw = bA
	gx = bB
	goto A
f:
	bx = aF
	by = aG
	bz = aH
	bA = aI
	bB = 0
	goto B
b:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto C
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		gE = g
		goto z
	}
	gn = 0
	aF = f
	aG = g
	aH = gn
	aI = gn
	goto f
x:
	e = gj
	f = gk
	g = 1
	goto b
a5:
	bU = 0
	hy = Fn3770(m, T)
	a = m.M
	if !(bU <= hy) {
		e = T
		f = bU
		g = 2
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cO = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	G = 1
	hA = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[57])))
	H = Fn3769(m, hA, b+48, G)
	a = m.M
	if H == 0 {
		c = G
		d = 3
		goto a
	}
	cP = 3
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[56])))
	U = Fn3771(m, H, hC)
	a = m.M
	if U == 0 {
		e = H
		f = bU
		g = cP
		goto b
	}
	cQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[37])))
	hE = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, U)
	a = m.M
	if !(0 <= hF) {
		e = H
		f = U
		g = cP
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	hG = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[37])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		cW = j
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[37])))
	cW = hI
a6:
	cX = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[59])))
	hL = m.Env.PyDict_SetItem(m, cW, hK, j)
	a = m.M
	if !(cX <= hL) {
		e = j
		f = cX
		g = 5
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[58])))
	k = Fn3772(m, hN)
	a = m.M
	if k == 0 {
		c = G
		d = 7
		goto a
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[60])))
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto a7
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, k, c0)
	a = m.M
	l = hQ
a8:
	if l != 0 {
		goto a9
	}
	bV = k
	bW = 7
	bX = 0
H:
	er = 0
	x = bV
	y = bW
	z = er
	A = bX
	B = er
h:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto ba
	}
	aJ = y
	aK = z
	aL = A
	aM = B
	aN = 0
	goto g
a7:
	hR = m.Env.PyObject_GetAttr(m, k, c0)
	a = m.M
	l = hR
	goto a8
l:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[59])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[36])))
	kK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if f4 == 0 {
		goto bb
	}
	kL = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, b1, f3, 0)
	a = m.M
	f5 = kL
bc:
	f6 = 94
	f7 = 1
	if f5 < 0 {
		c = f7
		d = f6
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[61])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[36])))
	kN = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kN)+76))
	if ga == 0 {
		goto bd
	}
	kO = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, b2, f9, 0)
	a = m.M
	gb = kO
be:
	if gb < 0 {
		c = f7
		d = f6
		goto a
	}
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	gc = 0
	gd = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[37])))
	kR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[62])))
	kS = m.Env.PyDict_SetItem(m, kQ, kR, aE)
	a = m.M
	if kS < gc {
		gj = aE
		gk = gc
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ge {
		goto d
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gf
	if gf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
bf:
	ky = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[63])))
	kz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fM == 0 {
		goto bg
	}
	kA = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, w, fL)
	a = m.M
	aA = kA
bh:
	if aA != 0 {
		goto bi
	}
	a3 = fI
	a4 = fJ
	a5 = 0
	a6 = R
	a7 = w
	goto s
t:
	fK = 0
	a3 = bY
	a4 = bZ
	a5 = fK
	a6 = b0
	a7 = fK
	goto s
bj:
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aj = Fn3774(m, ah, b+52, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if aj != 0 {
		goto bk
	}
	c = h
	d = 62
	goto a
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[46])))
	V = Fn3772(m, hT)
	a = m.M
	if V == 0 {
		bY = 8
		bZ = 0
		b0 = l
		goto t
	}
	c4 = 0
	aP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[64])))
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[65])))
	hW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[37])))
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[66])))
	W = Fn3773(m, aP+649168, hU, c4, hV, hW, hX)
	a = m.M
	if W == 0 {
		x = V
		y = 9
		z = 0
		A = c4
		B = l
		goto h
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bs = Fn3774(m, l, b+48|4, -2147483645)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if bs == 0 {
		c = G
		d = 7
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
O:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[58])))
	n = Fn3772(m, h2)
	a = m.M
	if n == 0 {
		c = G
		d = 14
		goto a
	}
	h3 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[60])))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if de == 0 {
		goto bl
	}
	h5 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	o = h5
bm:
	if o != 0 {
		goto bn
	}
	df = 0
	C = 14
	D = n
	E = df
	F = df
	goto e
bl:
	h6 = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	o = h6
	goto bm
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[46])))
	X = Fn3772(m, h8)
	a = m.M
	if X == 0 {
		bV = o
		bW = 15
		bX = 0
		goto H
	}
	di = 0
	aQ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[64])))
	ia = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[65])))
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[37])))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[68])))
	Y = Fn3773(m, aQ+649184, h9, di, ia, ib, ic)
	a = m.M
	if Y == 0 {
		x = o
		y = 16
		z = X
		A = di
		B = 0
		goto h
	}
	id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bt = Fn3774(m, o, b+48|4, -2147483645)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto S
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if bt == 0 {
		c = G
		d = 14
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
T:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[59])))
	Z = Fn3772(m, ii)
	a = m.M
	if Z == 0 {
		c = G
		d = 18
		goto a
	}
	dr = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[70])))
	ds = m.Env.PySequence_Contains(m, Z, ik)
	a = m.M
	if !(dr <= ds) {
		e = Z
		f = dr
		g = 18
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto U
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	h = 1
	if ds != h {
		goto m
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[58])))
	p = Fn3772(m, im)
	a = m.M
	if p != 0 {
		goto bo
	}
	c = h
	d = 19
	goto a
m:
	dK = 0
	aS = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[71])))
	iB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
	iC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	iD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
	I = Fn3773(m, aS+649216, iA, dK, iB, iC, iD)
	a = m.M
	if I != 0 {
		goto bp
	}
	c = h
	d = 24
	goto a
bo:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[60])))
	io = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dw == 0 {
		goto bq
	}
	ip = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, p, dv)
	a = m.M
	q = ip
br:
	if q != 0 {
		goto bs
	}
	dx = 0
	aF = p
	aG = 19
	aH = dx
	aI = dx
	goto f
bq:
	iq = m.Env.PyObject_GetAttr(m, p, dv)
	a = m.M
	q = iq
	goto br
bs:
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[46])))
	aa = Fn3772(m, is)
	a = m.M
	if aa == 0 {
		dA = 0
		C = 20
		D = q
		E = dA
		F = dA
		goto e
	}
	dB = 0
	aR = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[64])))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[65])))
	iv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[37])))
	iw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[73])))
	ab = Fn3773(m, aR+649200, it, dB, iu, iv, iw)
	a = m.M
	if ab == 0 {
		aF = aa
		aG = 21
		aH = q
		aI = dB
		goto f
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bu = Fn3774(m, q, b+48|4, -2147483645)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto X
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if bu == 0 {
		c = h
		d = 19
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto m
bp:
	iE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dL = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[37])))
	iG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[71])))
	iH = m.Env.PyDict_SetItem(m, iF, iG, I)
	a = m.M
	if !(0 <= iH) {
		e = I
		f = dK
		g = 24
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	dO = 0
	aT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[65])))
	iK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	iL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[76])))
	J = Fn3773(m, aT+649232, iI, dO, iJ, iK, iL)
	a = m.M
	if J == 0 {
		c = h
		d = 36
		goto a
	}
	iM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dP = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[37])))
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[75])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, J)
	a = m.M
	if !(0 <= iP) {
		e = J
		f = dO
		g = 36
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto aa
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	dS = 0
	aU = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	iR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[65])))
	iS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[37])))
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	K = Fn3773(m, aU+649248, iQ, dS, iR, iS, iT)
	a = m.M
	if K == 0 {
		c = h
		d = 50
		goto a
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dT = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[37])))
	iW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[61])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, K)
	a = m.M
	if !(0 <= iX) {
		e = K
		f = dS
		g = 50
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		goto ab
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[61])))
	L = Fn3772(m, iZ)
	a = m.M
	if L == 0 {
		c = h
		d = 56
		goto a
	}
	dW = 0
	dX = 56
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[54])))
	r = Fn3772(m, i1)
	a = m.M
	if r == 0 {
		dY = 0
		x = L
		y = dX
		z = dW
		A = dY
		B = dY
		goto h
	}
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[65])))
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if d0 == 0 {
		goto bt
	}
	i4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, r, dZ)
	a = m.M
	ac = i4
bu:
	if ac != 0 {
		goto bv
	}
	x = L
	y = dX
	z = dW
	A = r
	B = 0
	goto h
bt:
	i5 = m.Env.PyObject_GetAttr(m, r, dZ)
	a = m.M
	ac = i5
	goto bu
bv:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = Fn3774(m, L, b+52, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto ae
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if ad == 0 {
		c = h
		d = 56
		goto a
	}
	d7 = 0
	bv = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[78])))
	ae = Fn3773(m, bv+649264, d8, d7, d8, i6, i7)
	a = m.M
	if ae == 0 {
		bY = 56
		bZ = d7
		b0 = ad
		goto t
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	af = Fn3774(m, ad, b+52, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d9 {
		goto af
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ea
	if ea != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	eb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eb {
		goto ag
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ec
	if ec != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	if af == 0 {
		c = h
		d = 56
		goto a
	}
	ed = 0
	ee = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[37])))
	ja = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[65])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, af)
	a = m.M
	if !(ed <= jb) {
		e = af
		f = ed
		g = 56
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[61])))
	N = Fn3772(m, jd)
	a = m.M
	if N == 0 {
		c = h
		d = 62
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[54])))
	s = Fn3772(m, jf)
	a = m.M
	if s == 0 {
		bk = 62
		bl = N
		goto q
	}
	jg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[79])))
	jh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if ei == 0 {
		goto bw
	}
	ji = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	ag = ji
bx:
	if ag != 0 {
		goto by
	}
	ej = 0
	bx = s
	by = 62
	bz = ej
	bA = ej
	bB = N
	goto B
bw:
	jj = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	ag = jj
	goto bx
by:
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn3774(m, N, b+52, -2147483647)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	if ah == 0 {
		c = h
		d = 62
		goto a
	}
	eq = 0
	aV = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[65])))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[37])))
	jn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	ai = Fn3773(m, aV+649280, jk, eq, jl, jm, jn)
	a = m.M
	if ai != 0 {
		goto bj
	}
	bV = ah
	bW = 62
	bX = eq
	goto H
bk:
	ew = 0
	ex = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[37])))
	jq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[79])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, aj)
	a = m.M
	if !(ew <= jr) {
		e = aj
		f = ew
		g = 62
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[59])))
	ak = Fn3772(m, jt)
	a = m.M
	if ak == 0 {
		c = h
		d = 68
		goto a
	}
	eA = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[70])))
	eB = m.Env.PySequence_Contains(m, ak, jv)
	a = m.M
	if !(eA <= eB) {
		e = ak
		f = eA
		g = 68
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	aW = 1
	if eB != aW {
		goto n
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[61])))
	O = Fn3772(m, jx)
	a = m.M
	if O != 0 {
		goto bz
	}
	c = aW
	d = 69
	goto a
n:
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[59])))
	ap = Fn3772(m, jN)
	a = m.M
	if ap != 0 {
		goto bA
	}
	c = aW
	d = 75
	goto a
bz:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[54])))
	t = Fn3772(m, jz)
	a = m.M
	if t == 0 {
		bf = 69
		bg = O
		bh = 0
		goto r
	}
	jA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[70])))
	jB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eF == 0 {
		goto bB
	}
	jC = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, t, eE)
	a = m.M
	al = jC
bC:
	if al != 0 {
		goto bD
	}
	C = 69
	D = t
	E = O
	F = 0
	goto e
bB:
	jD = m.Env.PyObject_GetAttr(m, t, eE)
	a = m.M
	al = jD
	goto bC
bD:
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = Fn3774(m, O, b+52, -2147483647)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if am == 0 {
		c = aW
		d = 69
		goto a
	}
	aX = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[70])))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[65])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[37])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[81])))
	an = Fn3773(m, aX+649296, jE, 0, jF, jG, jH)
	a = m.M
	if an == 0 {
		bk = 69
		bl = am
		goto q
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ao = Fn3774(m, am, b+52, -2147483647)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto aq
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ar:
	if ao == 0 {
		c = aW
		d = 69
		goto a
	}
	eQ = 0
	eR = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[37])))
	jK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[70])))
	jL = m.Env.PyDict_SetItem(m, jJ, jK, ao)
	a = m.M
	if !(eQ <= jL) {
		e = ao
		f = eQ
		g = 69
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto n
bA:
	eU = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[82])))
	eV = m.Env.PySequence_Contains(m, ap, jP)
	a = m.M
	if !(eU <= eV) {
		e = ap
		f = eU
		g = 75
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	aY = 1
	if eV != aY {
		goto o
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[61])))
	P = Fn3772(m, jR)
	a = m.M
	if P != 0 {
		goto bE
	}
	c = aY
	d = 76
	goto a
o:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[59])))
	au = Fn3772(m, j7)
	a = m.M
	if au != 0 {
		goto bF
	}
	c = aY
	d = 81
	goto a
bE:
	eY = 76
	eZ = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[54])))
	u = Fn3772(m, jT)
	a = m.M
	if u == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = 0
		goto f
	}
	jU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[82])))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if e1 == 0 {
		goto bG
	}
	jW = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, u, e0)
	a = m.M
	aq = jW
bH:
	if aq == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = u
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto at
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = Fn3774(m, P, b+52, -2147483647)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto au
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5
	if e5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		goto av
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if ar != 0 {
		goto bI
	}
	c = aY
	d = 76
	goto a
bG:
	jX = m.Env.PyObject_GetAttr(m, u, e0)
	a = m.M
	aq = jX
	goto bH
bI:
	e8 = 0
	aZ = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[82])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[83])))
	as = Fn3773(m, aZ+649312, jY, e8, jZ, j0, j1)
	a = m.M
	if as == 0 {
		bf = 76
		bg = ar
		bh = e8
		goto r
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	at = Fn3774(m, ar, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aw
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto ax
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fc
	if fc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if at == 0 {
		c = aY
		d = 76
		goto a
	}
	fd = 0
	fe = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[37])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[82])))
	j5 = m.Env.PyDict_SetItem(m, j3, j4, at)
	a = m.M
	if !(fd <= j5) {
		e = at
		f = fd
		g = 76
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto o
bF:
	fh = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[84])))
	fi = m.Env.PySequence_Contains(m, au, j9)
	a = m.M
	if !(fh <= fi) {
		e = au
		f = fh
		g = 81
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	a0 = 1
	if fi != a0 {
		goto p
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[61])))
	Q = Fn3772(m, kb)
	a = m.M
	if Q != 0 {
		goto bJ
	}
	c = a0
	d = 82
	goto a
p:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[59])))
	az = Fn3772(m, kr)
	a = m.M
	if az != 0 {
		goto bK
	}
	c = a0
	d = 88
	goto a
bJ:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[54])))
	v = Fn3772(m, kd)
	a = m.M
	if v == 0 {
		fl = 0
		C = 82
		D = Q
		E = fl
		F = fl
		goto e
	}
	ke = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[84])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fn == 0 {
		goto bL
	}
	kg = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, v, fm)
	a = m.M
	av = kg
bM:
	if av != 0 {
		goto bN
	}
	fo = 0
	x = v
	y = 82
	z = Q
	A = fo
	B = fo
	goto h
bL:
	kh = m.Env.PyObject_GetAttr(m, v, fm)
	a = m.M
	av = kh
	goto bM
bN:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto az
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = Fn3774(m, Q, b+52, -2147483647)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aA
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if aw == 0 {
		c = a0
		d = 82
		goto a
	}
	fv = 0
	a1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[84])))
	kj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[65])))
	kk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	kl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
	ax = Fn3773(m, a1+649328, ki, fv, kj, kk, kl)
	a = m.M
	if ax == 0 {
		aF = aw
		aG = 82
		aH = 0
		aI = fv
		goto f
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ay = Fn3774(m, aw, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aD
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	if ay == 0 {
		c = a0
		d = 82
		goto a
	}
	fA = 0
	fB = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[37])))
	ko = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[84])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, ay)
	a = m.M
	if !(fA <= kp) {
		e = ay
		f = fA
		g = 82
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bK:
	fE = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[63])))
	fF = m.Env.PySequence_Contains(m, az, kt)
	a = m.M
	if !(fE <= fF) {
		e = az
		f = fE
		g = 88
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	bw = 1
	if fF != bw {
		goto l
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[61])))
	R = Fn3772(m, kv)
	a = m.M
	if R == 0 {
		c = bw
		d = 89
		goto a
	}
	fI = 89
	fJ = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[54])))
	w = Fn3772(m, kx)
	a = m.M
	if w != 0 {
		goto bf
	}
	bY = fI
	bZ = fJ
	b0 = R
	goto t
bg:
	kB = m.Env.PyObject_GetAttr(m, w, fL)
	a = m.M
	aA = kB
	goto bh
bi:
	fN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fN {
		goto aF
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fO
	if fO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = Fn3774(m, R, b+52, -2147483647)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	if aB == 0 {
		c = bw
		d = 89
		goto a
	}
	fT = 0
	a2 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[63])))
	kD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[65])))
	kE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	kF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	aC = Fn3773(m, a2+649344, kC, fT, kD, kE, kF)
	a = m.M
	if aC == 0 {
		C = 89
		D = aB
		E = 0
		F = fT
		goto e
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aD = Fn3774(m, aB, b+52, -2147483647)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fU {
		goto aI
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	if fV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	fW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	if aD == 0 {
		c = bw
		d = 89
		goto a
	}
	fY = 0
	fZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[37])))
	kI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[63])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aD)
	a = m.M
	if !(fY <= kJ) {
		e = aD
		f = fY
		g = 89
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto l
bb:
	kM = m.Env.PyObject_SetAttr(m, b1, f3, int32(0))
	a = m.M
	f5 = kM
	goto bc
bd:
	kP = m.Env.PyObject_SetAttr(m, b2, f9, int32(0))
	a = m.M
	gb = kP
	goto be
ba:
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	gi = 0
	if gh != 0 {
		aJ = y
		aK = z
		aL = A
		aM = B
		aN = gi
		goto g
	}
	gs = x
	gt = y
	gu = z
	gv = A
	gw = B
	gx = gi
	goto A
aO:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX != 0 {
		goto d
	}
	kY = m.G1
	kZ = m.G3
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	m.Env.PyErr_SetString(m, k0, kY+36828)
	a = m.M
	goto d
aQ:
	gM = 0
	goto aR
}
func Fn7479(m *base.Module) int32 {
	a := m.M
	var ci, b, aL, c, G, cj, ck, cl, cm, cn, aM, H, co, cp, cq, cr int32
	var cs, aN, I, ct, cu, cv, cw, cx, aO, J, cy, cz, cA, cB, cC, aP int32
	var K, cD, cE, cF, cG, cH, aQ, i, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aR, Z, cS, cT, cU, cV, aS, B, cW, cX, cY, cZ, c0, c1 int32
	var aT, u, c2, c3, c4, c5, c6, c7, c8, aU, L, c9, da, db, dc, dd int32
	var aV, aa, de, df, dg, dh, aW, ab, di, dj, dk, dl, aX, C, dm, dn int32
	var do, dp, dq, dr, aY, j, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var aZ, a0, aC, dC, dD, dE, a1, f, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, a2, D, dS, dT, dU, dV, dW, dX, a3, N, dY int32
	var dZ, d0, d1, d2, a4, ac, d3, d4, d5, d6, a5, O, d7, d8, d9, ea int32
	var eb, a6, q, ec, ed, ee, ef, eg, eh, ei, ej, a7, a8, aD, ek, el int32
	var em, a9, ba, aE, en, eo, ep, bb, bc, aF, eq, er, es, bd, be, aG int32
	var et, eu, ev, bf, bg, aH, ew, ex, ey, bh, n, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, bi, h, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, bj, k, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bk, r, e3 int32
	var e4, e5, e6, e7, e8, e9, bl, E, fa, fb, fc, fd, fe, ff, bm, ad int32
	var fg, fh, fi, fj, bn, P, fk, fl, fm, fn, fo, bo, v, fp, fq, fr int32
	var fs, ft, fu, bp, Q, fv, fw, fx, fy, fz, bq, o, fA, fB, fC, fD int32
	var fE, br, fF, fG, fH, bs, ae, fI, fJ, fK, fL, bt, s, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, bu, af, fU, fV, fW, fX, bv, d, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, bw, gb, gc, gd, ge, gf int32
	var bx, e, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, aI, gs, gt int32
	var gu, gv, gw, by, g, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, bz, F, gK, gL, gM, gN, gO, gP, bA, w, gQ, gR, gS, gT int32
	var gU, gV, gW, bB, ag, gX, gY, gZ, g0, bC, x, g1, g2, g3, g4, g5 int32
	var g6, g7, bD, ah, g8, g9, ha, hb, bE, ai, hc, hd, he, hf, bF, aj int32
	var hg, hh, hi, hj, bG, ak, hk, hl, hm, hn, bH, al, ho, hp, hq, hr int32
	var bI, am, hs, ht, hu, hv, bJ, an, hw, hx, hy, hz, bK, ao, hA, hB int32
	var hC, hD, bL, ap, hE, hF, hG, hH, bM, aq, hI, hJ, hK, hL, bN, ar int32
	var hM, hN, hO, hP, bO, as, hQ, hR, hS, hT, bP, at, hU, hV, hW, hX int32
	var bQ, R, hY, hZ, h0, h1, h2, bR, S, h3, h4, h5, h6, h7, bS, T int32
	var h8, h9, ia, ib, ic, bT, U, id, ie, ig, ih, ii, bU, V, ij, ik int32
	var il, im, in, bV, W, io, ip, iq, ir, is, bW, au, it, iu, iv, iw int32
	var bX, X, ix, iy, iz, iA, iB, bY, av, iC, iD, iE, iF, bZ, Y, iG int32
	var iH, iI, iJ, iK, b0, aw, iL, iM, iN, iO, b1, y, iP, iQ, iR, iS int32
	var iT, iU, iV, b2, z, iW, iX, iY, iZ, i0, i1, i2, b3, ax, i3, i4 int32
	var i5, i6, b4, p, i7, i8, i9, ja, jb, jc, jd, je, jf, b5, l, jg int32
	var jh, ji, jj, jk, jl, b6, jm, jn, jo, b7, t, jp, jq, jr, js, jt int32
	var ju, jv, jw, b8, ay, jx, jy, jz, jA, b9, az, jB, jC, jD, jE, ca int32
	var A, jF, jG, jH, jI, jJ, jK, jL, cb, aA, jM, jN, jO, jP, cc, cd int32
	var ce, aJ, cf, aK, cg, ch, aB int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9 int64
	ci = m.G0
	b = ci - 720
	m.G0 = b
	aL = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aB = aL
		goto b
	}
	G = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ck
	jQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jQ
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	aM = Fn7510(m, b+632, b+640, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93]))) = aM
	if aM == 0 {
		goto a
	}
	H = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cp
	jR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jR
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	aN = Fn7510(m, b+624, b+640, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99]))) = aN
	if aN == 0 {
		goto a
	}
	I = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cu
	jS = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jS
	cv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[102])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	aO = Fn7510(m, b+616, b+640, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cz
	jT = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jT
	cA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	aP = Fn7510(m, b+608, b+640, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108]))) = aP
	if aP == 0 {
		goto a
	}
	K = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cE
	jU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jU
	cF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[90])))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	aQ = Fn7510(m, b+600, b+640, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	jV = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jV
	aR = Fn7510(m, b+592, b+640, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))) = aR
	if aR == 0 {
		goto a
	}
	Z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cS
	jW = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jW
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[90])))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[127])))
	aS = Fn7510(m, b+584, b+640, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[128]))) = aS
	if aS == 0 {
		goto a
	}
	B = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cY
	jX = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jX
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	aT = Fn7510(m, b+576, b+640, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134]))) = aT
	if aT == 0 {
		goto a
	}
	u = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = c5
	jY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jY
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	aU = Fn7510(m, b+568, b+640, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = da
	jZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jZ
	db = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	aV = Fn7510(m, b+560, b+640, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147]))) = aV
	if aV == 0 {
		goto a
	}
	aa = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = de
	j0 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j0
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	aW = Fn7510(m, b+552, b+640, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150]))) = aW
	if aW == 0 {
		goto a
	}
	ab = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = di
	j1 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j1
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[152])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	aX = Fn7510(m, b+544, b+640, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154]))) = aX
	if aX == 0 {
		goto a
	}
	C = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = do
	j2 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j2
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159])))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	aY = Fn7510(m, b+536, b+640, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	j3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j3
	aZ = Fn7510(m, b+528, b+640, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a0
	aC = m.G1
	j4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j4
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
	dD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[170])))
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[171])))
	a1 = Fn7510(m, b+520, b+640, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172]))) = a1
	if a1 == a0 {
		goto a
	}
	f = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dO
	j5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j5
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	a2 = Fn7510(m, b+512, b+640, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dU
	j6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j6
	dV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	a3 = Fn7510(m, b+504, b+640, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dZ
	j7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j7
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[189])))
	a4 = Fn7510(m, b+496, b+640, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[190]))) = a4
	if a4 == 0 {
		goto a
	}
	ac = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d3
	j8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j8
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[193])))
	a5 = Fn7510(m, b+488, b+640, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[194]))) = a5
	if a5 == 0 {
		goto a
	}
	O = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = d8
	j9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j9
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[90])))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[196])))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[197])))
	a6 = Fn7510(m, b+480, b+640, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[198]))) = a6
	if a6 == 0 {
		goto a
	}
	q = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eg
	ka = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ka
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	a7 = Fn7510(m, b+472, b+640, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a8
	aD = m.G1
	kb = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kb
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[90])))
	el = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[205])))
	em = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	a9 = Fn7510(m, b+464, b+640, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[207]))) = a9
	if a9 == a8 {
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ba
	aE = m.G1
	kc = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kc
	en = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[90])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[209])))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[206])))
	bb = Fn7510(m, b+456, b+640, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[210]))) = bb
	if bb == ba {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bc
	aF = m.G1
	kd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kd
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[90])))
	er = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[212])))
	es = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[213])))
	bd = Fn7510(m, b+448, b+640, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[214]))) = bd
	if bd == bc {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = be
	aG = m.G1
	ke = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ke
	et = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	eu = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[216])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217])))
	bf = Fn7510(m, b+440, b+640, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218]))) = bf
	if bf == be {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bg
	aH = m.G1
	kf = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kf
	ew = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[90])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[220])))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[217])))
	bh = Fn7510(m, b+432, b+640, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[221]))) = bh
	if bh == bg {
		goto a
	}
	n = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	kg = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	eF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	bi = Fn7510(m, b+424, b+640, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226]))) = bi
	if bi == 0 {
		goto a
	}
	h = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	kh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	bj = Fn7510(m, b+416, b+640, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))) = bj
	if bj == 0 {
		goto a
	}
	k = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	ki = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ki
	bk = Fn7510(m, b+408, b+640, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234]))) = bk
	if bk == 0 {
		goto a
	}
	r = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = e5
	kj = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = kj
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = e6
	kk = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kk
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[238])))
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	bl = Fn7510(m, b+400, b+640, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fc
	kl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kl
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[244])))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	bm = Fn7510(m, b+392, b+640, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246]))) = bm
	if bm == 0 {
		goto a
	}
	ad = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fg
	km = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = km
	fh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[248])))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[249])))
	bn = Fn7510(m, b+384, b+640, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[250]))) = bn
	if bn == 0 {
		goto a
	}
	P = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fl
	kn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kn
	fm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[90])))
	fn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[253])))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[254])))
	bo = Fn7510(m, b+376, b+640, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[255]))) = bo
	if bo == 0 {
		goto a
	}
	v = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fr
	ko = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kp
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	ft = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	bp = Fn7510(m, b+368, b+640, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258]))) = bp
	if bp == 0 {
		goto a
	}
	Q = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fw
	kq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kq
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	bq = Fn7510(m, b+360, b+640, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[262]))) = bq
	if bq == 0 {
		goto a
	}
	o = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = br
	kr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kr
	fF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	fH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	bs = Fn7510(m, b+352, b+640, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267]))) = bs
	if bs == 0 {
		goto a
	}
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fI
	ks = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ks
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[90])))
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[269])))
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[270])))
	bt = Fn7510(m, b+344, b+640, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[271]))) = bt
	if bt == 0 {
		goto a
	}
	s = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fQ
	kt = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kt
	fR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	fS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276])))
	fT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277])))
	bu = Fn7510(m, b+336, b+640, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278]))) = bu
	if bu == 0 {
		goto a
	}
	af = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fU
	ku = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[248])))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[280])))
	bv = Fn7510(m, b+328, b+640, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[281]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ga
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bw
	gb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = gc
	kv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kv
	gd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	bx = Fn7510(m, b+320, b+640, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292]))) = bx
	if bx == 0 {
		goto a
	}
	e = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gr
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = aI
	gs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = aI
	kw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kw
	gu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	by = Fn7510(m, b+312, b+640, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296]))) = by
	if by == 0 {
		goto a
	}
	g = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gG
	kx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kx
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	bz = Fn7510(m, b+304, b+640, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gM
	ky = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ky
	gN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[302])))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[303])))
	bA = Fn7510(m, b+296, b+640, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[304]))) = bA
	if bA == 0 {
		goto a
	}
	w = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gT
	kz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kz
	gU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	gV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308])))
	gW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[309])))
	bB = Fn7510(m, b+288, b+640, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[310]))) = bB
	if bB == 0 {
		goto a
	}
	ag = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gX
	kA = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kA
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[269])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[312])))
	bC = Fn7510(m, b+280, b+640, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[313]))) = bC
	if bC == 0 {
		goto a
	}
	x = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = g4
	kB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kB
	g5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	g6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276])))
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[315])))
	bD = Fn7510(m, b+272, b+640, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316]))) = bD
	if bD == 0 {
		goto a
	}
	ah = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g8
	kC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kC
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[318])))
	bE = Fn7510(m, b+264, b+640, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[319]))) = bE
	if bE == 0 {
		goto a
	}
	ai = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hc
	kD = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD
	hd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	he = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[253])))
	hf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[321])))
	bF = Fn7510(m, b+256, b+640, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[322]))) = bF
	if bF == 0 {
		goto a
	}
	aj = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hg
	kE = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kE
	hh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[248])))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[315])))
	bG = Fn7510(m, b+248, b+640, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[324]))) = bG
	if bG == 0 {
		goto a
	}
	ak = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hk
	kF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kF
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[326])))
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[327])))
	bH = Fn7510(m, b+240, b+640, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[328]))) = bH
	if bH == 0 {
		goto a
	}
	al = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ho
	kG = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kG
	hp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	hq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[284])))
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[327])))
	bI = Fn7510(m, b+232, b+640, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[330]))) = bI
	if bI == 0 {
		goto a
	}
	am = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hs
	kH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kH
	ht = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[286])))
	hv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[327])))
	bJ = Fn7510(m, b+224, b+640, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[332]))) = bJ
	if bJ == 0 {
		goto a
	}
	an = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hw
	kI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kI
	hx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	hy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[334])))
	hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[335])))
	bK = Fn7510(m, b+216, b+640, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[336]))) = bK
	if bK == 0 {
		goto a
	}
	ao = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hA
	kJ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kJ
	hB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[90])))
	hC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[338])))
	hD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[315])))
	bL = Fn7510(m, b+208, b+640, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[339]))) = bL
	if bL == 0 {
		goto a
	}
	ap = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hE
	kK = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kK
	hF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	hG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[341])))
	hH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[342])))
	bM = Fn7510(m, b+200, b+640, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[343]))) = bM
	if bM == 0 {
		goto a
	}
	aq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hI
	kL = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kL
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	hK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[282])))
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[345])))
	bN = Fn7510(m, b+192, b+640, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[346]))) = bN
	if bN == 0 {
		goto a
	}
	ar = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hM
	kM = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kM
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[348])))
	bO = Fn7510(m, b+184, b+640, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[349]))) = bO
	if bO == 0 {
		goto a
	}
	as = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hQ
	kN = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kN
	hR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[351])))
	hT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[327])))
	bP = Fn7510(m, b+176, b+640, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[352]))) = bP
	if bP == 0 {
		goto a
	}
	at = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hU
	kO = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kO
	hV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	hW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[354])))
	hX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[318])))
	bQ = Fn7510(m, b+168, b+640, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[355]))) = bQ
	if bQ == 0 {
		goto a
	}
	R = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hZ
	kP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kP
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90])))
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[357])))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[358])))
	bR = Fn7510(m, b+160, b+640, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[359]))) = bR
	if bR == 0 {
		goto a
	}
	S = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h4
	kQ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kQ
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[90])))
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[361])))
	h7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[362])))
	bS = Fn7510(m, b+152, b+640, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363]))) = bS
	if bS == 0 {
		goto a
	}
	T = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h9
	kR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kR
	ia = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	ib = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[366])))
	ic = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[367])))
	bT = Fn7510(m, b+144, b+640, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[368]))) = bT
	if bT == 0 {
		goto a
	}
	U = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ie
	kS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kS
	ig = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[90])))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[370])))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[371])))
	bU = Fn7510(m, b+136, b+640, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[372]))) = bU
	if bU == 0 {
		goto a
	}
	V = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ik
	kT = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kT
	il = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	im = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[374])))
	in = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[375])))
	bV = Fn7510(m, b+128, b+640, il, im, in, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[376]))) = bV
	if bV == 0 {
		goto a
	}
	W = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ip
	kU = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kU
	iq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[378])))
	is = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[379])))
	bW = Fn7510(m, b+120, b+640, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[380]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = it
	kV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kV
	iu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[90])))
	iv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[382])))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[318])))
	bX = Fn7510(m, b+112, b+640, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[383]))) = bX
	if bX == 0 {
		goto a
	}
	X = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iy
	kW = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kW
	iz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	iA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[385])))
	iB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[358])))
	bY = Fn7510(m, b+104, b+640, iz, iA, iB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[386]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iC
	kX = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kX
	iD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[90])))
	iE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[388])))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[389])))
	bZ = Fn7510(m, b+96, b+640, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[390]))) = bZ
	if bZ == 0 {
		goto a
	}
	Y = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iH
	kY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kY
	iI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[393])))
	iK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[394])))
	b0 = Fn7510(m, b+88, b+640, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[395]))) = b0
	if b0 == 0 {
		goto a
	}
	aw = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iL
	kZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	iN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[397])))
	iO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[318])))
	b1 = Fn7510(m, b+80, b+640, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[398]))) = b1
	if b1 == 0 {
		goto a
	}
	y = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iS
	k0 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k0
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[402])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[403])))
	b2 = Fn7510(m, b+72, b+640, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[404]))) = b2
	if b2 == 0 {
		goto a
	}
	z = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iZ
	k1 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k1
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	i1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[408])))
	i2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[409])))
	b3 = Fn7510(m, b+64, b+640, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[410]))) = b3
	if b3 == 0 {
		goto a
	}
	ax = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i3
	k2 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[90])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[412])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[342])))
	b4 = Fn7510(m, b+56, b+640, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[413]))) = b4
	if b4 == 0 {
		goto a
	}
	p = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	k3 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k3
	jd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	je = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	jf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[416])))
	b5 = Fn7510(m, b+48, b+640, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[417]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jl
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = b6
	jm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	jn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[422])))
	jo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[423])))
	k4 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k4
	b7 = Fn7510(m, b+40, b+640, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[425]))) = b7
	if b7 == 0 {
		goto a
	}
	t = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jt
	k5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k5
	ju = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	jv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[427])))
	jw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[428])))
	b8 = Fn7510(m, b+32, b+640, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[429]))) = b8
	if b8 == 0 {
		goto a
	}
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jx
	k6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k6
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[431])))
	b9 = Fn7510(m, b+24, b+640, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[432]))) = b9
	if b9 == 0 {
		goto a
	}
	az = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jB
	k7 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k7
	jC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	jD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[269])))
	jE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[434])))
	ca = Fn7510(m, b+16, b+640, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[435]))) = ca
	if ca == 0 {
		goto a
	}
	A = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jI
	k8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k8
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	jK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[276])))
	jL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[437])))
	cb = Fn7510(m, b+8, b+640, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[438]))) = cb
	if cb == 0 {
		goto a
	}
	aA = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jM
	k9 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b))) = k9
	jN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	jO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[244])))
	jP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[440])))
	cc = Fn7510(m, b, b+640, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[441]))) = cc
	if cc == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		aB = 0
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	aJ = 0
	if ce == aJ {
		ch = aJ
		goto c
	}
	aB = aJ
b:
	m.G0 = b + 720
	return aB
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = ch
	goto b
a:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		aB = aL
		goto b
	}
	aK = -1
	cg = cf + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		aB = aK
		goto b
	}
	ch = aK
	goto c
}
func Fn8141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, Z, gx, aT, aU, bI, aV, bJ, aW, bK, aX, bL, aY, bM, aZ int32
	var bN, a0, gy, gz, gA, gB, bO, gC, gD, gE, gF, bP, gG, gH, gI, gJ int32
	var bQ, gK, gL, bR, gM, ar, bS, a1, bT, gN, bU, gO, bV, a2, bW, gP int32
	var bX, gQ, bY, a3, bZ, gR, b0, gS, b1, a4, gT, as, gU, gV, gW, at int32
	var b2, b3, a5, b4, a6, b5, a7, b6, a8, b7, au, b8, b9, a9, ca, gX int32
	var cb, gY, cc, gZ, g0, g1, g2, cd, g3, g4, g5, g6, ce, g7, g8, cf int32
	var g9, av, cg, ba, ch, ha, ci, hb, cj, bb, ck, hc, cl, hd, cm, bc int32
	var cn, he, co, hf, cp, w, aa, p, ab, Q, hg, c, f, cq, cr, hh int32
	var hi, hj, hk, hl, hm, hn, R, ho, cs, ct, cu, hp, hq, hr, aw, cv int32
	var cw, ax, cx, cy, ay, cz, cA, az, cB, cC, aA, cD, cE, aB, cF, cG int32
	var aC, cH, cI, cJ, hs, ht, cK, hu, cL, hv, cM, hw, e, hx, hy, hz int32
	var hA, cN, cO, cP, hB, hC, cQ, cR, cS, hD, bd, aD, be, cT, cU, hE int32
	var bf, hF, ac, cV, cW, hG, hH, hI, cX, r, hJ, hK, bg, bh, cY, cZ int32
	var c0, c1, ad, S, c2, c3, hL, hM, x, c4, c5, c6, c7, c8, c9, hN int32
	var T, hO, bi, I, hP, da, bj, db, bk, dc, hQ, J, K, L, hR, dd int32
	var hS, de, hT, hU, n, df, bl, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, aE, s, dh, h7, h8, di, dj, h9, dk, U, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, bm, bn, bo, ia int32
	var ib, ic, aF, dz, dA, dB, g, d, id, dC, ie, dD, ig, ih, dE, ii int32
	var dF, ij, dG, ik, il, dH, im, dI, in, dJ, io, ip, dK, iq, dL, ir int32
	var dM, is, it, dN, iu, iv, iw, ix, dO, dP, iy, bp, iz, ae, dQ, dR int32
	var iA, iB, iC, dS, t, iD, iE, bq, br, dT, dU, dV, dW, dX, af, dY int32
	var V, dZ, y, d0, d1, d2, d3, iF, d4, iG, d5, iH, iI, z, d6, d7 int32
	var iJ, d8, iK, d9, iL, iM, ea, eb, ec, ed, ee, iN, bs, iO, ag, ef int32
	var eg, iP, iQ, iR, eh, u, iS, iT, bt, bu, ei, ej, ek, el, em, ah int32
	var en, W, eo, q, ep, eq, er, es, iU, iV, iW, iX, et, eu, ev, ew int32
	var ex, iY, iZ, aG, i0, i1, ai, ey, ez, i2, eA, i3, eB, i4, i5, eC int32
	var i6, eD, i7, eE, i8, i9, eF, ja, eG, jb, eH, jc, jd, je, jf, eI int32
	var eJ, jg, bv, jh, aj, eK, eL, ji, jj, jk, eM, o, jl, jm, jn, jo int32
	var eN, eO, eP, eQ, jp, eR, jq, eS, jr, js, jt, ju, eT, eU, jv, jw int32
	var A, jx, jy, bw, bx, eV, eW, eX, eY, ak, eZ, e0, by, N, e1, e2 int32
	var jz, e3, jA, e4, jB, jC, e5, e6, e7, e8, jD, jE, B, jF, jG, bz int32
	var bA, e9, fa, fb, fc, al, fd, fe, bB, O, ff, fg, jH, fh, jI, fi int32
	var jJ, jK, fj, fk, fl, jL, fm, jM, fn, jN, jO, jP, jQ, fo, jR, jS int32
	var C, jT, fp, jU, fq, jV, jW, D, fr, fs, jX, ft, jY, fu, jZ, j0 int32
	var fv, fw, fx, fy, j1, j2, E, j3, j4, bC, bD, fz, fA, fB, fC, fD int32
	var am, fE, bE, P, fF, fG, j5, fH, j6, fI, j7, j8, fJ, fK, fL, j9 int32
	var ka, F, kb, fM, kc, fN, kd, ke, v, fO, fP, kf, kg, bF, bG, fQ int32
	var fR, fS, fT, an, bH, fU, fV, aH, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var G, H, f4, f5, X, Y, f6, f7, l, h, i, j, k, f8, aI, ao int32
	var ap, aJ, f9, ga, gb, gc, gd, ge, aK, gf, gg, aL, gh, gi, aM, gj int32
	var gk, aN, gl, gm, aO, gn, gp, aP, gq, gr, aQ, gs, gt, aR, gu, gv int32
	var aq int32
	var aS, kh, ki, kj, kk int64
	_, _, _ = gW, ho, hr
	gw = m.G0
	b = gw - 160
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Z = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gx
	kh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	if l3 == 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto k
	}
	if aT == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 68419
	ho = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cs = R + 4318
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 1 {
		goto aX
	}
	ct = 6
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	if l2 < 1 {
		goto aZ
	}
	cu = R + 18628
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	hp = m.G13
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, R+88888, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	cJ = m.G1
	Fn7925(m, cJ+67878, 1017, cJ+2114)
	a = m.M
	aq = 0
f:
	m.G0 = b + 160
	return aq
Q:
	if ap == 0 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto s
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gb {
		goto R
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gc
	if gc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gd {
		goto S
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ge
	if ge != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto t
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gf {
		goto t
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gg
	if gg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto u
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gh {
		goto u
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gi
	if gi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto v
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gj {
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gk
	if gk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto w
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gl {
		goto w
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gm
	if gm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto x
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gn {
		goto x
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp
	if gp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto y
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto y
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gs {
		goto z
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gt
	if gt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		aq = ao
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		aq = ao
		goto f
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		aq = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = ao
	goto f
a:
	f8 = m.G1
	Fn7925(m, f8+67878, k, f8+2114)
	a = m.M
	aI = h
	ao = 0
	ap = i
	aJ = j
	goto Q
T:
	hs = m.G5
	if w != hs {
		e = w
		goto U
	}
	ht = m.G5
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK != 0 {
		goto a1
	}
	h = ht
	i = 0
	j = f
	k = 1050
	goto a
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
a2:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a3:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[447])))
	if hi == 0 {
		goto T
	}
	hj = m.G5
	if hg == hj {
		goto T
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[448])))
	hm = m.G50
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	Fn8051(m, hn, hl)
	a = m.M
	h = w
	i = 0
	j = f
	k = 1048
	goto a
J:
	switch l2 + -1 {
	case 0:
		b9 = 0
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto a4
	default:
		goto aU
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto e
K:
	a0 = 0
	gy = m.G1
	gz = Fn8017(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aT, gy+68419, a0)
	a = m.M
	if gz < a0 {
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if gA != 0 {
		goto a5
	}
	gB = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < bO {
		goto a6
	}
	gC = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC))) = bO + 1
a6:
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gD
a5:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gE != 0 {
		goto a7
	}
	gF = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < bP {
		goto a8
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = bP + 1
a8:
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gH
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gI != 0 {
		goto a9
	}
	gJ = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < bQ {
		goto ba
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = bQ + 1
ba:
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		a1 = bR
		goto bb
	}
	gM = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[449])))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	a1 = ar
bb:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		a2 = bT
		goto bd
	}
	gN = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < bU {
		goto be
	}
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(gO))) = bU + 1
be:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	a2 = bV
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		a3 = bW
		goto bf
	}
	gP = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < bX {
		goto bg
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bX + 1
bg:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	a3 = bY
bf:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		a4 = bZ
		goto bh
	}
	gR = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < b0 {
		goto bi
	}
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(gS))) = b0 + 1
bi:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	a4 = b1
bh:
	if l2 != 0 {
		w = a2
		aa = a1
		p = a3
		ab = a4
		goto g
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gT != 0 {
		w = a2
		aa = a1
		p = a3
		ab = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 89434
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, as+88888, b+32)
	a = m.M
	goto k
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto L
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bL + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto M
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto N
P:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto O
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto P
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		cb = b9
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cb = gX
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	if cb != 0 {
		goto bq
	}
	gY = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cc {
		goto br
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cc + 1
br:
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
bq:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g1 != 0 {
		goto bs
	}
	g2 = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < cd {
		goto bt
	}
	g3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g3))) = cd + 1
bt:
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
bs:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if g5 != 0 {
		goto bu
	}
	g6 = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < ce {
		goto bv
	}
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g7))) = ce + 1
bv:
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
bu:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cf != 0 {
		ba = cf
		goto bw
	}
	g9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[449])))
	cg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cg {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cg + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = av
	ba = av
bw:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ch != 0 {
		bb = ch
		goto by
	}
	ha = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < ci {
		goto bz
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = ci + 1
bz:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	bb = cj
by:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ck != 0 {
		bc = ck
		goto bA
	}
	hc = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cl {
		goto bB
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cl + 1
bB:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	bc = cm
bA:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cn != 0 {
		w = bb
		aa = ba
		p = bc
		ab = cn
		goto g
	}
	he = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < co {
		goto bC
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = co + 1
bC:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	w = bb
	aa = ba
	p = bc
	ab = cp
	goto g
W:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b8 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	b9 = au
	goto V
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b7 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	goto W
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	goto X
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	goto Y
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b4 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto Z
aV:
	cs = R + 5029
	goto aW
aX:
	ct = 1
	goto aY
aZ:
	cu = R + 89434
	goto a0
U:
	hx = m.G11
	if f == hx {
		goto aa
	}
	hy = m.G12
	if f == hy {
		goto aa
	}
	hz = m.G5
	if f != hz {
		goto bI
	}
aa:
	hA = m.G11
	cP = base.B2i32(f == hA)
bJ:
	if cP == 0 {
		goto bK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = m.G10
	if hB != hC {
		goto bL
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cQ <= 1073741823 {
		goto bM
	}
	g = 0
	d = f
c:
	id = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[450])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dD == 0 {
		goto bN
	}
	ig = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, c, dC, Q)
	a = m.M
	dE = ig
bO:
	if 0 <= dE {
		goto bP
	}
	h = e
	i = g
	j = d
	k = 1062
	goto a
a1:
	hu = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < cL {
		goto ab
	}
	hv = m.G5
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = cM
	if cM != 0 {
		goto ab
	}
	hw = m.G5
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ab:
	e = cK
	goto U
bI:
	cN = 0
	cO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cN <= cO {
		cP = cO
		goto bJ
	}
	h = e
	i = cN
	j = f
	k = 1051
	goto a
A:
	h = e
	i = 0
	j = f
	k = 1054
	goto a
h:
	h = e
	i = g
	j = d
	k = 1067
	goto a
b:
	h = e
	i = g
	j = d
	k = l
	goto a
i:
	f6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f6 {
		l = Y
		goto b
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f7
	if f7 != 0 {
		l = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = e
	i = g
	j = d
	k = Y
	goto a
d:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		l = H
		goto b
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		l = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = H
	goto b
j:
	i6 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[451])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+76))
	if eE == 0 {
		goto bQ
	}
	i8 = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, ab)
	a = m.M
	eF = i8
bR:
	if 0 <= eF {
		goto bS
	}
	h = e
	i = g
	j = d
	k = 1072
	goto a
ac:
	if ed == 0 {
		goto ad
	}
	ee = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[452])))
	bs = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[453])))
	iO = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bs, iO)
	a = m.M
	if ag == 0 {
		goto bT
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		u = ag
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef + 1
	u = ag
ae:
	iS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iT = m.G28
	if iS == iT {
		goto bU
	}
	em = b + 156
	ah = u
	en = -2147483648
	W = 0
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	q = Fn7937(m, ah, em, en)
	a = m.M
	if W == eo {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eq
	if eq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < er {
		goto af
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = es
	if es != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	if q == 0 {
		goto h
	}
	iU = m.G11
	if q == iU {
		goto ag
	}
	iV = m.G12
	if q == iV {
		goto ag
	}
	iW = m.G5
	if q != iW {
		goto bW
	}
ag:
	iX = m.G11
	eu = base.B2i32(q == iX)
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto ah
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ew
	if ew != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	if eu != 0 {
		goto ad
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	aG = 1068
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	ai = Fn7937(m, i1, b+156, -2147483647)
	a = m.M
	if ai == ex {
		l = aG
		goto b
	}
	Fn8051(m, ai, 0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		l = aG
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		l = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = e
	i = g
	j = d
	k = aG
	goto a
C:
	h = e
	i = g
	j = d
	k = 1071
	goto a
bY:
	Fn7927(m, T, K, J, L)
	a = m.M
	h = e
	i = n
	j = x
	k = bm
	goto a
bK:
	cU = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[452])))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[455])))
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bf, hF)
	a = m.M
	if ac == 0 {
		goto bZ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		r = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV + 1
	r = ac
ai:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hK = m.G28
	if hJ == hK {
		goto b0
	}
	ad = r
	S = 0
	c2 = b + 68
	c3 = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	x = Fn7937(m, ad, c2, c3)
	a = m.M
	if S == 0 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if x == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	hN = m.G5
	if Q != hN {
		goto b2
	}
	g = 0
	d = x
	goto c
al:
	be = 0
	if 1073741823 < bd {
		g = be
		d = aD
		goto c
	}
	cT = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		g = be
		d = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = be
	d = aD
	goto c
bL:
	cS = m.Env.PyObject_Str(m, f)
	a = m.M
	if cS != 0 {
		goto b3
	}
	h = e
	i = 0
	j = f
	k = 1052
	goto a
bM:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	bd = cR
	aD = f
	goto al
b3:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = hD
	aD = cS
	goto al
bZ:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto b4
	}
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, cW, hH)
	a = m.M
	if hI == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	cX = Fn7944(m, bf)
	a = m.M
	if cX == 0 {
		goto A
	}
	r = cX
	goto ai
b0:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cY {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + 1
b5:
	cZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cZ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cZ + 1
b6:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	ad = bg
	S = bh
	c2 = b + 64
	c3 = 2
	goto b1
b2:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bi = hO
b7:
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	if I == 0 {
		goto b8
	}
	hP = m.G5
	if I != hP {
		goto b9
	}
b8:
	da = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if da != 0 {
		bi = da
		goto b7
	}
	bj = 0
	J = bj
	K = bj
	L = bj
ca:
	hR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[457])))
	hS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if de == 0 {
		goto cb
	}
	hT = m.T0[de].(func(*base.Module, int32, int32) int32)(m, Q, dd)
	a = m.M
	n = hT
cc:
	df = 0
	if n != 0 {
		goto cd
	}
	dy = 1057
ce:
	bm = dy
	bn = 0
	bo = df
an:
	Fn7909(m, bo)
	a = m.M
	Fn7909(m, bn)
	a = m.M
	ia = m.G4
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn7924(m, T, ib)
	a = m.M
	if ic == 0 {
		goto bY
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+88))
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = dz
	if aF == dz {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	Fn7927(m, T, K, J, L)
	a = m.M
	g = n
	d = x
	goto c
b9:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = db + 1
cf:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dc + 1
cg:
	hQ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	K = bk
	L = hQ
	goto ca
cb:
	hU = m.Env.PyObject_GetAttr(m, Q, dd)
	a = m.M
	n = hU
	goto cc
cd:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hV = m.G10
	if bl != hV {
		goto ch
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		s = n
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dg + 1
	s = n
ao:
	dh = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	di = 1058
	dj = 3
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	U = Fn8035(m, b+64, dj, h9+dj, dk<<25>>31+int32(uint32(dk)>>2)&7)
	a = m.M
	if U != 0 {
		goto ci
	}
	bm = di
	bn = 0
	bo = s
	goto an
ch:
	hW = m.G26
	if bl != hW {
		goto cj
	}
	hX = m.G26
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+44))
	hZ = m.T0[hY].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aE = hZ
ap:
	if aE != 0 {
		s = aE
		goto ao
	}
	dy = 1058
	goto ce
cj:
	h0 = m.G27
	if bl == h0 {
		h1 = m.G27
		h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
		h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aE = h3
		goto ap
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[460])))
	h6 = m.Env.PyObject_Format(m, n, h5)
	a = m.M
	aE = h6
	goto ap
ci:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dn = m.Env.PyNumber_InPlaceAdd(m, x, U)
	a = m.M
	if dn == 0 {
		bm = di
		bn = U
		bo = df
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	if K == 0 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if J == 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < du {
		goto G
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dv
	if dv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if L == 0 {
		goto H
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	g = n
	d = dn
	goto c
bN:
	ih = m.Env.PyObject_SetAttr(m, c, dC, Q)
	a = m.M
	dE = ih
	goto bO
bP:
	ii = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[461])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if dG == 0 {
		goto ck
	}
	ik = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, d)
	a = m.M
	dH = ik
cl:
	if 0 <= dH {
		goto cm
	}
	h = e
	i = g
	j = d
	k = 1063
	goto a
ck:
	il = m.Env.PyObject_SetAttr(m, c, dF, d)
	a = m.M
	dH = il
	goto cl
cm:
	im = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[462])))
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(in)+76))
	if dJ == 0 {
		goto cn
	}
	io = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, aa)
	a = m.M
	dK = io
co:
	if 0 <= dK {
		goto cp
	}
	h = e
	i = g
	j = d
	k = 1064
	goto a
cn:
	ip = m.Env.PyObject_SetAttr(m, c, dI, aa)
	a = m.M
	dK = ip
	goto co
cp:
	iq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[463])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if dM == 0 {
		goto cq
	}
	is = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, e)
	a = m.M
	dN = is
cr:
	if 0 <= dN {
		goto cs
	}
	h = e
	i = g
	j = d
	k = 1065
	goto a
cq:
	it = m.Env.PyObject_SetAttr(m, c, dL, e)
	a = m.M
	dN = it
	goto cr
cs:
	iu = m.G5
	if p == iu {
		goto ct
	}
	iv = m.G11
	if p == iv {
		goto cu
	}
	iw = m.G12
	if p != iw {
		goto cv
	}
cu:
	ix = m.G11
	ed = base.B2i32(p == ix)
	goto ac
ct:
	dP = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[452])))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[464])))
	iz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bp, iz)
	a = m.M
	if ae == 0 {
		goto cw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		t = ae
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dQ + 1
	t = ae
at:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iE = m.G28
	if iD == iE {
		goto cx
	}
	dX = b + 156
	af = t
	dY = -2147483648
	V = 0
cy:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	y = Fn7937(m, af, dX, dY)
	a = m.M
	if V == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
au:
	if y == 0 {
		goto C
	}
	iF = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[465])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if d5 == 0 {
		goto cz
	}
	iH = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, y, d4)
	a = m.M
	z = iH
cA:
	if z != 0 {
		goto cB
	}
	X = y
	Y = 1071
	goto i
cv:
	dO = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dO {
		ed = dO
		goto ac
	}
	goto h
cw:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto cC
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dR, iB)
	a = m.M
	if iC == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dS = Fn7944(m, bp)
	a = m.M
	if dS == 0 {
		goto C
	}
	t = dS
	goto at
cx:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dT + 1
cD:
	dU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dU {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dU + 1
cE:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	dX = b + 152
	af = bq
	dY = 1
	V = br
	goto cy
cz:
	iI = m.Env.PyObject_GetAttr(m, y, d4)
	a = m.M
	z = iI
	goto cA
cB:
	d6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	iJ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[466])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iK)+76))
	if d9 == 0 {
		goto cF
	}
	iL = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, c, d8, z)
	a = m.M
	ea = iL
cG:
	if 0 <= ea {
		goto cH
	}
	G = z
	H = 1071
	goto d
cF:
	iM = m.Env.PyObject_SetAttr(m, c, d8, z)
	a = m.M
	ea = iM
	goto cG
cH:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
ad:
	i2 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[466])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eB == 0 {
		goto cI
	}
	i4 = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, p)
	a = m.M
	eC = i4
cJ:
	if 0 <= eC {
		goto j
	}
	h = e
	i = g
	j = d
	k = 1069
	goto a
bT:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto cK
	}
	iP = m.G15
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, eg, iQ)
	a = m.M
	if iR == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eh = Fn7944(m, bs)
	a = m.M
	if eh == 0 {
		goto h
	}
	u = eh
	goto ae
bU:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ei {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ei + 1
cL:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ej + 1
cM:
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	em = b + 152
	ah = bt
	en = 1
	W = bu
	goto bV
bW:
	et = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= et {
		eu = et
		goto bX
	}
	X = q
	Y = 1067
	goto i
cI:
	i5 = m.Env.PyObject_SetAttr(m, c, eA, p)
	a = m.M
	eC = i5
	goto cJ
bQ:
	i9 = m.Env.PyObject_SetAttr(m, c, eD, ab)
	a = m.M
	eF = i9
	goto bR
bS:
	ja = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[467])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eH == 0 {
		goto cN
	}
	jc = m.G5
	jd = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jc)
	a = m.M
	eI = jd
cO:
	if 0 <= eI {
		goto cP
	}
	h = e
	i = g
	j = d
	k = 1073
	goto a
cN:
	je = m.G5
	jf = m.Env.PyObject_SetAttr(m, c, eG, je)
	a = m.M
	eI = jf
	goto cO
cP:
	eJ = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[452])))
	bv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[468])))
	jh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bv, jh)
	a = m.M
	if aj == 0 {
		goto cQ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		o = aj
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK + 1
	o = aj
ay:
	jl = m.G11
	if o == jl {
		goto az
	}
	jm = m.G12
	if o == jm {
		goto az
	}
	jn = m.G5
	if o != jn {
		goto cR
	}
az:
	jo = m.G11
	eO = base.B2i32(o == jo)
cS:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto aA
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	if eO == 0 {
		goto aB
	}
	jp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[469])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jq)+76))
	if eS == 0 {
		goto cT
	}
	jr = m.G5
	js = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, c, eR, jr)
	a = m.M
	eT = js
cU:
	if 0 <= eT {
		goto aB
	}
	h = e
	i = g
	j = d
	k = 1075
	goto a
aC:
	h = e
	i = g
	j = d
	k = 1074
	goto a
cQ:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto cV
	}
	ji = m.G15
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eL, jj)
	a = m.M
	if jk == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eM = Fn7944(m, bv)
	a = m.M
	if eM == 0 {
		goto aC
	}
	o = eM
	goto ay
cR:
	eN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eN {
		eO = eN
		goto cS
	}
	G = o
	H = 1074
	goto d
aB:
	eU = 1076
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[470])))
	A = Fn7929(m, jw)
	a = m.M
	if A == 0 {
		l = eU
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jy = m.G28
	if jx == jy {
		goto cW
	}
	ak = A
	eZ = b + 156
	e0 = -2147483648
	by = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	N = Fn7937(m, ak, eZ, e0)
	a = m.M
	Fn7909(m, by)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	if N == 0 {
		l = eU
		goto b
	}
	jz = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[471])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jA)+76))
	if e4 == 0 {
		goto cY
	}
	jB = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, N)
	a = m.M
	e5 = jB
cZ:
	if 0 <= e5 {
		goto c0
	}
	G = N
	H = 1076
	goto d
cT:
	jt = m.G5
	ju = m.Env.PyObject_SetAttr(m, c, eR, jt)
	a = m.M
	eT = ju
	goto cU
cW:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eV + 1
c1:
	eW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eW {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eW + 1
c2:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	ak = bw
	eZ = b + 152
	e0 = 1
	by = bx
	goto cX
cY:
	jC = m.Env.PyObject_SetAttr(m, c, e3, N)
	a = m.M
	e5 = jC
	goto cZ
c0:
	e6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	e8 = 1077
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[472])))
	B = Fn7929(m, jE)
	a = m.M
	if B == 0 {
		l = e8
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G28
	if jF == jG {
		goto c3
	}
	al = B
	fd = b + 156
	fe = -2147483648
	bB = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	O = Fn7937(m, al, fd, fe)
	a = m.M
	Fn7909(m, bB)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto aG
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fg
	if fg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	if O == 0 {
		l = e8
		goto b
	}
	jH = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[473])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fi == 0 {
		goto c5
	}
	jJ = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, fh, O)
	a = m.M
	fj = jJ
c6:
	if 0 <= fj {
		goto c7
	}
	G = O
	H = 1077
	goto d
c3:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = e9 + 1
c8:
	fa = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fa {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fa + 1
c9:
	fb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	al = bz
	fd = b + 152
	fe = 1
	bB = bA
	goto c4
c5:
	jK = m.Env.PyObject_SetAttr(m, c, fh, O)
	a = m.M
	fj = jK
	goto c6
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	jL = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[474])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if fn == 0 {
		goto da
	}
	jN = m.G11
	jO = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, c, fm, jN)
	a = m.M
	fo = jO
db:
	if 0 <= fo {
		goto dc
	}
	h = e
	i = g
	j = d
	k = 1078
	goto a
da:
	jP = m.G11
	jQ = m.Env.PyObject_SetAttr(m, c, fm, jP)
	a = m.M
	fo = jQ
	goto db
dc:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[475])))
	C = Fn7929(m, jS)
	a = m.M
	if C == 0 {
		h = e
		i = g
		j = d
		k = 1080
		goto a
	}
	jT = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[476])))
	jU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if fq == 0 {
		goto dd
	}
	jV = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, C, fp)
	a = m.M
	D = jV
de:
	if D != 0 {
		goto df
	}
	G = C
	H = 1080
	goto d
dd:
	jW = m.Env.PyObject_GetAttr(m, C, fp)
	a = m.M
	D = jW
	goto de
df:
	fr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fr {
		goto aJ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fs
	if fs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	jX = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[477])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jY)+76))
	if fu == 0 {
		goto dg
	}
	jZ = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, D)
	a = m.M
	fv = jZ
dh:
	if 0 <= fv {
		goto di
	}
	X = D
	Y = 1080
	goto i
dg:
	j0 = m.Env.PyObject_SetAttr(m, c, ft, D)
	a = m.M
	fv = j0
	goto dh
di:
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	fy = 1081
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[478])))
	E = Fn7929(m, j2)
	a = m.M
	if E == 0 {
		l = fy
		goto b
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j4 = m.G28
	if j3 == j4 {
		goto dj
	}
	fD = b + 156
	am = E
	fE = -2147483648
	bE = 0
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	P = Fn7937(m, am, fD, fE)
	a = m.M
	Fn7909(m, bE)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	if P == 0 {
		l = fy
		goto b
	}
	j5 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[479])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if fI == 0 {
		goto dl
	}
	j7 = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, c, fH, P)
	a = m.M
	fJ = j7
dm:
	if 0 <= fJ {
		goto dn
	}
	X = P
	Y = 1081
	goto i
dj:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fz {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fz + 1
do:
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA + 1
dp:
	fB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fB {
		goto aM
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fC
	if fC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	fD = b + 152
	am = bC
	fE = 1
	bE = bD
	goto dk
dl:
	j8 = m.Env.PyObject_SetAttr(m, c, fH, P)
	a = m.M
	fJ = j8
	goto dm
dn:
	fK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[480])))
	F = Fn7929(m, ka)
	a = m.M
	if F == 0 {
		goto aO
	}
	kb = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[481])))
	kc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if fN == 0 {
		goto dq
	}
	kd = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, F, fM)
	a = m.M
	v = kd
dr:
	if v != 0 {
		goto ds
	}
	G = F
	H = 1083
	goto d
aO:
	h = e
	i = g
	j = d
	k = 1083
	goto a
dq:
	ke = m.Env.PyObject_GetAttr(m, F, fM)
	a = m.M
	v = ke
	goto dr
ds:
	fO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kg = m.G28
	if kf == kg {
		goto dt
	}
	an = v
	bH = 0
	fU = -2147483647
	fV = b + 156
du:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aH = Fn7937(m, an, fV, fU)
	a = m.M
	Fn7909(m, bH)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	if aH == 0 {
		goto aO
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		f3 = f0
		goto dv
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	f3 = f2
dv:
	aI = e
	ao = f3
	ap = g
	aJ = d
	goto Q
dt:
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fQ {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fQ + 1
dw:
	fR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fR {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fR + 1
dx:
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		goto aS
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	an = bF
	bH = bG
	fU = 2
	fV = b + 152
	goto du
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, ed, b, ee, aI, aJ, bh, aK, ef, eg, A, ap, eh, ei, ej, aq int32
	var bi, c, B, bj, ek, aL, el, R, bk, ar, em, en, eo, bl, bm, bn int32
	var ep, eq, er, bo, k, es, bp, et, bq, eu, ev, aM, G, br, bs, bt int32
	var ew, aN, ex, S, bu, bv, ey, ez, eA, bw, l, eB, eC, aO, aP, bx int32
	var by, bz, bA, T, bB, H, bC, eD, eE, q, bD, bE, bF, bG, aQ, bH int32
	var eF, aR, eG, U, bI, bJ, eH, eI, eJ, bK, aS, r, eK, eL, as, aT int32
	var bL, bM, bN, bO, V, I, bP, bQ, bR, J, bS, bT, bU, bV, aU, C int32
	var eM, eN, at, aV, bW, bX, bY, bZ, D, W, b0, b1, eO, s, b2, X int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, au, ce, cf, cg, eP int32
	var ch, eQ, ci, eR, eS, d, cj, ck, cl, eT, eU, Y, cm, aW, cn, co int32
	var cp, Z, cq, cr, cs, aX, eV, eW, aa, ct, cu, cv, cw, aY, cx, eX int32
	var aZ, eY, ab, cy, cz, eZ, e0, e1, cA, a0, cB, t, e2, cC, e3, cD int32
	var e4, e5, K, a1, e6, e7, av, aw, cE, cF, cG, cH, ac, L, cI, cJ int32
	var E, cK, cL, cM, cN, cO, cP, a2, e8, cQ, e9, cR, fa, fb, cS, ax int32
	var cT, cU, cV, fc, a3, fd, ad, cW, cX, fe, ff, fg, cY, a4, n, fh int32
	var fi, fj, fk, cZ, c0, c1, c2, c3, c4, c5, fl, fm, ay, c6, c7, c8 int32
	var c9, fn, fo, F, ae, N, fp, fq, e, fr, fs, o, ft, fu, az, a5 int32
	var da, db, dc, dd, af, a6, de, df, ag, dg, dh, di, dj, dk, a7, dl int32
	var dm, aA, fv, fw, O, fx, dn, fy, do, fz, fA, u, fB, a8, a9, fC int32
	var dp, ba, bb, bc, ah, p, dq, dr, ds, dt, fD, fE, fF, fG, du, dv int32
	var dw, dx, aB, fH, fI, fJ, fK, fL, ai, dy, dz, dA, dB, fM, bd, dC int32
	var dD, fN, be, fO, fP, fQ, dE, dF, fR, fS, fT, fU, fV, v, fW, fX int32
	var aC, aD, dG, dH, dI, dJ, dK, aj, bf, dL, ak, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, al, am, an, dV, dW, f, g, h, w, x, y, z int32
	var aE, dX, dY, dZ, d0, d1, d2, i, j, aF, d3, d4, d5, d6, P, aG int32
	var d7, d8, d9, Q, aH, ea, eb, ec, ao int32
	var fY int64
	_, _ = ej, eo
	bg = 0
	ed = m.G0
	b = ed - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	ee = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(ee)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fY
	if l3 == bg {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 89434
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ar+88888, b)
	a = m.M
c:
	ec = m.G1
	Fn7925(m, ec+67815, 1577, ec+2114)
	a = m.M
	ao = 0
h:
	m.G0 = b + 112
	return ao
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ao = Q
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		ao = Q
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		ao = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = Q
	goto h
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	d9 = m.G1
	Fn7925(m, d9+67815, P, d9+2114)
	a = m.M
	Q = 0
	goto j
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d4
	if d4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	if i == 0 {
		P = j
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d5 {
		P = j
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d6
	if d6 != 0 {
		P = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	P = j
	goto d
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if x == 0 {
		i = y
		j = z
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		i = y
		j = z
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		i = y
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = y
	j = z
	goto b
a:
	w = 0
	x = f
	y = g
	z = h
	goto e
y:
	dW = 0
	f = dW
	g = dW
	h = 1578
	goto a
o:
	es = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[484])))
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bq == 0 {
		goto at
	}
	eu = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, k, bp)
	a = m.M
	aM = eu
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	G = 1578
	if aM != 0 {
		goto av
	}
	f = k
	g = 0
	h = G
	goto a
aw:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto ax
	}
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bn, eq)
	a = m.M
	if er == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bo = Fn7944(m, aL)
	a = m.M
	if bo == 0 {
		goto y
	}
	k = bo
	goto o
ay:
	if A == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
p:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	bj = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[452])))
	aL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[483])))
	el = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aL, el)
	a = m.M
	if R == B {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		k = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
	k = R
	goto o
w:
	if l2 != 1 {
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	c = aq
	goto p
x:
	aK = 0
	ef = m.G1
	eg = Fn8017(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, ef+68419, aK)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eg < aK {
		goto ay
	}
	if l2 != 0 {
		c = A
		goto p
	}
	if A != 0 {
		c = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 89434
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ap+88888, b+32)
	a = m.M
	goto c
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto x
at:
	ev = m.Env.PyObject_GetAttr(m, k, bp)
	a = m.M
	aM = ev
	goto au
av:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bt = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[452])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[455])))
	ex = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aN, ex)
	a = m.M
	if S == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		l = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
	l = S
A:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G28
	if eB == eC {
		goto aC
	}
	T = l
	bB = b + 68
	H = 0
	bC = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	q = Fn7937(m, T, bB, bC)
	a = m.M
	if H == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aQ = 0
	if q == aQ {
		al = aQ
		am = G
		goto f
	}
	bH = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[452])))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[453])))
	eG = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aR, eG)
	a = m.M
	if U == 0 {
		goto aE
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	r = U
aG:
	eK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eL = m.G28
	if eK == eL {
		goto aH
	}
	V = r
	I = 0
	bP = b + 68
	bQ = -2147483648
aI:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = Fn7937(m, V, bP, bQ)
	a = m.M
	if I == bR {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if J == aU {
		dU = aU
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eN = m.G28
	if eM == eN {
		goto aJ
	}
	D = 0
	W = C
	b0 = b + 64 | 4
	b1 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	eO = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s != 0 {
		goto aL
	}
	w = D
	x = q
	y = J
	z = G
	goto e
g:
	dV = 0
	f = dV
	g = dV
	h = an
	goto a
aB:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aM
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bv, ez)
	a = m.M
	if eA == 0 {
		an = G
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bw = Fn7944(m, aN)
	a = m.M
	if bw == 0 {
		an = G
		goto g
	}
	l = bw
	goto A
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bx + 1
aN:
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	T = aO
	bB = b + 64
	H = aP
	bC = 2
	goto aD
f:
	f = 0
	g = al
	h = am
	goto a
D:
	f = q
	g = dU
	h = 1579
	goto a
aE:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto F
	}
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bJ, eI)
	a = m.M
	if eJ != 0 {
		goto aP
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	f = q
	g = bK
	h = 1579
	goto a
F:
	aS = Fn7944(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	if aS == 0 {
		dU = aQ
		goto D
	}
	r = aS
	goto aG
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aH:
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto G
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	V = as
	I = aT
	bP = b + 64
	bQ = 1
	goto aI
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	D = aV
	W = at
	b0 = b + 64
	b1 = 2
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aU:
	X = m.Env.PyObject_Vectorcall(m, W, b0, b1, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if D == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if X == au {
		w = au
		x = au
		y = cb
		z = G
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	eP = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[473])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ci == cg {
		goto aV
	}
	eR = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	d = eR
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	cj = 1580
	if d == 0 {
		an = cj
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aX:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, eU, b+64, int32(-2147483647), cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if cm < 1073741824 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
t:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if Y == Z {
		w = Z
		x = Z
		y = Z
		z = cj
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
aZ:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto O
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aa != 0 {
		goto a0
	}
	f = 0
	g = aX
	h = 1581
	goto a
aV:
	eS = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	d = eS
	goto aW
aY:
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	co = aW
a2:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto t
a1:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto t
	}
	co = cn
	goto a2
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	cx = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[452])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[489])))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aZ, eY)
	a = m.M
	if ab == aY {
		goto a3
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	t = ab
a5:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[467])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto a6
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	K = e4
a7:
	a1 = 1582
	if K == 0 {
		an = a1
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e7 = m.G28
	if e6 == e7 {
		goto a8
	}
	ac = t
	L = 0
	cI = b + 68
	cJ = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E = Fn7937(m, ac, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	if L == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	if E == a2 {
		al = a2
		am = a1
		goto f
	}
	e8 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[471])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if cR == 0 {
		goto ba
	}
	fa = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, E)
	a = m.M
	cS = fa
bb:
	ax = 0
	if cS < ax {
		w = ax
		x = ax
		y = ax
		z = a1
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	cV = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[452])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[468])))
	fd = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a3, fd)
	a = m.M
	if ad == 0 {
		goto bc
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cW {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	n = ad
be:
	fh = m.G11
	if n == fh {
		goto T
	}
	fi = m.G12
	if n == fi {
		goto T
	}
	fj = m.G5
	if n != fj {
		goto bf
	}
T:
	fk = m.G11
	c1 = base.B2i32(n == fk)
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if c1 == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bh:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ay != 0 {
		goto bi
	}
	P = 1584
	goto d
a3:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto W
	}
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cz, e0)
	a = m.M
	if e1 != 0 {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = cA
bk:
	f = 0
	g = cB
	h = 1582
	goto a
W:
	a0 = Fn7944(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if a0 != 0 {
		t = a0
		goto a5
	}
	cB = 0
	goto bk
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a6:
	e5 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	K = e5
	goto a7
a8:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cE + 1
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ac = aw
	L = av
	cI = b + 64
	cJ = 2
	goto a9
ba:
	fb = m.Env.PyObject_SetAttr(m, c, cQ, E)
	a = m.M
	cS = fb
	goto bb
bc:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto Y
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cX, ff)
	a = m.M
	if fg != 0 {
		goto bn
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	i = cY
	j = 1583
	goto b
Y:
	a4 = Fn7944(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if a4 != 0 {
		n = a4
		goto be
	}
	i = 0
	j = 1583
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bf:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto bg
	}
	f = 0
	g = cZ
	h = 1583
	goto a
i:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[491])))
	F = Fn7929(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	if F != 0 {
		goto bo
	}
	i = 0
	j = 1585
	goto b
bi:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto i
bo:
	ae = 0
	N = 1585
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[492])))
	e = Fn8092(m, F, fq)
	a = m.M
	if e == ae {
		al = ae
		am = N
		goto f
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[493])))
	o = Fn8092(m, F, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fu = m.G28
	if ft == fu {
		goto bp
	}
	af = o
	a6 = 0
	de = b + 68
	df = -2147483648
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	ag = Fn7937(m, af, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn7909(m, a6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if ag == di {
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dj {
		goto ab
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk
	if dk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7923(m, aA, b+96, b+92, b+88)
	a = m.M
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[494])))
	O = Fn7929(m, fw)
	a = m.M
	if O == 0 {
		a8 = a7
		goto ad
	}
	fx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[467])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if do == 0 {
		goto br
	}
	fz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	u = fz
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if u == 0 {
		a8 = a7
		goto ad
	}
	fB = m.Env.PyObject_SetItem(m, O, u, c)
	a = m.M
	if 0 <= fB {
		goto bt
	}
	a8 = u
ad:
	Fn7909(m, O)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	Fn7909(m, a8)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7909(m, fC)
	a = m.M
	dp = m.G1
	Fn7925(m, dp+67815, 1586, dp+2114)
	a = m.M
	Fn7926(m, aA, b+104, b+108, b+100)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	ah = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ah == a9 {
		goto v
	}
	p = Fn7938(m, e, ah, 0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	if p == 0 {
		goto v
	}
	fD = m.G11
	if p == fD {
		goto ag
	}
	fE = m.G12
	if p == fE {
		goto ag
	}
	fF = m.G5
	if p != fF {
		goto bu
	}
ag:
	fG = m.G11
	bd = base.B2i32(p == fG)
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		goto ah
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	if dD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if bd < 0 {
		goto v
	}
	if bd != 0 {
		goto bw
	}
	fN = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, fN, ba, bb, bc)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
v:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7927(m, aA, fO, fP, fQ)
	a = m.M
	f = 0
	g = a9
	h = N
	goto a
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[495])))
	v = Fn7929(m, fV)
	a = m.M
	if v != 0 {
		goto bx
	}
	P = 1587
	goto d
bw:
	Fn7909(m, ba)
	a = m.M
	Fn7909(m, bb)
	a = m.M
	Fn7909(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7927(m, aA, fR, fS, fT)
	a = m.M
	goto ai
Z:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		al = ae
		am = N
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		al = ae
		am = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = 0
	g = ae
	h = N
	goto a
bp:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
by:
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	af = az
	a6 = a5
	de = b + 64
	df = 1
	goto bq
bu:
	fM = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bd = fM
	goto bv
bt:
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	fH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7909(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7909(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7909(m, fJ)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[496])))
	ai = Fn7938(m, e, fL, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	if ai == 0 {
		an = N
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ai
br:
	fA = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	u = fA
	goto bs
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fX = m.G28
	if fW == fX {
		goto bA
	}
	dK = b + 68
	aj = v
	bf = 0
	dL = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	ak = Fn7937(m, aj, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Fn7909(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dO
	if ak != 0 {
		goto bC
	}
	f = 0
	g = dO
	h = 1587
	goto a
bA:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	dK = b + 64
	aj = aD
	bf = aC
	dL = 2
	goto bB
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		Q = dR
		goto j
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	Q = dT
	goto j
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hb, b, hc, bK, bL, cE, bM, hd, he, Q, aX, hf, hg, hh, aY int32
	var cF, g, an, hi, cG, hj, cH, hk, aZ, hl, hm, hn, cI, cJ, ho, l int32
	var hp, cK, hq, hr, hs, ht, hu, cL, cM, cN, cO, cP, cQ, cR, bN, cS int32
	var hv, c, cT, bO, hw, hx, q, cU, cV, hy, hz, hA, hB, hC, hD, cW int32
	var cX, bP, cY, cZ, c0, bQ, hE, hF, aB, c1, c2, hG, aC, bR, c3, c4 int32
	var R, hH, c5, hI, c6, a0, hJ, j, v, a1, a2, hK, c7, hL, bS, hM int32
	var aD, c8, c9, hN, hO, hP, da, hQ, bT, hR, S, hS, db, hT, dc, hU int32
	var hV, n, hW, dd, de, df, hX, hY, hZ, h0, h1, dg, dh, di, dj, dk int32
	var dl, dm, dn, h2, h3, a3, do, dp, bU, h4, dq, dr, ds, h5, bV, h6 int32
	var aE, dt, du, h7, h8, h9, dv, ia, bW, ib, T, ic, dw, id, dx, ie int32
	var ig, ih, ii, dy, ij, dz, dA, dB, d, ik, il, im, in, io, dC, dD int32
	var dE, ip, iq, dF, ir, dG, is, it, iu, iv, e, iw, dH, dI, aF, ix int32
	var bX, U, iy, dJ, bY, dK, bZ, dL, iz, dM, dN, iA, iB, ao, ap, dO int32
	var dP, b0, b1, dQ, dR, a4, J, a5, V, b2, W, dS, dT, dU, dV, dW int32
	var iC, dX, dY, dZ, a6, d0, d1, d2, a7, d3, d4, d5, a8, d6, d7, X int32
	var iD, d8, iE, d9, Y, Z, aa, K, iF, ea, iG, iH, iI, iJ, iK, b3 int32
	var iL, eb, ec, b4, iM, ed, b5, ee, iN, iO, b6, b7, iP, b8, iQ, aG int32
	var ef, eg, iR, iS, iT, iU, iV, eh, w, iW, ei, iX, ej, iY, iZ, i int32
	var i0, aq, ek, el, em, i1, b9, i2, aH, en, eo, i3, i4, i5, i6, i7 int32
	var ep, eq, er, x, i8, es, i9, et, ja, jb, y, jc, eu, ev, jd, je int32
	var ca, cb, ew, ex, ey, ez, ar, eA, aI, eB, cc, o, eC, eD, eE, eF int32
	var jf, aJ, eG, jg, jh, eH, eI, ji, eJ, jj, cd, a9, eK, k, jk, eL int32
	var eM, jl, eN, jm, jn, jo, eO, eP, ba, eQ, eR, eS, eT, eU, eV, bb int32
	var eW, eX, eY, bc, eZ, e0, e1, bd, e2, e3, e4, be, jp, e5, bf, bg int32
	var e6, e7, e8, e9, fa, fb, fc, jq, jr, bh, bi, bj, ce, bk, bl, fd int32
	var fe, ff, fg, ab, ac, ad, ae, af, ag, fh, bm, js, bn, bo, fi, fj int32
	var fk, fl, fm, fn, as, at, jt, ju, jv, fo, jw, fp, jx, jy, ah, jz int32
	var jA, fq, fr, fs, ft, fu, bp, jB, jC, jD, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, aK, aL, aM, aN, co, fv, fw, au, cp, cq, cr, ai, z int32
	var r, s, f, aj, ak, A, al, t, u, av, bq, br, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, bs, fI, fJ, fK, bt, fL, fM, fN, B int32
	var cs, jE, fO, fP, fQ, ct, fR, aO, fS, cu, fT, C, D, cv, fU, jF int32
	var cw, jG, aP, fV, fW, jH, jI, jJ, fX, cx, L, jK, fY, jL, fZ, jM int32
	var jN, jO, jP, f0, f1, f2, f3, f4, jQ, jR, jS, f5, cy, jT, jU, aQ int32
	var f6, f7, f8, f9, ga, bu, gb, gc, gd, ge, gf, gg, aw, bv, bw, jV int32
	var jW, bx, gh, gi, gj, gk, gl, gm, cz, gn, aR, aS, gp, by, gq, gr int32
	var gs, gt, gu, gv, bz, gw, gx, gy, bA, gz, gA, gB, bB, gC, gD, jX int32
	var N, h, O, gE, gF, jY, cA, jZ, aT, gG, gH, j0, j1, j2, j3, cB int32
	var j4, P, j5, gI, j6, gJ, j7, j8, j9, ka, gK, bC, bD, bE, bF, bG int32
	var kb, gL, gM, gN, cC, kc, kd, ke, gO, gP, kf, kg, aU, gQ, gR, kh int32
	var gS, gT, gU, gV, gW, gX, ki, kj, E, p, F, G, H, I, bH, gY int32
	var gZ, bI, g0, g1, kk, ax, ay, am, az, aA, g2, g3, g4, g5, g6, g7 int32
	var bJ, g8, g9, ha, aV, aW int32
	var kl int64
	_, _, _, _, _ = hh, hn, jS, jW, ke
	cD = 0
	hb = m.G0
	b = hb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	hc = m.G1
	kl = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kl
	if l3 == cD {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto b
	}
	if bK == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 58462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 89434
	hl = m.G13
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aZ+88888, b+32)
	a = m.M
b:
	ha = m.G1
	Fn9206(m, ha+58445, 543, ha+2134)
	a = m.M
	aV = 0
	aW = b
e:
	m.G0 = aW + 128
	return aV
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	hp = m.G1
	cK = 550
	if l != 0 {
		goto bd
	}
	cp = 0
	cq = cK
	cr = hp + 2134
ai:
	ai = 0
	z = ai
	r = ai
	s = cp
	f = ai
	aj = cq
	ak = cr
	A = ai
	al = ai
	t = ai
	u = ai
c:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == bq {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fx {
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fy
	if fy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fz
	if s == fz {
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == fK {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	fN = *(*int32)(unsafe.Add(a, uint32(av)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fN)))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	if B == cs {
		goto be
	}
	jE = m.G5
	if B != jE {
		goto bf
	}
be:
	fO = 0
	if B == fO {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	fT = 0
	C = fT
	D = fT
	cv = fO
bg:
	Fn9335(m, av, b+108, b+112, b+120)
	a = m.M
	fU = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[498])))
	cw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[499])))
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cw, jG)
	a = m.M
	if aP == 0 {
		goto bh
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	L = aP
bj:
	jK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[500])))
	jL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fZ == 0 {
		goto bk
	}
	jM = m.G11
	jN = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, L, fY, jM)
	a = m.M
	f0 = jN
bl:
	if f0 < 0 {
		gn = L
		goto aj
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f3
	if al == f3 {
		goto al
	}
	if f != 0 {
		goto bm
	}
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f4 + 58499
	jQ = m.G42
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, f4+6390, b)
	a = m.M
	aR = 0
	aS = 576
q:
	gp = *(*int32)(unsafe.Add(a, uint32(av)+92))
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cv
	if by == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gy
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bA == gy {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
v:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gB
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bB == gB {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jX = m.G1
	if aR != 0 {
		bC = z
		bD = aR
		bE = f
		bF = aS
		bG = A
		goto am
	}
	E = z
	p = b
	F = f
	G = aS
	H = jX + 2134
	I = A
a:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if bH == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if bI == 0 {
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g0 {
		goto y
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g1
	if g1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
y:
	kk = m.G1
	Fn9206(m, kk+58445, G, H)
	a = m.M
	ax = E
	ay = 0
	am = p
	az = F
	aA = I
an:
	if az == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g2 {
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g3
	if g3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ax == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+92))
	if bJ == 0 {
		aV = ay
		aW = am
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g8 {
		aV = ay
		aW = am
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g9
	if g9 != 0 {
		aV = ay
		aW = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aV = ay
	aW = am
	goto e
bn:
	ho = m.Env.PyObject_GetAttr(m, g, cG)
	a = m.M
	l = ho
	goto ah
bo:
	if Q == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
C:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	hi = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[501])))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cH == an {
		goto bn
	}
	hk = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, g, cG)
	a = m.M
	l = hk
	goto ah
af:
	if l2 != 1 {
		goto bc
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	g = aY
	goto C
ag:
	bM = 0
	hd = m.G1
	he = Fn9333(m, l3, l1+l2<<2, b+96, bM, b+92, l2, bK, hd+58462, bM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if he < bM {
		goto bo
	}
	if l2 != 0 {
		g = Q
		goto C
	}
	if Q != 0 {
		g = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX + 58462
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX + 89434
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, aX+88888, b+64)
	a = m.M
	goto b
bb:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cE + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	goto ag
br:
	gX = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gX
	ki = m.G1
	if gX == 0 {
		goto bs
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = ki + 2134
	I = bG
	goto a
bt:
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto ao
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if gE != 0 {
		goto ap
	}
	if h != 0 {
		goto bu
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cC + 58499
	kc = m.G42
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, cC+6390, b+16)
	a = m.M
	E = N
	p = b
	F = 0
	G = 576
	H = cC + 2134
	I = O
	goto a
am:
	kb = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gL <= 1073741823 {
		goto br
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = kb + 2134
	I = bG
	goto a
aq:
	gF = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[498])))
	cA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[499])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cA, jZ)
	a = m.M
	if aT == 0 {
		goto bv
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	P = aT
bx:
	j5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[500])))
	j6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if gJ == 0 {
		goto by
	}
	j7 = m.G11
	j8 = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, P, gI, j7)
	a = m.M
	gK = j8
bz:
	if 0 <= gK {
		goto bt
	}
	bC = N
	bD = P
	bE = h
	bF = 574
	bG = O
	goto am
bd:
	hq = m.G11
	if l == hq {
		goto ar
	}
	hr = m.G12
	if l == hr {
		goto ar
	}
	hs = m.G5
	if l != hs {
		goto bA
	}
ar:
	ht = m.G11
	cN = base.B2i32(l == ht)
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cN != 0 {
		goto bC
	}
	cR = 0
	N = cR
	h = cR
	O = cQ
	gE = 1
	goto aq
bA:
	hu = m.G1
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bB
	}
	cp = cL
	cq = cK
	cr = hu + 2134
	goto ai
bC:
	bN = 0
	cS = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[502])))
	c = Fn9193(m, hv, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	if c == 0 {
		cp = bN
		cq = 551
		cr = cS + 2134
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bD:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, hx, b+96, int32(-2147483647), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hy = m.G1
	if q != 0 {
		goto bE
	}
	fv = bO
	fw = hy + 2134
bF:
	au = 0
	z = au
	r = au
	s = fv
	f = c
	aj = 552
	ak = fw
	A = au
	al = au
	t = au
	u = au
	goto c
bE:
	hz = m.G11
	if q == hz {
		goto au
	}
	hA = m.G12
	if q == hA {
		goto au
	}
	hB = m.G5
	if q != hB {
		goto bG
	}
au:
	hC = m.G11
	bP = base.B2i32(q == hC)
bH:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if bP != 0 {
		goto bI
	}
	R = 0
D:
	hH = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < c5 {
		goto bJ
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = c5 + 1
bJ:
	c6 = b + 100
	a0 = 0
	hJ = m.G5
	j = hJ
	v = a0
	a1 = a0
	a2 = a0
aw:
	hK = m.G5
	if j == hK {
		goto ax
	}
	c7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[498])))
	bS = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[499])))
	hM = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bS, hM)
	a = m.M
	if aD == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	S = aD
bM:
	hS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[504])))
	hT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dc == 0 {
		goto bN
	}
	hU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, S, db)
	a = m.M
	n = hU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	hW = m.G1
	dd = 557
	if n != 0 {
		goto bP
	}
	cl = j
	cm = dd
	cn = hW + 2134
ay:
	aK = cl
	aL = 0
	aM = cm
	aN = cn
f:
	co = 0
	z = aK
	r = co
	s = aL
	f = c
	aj = aM
	ak = aN
	A = v
	al = R
	t = co
	u = co
	goto c
bG:
	hD = m.G1
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cW <= cX {
		bP = cX
		goto bH
	}
	fv = cW
	fw = hD + 2134
	goto bF
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
bQ:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, hF, b+96, int32(-2147483647), bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto az
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hG = m.G1
	if aB == 0 {
		aC = 0
		z = aC
		r = aC
		s = bQ
		f = c
		aj = 554
		ak = hG + 2134
		A = aC
		al = 1
		t = aC
		u = aC
		goto c
	}
	bR = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		R = bR
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		R = bR
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	R = bR
	goto D
E:
	ck = 0
	z = a3
	r = ck
	s = ci
	f = c
	aj = 559
	ak = cj
	A = v
	al = R
	t = ck
	u = ck
	goto c
F:
	ch = 0
	z = d
	r = ch
	s = cf
	f = c
	aj = 571
	ak = cg
	A = e
	al = R
	t = ch
	u = ch
	goto c
bR:
	bp = 0
	jB = m.G50
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	Fn9240(m, jC, bp, bp, bp)
	a = m.M
	jD = m.G1
	cf = bp
	cg = jD + 2134
	goto F
aA:
	ik = m.G11
	if d == ik {
		goto aB
	}
	il = m.G12
	if d == il {
		goto aB
	}
	im = m.G5
	if d != im {
		goto bS
	}
aB:
	in = m.G11
	dE = base.B2i32(d == in)
bT:
	if dE == 0 {
		N = d
		h = c
		O = v
		gE = base.B2i32(bP == a0)
		goto aq
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iq = m.G20
	if ip != iq {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dF <= ir>>1 {
		goto bV
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dG
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	it = *(*int32)(unsafe.Add(a, uint32(is+dG<<2)))
	e = it
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	iw = m.G1
	if e != 0 {
		goto bW
	}
	cl = d
	cm = 562
	cn = iw + 2134
	goto ay
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dm + 1
bX:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	a3 = m.Env.PyObject_VectorcallMethod(m, h3, b+96, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < do {
		goto aD
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	if dp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	h4 = m.G1
	if a3 != 0 {
		goto bY
	}
	aK = j
	aL = bU
	aM = 558
	aN = h4 + 2134
	goto f
bK:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aE
	}
	hN = m.G15
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, c9, hO)
	a = m.M
	if hP != 0 {
		goto bZ
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	hQ = m.G1
	aK = j
	aL = da
	aM = 557
	aN = hQ + 2134
	goto f
aE:
	bT = Fn9209(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT
	hR = m.G1
	if bT != 0 {
		S = bT
		goto bM
	}
	cl = j
	cm = 557
	cn = hR + 2134
	goto ay
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bN:
	hV = m.Env.PyObject_GetAttr(m, S, db)
	a = m.M
	n = hV
	goto bO
bP:
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < de {
		goto aF
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = df
	if df != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hX = m.G11
	if n == hX {
		goto aG
	}
	hY = m.G12
	if n == hY {
		goto aG
	}
	hZ = m.G5
	if n != hZ {
		goto b0
	}
aG:
	h0 = m.G11
	di = base.B2i32(n == h0)
b1:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	if di == dl {
		d = j
		goto aA
	}
	goto ax
b0:
	h1 = m.G1
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dg <= dh {
		di = dh
		goto b1
	}
	aK = j
	aL = dg
	aM = dd
	aN = h1 + 2134
	goto f
bY:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto aI
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	ds = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[498])))
	bV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[499])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bV, h6)
	a = m.M
	if aE == 0 {
		goto b2
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	T = aE
b4:
	ic = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[504])))
	id = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dx == 0 {
		goto b5
	}
	ie = m.G12
	ig = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, T, dw, ie)
	a = m.M
	dy = ig
b6:
	ij = m.G1
	dz = 0
	if dz <= dy {
		goto b7
	}
	ci = dz
	cj = ij + 2134
	goto E
b2:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aJ
	}
	h7 = m.G15
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, du, h8)
	a = m.M
	if h9 != 0 {
		goto b8
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	ia = m.G1
	ci = dv
	cj = ia + 2134
	goto E
aJ:
	bW = Fn9209(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	ib = m.G1
	if bW != 0 {
		T = bW
		goto b4
	}
	ci = bU
	cj = ib + 2134
	goto E
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b5:
	ih = m.G12
	ii = m.Env.PyObject_SetAttr(m, T, dw, ih)
	a = m.M
	dy = ii
	goto b6
b7:
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = a3
	goto aA
bS:
	io = m.G1
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dC <= dD {
		dE = dD
		goto bT
	}
	aK = d
	aL = dC
	aM = 560
	aN = io + 2134
	goto f
bU:
	iv = Fn9439(m, d)
	a = m.M
	e = iv
	goto aC
bV:
	iu = Fn9438(m, d)
	a = m.M
	e = iu
	goto aC
bW:
	if v == 0 {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bX = ix
b9:
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	if U == 0 {
		goto ca
	}
	iy = m.G5
	if U != iy {
		goto cb
	}
ca:
	dJ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dJ != 0 {
		bX = dJ
		goto b9
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	dM = bY
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G28
	if iA == iB {
		goto ce
	}
	a4 = -2147483648
	J = 0
	a5 = c6
	V = e
H:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	W = Fn9204(m, V, a5, a4, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if J == b2 {
		goto I
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto aL
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	iC = m.G1
	if W == dW {
		goto cf
	}
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aM:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == dZ {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a7 == d2 {
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d3 {
		goto K
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4
	if d4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d5
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == d5 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = a1
	at = a2
g:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[507])))
	if ju == 0 {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	jv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[501])))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fp == 0 {
		goto cg
	}
	jx = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, g, fo)
	a = m.M
	ah = jx
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	jz = m.G1
	if ah != 0 {
		goto ci
	}
	cf = 0
	cg = jz + 2134
	goto F
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dK + 1
cj:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
ck:
	iz = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	dM = iz
	goto cc
ce:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
cl:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	b0 = 1
	b1 = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a4 = b0
	J = ao
	a5 = b1
	V = ap
	goto H
cf:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	iD = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	iE = m.G15
	d9 = 568
	if d8 != 0 {
		goto cn
	}
	bk = d9
	bl = iD + 2134
M:
	fd = 0
	fe = bk
	ff = bl
co:
	fg = 0
	ab = fg
	ac = fd
	ad = fe
	ae = ff
	af = fg
	ag = X
d:
	fh = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(fh)))
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(fh))) = js
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto N
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		goto N
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj
	if fj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if bo == 0 {
		goto O
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fk {
		goto O
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl
	if fl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	if bn == 0 {
		goto P
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
P:
	z = d
	r = ab
	s = ac
	f = c
	aj = ad
	ak = ae
	A = e
	al = R
	t = af
	u = ag
	goto c
cn:
	if W != 0 {
		goto cp
	}
	Y = 568
cq:
	if W != 0 {
		goto cr
	}
	Z = iC + 2134
cs:
	aa = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	K = *(*int32)(unsafe.Add(a, uint32(iE)))
	if aa == K {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	if ea&67108864 == 0 {
		goto ct
	}
	iG = Fn9342(m, aa, K)
	a = m.M
	b6 = iG
aN:
	if b6 == 0 {
		goto aO
	}
Q:
	b7 = m.G1
	Fn9206(m, b7+58445, Y, Z)
	a = m.M
	Fn9335(m, aF, b+116, b+104, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[498])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[508])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b8, iQ)
	a = m.M
	if aG == 0 {
		goto cu
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		w = aG
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef + 1
	w = aG
aP:
	iW = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[509])))
	iX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ej == 0 {
		goto cv
	}
	iY = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, w, ei)
	a = m.M
	i = iY
cw:
	i0 = m.G1
	aq = 570
	if i != 0 {
		goto cx
	}
	fd = w
	fe = aq
	ff = i0 + 2134
	goto co
cp:
	Y = a2
	goto cq
cr:
	Z = a1
	goto cs
aO:
	ce = 0
	ab = ce
	ac = ce
	ad = Y
	ae = Z
	af = ce
	ag = X
	goto d
ct:
	iH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < iI {
		goto h
	}
	if -1 < ea {
		goto h
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if iJ&1073741824 == 0 {
		goto h
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if iK&64 == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if b3 == 0 {
		goto cy
	}
	iL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eb {
		goto cz
	}
	bk = d9
	bl = iL + 2134
	goto M
h:
	iO = m.Env.PyErr_GivenExceptionMatches(m, aa, K)
	a = m.M
	b6 = iO
	goto aN
cy:
	b5 = aa
cA:
	if b5 == 0 {
		goto cB
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if ee != K {
		b5 = ee
		goto cA
	}
	goto Q
cz:
	ec = eb
	b4 = b3 + 16
cC:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iM == K {
		goto Q
	}
	ed = ec + -1
	if ed != 0 {
		ec = ed
		b4 = b4 + 4
		goto cC
	}
	goto aO
cB:
	iN = m.G18
	b6 = base.B2i32(K == iN)
	goto aN
cu:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aQ
	}
	iR = m.G1
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, eg, iT)
	a = m.M
	if iU != 0 {
		goto cD
	}
	bk = 570
	bl = iR + 2134
	goto M
aQ:
	iV = m.G1
	eh = Fn9209(m, b8)
	a = m.M
	if eh != 0 {
		w = eh
		goto aP
	}
	bk = 570
	bl = iV + 2134
	goto M
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cv:
	iZ = m.Env.PyObject_GetAttr(m, w, ei)
	a = m.M
	i = iZ
	goto cw
cx:
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto aR
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	em = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[498])))
	b9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[508])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b9, i2)
	a = m.M
	if aH == 0 {
		goto cE
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		x = aH
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	x = aH
aS:
	i8 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[510])))
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	et = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if et == 0 {
		goto cF
	}
	ja = m.T0[et].(func(*base.Module, int32, int32) int32)(m, x, es)
	a = m.M
	y = ja
cG:
	jc = m.G1
	if y != 0 {
		goto cH
	}
	bh = x
	bi = jc + 2134
	bj = X
R:
	ab = bh
	ac = 0
	ad = aq
	ae = bi
	af = i
	ag = bj
	goto d
cE:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aT
	}
	i3 = m.G1
	i4 = m.G15
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, eo, i5)
	a = m.M
	if i6 != 0 {
		goto cI
	}
	eq = i3 + 2134
cJ:
	er = 0
	ab = er
	ac = er
	ad = aq
	ae = eq
	af = i
	ag = X
	goto d
aT:
	i7 = m.G1
	ep = Fn9209(m, b9)
	a = m.M
	if ep != 0 {
		x = ep
		goto aS
	}
	eq = i7 + 2134
	goto cJ
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cF:
	jb = m.Env.PyObject_GetAttr(m, x, es)
	a = m.M
	y = jb
	goto cG
cH:
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aU
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	jd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G28
	if jd == je {
		goto cK
	}
	ar = 0
	eA = -2147483648
	aI = y
	eB = c6
cL:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	o = Fn9204(m, aI, eB, eA, cc)
	a = m.M
	if ar == cc {
		goto S
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto S
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	if eD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	jf = m.G1
	aJ = 0
	if o != 0 {
		goto cM
	}
	eG = 0
	ab = aJ
	ac = eG
	ad = aq
	ae = jf + 2134
	af = i
	ag = eG
	goto d
cK:
	ca = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ew {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ew + 1
cN:
	ex = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex + 1
cO:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	ar = cb
	eA = 1
	aI = ca
	eB = b + 96
	goto cL
cM:
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jh = m.G21
	if jg != jh {
		goto cP
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if eH <= 1073741823 {
		goto cQ
	}
	k = o
T:
	jk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jk)+64))
	if eL == 0 {
		goto cR
	}
	eM = m.G1
	jl = m.Env.Py_EnterRecursiveCall(m, eM+9520)
	a = m.M
	if jl == 0 {
		goto cS
	}
	bh = aJ
	bi = eM + 2134
	bj = k
	goto R
aX:
	if 1073741823 < cd {
		k = a9
		goto T
	}
	eK = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eK
	if eK != 0 {
		k = a9
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = a9
	goto T
cP:
	ji = m.G1
	eJ = m.Env.PySequence_Tuple(m, o)
	a = m.M
	if eJ != 0 {
		goto cT
	}
	ab = aJ
	ac = o
	ad = aq
	ae = ji + 2134
	af = i
	ag = 0
	goto d
cQ:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	cd = eI
	a9 = o
	goto aX
cT:
	jj = *(*int32)(unsafe.Add(a, uint32(o)))
	cd = jj
	a9 = eJ
	goto aX
cU:
	fc = m.G1
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, fc+36487)
	a = m.M
	bh = aJ
	bi = fc + 2134
	bj = k
	goto R
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		goto aZ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto a0
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a0:
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == eY {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == e1 {
		goto W
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	be = *(*int32)(unsafe.Add(a, uint32(e4)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(e4))) = jp
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e5
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if be == e5 {
		goto X
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto X
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if bg == 0 {
		goto Y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e8 {
		goto Y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e9
	if e9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Y:
	if bf == 0 {
		as = Z
		at = Y
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		as = Z
		at = Y
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		as = Z
		at = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	as = Z
	at = Y
	goto g
cR:
	jo = m.G1
	eO = 0
	eP = m.Env.PyObject_Call(m, i, k, eO)
	a = m.M
	if eP != 0 {
		ba = eP
		goto aY
	}
	ab = 0
	ac = eO
	ad = aq
	ae = jo + 2134
	af = i
	ag = k
	goto d
cS:
	eN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		ba = eN
		goto aY
	}
	jm = m.G1
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto cU
	}
	bh = aJ
	bi = jm + 2134
	bj = k
	goto R
cg:
	jy = m.Env.PyObject_GetAttr(m, g, fo)
	a = m.M
	ah = jy
	goto ch
ci:
	jA = m.G1
	fq = 0
	fr = m.Env.PySequence_Contains(m, ah, e)
	a = m.M
	if !(fq <= fr) {
		cf = fq
		cg = jA + 2134
		goto F
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fs {
		goto a2
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ft
	if ft != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fu
	if fr == fu {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	goto bR
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fR + 1
cV:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aO != 0 {
		goto cW
	}
	cu = 0
a3:
	C = cu
	D = ct
	cv = B
	goto bg
cW:
	fS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fS {
		cu = aO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fS + 1
	cu = aO
	goto a3
aj:
	aR = gn
	aS = 574
	goto q
bh:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a4
	}
	jH = m.G15
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, fW, jI)
	a = m.M
	if jJ != 0 {
		goto cX
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fX
	gn = fX
	goto aj
a4:
	cx = Fn9209(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	if cx != 0 {
		L = cx
		goto bj
	}
	aR = 0
	aS = 574
	goto q
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bk:
	jO = m.G11
	jP = m.Env.PyObject_SetAttr(m, L, fY, jO)
	a = m.M
	f0 = jP
	goto bl
al:
	ga = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cv
	if bu == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
Z:
	if D == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if C == 0 {
		goto ab
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw == 0 {
		goto a5
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if jV == aw {
		goto a5
	}
	jW = m.Env.PyException_SetTraceback(m, bw, aw)
	a = m.M
a5:
	bx = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bw
	if bx == 0 {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gh {
		goto ac
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gi
	if gi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ac:
	if bv == 0 {
		goto ad
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gj {
		goto ad
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gk
	if gk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ad:
	if aw == 0 {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	E = z
	p = b
	F = f
	G = aj
	H = ak
	I = A
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f5 + 1
cY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aQ = m.Env.PyObject_VectorcallMethod(m, jU, b+96, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a6
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aQ == 0 {
		aR = cy
		aS = 576
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto al
bv:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto a8
	}
	j0 = m.G15
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, gH, j1)
	a = m.M
	if j2 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j3 = m.G1
	E = N
	p = b
	F = h
	G = 574
	H = j3 + 2134
	I = O
	goto a
a8:
	cB = Fn9209(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	j4 = m.G1
	if cB != 0 {
		P = cB
		goto bx
	}
	E = N
	p = b
	F = h
	G = 574
	H = j4 + 2134
	I = O
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
by:
	j9 = m.G11
	ka = m.Env.PyObject_SetAttr(m, P, gI, j9)
	a = m.M
	gK = ka
	goto bz
ap:
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < gV {
		ax = N
		ay = gU
		am = b
		az = h
		aA = O
		goto an
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV + 1
	ax = N
	ay = gW
	am = b
	az = h
	aA = O
	goto an
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gO + 1
c0:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gP
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	aU = m.Env.PyObject_VectorcallMethod(m, kg, b+96, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kh = m.G1
	if aU == 0 {
		E = N
		p = b
		F = h
		G = 576
		H = kh + 2134
		I = O
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gS {
		goto ba
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gT
	if gT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ap
bs:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	kj = m.G1
	E = bC
	p = b
	F = bE
	G = bF
	H = kj + 2134
	I = bG
	goto a
}
