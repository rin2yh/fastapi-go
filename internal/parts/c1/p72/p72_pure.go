//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p71"
	"unsafe"
)

func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fG, b, fH, bn, bo, b3, bp, fI, fJ, y, aM, fK, fL, fM, aN int32
	var b4, d, b5, b6, fN, bq, fO, ad, b7, aO, fP, fQ, fR, b8, b9, ca int32
	var fS, fT, fU, cb, u, fV, fW, br, bs, cc, cd, ce, cf, cg, ae, Q int32
	var ch, ci, c, cj, ck, cl, cm, fX, fY, fZ, f0, cn, co, cp, cq, aP int32
	var z, cr, f1, bt, f2, af, cs, ct, f3, f4, f5, cu, A, cv, cw, cx int32
	var cy, cz, cA, cB, f6, bu, f7, ag, cC, cD, f8, f9, ga, cE, v, gb int32
	var gc, bv, bw, cF, cG, cH, cI, cJ, ah, R, cK, g, cL, cM, cN, cO int32
	var cP, gd, ge, cQ, cR, aQ, cS, gf, cT, bx, cU, cV, ai, gg, gh, gi int32
	var gj, by, cW, cX, cY, gk, gl, gm, aR, cZ, bz, c0, bA, c1, c2, aj int32
	var ak, c3, c4, o, c5, c6, gn, bB, B, al, c7, gp, gq, c8, c9, da int32
	var db, dc, r, j, dd, de, gr, gs, df, aS, dg, gt, gu, gv, gw, dh int32
	var aT, di, dj, dk, dl, dm, gx, dn, do, gy, gz, gA, dp, bC, bD, bE int32
	var dq, l, n, dr, gB, bF, gC, am, ds, dt, gD, gE, gF, du, w, gG int32
	var gH, bG, bH, dv, dw, dx, dy, dz, an, S, dA, h, dB, dC, dD, dE int32
	var dF, gI, gJ, dG, dH, aU, dI, gK, dJ, bI, dK, dL, ao, gL, gM, gN int32
	var gO, bJ, dM, dN, dO, gP, gQ, gR, aV, dP, bK, dQ, dR, bL, dS, ap int32
	var aq, dT, dU, p, dV, dW, gS, bM, C, ar, dX, gT, gU, dY, dZ, d0 int32
	var d1, d2, e, f, d3, d4, d5, d6, gV, gW, d7, aW, d8, gX, gY, gZ int32
	var g0, d9, aX, ea, eb, g1, g2, g3, g4, ec, ed, bN, D, ee, g5, bO int32
	var g6, as, ef, eg, g7, g8, g9, eh, E, ei, ej, ek, el, em, en, eo int32
	var ha, bP, hb, at, ep, eq, hc, hd, he, er, x, hf, hg, bQ, bR, es int32
	var et, eu, ev, T, au, ew, ex, i, ey, ez, eA, eB, eC, hh, hi, eD int32
	var eE, aY, eF, hj, eG, bS, eH, eI, av, hk, hl, hm, hn, bT, eJ, eK int32
	var eL, ho, hp, hq, aZ, eM, bU, eN, eO, bV, eP, aw, ax, eQ, eR, q int32
	var eS, eT, hr, bW, F, ay, hs, ht, eU, eV, eW, eX, eY, s, k, eZ int32
	var e0, e1, e2, hu, hv, e3, a0, e4, hw, hx, hy, hz, e5, a1, e6, e7 int32
	var e8, e9, fa, hA, fb, fc, hB, hC, hD, bX, bY, t, G, a2, fd, fe int32
	var bZ, ff, fg, fh, hE, fi, fj, hF, hG, hH, b0, b1, fk, fl, fm, a3 int32
	var a4, a5, a6, a7, a8, az, aA, aB, aC, aD, aE, aF, fn, fo, H, I int32
	var J, K, L, N, a9, ba, bb, bc, bd, be, fp, fq, aG, aH, aI, aJ int32
	var aK, U, V, W, X, Y, fr, fs, bf, bg, bh, O, ft, fu, fv, Z int32
	var aa, ab, fw, bi, bj, ac, fx, fy, fz, fA, bk, bl, fB, fC, P, bm int32
	var fD, fE, fF, aL int32
	var hI int64
	_, _, _, _, _, _, _, _, _, _, _ = fM, fR, gj, gm, gA, gO, gR, hn, hq, hD, hH
	b2 = 0
	fG = m.G0
	b = fG - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	fH = m.G1
	hI = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hI
	if l3 == b2 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO + 59347
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO + 107899
	fP = m.G16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aO+107279, b+144)
	a = m.M
a:
	fF = m.G1
	Fn780(m, fF+59320, 1324, fF+2244)
	a = m.M
	aL = 0
f:
	m.G0 = b + 208
	return aL
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bm == 0 {
		aL = P
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fD {
		aL = P
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fE
	if fE != 0 {
		aL = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aL = P
	goto f
K:
	fB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fB {
		P = bk
		goto g
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fC
	if fC != 0 {
		P = bk
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	P = bk
	goto g
p:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if ac == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if bj == 0 {
		P = bi
		goto g
	}
	bk = bi
	bl = bj
	goto K
b:
	fw = m.G1
	Fn780(m, fw+59320, Z, fw+2244)
	a = m.M
	bi = 0
	bj = aa
	ac = ab
	goto p
h:
	if O == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	fv = m.G1
	Fn780(m, fv+59320, bh, fv+2244)
	a = m.M
	bi = 0
	bj = bf
	ac = bg
	goto p
i:
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fr {
		bf = V
		bg = W
		bh = X
		O = Y
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fs
	if fs != 0 {
		bf = V
		bg = W
		bh = X
		O = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bf = V
	bg = W
	bh = X
	O = Y
	goto h
j:
	if aG == 0 {
		bf = aH
		bg = aI
		bh = aJ
		O = aK
		goto h
	}
	U = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
	goto i
M:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		aG = a9
		aH = ba
		aI = bb
		aJ = bd
		aK = be
		goto j
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fq
	if fq != 0 {
		aG = a9
		aH = ba
		aI = bb
		aJ = bd
		aK = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aG = a9
	aH = ba
	aI = bb
	aJ = bd
	aK = be
	goto j
c:
	if K == 0 {
		aG = H
		aH = I
		aI = J
		aJ = L
		aK = N
		goto j
	}
	a9 = H
	ba = I
	bb = J
	bc = K
	bd = L
	be = N
	goto M
s:
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fn {
		H = az
		I = aA
		J = aC
		K = aD
		L = aE
		N = aF
		goto c
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fo
	if fo != 0 {
		H = az
		I = aA
		J = aC
		K = aD
		L = aE
		N = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	H = az
	I = aA
	J = aC
	K = aD
	L = aE
	N = aF
	goto c
k:
	az = a3
	aA = a4
	aB = a5
	aC = a6
	aD = a7
	aE = a8
	aF = 0
	goto s
N:
	Z = fk
	aa = fl
	ab = fm
	goto b
d:
	dr = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[3])))
	gC = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bF, gC)
	a = m.M
	if am == 0 {
		goto aY
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		w = am
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ds + 1
	w = am
O:
	gG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gH = m.G32
	if gG == gH {
		goto aZ
	}
	dz = b + 204
	an = w
	S = 0
	dA = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = S
	h = Fn772(m, an, dz, dA)
	a = m.M
	if S == 0 {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		goto t
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if h == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gI = m.G13
	if dF == gI {
		goto a1
	}
	gJ = m.G11
	if dF != gJ {
		goto a2
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dG != 2 {
		ao = dG
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dI {
		dJ = dH
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI + 1
	gK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dJ = gK
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dK <= 1073741823 {
		dR = dK
		bL = bI
		dS = aU
		goto R
	}
	ap = bI
	aq = aU
S:
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dT {
		e = ap
		f = aq
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU == 0 {
		d0 = h
		d1 = ap
		d2 = aq
		goto T
	}
	e = ap
	f = aq
l:
	if n == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G11
	if gV != gW {
		goto a4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d7 <= aW {
		goto V
	}
	if aW <= d7>>1 {
		goto V
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d8 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + 1
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gX+aW<<2))) = f
m:
	g1 = m.G26
	if e == g1 {
		goto W
	}
	g2 = m.G14
	if e == g2 {
		goto W
	}
	g3 = m.G5
	if e != g3 {
		goto a6
	}
W:
	g4 = m.G26
	ed = base.B2i32(e == g4)
a7:
	if ed == 0 {
		goto X
	}
	bN = 0
	D = Fn948(m, e, bN, bN)
	a = m.M
	if D == bN {
		goto Y
	}
	ee = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[4])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if as == 0 {
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		E = as
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
	E = as
Z:
	ei = 0
	ej = m.Env.PySequence_Contains(m, E, D)
	a = m.M
	if ei <= ej {
		goto a9
	}
	a3 = D
	a4 = e
	a5 = E
	a6 = f
	a7 = ei
	a8 = 1337
	goto k
aa:
	l = d
	n = 0
	goto d
ab:
	Z = 1332
	aa = d
	ab = dq
	goto b
ac:
	if cq == 0 {
		goto aa
	}
	aP = 0
	z = Fn948(m, d, aP, aP)
	a = m.M
	if z == aP {
		dq = aP
		goto ab
	}
	cr = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	bt = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bt, f2)
	a = m.M
	if af == 0 {
		goto ba
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		A = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	A = af
ad:
	cv = 0
	cw = m.Env.PySequence_Contains(m, A, z)
	a = m.M
	if cv <= cw {
		goto bb
	}
	a3 = A
	a4 = d
	a5 = z
	a6 = cv
	a7 = 0
	a8 = 1332
	goto k
w:
	cp = m.G1
	Fn780(m, cp+59320, 1331, cp+2244)
	a = m.M
	bk = 0
	bl = d
	goto K
x:
	fV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fW = m.G32
	if fV == fW {
		goto bc
	}
	cg = b + 204
	ae = u
	Q = 0
	ch = -2147483648
bd:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Q
	c = Fn772(m, ae, cg, ch)
	a = m.M
	if Q == ci {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if c == 0 {
		goto w
	}
	fX = m.G26
	if d == fX {
		goto af
	}
	fY = m.G14
	if d == fY {
		goto af
	}
	fZ = m.G5
	if d != fZ {
		goto be
	}
af:
	f0 = m.G26
	cq = base.B2i32(d == f0)
	goto ac
bf:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bg
	}
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ca, fT)
	a = m.M
	if fU == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cb = Fn783(m, bq)
	a = m.M
	if cb == 0 {
		goto w
	}
	u = cb
	goto x
bh:
	if y == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
bi:
	b6 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bq, fO)
	a = m.M
	if ad == 0 {
		goto bf
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		u = ad
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7 + 1
	u = ad
	goto x
I:
	if l2 != 1 {
		goto aX
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aN
	d = aN
	goto z
J:
	bp = 0
	fI = m.G1
	fJ = Fn927(m, l3, l1+l2<<2, b+200, bp, b+196, l2, bn, fI+59347, bp)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fJ < bp {
		goto bh
	}
	if l2 != 0 {
		d = y
		goto z
	}
	if y != 0 {
		d = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aM + 59347
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM + 107899
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aM+107279, b+176)
	a = m.M
	goto a
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	goto J
bc:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cc {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cc + 1
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cd + 1
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cg = b + 200
	ae = br
	Q = bs
	ch = 1
	goto bd
be:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cn <= co {
		cq = co
		goto ac
	}
	dq = cn
	goto ab
ah:
	bE = 0
	a3 = bE
	a4 = d
	a5 = z
	a6 = bE
	a7 = bE
	a8 = 1332
	goto k
ba:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bn
	}
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, ct, f4)
	a = m.M
	if f5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cu = Fn783(m, bt)
	a = m.M
	if cu == 0 {
		goto ah
	}
	A = cu
	goto ad
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if cw != 1 {
		goto aa
	}
	cB = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	bu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[5])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bu, f7)
	a = m.M
	if ag == 0 {
		goto bo
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		v = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC + 1
	v = ag
ak:
	gb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gc = m.G32
	if gb == gc {
		goto bp
	}
	cJ = b + 204
	ah = v
	R = 0
	cK = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R
	g = Fn772(m, ah, cJ, cK)
	a = m.M
	if R == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if g == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gd = m.G13
	if cP == gd {
		goto br
	}
	ge = m.G11
	if cP != ge {
		goto bs
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cQ != 2 {
		ai = cQ
		goto am
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cS {
		cT = cR
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cS + 1
	gf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = gf
bt:
	bx = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if cU <= 1073741823 {
		bA = bx
		c1 = cU
		c2 = aQ
		goto an
	}
	aj = bx
	ak = aQ
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		r = aj
		j = ak
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 == 0 {
		da = g
		db = aj
		dc = ak
		goto ap
	}
	r = aj
	j = ak
n:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto aq
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G11
	if gr != gs {
		goto bu
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df <= aS {
		goto ar
	}
	if aS <= df>>1 {
		goto ar
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dg + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gt+aS<<2))) = j
	l = r
	n = j
	goto d
B:
	Z = 1333
	aa = d
	ab = 0
	goto b
bo:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bw
	}
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cE = Fn783(m, bu)
	a = m.M
	if cE == 0 {
		goto B
	}
	v = cE
	goto ak
bp:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cF + 1
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cG + 1
by:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto as
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	cJ = b + 200
	ah = bv
	R = bw
	cK = 2
	goto bq
C:
	U = g
	V = d
	W = bC
	X = bD
	Y = 0
	goto i
at:
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	gx = Fn1035(m)
	a = m.M
	if gx != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dn = m.G1
	if B != 0 {
		goto bA
	}
	do = 29282
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn + do
	gy = m.G34
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dn+56102, b+128)
	a = m.M
bz:
	dp = 0
	H = dp
	I = d
	J = 0
	K = B
	L = 1333
	N = dp
	goto c
ap:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	r = db
	j = dc
	goto n
bC:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto av
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	gn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	B = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if B != 0 {
		goto bD
	}
	dk = 0
	goto at
aw:
	bC = 0
	bD = 1333
	goto C
bs:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bC
	}
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1 + 1
	aj = bA
	ak = c2
	goto ao
bE:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cZ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ + 1
bF:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741824 <= c0 {
		aj = bz
		ak = aR
		goto ao
	}
	bA = bz
	c1 = c0
	c2 = aR
	goto an
am:
	if ai < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	gg = m.G1
	gh = m.G34
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+107363, b+96)
	a = m.M
	goto aw
br:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cV == 2 {
		goto bE
	}
	ai = cV
	goto am
bG:
	by = 0
	cW = 1333
	if ai < by {
		bC = by
		bD = cW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cX = m.G1
	if ai == 1 {
		goto bH
	}
	cY = 29282
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX + cY
	gk = m.G34
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cX+56102, b+112)
	a = m.M
	bC = by
	bD = cW
	goto C
bH:
	cY = 107899
	goto bI
bD:
	al = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		dk = 1
		goto at
	}
	c7 = 0
	gp = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gq = Fn1038(m, gp, 2)
	a = m.M
	if !(c7 <= gq) {
		az = 0
		aA = d
		aB = al
		aC = c7
		aD = B
		aE = 1333
		aF = o
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		r = al
		j = B
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		r = al
		j = B
		goto n
	}
	da = o
	db = al
	dc = B
	goto ap
ax:
	fk = 1334
	fl = r
	fm = j
	goto N
bu:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	dh = 0
	aT = m.Env.PyObject_VectorcallMethod(m, gw, b+200, int32(-2147483646), dh)
	a = m.M
	if aT == dh {
		goto ax
	}
	di = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < di {
		l = r
		n = j
		goto d
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dj
	if dj != 0 {
		l = r
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	l = r
	n = j
	goto d
ar:
	gu = m.Env.PyList_Append(m, c, j)
	a = m.M
	if 0 <= gu {
		l = r
		n = j
		goto d
	}
	goto ax
bA:
	do = 107899
	goto bB
u:
	fk = 1335
	fl = l
	fm = n
	goto N
aY:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bJ
	}
	gD = m.G20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dt, gE)
	a = m.M
	if gF == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	du = Fn783(m, bF)
	a = m.M
	if du == 0 {
		goto u
	}
	w = du
	goto O
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dv + 1
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dw + 1
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	dz = b + 200
	an = bG
	S = bH
	dA = 2
	goto a0
D:
	U = h
	V = l
	W = n
	X = b0
	Y = b1
	goto i
az:
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ff
	fi = m.G1
	if C != 0 {
		goto bN
	}
	fj = 29282
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fi + fj
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, fi+56102, b+80)
	a = m.M
bM:
	H = 0
	I = l
	J = n
	K = C
	L = 1335
	N = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	e = d1
	f = d2
	goto l
bP:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	gS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	C = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if C != 0 {
		goto bQ
	}
	ff = 0
	goto az
aC:
	b0 = 1335
	b1 = 0
	goto D
a2:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p != 0 {
		goto bP
	}
	goto aC
R:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dR + 1
	ap = bL
	aq = dS
	goto S
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dP + 1
bS:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dQ {
		ap = bK
		aq = aV
		goto S
	}
	dR = dQ
	bL = bK
	dS = aV
	goto R
Q:
	if ao < 3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gL = m.G1
	gM = m.G34
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+107363, b+48)
	a = m.M
	goto aC
a1:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dL == 2 {
		goto bR
	}
	ao = dL
	goto Q
bT:
	bJ = 0
	dM = 1335
	if ao < bJ {
		b0 = dM
		b1 = bJ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	dN = m.G1
	if ao == 1 {
		goto bU
	}
	dO = 29282
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + dO
	gP = m.G34
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, dN+56102, b+64)
	a = m.M
	b0 = dM
	b1 = bJ
	goto D
bU:
	dO = 107899
	goto bV
bQ:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ar == 0 {
		ff = 1
		goto az
	}
	dX = 0
	gT = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gU = Fn1038(m, gT, 2)
	a = m.M
	if !(dX <= gU) {
		az = dX
		aA = l
		aB = ar
		aC = n
		aD = C
		aE = 1335
		aF = p
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		e = ar
		f = C
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		e = ar
		f = C
		goto l
	}
	d0 = p
	d1 = ar
	d2 = C
	goto T
E:
	Z = bZ
	aa = e
	ab = f
	goto b
aD:
	bZ = 1336
	goto E
a4:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	d9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, g0, b+200, int32(-2147483646), d9)
	a = m.M
	if aX == d9 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto m
V:
	gY = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= gY {
		goto m
	}
	goto aD
e:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 != 0 {
		goto bW
	}
	Z = 1340
	aa = t
	ab = G
	goto b
X:
	t = e
	G = f
	goto e
Y:
	bZ = 1337
	goto E
a6:
	ec = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ec < 0 {
		goto Y
	}
	ed = ec
	goto a7
aE:
	U = D
	V = e
	W = f
	X = 1337
	Y = 0
	goto i
a8:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bX
	}
	g7 = m.G20
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, eg, g8)
	a = m.M
	if g9 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	eh = Fn783(m, bO)
	a = m.M
	if eh == 0 {
		goto aE
	}
	E = eh
	goto Z
a9:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	if ej != 1 {
		goto X
	}
	eo = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	bP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[5])))
	hb = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, ha, bP, hb)
	a = m.M
	if at == 0 {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		x = at
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ep + 1
	x = at
aH:
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hg = m.G32
	if hf == hg {
		goto bZ
	}
	T = 0
	au = x
	ew = b + 204
	ex = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = T
	i = Fn772(m, au, ew, ex)
	a = m.M
	if T == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	if i == 0 {
		goto G
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = m.G13
	if eC == hh {
		goto b1
	}
	hi = m.G11
	if eC != hi {
		goto b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eD != 2 {
		av = eD
		goto aJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eF {
		eG = eE
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF + 1
	hj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eG = hj
b3:
	bS = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if eH <= 1073741823 {
		eO = eH
		bV = bS
		eP = aY
		goto aK
	}
	aw = bS
	ax = aY
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		s = aw
		k = ax
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR == 0 {
		eW = aw
		eX = i
		eY = ax
		goto aM
	}
	s = aw
	k = ax
o:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eZ {
		goto aN
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aN:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto aO
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	if e2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = m.G11
	if hu != hv {
		goto b4
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e3 <= a0 {
		goto aP
	}
	if a0 <= e3>>1 {
		goto aP
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0 + 1
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hw+a0<<2))) = k
	t = s
	G = k
	goto e
G:
	bZ = 1338
	goto E
bY:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto b6
	}
	hc = m.G20
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_GivenExceptionMatches(m, eq, hd)
	a = m.M
	if he == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	er = Fn783(m, bP)
	a = m.M
	if er == 0 {
		goto G
	}
	x = er
	goto aH
bZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < es {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = es + 1
b7:
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < et {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et + 1
b8:
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aQ
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	T = bR
	au = bQ
	ew = b + 200
	ex = 2
	goto b0
H:
	a3 = 0
	a4 = e
	a5 = i
	a6 = f
	a7 = bX
	a8 = bY
	goto k
aR:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	hA = Fn1035(m)
	a = m.M
	if hA != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8
	fb = m.G1
	if F != 0 {
		goto ca
	}
	fc = 29282
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	hB = m.G34
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, fb+56102, b+32)
	a = m.M
b9:
	H = 0
	I = e
	J = f
	K = F
	L = 1338
	N = 0
	goto c
aM:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	s = eW
	k = eY
	goto o
cc:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		goto aT
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eT
	if eT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	hr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(hr)+112))
	F = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if F != 0 {
		goto cd
	}
	e8 = 0
	goto aR
aU:
	bX = 0
	bY = 1338
	goto H
b2:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto cc
	}
	goto aU
aK:
	*(*int32)(unsafe.Add(a, uint32(bV))) = eO + 1
	aw = bV
	ax = eP
	goto aL
ce:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eM + 1
cf:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= eN {
		aw = bU
		ax = aZ
		goto aL
	}
	eO = eN
	bV = bU
	eP = aZ
	goto aK
aJ:
	if av < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hk = m.G1
	hl = m.G34
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+107363, b)
	a = m.M
	goto aU
b1:
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eI == 2 {
		goto ce
	}
	av = eI
	goto aJ
cg:
	bT = 0
	eJ = 1338
	if av < bT {
		bX = bT
		bY = eJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	eK = m.G1
	if av == 1 {
		goto ch
	}
	eL = 29282
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	ho = m.G34
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, eK+56102, b+16)
	a = m.M
	bX = bT
	bY = eJ
	goto H
ch:
	eL = 107899
	goto ci
cd:
	ay = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ay == 0 {
		e8 = 1
		goto aR
	}
	hs = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ht = Fn1038(m, hs, 2)
	a = m.M
	if !(0 <= ht) {
		a9 = ay
		ba = e
		bb = f
		bc = F
		bd = 1338
		be = q
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eU {
		s = ay
		k = F
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eV
	if eV != 0 {
		s = ay
		k = F
		goto o
	}
	eW = ay
	eX = q
	eY = F
	goto aM
aV:
	Z = 1339
	aa = s
	ab = k
	goto b
b4:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	e5 = 0
	a1 = m.Env.PyObject_VectorcallMethod(m, hz, b+200, int32(-2147483646), e5)
	a = m.M
	if a1 == e5 {
		goto aV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		t = s
		G = k
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		t = s
		G = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	t = s
	G = k
	goto e
aP:
	hx = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= hx {
		t = s
		G = k
		goto e
	}
	goto aV
ca:
	fc = 107899
	goto cb
bW:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = c
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fe + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = t
	bi = a2
	bj = t
	ac = G
	goto p
bN:
	fj = 107899
	goto bO
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fy, b, fz, bn, bo, bZ, bp, fA, fB, x, aJ, fC, fD, fE, aK int32
	var b0, i, b1, b2, fF, bq, fG, Y, b3, aL, fH, fI, fJ, b4, b5, b6 int32
	var fK, fL, fM, b7, q, fN, fO, br, bs, b8, b9, ca, cb, Z, cc, H int32
	var cd, ce, c, cf, cg, ch, ci, cj, fP, bt, fQ, aa, ck, cl, fR, fS int32
	var fT, cm, r, fU, fV, bu, bv, cn, co, cp, cq, ab, cr, I, cs, g int32
	var ct, cu, cv, cw, cx, fW, fX, cy, cz, aM, cA, fY, cB, bw, cC, cD int32
	var ac, fZ, f0, f1, f2, bx, cE, cF, cG, f3, f4, f5, aN, cH, by, cI int32
	var bz, cJ, cK, ad, ae, cL, cM, k, cN, cO, f6, bA, w, af, cP, f7 int32
	var f8, cQ, cR, cS, cT, cU, d, e, cV, cW, f9, ga, cX, aO, cY, gb int32
	var gc, gd, ge, cZ, aP, c0, c1, gf, gg, gh, gi, c2, c3, c4, ag, f int32
	var gj, c5, gk, gl, gm, gn, ah, bB, c6, c7, gp, c8, gq, gr, gs, gt int32
	var gu, c9, gv, da, gw, ai, db, gx, dc, aQ, dd, de, gy, df, gz, dg int32
	var gA, gB, j, dh, gC, bC, gD, aj, di, dj, gE, gF, gG, dk, s, gH int32
	var dl, gI, dm, gJ, gK, t, bD, dn, do, gL, gM, bE, bF, dp, dq, dr int32
	var ds, ak, J, dt, du, gN, gO, n, dv, dw, dx, dy, gP, gQ, dz, aR int32
	var dA, gR, dB, gS, gT, gU, dC, aS, dD, dE, dF, dG, dH, dI, dJ, aT int32
	var dK, dL, dM, gV, bG, gW, al, dN, dO, gX, gY, gZ, dP, u, g0, dQ int32
	var g1, dR, bH, g2, g3, bI, dS, g4, g5, g6, g7, dT, dU, o, dV, dW int32
	var g8, g9, dX, aU, dY, ha, dZ, hb, hc, hd, bJ, aV, d0, d1, d2, d3 int32
	var d4, he, bK, hf, am, d5, d6, hg, hh, hi, d7, p, d8, d9, ea, hj int32
	var hk, hl, hm, hn, ho, hp, an, hq, hr, bL, bM, eb, ec, ed, ee, K int32
	var ef, eg, ao, h, eh, ei, ej, ek, el, em, en, hs, ht, eo, ep, aW int32
	var eq, hu, er, bN, es, et, ap, hv, hw, hx, hy, bO, eu, ev, ew, hz int32
	var hA, hB, aX, ex, bP, ey, ez, eA, bQ, aq, ar, eB, eC, l, eD, eE int32
	var hC, bR, y, as, eF, hD, hE, eG, eH, eI, eJ, eK, z, v, eL, eM int32
	var eN, eO, hF, aY, eP, eQ, eR, eS, eT, eU, hG, eV, eW, hH, hI, hJ int32
	var bS, bT, eX, aZ, a0, bU, bV, a1, a2, a3, L, eY, eZ, e0, hK, e1 int32
	var e2, hL, hM, hN, N, e3, at, au, av, aw, ax, ay, az, e4, e5, bW int32
	var bX, e6, aA, aB, aC, aD, aE, aF, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, O, P, Q, R, S, T, a4, a5, a6, a7, a8, a9, fh, fi int32
	var A, B, C, D, E, fj, fk, U, V, W, X, ba, bb, bc, bd, fl int32
	var fm, be, bf, bg, fn, bh, bi, bj, fo, aG, aH, F, fp, fq, fr, fs int32
	var bk, bl, ft, fu, G, bm, fv, fw, fx, aI int32
	var hO int64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f2, f5, hn, hy, hB, hJ, hN
	bY = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	fz = m.G1
	hO = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	if l3 == bY {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 80432
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 107899
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aL+107279, b+112)
	a = m.M
a:
	fx = m.G1
	Fn780(m, fx+80405, 1686, fx+2244)
	a = m.M
	aI = 0
f:
	m.G0 = b + 176
	return aI
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bm == 0 {
		aI = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		aI = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		aI = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aI = G
	goto f
L:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		G = bl
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		G = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	G = bl
	goto g
h:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if F == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if aG == 0 {
		G = aH
		goto g
	}
	bk = aG
	bl = aH
	goto L
i:
	fo = m.G1
	Fn780(m, fo+80405, bj, fo+2244)
	a = m.M
	aG = bh
	aH = 0
	F = bi
	goto h
t:
	bh = i
	bi = 0
	bj = 1691
	goto i
j:
	fn = m.G1
	Fn780(m, fn+80405, bg, fn+2244)
	a = m.M
	aG = be
	aH = 0
	F = bf
	goto h
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	be = ba
	bf = bb
	bg = bd
	goto j
c:
	if W == 0 {
		be = U
		bf = V
		bg = X
		goto j
	}
	ba = U
	bb = V
	bc = W
	bd = X
	goto N
k:
	if B == 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = A
	V = C
	W = D
	X = E
	goto c
O:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a5
	B = a6
	C = a7
	D = a8
	E = a9
	goto k
d:
	if O == 0 {
		A = P
		B = Q
		C = R
		D = S
		E = T
		goto k
	}
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
	a9 = T
	goto O
P:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	O = fa
	P = fb
	Q = fc
	R = fe
	S = ff
	T = fg
	goto d
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = 0
		T = aF
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	e9 = 0
	if e8 != 0 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = e9
		T = aF
		goto d
	}
	fa = aA
	fb = aB
	fc = aC
	fd = aD
	fe = aE
	ff = e9
	fg = aF
	goto P
v:
	e6 = 0
	aA = e6
	aB = i
	aC = e6
	aD = g
	aE = bW
	aF = bX
	goto u
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e4 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5
	if e5 != 0 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	fa = at
	fb = au
	fc = av
	fd = aw
	fe = ax
	ff = ay
	fg = az
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hK = Fn1035(m)
	a = m.M
	if hK != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eY
	e1 = m.G1
	if w != 0 {
		goto aS
	}
	e2 = 29282
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1 + e2
	hL = m.G34
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, e1+56102, b+96)
	a = m.M
aR:
	N = 0
	e3 = 1691
	if w == N {
		bh = i
		bi = N
		bj = e3
		goto i
	}
	at = N
	au = i
	av = N
	aw = w
	ax = N
	ay = N
	az = e3
	goto w
b:
	bh = d
	bi = e
	bj = L
	goto i
S:
	L = 1692
	goto b
l:
	aA = 0
	aB = d
	aC = a1
	aD = a2
	aE = e
	aF = a3
	goto u
x:
	a1 = bU
	a2 = j
	a3 = bV
	goto l
T:
	bU = 0
	bV = 1694
	goto x
aU:
	dM = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[8])))
	gW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bG, gW)
	a = m.M
	if al == 0 {
		goto aV
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		u = al
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dN + 1
	u = al
U:
	g0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[9])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if dR == 0 {
		goto aW
	}
	bH = 1697
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+14230)
	a = m.M
	if g3 == 0 {
		goto aX
	}
	aZ = 0
	a0 = bH
y:
	a4 = u
	a5 = d
	a6 = aZ
	a7 = e
	a8 = 0
	a9 = a0
	goto O
V:
	gy = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[10])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dg == 0 {
		goto aY
	}
	gA = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	j = gA
aZ:
	if j != 0 {
		goto a0
	}
	L = 1694
	goto b
m:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if aQ == 0 {
		goto aU
	}
	goto V
a1:
	db = 0
	gx = m.Env.PyObject_RichCompare(m, f, c5, int32(3))
	a = m.M
	dc = Fn963(m, gx)
	a = m.M
	if db <= dc {
		aQ = dc
		goto m
	}
	a1 = db
	a2 = f
	a3 = 1693
	goto l
z:
	aQ = 1
	goto m
e:
	if ai == 64 {
		aQ = ag
		goto m
	}
	goto z
a2:
	if bB == 0 {
		goto a3
	}
	if ah&64 != 0 {
		goto a4
	}
	c9 = 28
a5:
	da = f + c9
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	ai = gw
	goto e
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	ai = gu
	goto e
a8:
	if bB == 0 {
		goto a9
	}
	if ah&64 != 0 {
		goto ba
	}
	c8 = 28
bb:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c8))))
	ai = gq
	goto e
X:
	L = 1693
	goto b
Y:
	if c4 == 0 {
		goto V
	}
	ag = 0
	f = Fn948(m, d, ag, ag)
	a = m.M
	if f == ag {
		goto X
	}
	gj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[11])))
	if f == c5 {
		aQ = ag
		goto m
	}
	gk = m.G5
	if f == gk {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G33
	if gl != gm {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gn != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = ah & 32
	c6 = int32(uint32(ah)>>2) & 7
	if c6 == 1 {
		goto a8
	}
	if c6 != 2 {
		goto a2
	}
	if bB == 0 {
		goto a7
	}
	if ah&64 != 0 {
		goto bc
	}
	c7 = 28
bd:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(f+c7))))
	ai = gp
	goto e
A:
	c3 = m.G1
	Fn780(m, c3+80405, 1690, c3+2244)
	a = m.M
	bk = i
	bl = 0
	goto L
B:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G32
	if fN == fO {
		goto be
	}
	Z = q
	cc = b + 172
	H = 0
	cd = -2147483648
bf:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	c = Fn772(m, Z, cc, cd)
	a = m.M
	if H == ce {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	if c == 0 {
		goto A
	}
	cj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bt, fQ)
	a = m.M
	if aa == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		r = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	r = aa
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G32
	if fU == fV {
		goto bh
	}
	ab = r
	cr = b + 172
	I = 0
	cs = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	g = Fn772(m, ab, cr, cs)
	a = m.M
	if I == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if g == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G13
	if cx == fW {
		goto bj
	}
	fX = m.G11
	if cx != fX {
		goto bk
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ac = cy
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		cB = cz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fY
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cC <= 1073741823 {
		bz = bw
		cJ = cC
		cK = aM
		goto ad
	}
	ad = bw
	ae = aM
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		d = ad
		e = ae
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cS = ad
		cT = g
		cU = ae
		goto af
	}
	d = ad
	e = ae
n:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G11
	if f9 != ga {
		goto bm
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX <= aO {
		goto ah
	}
	if aO <= cX>>1 {
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aO<<2))) = e
o:
	gf = m.G26
	if d == gf {
		goto ai
	}
	gg = m.G14
	if d == gg {
		goto ai
	}
	gh = m.G5
	if d != gh {
		goto bo
	}
ai:
	gi = m.G26
	c4 = base.B2i32(d == gi)
	goto Y
bp:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bq
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, b6, fL)
	a = m.M
	if fM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	b7 = Fn783(m, bq)
	a = m.M
	if b7 == 0 {
		goto A
	}
	q = b7
	goto B
br:
	if x == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
bs:
	b2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[7])))
	fG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bq, fG)
	a = m.M
	if Y == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		q = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3 + 1
	q = Y
	goto B
J:
	if l2 != 1 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	i = aK
	goto E
K:
	bp = 0
	fA = m.G1
	fB = Fn927(m, l3, l1+l2<<2, b+168, bp, b+164, l2, bn, fA+80432, bp)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fB < bp {
		goto br
	}
	if l2 != 0 {
		i = x
		goto E
	}
	if x != 0 {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ + 80432
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ + 107899
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aJ+107279, b+144)
	a = m.M
	goto a
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	goto K
be:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
bw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	Z = br
	cc = b + 168
	H = bs
	cd = 1
	goto bf
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bx
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cl, fS)
	a = m.M
	if fT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cm = Fn783(m, bt)
	a = m.M
	if cm == 0 {
		goto t
	}
	r = cm
	goto aa
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
by:
	co = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = co + 1
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	ab = bu
	cr = b + 168
	I = bv
	cs = 2
	goto bi
af:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = cS
	e = cU
	goto n
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto bB
	}
	eY = 0
	goto Q
am:
	bW = 0
	bX = 1691
	goto v
bk:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bA
	}
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
	ad = bz
	ae = cK
	goto ae
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cH + 1
bD:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= cI {
		ad = by
		ae = aN
		goto ae
	}
	bz = by
	cJ = cI
	cK = aN
	goto ad
ac:
	if ac < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fZ = m.G1
	f0 = m.G34
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+107363, b+64)
	a = m.M
	goto am
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bC
	}
	ac = cD
	goto ac
bE:
	bx = 0
	cE = 1691
	if ac < bx {
		bW = bx
		bX = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cF = m.G1
	if ac == 1 {
		goto bF
	}
	cG = 29282
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF + cG
	f3 = m.G34
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, cF+56102, b+80)
	a = m.M
	bW = bx
	bX = cE
	goto v
bF:
	cG = 107899
	goto bG
bB:
	af = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if af == 0 {
		eY = 1
		goto Q
	}
	cP = 0
	f7 = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn1038(m, f7, 2)
	a = m.M
	if !(cP <= f8) {
		at = af
		au = i
		av = k
		aw = w
		ax = cP
		ay = 0
		az = 1691
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		d = af
		e = w
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		d = af
		e = w
		goto n
	}
	cS = af
	cT = k
	cU = w
	goto af
bm:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cZ = 0
	aP = m.Env.PyObject_VectorcallMethod(m, ge, b+168, int32(-2147483646), cZ)
	a = m.M
	if aP == cZ {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ah:
	gc = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= gc {
		goto o
	}
	goto S
bo:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c4 = c2
		goto Y
	}
	goto X
bc:
	c7 = 20
	goto bd
a9:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ai = gs
	goto e
ba:
	c8 = 20
	goto bb
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	da = gv
	goto a6
a4:
	c9 = 20
	goto a5
aY:
	gB = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	j = gB
	goto aZ
a0:
	dh = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[13])))
	gD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bC, gD)
	a = m.M
	if aj == 0 {
		goto bH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		s = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 1
	s = aj
an:
	gH = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[14])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dm == 0 {
		goto bI
	}
	gJ = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = gJ
bJ:
	bD = 1694
	if t == 0 {
		bU = s
		bV = bD
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gM = m.G32
	if gL == gM {
		goto bK
	}
	ak = t
	J = 0
	dt = b + 172
	du = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	n = Fn772(m, ak, dt, du)
	a = m.M
	if J == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	if n != 0 {
		goto bM
	}
	bU = 0
	bV = bD
	goto x
bH:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bN
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dj, gF)
	a = m.M
	if gG == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dk = Fn783(m, bC)
	a = m.M
	if dk == 0 {
		goto T
	}
	s = dk
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = gK
	goto bJ
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
bO:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dq + 1
bP:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	ak = bE
	J = bF
	dt = b + 168
	du = 2
	goto bL
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G11
	if gP != gQ {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dz <= aR {
		goto ar
	}
	if aR <= dz>>1 {
		goto ar
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gR+aR<<2))) = n
p:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bS
	}
	L = 1696
	goto b
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
au:
	aA = n
	aB = d
	aC = dD
	aD = j
	aE = e
	aF = bD
	goto u
bQ:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	dC = 0
	aS = m.Env.PyObject_VectorcallMethod(m, gU, b+168, int32(-2147483646), dC)
	a = m.M
	if aS != 0 {
		goto bT
	}
	dD = dC
	goto au
ar:
	dB = 0
	gS = m.Env.PyList_Append(m, j, n)
	a = m.M
	if gS < dB {
		dD = dB
		goto au
	}
	goto p
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d
	aG = d
	aH = aT
	F = e
	goto h
av:
	L = 1697
	goto b
aV:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bW
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dO, gY)
	a = m.M
	if gZ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dP = Fn783(m, bG)
	a = m.M
	if dP == 0 {
		goto av
	}
	u = dP
	goto U
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G11
	if g8 != g9 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dX <= aU {
		goto ay
	}
	if aU <= dX>>1 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+aU<<2))) = o
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	d4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[16])))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, he, bK, hf)
	a = m.M
	if am == 0 {
		goto bZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		p = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d5 + 1
	p = am
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if d9 == 0 {
		goto b0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b1
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = m.G1
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+72199, b)
	a = m.M
b2:
	ba = d
	bb = e
	bc = p
	bd = 1698
	goto N
aW:
	dT = 0
	dU = m.Env.PyObject_Call(m, u, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto aw
	}
	aZ = dT
	a0 = 1697
	goto y
aX:
	bI = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, u, dQ, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto aw
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		aZ = bI
		a0 = bH
		goto y
	}
	g5 = m.G1
	g6 = m.G24
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+53532)
	a = m.M
	aZ = bI
	a0 = bH
	goto y
aB:
	a1 = eX
	a2 = o
	a3 = 1697
	goto l
bX:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, hd, b+168, int32(-2147483646), bJ)
	a = m.M
	if aV == bJ {
		eX = bJ
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto q
ay:
	dZ = 0
	hb = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dZ <= hb {
		goto q
	}
	eX = dZ
	goto aB
G:
	L = 1698
	goto b
bZ:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b3
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d6, hh)
	a = m.M
	if hi == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	d7 = Fn783(m, bK)
	a = m.M
	if d7 == 0 {
		goto G
	}
	p = d7
	goto aA
b4:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hr = m.G32
	if hq == hr {
		goto b5
	}
	K = 0
	ef = b + 172
	eg = -2147483647
	ao = p
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	h = Fn772(m, ao, ef, eg)
	a = m.M
	if K == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	if h == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G13
	if en == hs {
		goto b7
	}
	ht = m.G11
	if en != ht {
		goto b8
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eo != 2 {
		ap = eo
		goto aE
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		er = ep
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eq + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = hu
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bN)))
	if es <= 1073741823 {
		ez = es
		eA = aW
		bQ = bN
		goto aF
	}
	aq = aW
	ar = bN
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		z = aq
		v = ar
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC == 0 {
		eI = h
		eJ = aq
		eK = ar
		goto aH
	}
	z = aq
	v = ar
r:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	hF = Fn1026(m, c, z)
	a = m.M
	if hF != -1 {
		goto ca
	}
	eR = 1699
cb:
	bh = v
	bi = z
	bj = eR
	goto i
b1:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[17])))
	an = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, hp)
	a = m.M
	if an != 0 {
		goto b4
	}
	goto b2
b5:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eb + 1
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	K = bM
	ef = b + 168
	eg = 2
	ao = bL
	goto b6
I:
	a1 = bS
	a2 = h
	a3 = bT
	goto l
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	hG = Fn1035(m)
	a = m.M
	if hG != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eV = m.G1
	if y != 0 {
		goto cf
	}
	eW = 29282
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	hH = m.G34
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eV+56102, b+48)
	a = m.M
ce:
	U = d
	V = e
	W = y
	X = 1698
	goto c
aH:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = eJ
	v = eK
	goto r
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	y = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto ci
	}
	eS = 0
	goto aL
aO:
	bS = 0
	bT = 1698
	goto I
b8:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l != 0 {
		goto ch
	}
	goto aO
aF:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez + 1
	aq = eA
	ar = bQ
	goto aG
cj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
ck:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= ey {
		aq = aX
		ar = bP
		goto aG
	}
	ez = ey
	eA = aX
	bQ = bP
	goto aF
aE:
	if ap < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	hv = m.G1
	hw = m.G34
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+107363, b+16)
	a = m.M
	goto aO
b7:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et == 2 {
		goto cj
	}
	ap = et
	goto aE
cl:
	bO = 0
	eu = 1698
	if ap < bO {
		bS = bO
		bT = eu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	ev = m.G1
	if ap == 1 {
		goto cm
	}
	ew = 29282
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ev + ew
	hz = m.G34
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ev+56102, b+32)
	a = m.M
	bS = bO
	bT = eu
	goto I
cm:
	ew = 107899
	goto cn
ci:
	as = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if as == 0 {
		eS = 1
		goto aL
	}
	eF = 0
	hD = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hE = Fn1038(m, hD, 2)
	a = m.M
	if !(eF <= hE) {
		at = l
		au = d
		av = eF
		aw = as
		ax = e
		ay = y
		az = 1698
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		z = y
		v = as
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		z = y
		v = as
		goto r
	}
	eI = l
	eJ = y
	eK = as
	goto aH
ca:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		eR = 1700
		goto cb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
co:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = v
	aG = v
	aH = aY
	F = z
	goto h
cf:
	eW = 107899
	goto cg
aS:
	e2 = 107899
	goto aT
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aS, b, o, p, X, A, Y, B, Z, C, aa, D, ab, E, ac int32
	var F, ad, G, ae, H, aT, aU, I, af, J, ag, K, ah, L, ai, N int32
	var aj, O, ak, P, al, q, aV, aW, aX, Q, aY, aZ, am, an, R, S int32
	var a0, T, U, c, d, a1, a2, a3, a4, ao, e, f, g, h, i, j int32
	var k, r, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var l, s, a5, a6, a7, t, aD, aE, u, aF, aG, v, aH, aI, w, aJ int32
	var aK, x, aL, aM, y, aN, aO, z, aP, aQ, aR, n int32
	var V, a8, a9, ba, bb int64
	_, _ = aX, a7
	W = 0
	aS = m.G0
	b = aS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	o = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == W {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto r
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+107279, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aR = m.G1
	Fn780(m, aR+5469, 3065, aR+2244)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+107279, b+32)
	a = m.M
	goto c
C:
	l = d + 2
	goto a
D:
	l = d + 3
	goto a
E:
	l = l2 + S
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = Fn1170(m, e, f, g, h, i, j, k)
	a = m.M
	if e == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		n = r
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		n = r
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		n = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = r
	goto e
y:
	am = 3
	an = l2 & am
	if an == am {
		U = l2
		goto F
	}
	R = b + 96 + l2<<2
	S = 0
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 == 0 {
		goto E
	}
	T = S + 1
	if an^T != 3 {
		R = R + 4
		S = T
		goto G
	}
	U = l2 + T
F:
	if uint32(l2+-4) < 3 {
		goto b
	}
	c = b + 96 + U<<2
	d = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == 0 {
		l = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a2 != 0 {
		goto I
	}
	l = d + 1
	goto a
z:
	Q = 0
	aY = m.G1
	aZ = Fn927(m, l3, X, b+64, Q, b+96, l2, p, aY+5496, Q)
	a = m.M
	if aZ < Q {
		goto c
	}
	goto y
r:
	if l2 != 7 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	aT = m.G1
	aU = Fn927(m, l3, X, b+64, H, b+96, l2, p, aT+5496, H)
	a = m.M
	if aU < H {
		goto c
	}
	if 6 < uint32(l2) {
		goto b
	}
	goto y
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto s
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto u
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto w
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	goto x
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a4 == 0 {
		goto D
	}
	ao = d + 4
	if ao != 7 {
		c = c + 16
		d = ao
		goto H
	}
	goto b
	goto b
}
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, fn, b, fo, ba, bb, bJ, bc, fp, fq, T, aI, fr, fs, ft, aJ int32
	var bK, c, bd, fu, bL, fv, bM, fw, aK, fx, fy, fz, bN, bO, fA, n int32
	var be, bf, fB, fC, fD, fE, bP, bQ, bR, bS, bT, fF, bU, fG, bV, fH int32
	var fI, o, bW, bX, fJ, fK, A, bY, bg, bZ, b0, b1, aL, fL, fM, fN int32
	var fO, b2, b3, b4, b5, b6, b7, fP, bh, fQ, ar, b8, b9, fR, fS, fT int32
	var bi, bj, N, fU, ca, fV, cb, fW, fX, U, aM, bk, O, cc, cd, fY int32
	var ce, fZ, cf, f0, f1, V, bl, cg, ch, f2, ci, f3, cj, f4, f5, W int32
	var f6, f7, aN, bm, ck, cl, cm, cn, ag, co, as, cp, cq, X, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, Y, f8, cA, f9, cB, ga, gb, cC, cD int32
	var cE, cF, cG, gc, cH, gd, cI, ge, gf, g, aO, aP, gg, cJ, gh, gi int32
	var gj, cK, gk, gl, cL, gm, cM, cN, cO, cP, Z, bn, cQ, gn, gp, bo int32
	var bp, cR, cS, gq, aQ, aR, at, bq, br, ah, j, cT, cU, cV, cW, ai int32
	var cX, h, i, cY, F, G, au, gr, k, cZ, c0, c1, e, c2, c3, gs int32
	var c4, gt, c5, gu, gv, p, aS, gw, gx, gy, gz, c6, c7, c8, c9, da int32
	var db, dc, dd, de, gA, df, gB, dg, gC, gD, q, dh, di, gE, gF, B int32
	var dj, bs, dk, dl, dm, gG, gH, gI, gJ, dn, do, dp, dq, dr, ds, gK int32
	var dt, gL, du, gM, gN, H, bt, dv, aT, dw, gO, dx, dy, I, gP, gQ int32
	var dz, dA, dB, dC, J, dD, av, aU, aV, aW, aX, gR, d, gS, dE, aY int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, gT, gU, dO, dP, dQ, dR, aw int32
	var aZ, dS, dT, dU, bu, gV, dV, gW, bv, a0, a1, dW, a2, ax, aa, K int32
	var r, P, gX, gY, dX, gZ, bw, dY, bx, dZ, d0, by, bz, d1, d2, g0 int32
	var g1, g2, d3, d4, d5, l, d6, d7, g3, g4, g5, d8, g6, g7, L, g8 int32
	var bA, g9, ha, hb, d9, hc, hd, f, ea, eb, ec, ed, he, hf, hg, hh int32
	var ee, ef, eg, eh, hi, bB, hj, ay, ei, ej, hk, hl, hm, ek, C, hn int32
	var el, ho, em, hp, hq, aj, bC, hr, hs, bD, bE, en, eo, ep, eq, ak int32
	var er, az, es, et, ht, eu, ev, ew, ex, ey, ez, al, hu, eA, hv, eB int32
	var hw, hx, eC, eD, bF, bG, eE, eF, bH, eG, eH, eI, eJ, eK, eL, eM int32
	var a3, a4, eN, Q, R, S, eO, eP, eQ, eR, eS, eT, eU, a5, eV, eW int32
	var eX, eY, eZ, aA, s, t, u, v, w, x, y, z, e0, e1, aB, aC int32
	var aD, aE, aF, a6, ab, ac, D, ad, E, ae, af, a7, e2, e3, e4, e5 int32
	var e6, e7, a8, e8, e9, fa, am, an, ao, ap, aq, fb, fc, fd, fe, ff int32
	var fg, fh, fi, a9, fj, fk, fl, aG int32
	var hy, aH, fm int64
	_, _, _, _ = ft, fz, gj, gP
	bI = 0
	fn = m.G0
	b = fn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	fo = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hy
	if l3 == bI {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto c
	}
	if ba == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 23499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 107899
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, aK+107279, b+16)
	a = m.M
c:
	fl = m.G1
	Fn1332(m, fl+23481, 108, fl+2799)
	a = m.M
	aG = 0
h:
	m.G0 = b + 96
	return aG
H:
	be = 109
	bf = 0
	if n == bf {
		aB = bf
		aC = be
		goto e
	}
	fB = m.G26
	if n == fB {
		goto I
	}
	fC = m.G14
	if n == fC {
		goto I
	}
	fD = m.G5
	if n != fD {
		goto aG
	}
I:
	fE = m.G26
	bR = base.B2i32(n == fE)
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if bR == 0 {
		goto f
	}
	fF = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[23])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if bV == 0 {
		goto aI
	}
	fH = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	o = fH
aJ:
	if o == 0 {
		aB = bf
		aC = be
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
aK:
	bX = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	A = m.Env.PyObject_VectorcallMethod(m, fK, b+72, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if bY < 1073741824 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
l:
	aL = 0
	if A == aL {
		aB = aL
		aC = be
		goto e
	}
	fL = m.G26
	if A == fL {
		goto K
	}
	fM = m.G14
	if A == fM {
		goto K
	}
	fN = m.G5
	if A != fN {
		goto aM
	}
K:
	fO = m.G26
	b4 = base.B2i32(A == fO)
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if b4 == 0 {
		goto f
	}
	b7 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	bh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bh, fQ)
	a = m.M
	if ar == 0 {
		goto aO
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b8 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	N = ar
aQ:
	fU = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[28])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cb == 0 {
		goto aR
	}
	fW = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	U = fW
aS:
	aM = 110
	if U == 0 {
		aB = aL
		aC = aM
		goto e
	}
	bk = 0
	O = Fn1428(m, U, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if O == bk {
		eT = bk
		eU = U
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	fY = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[23])))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cf == 0 {
		goto aT
	}
	f0 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, O, ce)
	a = m.M
	V = f0
aU:
	bl = 0
	if V == bl {
		eR = bl
		eS = aM
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto P
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	f2 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[23])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cj == 0 {
		goto aV
	}
	f4 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	W = f4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		eT = bl
		eU = V
		goto M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f7 = m.G32
	if f6 == f7 {
		goto aX
	}
	ag = 0
	co = b + 76
	as = N
	cp = -2147483646
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	cq = 0
	X = Fn1326(m, as, co, cp, cq)
	a = m.M
	if ag == cq {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto R
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	if X == Y {
		ab = cx
		ac = Y
		D = Y
		ad = aM
		E = Y
		ae = Y
		af = Y
		goto d
	}
	f8 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[23])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if cB == 0 {
		goto aZ
	}
	ga = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, X)
	a = m.M
	cC = ga
a0:
	cD = 0
	if cD <= cC {
		goto a1
	}
	eX = cD
	eY = X
	eZ = 110
a2:
	aA = 0
	s = eX
	t = eY
	u = aA
	v = aA
	w = eZ
	x = aA
	y = aA
	z = aA
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e0 {
		ab = s
		ac = u
		D = v
		ad = w
		E = x
		ae = y
		af = z
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e1
	if e1 != 0 {
		ab = s
		ac = u
		D = v
		ad = w
		E = x
		ae = y
		af = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ab = s
	ac = u
	D = v
	ad = w
	E = x
	ae = y
	af = z
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto n
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e2 {
		goto n
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e3
	if e3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e4 {
		goto o
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e5
	if e5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e6 {
		goto p
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e7
	if e7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	fa = m.G1
	Fn1332(m, fa+23481, ad, fa+2799)
	a = m.M
	am = 0
	an = ab
	ao = ac
	ap = ae
	aq = af
T:
	if an == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if ap == 0 {
		goto t
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ff {
		goto t
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fg
	if fg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if aq == 0 {
		goto u
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fh {
		goto u
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fi
	if fi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == 0 {
		aG = am
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		aG = am
		goto h
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fk
	if fk != 0 {
		aG = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aG = am
	goto h
a3:
	fA = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	n = fA
	goto H
a4:
	if T == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
v:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	fu = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[23])))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bM == bd {
		goto a3
	}
	fw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	n = fw
	goto H
F:
	if l2 != 1 {
		goto aF
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	c = aJ
	goto v
G:
	bc = 0
	fp = m.G1
	fq = Fn1408(m, l3, l1+l2<<2, b+72, bc, b+68, l2, ba, fp+23499, bc)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fq < bc {
		goto a4
	}
	if l2 != 0 {
		c = T
		goto v
	}
	if T != 0 {
		c = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 23499
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 107899
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aI+107279, b+48)
	a = m.M
	goto c
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bJ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bJ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	goto G
g:
	a6 = 0
	ab = aD
	ac = aE
	D = a6
	ad = aF
	E = a6
	ae = a6
	af = a6
	goto d
e:
	aD = 0
	aE = aB
	aF = aC
	goto g
U:
	eX = eV
	eY = eW
	eZ = 109
	goto a2
aG:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bQ < bP {
		eV = bP
		eW = n
		goto U
	}
	bR = bQ
	goto aH
M:
	a5 = 0
	ab = eT
	ac = a5
	D = eU
	ad = aM
	E = a5
	ae = a5
	af = a5
	goto d
O:
	aD = eR
	aE = 0
	aF = eS
	goto g
f:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	gc = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[29])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cI == cG {
		goto a7
	}
	ge = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	g = ge
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aO = 111
	aP = 0
	if g == aP {
		eR = aP
		eS = aO
		goto O
	}
	gg = m.G5
	if g != gg {
		goto a9
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ + 21364
	gh = m.G4
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cJ+107539, b)
	a = m.M
	aD = aP
	aE = 0
	aF = aO
	goto g
aI:
	fI = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	o = fI
	goto aJ
aL:
	bg = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b0 = bg
bb:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto l
ba:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ
	goto bb
aM:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if b3 < b2 {
		eV = b2
		eW = A
		goto U
	}
	b4 = b3
	goto aN
aO:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto V
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, b9, fS)
	a = m.M
	if fT != 0 {
		goto bc
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	aD = bi
	aE = bi
	aF = 110
	goto g
V:
	bj = Fn1334(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	if bj == 0 {
		aB = aL
		aC = 110
		goto e
	}
	N = bj
	goto aQ
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aR:
	fX = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	U = fX
	goto aS
aT:
	f1 = m.Env.PyObject_GetAttr(m, O, ce)
	a = m.M
	V = f1
	goto aU
aV:
	f5 = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	W = f5
	goto aW
aX:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cl {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cl + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	ag = bm
	co = b + 72
	as = aN
	cp = 3
	goto aY
aZ:
	gb = m.Env.PyObject_SetAttr(m, c, cA, X)
	a = m.M
	cC = gb
	goto a0
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
a7:
	gf = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	g = gf
	goto a8
a9:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gk = m.G9
	gl = m.G1
	if cK == gk {
		goto bf
	}
	cL = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[30])))
	gm = m.G10
	if cK != gm {
		goto bg
	}
bf:
	cM = m.Env.PyDict_Size(m, g)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN <= 1073741823 {
		goto bh
	}
	at = g
	bq = cM
	br = 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	ah = 0
	if at == ah {
		ab = aP
		ac = ah
		D = ah
		ad = aO
		E = ah
		ae = ah
		af = ah
		goto d
	}
	j = at
	cT = bq
	cU = br
bi:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto Y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	cX = ai
	h = ai
	i = ai
	cY = ai
bj:
	F = cY
	G = cX
Z:
	au = 0
	gr = Fn1416(m, j, cT, b+84, b+88, b+92, cU)
	a = m.M
	switch gr + 1 {
	case 0:
		s = F
		t = j
		u = G
		v = au
		w = 111
		x = au
		y = h
		z = i
		goto a
	case 1:
		goto bk
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == c1 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	gs = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[23])))
	gt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if c5 == 0 {
		goto bl
	}
	gu = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, e, c4)
	a = m.M
	p = gu
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	aS = 112
	if p == 0 {
		Q = aS
		R = h
		S = i
		goto b
	}
	gw = m.G26
	if p == gw {
		goto aa
	}
	gx = m.G14
	if p == gx {
		goto aa
	}
	gy = m.G5
	if p != gy {
		goto bn
	}
aa:
	gz = m.G26
	db = base.B2i32(p == gz)
bo:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = de
	if db == de {
		F = k
		G = e
		goto Z
	}
	gA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[23])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dg == 0 {
		goto bp
	}
	gC = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	q = gC
bq:
	if q == 0 {
		Q = aS
		R = h
		S = i
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + 1
br:
	di = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	B = m.Env.PyObject_VectorcallMethod(m, gF, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if dj < 1073741824 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
y:
	if B == 0 {
		Q = aS
		R = h
		S = i
		goto b
	}
	gG = m.G26
	if B == gG {
		goto ac
	}
	gH = m.G14
	if B == gH {
		goto ac
	}
	gI = m.G5
	if B != gI {
		goto bt
	}
ac:
	gJ = m.G26
	dp = base.B2i32(B == gJ)
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto ad
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	if dp == ds {
		F = k
		G = e
		goto Z
	}
	gK = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[28])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if du == 0 {
		goto bv
	}
	gM = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	H = gM
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bt = 113
	if H == 0 {
		Q = bt
		R = h
		S = i
		goto b
	}
	dv = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[31])))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[32])))
	if dw < 1 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gO != 44 {
		goto ae
	}
	dx = m.G1
	dy = dw + -1
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[32]))) = dy
	I = *(*int32)(unsafe.Add(a, uint32(dx+923556+dy<<2)+980))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = 0
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(I))) = aH
	gP = m.Env.PyObject_Init(m, I, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	J = I
bx:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dD + 1
by:
	av = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[33])))
	aV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
	aX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	gR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	d = m.Env.X_PyObject_GC_New(m, gR)
	a = m.M
	if d == 0 {
		aw = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	gS = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gS + 626
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dE + 1
bz:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aY
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aY)
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fm
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fm
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aY
	if aV == aY {
		goto af
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aV
	if aW == 0 {
		goto ag
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aW
	if aU == 0 {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	if aX == 0 {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G11
	if dN == gT {
		goto bA
	}
	gU = m.G13
	if dN != gU {
		goto bB
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dO = 0
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dP {
		a2 = dO
		ax = dO
		goto A
	}
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	dR = 0
	bv = dQ
	a0 = dR
	a1 = dR
bC:
	if 1073741823 < bv {
		a2 = a0
		ax = a1
		goto A
	}
	dW = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		a2 = a0
		ax = a1
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = a0
	ax = a1
A:
	aa = a2
	K = h
	r = i
bD:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		goto bE
	}
	gX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gY = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gX != gY {
		goto bF
	}
	if dX <= aa {
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(gZ+aa<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dY < 1073741824 {
		d0 = dY
		by = bw
		goto al
	}
	bz = bw
am:
	d5 = aa + 1
	l = bz
bG:
	if K == 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d6 {
		goto B
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d7
	if d7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+87)))
	if g4&16 == 0 {
		goto an
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if d8 == 0 {
		goto an
	}
	g6 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, l, k)
	a = m.M
	L = g6
bH:
	if L != 0 {
		goto bI
	}
	s = k
	t = j
	u = e
	v = au
	w = 114
	x = 0
	y = l
	z = r
	goto a
ao:
	j = Z
	cT = 0
	cU = cP
	goto bi
bg:
	if cL == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	cP = 0
	Z = m.Env.PyObject_VectorcallMethod(m, cL, b+72, int32(-2147483647), cP)
	a = m.M
	if Z != 0 {
		goto bK
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	aD = bn
	aE = bn
	aF = aO
	goto g
bh:
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + cO
	at = g
	bq = cM
	br = cO
	goto X
j:
	at = aQ
	bq = aR
	br = 0
	goto X
bJ:
	gq = m.Env.PyObject_GetIter(m, g)
	a = m.M
	aQ = gq
	aR = 0
	goto j
bK:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gn = m.G13
	if cQ == gn {
		goto ao
	}
	gp = m.G11
	if cQ == gp {
		goto ao
	}
	bo = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	bp = 0
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		aQ = bo
		aR = bp
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		aQ = bo
		aR = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aQ = bo
	aR = bp
	goto j
ap:
	s = k
	t = j
	u = e
	v = au
	w = eO
	x = 0
	y = eP
	z = eQ
	goto a
b:
	eO = Q
	eP = R
	eQ = S
	goto ap
aq:
	s = k
	t = j
	u = e
	v = 0
	w = aS
	x = eN
	y = h
	z = i
	goto a
ar:
	s = k
	t = j
	u = e
	v = d
	w = bt
	x = 0
	y = h
	z = i
	goto a
bL:
	eO = 116
	eP = l
	eQ = f
	goto ap
bk:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto as
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		am = c
		an = F
		ao = G
		ap = h
		aq = i
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
	am = c
	an = F
	ao = G
	ap = h
	aq = i
	goto T
bl:
	gv = m.Env.PyObject_GetAttr(m, e, c4)
	a = m.M
	p = gv
	goto bm
bn:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c6 <= c7 {
		db = c7
		goto bo
	}
	eN = c6
	goto aq
bp:
	gD = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	q = gD
	goto bq
bs:
	bs = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dl = bs
bN:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto y
bM:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk
	goto bN
bt:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if do < dn {
		eN = dn
		goto aq
	}
	dp = do
	goto bu
bv:
	gN = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	H = gN
	goto bw
bB:
	bu = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	if bu == 0 {
		goto ar
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	if dV == 0 {
		goto ar
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = gW
	a0 = -1
	a1 = dV
	goto bC
z:
	aZ = 113
	dS = m.G1
	Fn1332(m, dS+34692, aZ, dS+2799)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		Q = aZ
		R = h
		S = i
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dU
	if dU != 0 {
		Q = aZ
		R = h
		S = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = aZ
	R = h
	S = i
	goto b
ae:
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	dz = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if dz != 0 {
		J = dz
		goto bx
	}
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		aw = dA
		goto z
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	aw = dC
	goto z
at:
	goto bL
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cX = e
	h = a3
	i = a4
	cY = k
	goto bj
au:
	a3 = eM
	a4 = eL
	goto k
av:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	eL = eJ
	eM = eK
	goto au
bO:
	eE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eE {
		goto aw
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eF
	if eF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eG {
		eL = f
		eM = l
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eH
	if eH != 0 {
		a3 = l
		a4 = f
		goto k
	}
	eI = bH
	eJ = f
	eK = l
	goto av
C:
	s = k
	t = j
	u = e
	v = 0
	w = bF
	x = bG
	y = l
	z = f
	goto a
bP:
	eh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[26])))
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[27])))
	hj = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bB, hj)
	a = m.M
	if ay == 0 {
		goto bQ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		C = ay
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei + 1
	C = ay
ax:
	hn = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[23])))
	ho = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if em == 0 {
		goto bR
	}
	hp = m.T0[em].(func(*base.Module, int32, int32) int32)(m, e, el)
	a = m.M
	aj = hp
bS:
	bC = 116
	if aj != 0 {
		goto bT
	}
	s = k
	t = j
	u = e
	v = au
	w = bC
	x = C
	y = l
	z = f
	goto a
i:
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d3 {
		a3 = K
		a4 = r
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d4
	if d4 == 0 {
		eI = P
		eJ = r
		eK = K
		goto av
	}
	a3 = K
	a4 = r
	goto k
bE:
	d1 = m.T0[ax].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if d1 != 0 {
		d5 = aa
		l = d1
		goto bG
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto i
	}
	g0 = m.G15
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn1353(m, d2, g1)
	a = m.M
	if g2 == 0 {
		Q = bt
		R = K
		S = r
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(by))) = d0 + 1
	bz = by
	goto am
bF:
	if dX <= aa {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P+aa<<2+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dZ {
		bz = bx
		goto am
	}
	d0 = dZ
	by = bx
	goto al
an:
	g7 = m.Env.PyObject_GetAttr(m, l, k)
	a = m.M
	L = g7
	goto bH
bI:
	g8 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[23])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+87)))
	if ha&16 == 0 {
		goto ay
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if d9 == 0 {
		goto ay
	}
	hc = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, L, bA)
	a = m.M
	f = hc
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f != 0 {
		goto bV
	}
	s = k
	t = j
	u = e
	v = L
	w = 114
	x = 0
	y = l
	z = r
	goto a
ay:
	hd = m.Env.PyObject_GetAttr(m, L, bA)
	a = m.M
	f = hd
	goto bU
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	if r == 0 {
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto D
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	he = m.G26
	if f == he {
		goto aA
	}
	hf = m.G14
	if f == hf {
		goto aA
	}
	hg = m.G5
	if f != hg {
		goto bW
	}
aA:
	hh = m.G26
	eg = base.B2i32(f == hh)
bX:
	if eg == 0 {
		aa = d5
		K = l
		r = f
		goto bD
	}
	goto bP
bW:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ee <= ef {
		eg = ef
		goto bX
	}
	bF = 115
	bG = ee
	goto C
bQ:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bY
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, ej, hl)
	a = m.M
	if hm == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	ek = Fn1334(m, bB)
	a = m.M
	if ek == 0 {
		goto at
	}
	C = ek
	goto ax
bR:
	hq = m.Env.PyObject_GetAttr(m, e, el)
	a = m.M
	aj = hq
	goto bS
bT:
	hr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hs = m.G32
	if hr == hs {
		goto bZ
	}
	ak = 0
	er = -2147483646
	az = C
	es = b + 76
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	et = 0
	ht = Fn1326(m, az, es, er, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ht
	if ak == et {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ey {
		goto aC
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ez
	if ez != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al != 0 {
		goto b1
	}
	bF = bC
	bG = 0
	goto C
bZ:
	bD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = en + 1
b2:
	eo = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eo {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eo + 1
b3:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto aD
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	ak = bE
	er = 3
	az = bD
	es = b + 72
	goto b0
b1:
	hu = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[23])))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if eB == 0 {
		goto b4
	}
	hw = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, e, eA, al)
	a = m.M
	eC = hw
b5:
	eD = 0
	if eD <= eC {
		goto bO
	}
	bF = bC
	bG = eD
	goto C
b4:
	hx = m.Env.PyObject_SetAttr(m, e, eA, al)
	a = m.M
	eC = hx
	goto b5
}
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, A, fs, ag, aX, aY, bL, aZ, bM, a0, bN, a1, bO, a2, bP int32
	var a3, bQ, a4, bR, a5, bS, a6, bT, a7, bU, a8, ft, fu, fv, fw, a9 int32
	var bV, bW, fx, ah, bX, ai, bY, fy, bZ, fz, b0, aj, b1, fA, b2, fB int32
	var b3, ak, b4, fC, b5, fD, b6, al, b7, fE, b8, fF, b9, am, ca, fG int32
	var cb, fH, cc, an, cd, fI, ce, fJ, cf, ao, fK, ba, fL, bb, cg, bc int32
	var ch, bd, ci, be, cj, bf, ck, bg, cl, bh, cm, bi, cn, bj, co, bk int32
	var cp, fM, fN, bl, cq, cr, fO, ap, cs, bm, ct, fP, cu, fQ, cv, bn int32
	var cw, fR, cx, fS, cy, bo, cz, fT, cA, fU, cB, bp, cC, fV, cD, fW int32
	var cE, bq, cF, fX, cG, fY, cH, br, cI, fZ, cJ, f0, cK, J, f1, cL int32
	var cM, f2, f3, f4, g, c, K, L, N, O, P, f5, f6, d, cN, cO int32
	var cP, f7, bs, f8, Q, cQ, cR, f9, ga, gb, cS, o, gc, gd, bt, bu int32
	var cT, cU, cV, cW, R, B, cX, cY, ge, gf, aq, cZ, c0, c1, c2, c3 int32
	var c4, c5, gg, bv, gh, S, c6, c7, gi, gj, gk, c8, p, gl, c9, gm int32
	var da, gn, gp, l, ar, db, dc, dd, gq, gr, h, de, bw, df, dg, dh int32
	var gs, di, gt, dj, gu, gv, f, dk, dl, dm, gw, bx, gx, T, dn, do int32
	var gy, gz, gA, dp, n, gB, dq, gC, dr, gD, gE, C, ds, gF, gG, by int32
	var bz, dt, du, dv, dw, dx, U, D, dy, e, dz, dA, dB, dC, dD, dE int32
	var dF, gH, gI, dG, dH, as, dI, gJ, dJ, bA, dK, dL, V, gK, gL, gM int32
	var gN, dM, dN, gO, gP, gQ, at, dO, bB, dP, dQ, bC, dR, W, X, dS int32
	var dT, i, dU, dV, gR, bD, r, Y, dW, gS, gT, dX, dY, dZ, d0, d1 int32
	var j, k, d2, d3, d4, gU, gV, au, d5, d6, d7, d8, d9, gW, ea, gX int32
	var x, eb, gY, gZ, av, ec, ed, ee, ef, eg, eh, ei, g0, g1, g2, ej int32
	var g3, bE, g4, Z, ek, el, g5, g6, g7, em, q, g8, g9, bF, bG, en int32
	var eo, ep, eq, aa, E, er, es, aw, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ax, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, bH, eV, ha, eW, eX, hb, hc, hd, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eY, eZ, ab, ac, ad int32
	var aM, ae, y, e0, e1, e2, bI, e3, e4, e5, e6, F, G, H, I, e7 int32
	var s, t, u, v, w, e8, e9, aN, aO, z, aP, fa, fb, aQ, fc, aR int32
	var aS, fd, fe, ff, fg, fh, bJ, aT, fi, fj, fk, fl, aU, he, hf, hg int32
	var aV, bK, aW, fm, fn, fo, fp, fq int32
	var af, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = f1, f4, gN, gQ, hd, hg
	fr = m.G0
	b = fr - 208
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	A = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	hh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	if l3 == 0 {
		goto t
	}
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < ag {
		aV = ag
		goto g
	}
	if aX == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 9833
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cL = J + 7868
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if l2 < 2 {
		goto aB
	}
	cM = 10
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, J+107279, b)
	a = m.M
	aV = 0
g:
	bK = aV
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(b+160+bK)))
	if aW == 0 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
h:
	fo = bK + 4
	if fo != 40 {
		bK = fo
		goto aD
	}
	fp = m.G1
	Fn1659(m, fp+9812, 172, fp+2352)
	a = m.M
	fq = 0
aE:
	m.G0 = b + 208
	return fq
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU + 9833
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU + 29282
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aU+107279, b+80)
	a = m.M
	aV = ag
	goto g
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
aG:
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[46])))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[47])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bs, f8)
	a = m.M
	if Q == 0 {
		goto aH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		o = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ + 1
	o = Q
F:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G32
	if gc == gd {
		goto aI
	}
	R = o
	B = 0
	cX = b + 112 | 4
	cY = -2147483644
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f5
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	aq = Fn1658(m, R, cX, cY)
	a = m.M
	if B == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if aq == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	c5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[46])))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[49])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if S == 0 {
		goto aK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		p = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	p = S
I:
	gl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[50])))
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if da == 0 {
		goto aL
	}
	gn = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	l = gn
aM:
	if l != 0 {
		goto aN
	}
	ar = 0
	eJ = g
	eK = c
	ax = p
	eL = ar
	eM = 177
	eN = ar
	eO = ar
	eP = ar
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ay = eK
	az = eN
	aA = eL
	aB = eO
	aC = eM
	aD = eJ
	aE = eP
K:
	if az == 0 {
		ab = ay
		ac = aA
		ad = aB
		aM = aC
		ae = aD
		y = aE
		goto k
	}
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aF
	ac = aH
	ad = aI
	aM = aJ
	ae = aK
	y = aL
k:
	if y == 0 {
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto l
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	e2 = m.G1
	Fn1659(m, e2+9812, aM, e2+2352)
	a = m.M
	bI = 0
	if ac == bI {
		aN = ab
		aO = bI
		z = ad
		aP = ae
		goto m
	}
	s = ab
	t = bI
	u = ac
	v = ad
	w = ae
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aN = s
	aO = t
	z = v
	aP = w
m:
	if z == 0 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aR = aP
	aS = aN
	fd = aO
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	bJ = 0
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(b+160+bJ)))
	if aT == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	fk = bJ + 4
	if fk != 40 {
		bJ = fk
		goto aR
	}
	fq = fd
	goto aE
t:
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto aS
	default:
		goto ay
	}
u:
	a8 = 0
	ft = m.G1
	fu = Fn1705(m, l3, l1+l2<<2, b+112, a8, b+160, l2, aX, ft+9833, a8)
	a = m.M
	if fu < a8 {
		aV = ag
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fv != 0 {
		goto aT
	}
	fw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[44])))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW != 0 {
		ai = bW
		goto aV
	}
	fx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[45])))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bY != 0 {
		aj = bY
		goto aX
	}
	fy = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bZ {
		goto aY
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bZ + 1
aY:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aj = b0
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		ak = b1
		goto aZ
	}
	fA = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < b2 {
		goto a0
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = b2 + 1
a0:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b3
	ak = b3
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b4 != 0 {
		al = b4
		goto a1
	}
	fC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto a2
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
a2:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	al = b6
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 != 0 {
		am = b7
		goto a3
	}
	fE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b8 {
		goto a4
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = b8 + 1
a4:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	am = b9
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ca != 0 {
		an = ca
		goto a5
	}
	fG = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cb {
		goto a6
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cb + 1
a6:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	an = cc
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd != 0 {
		ao = cd
		goto a7
	}
	fI = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ce {
		goto a8
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ce + 1
a8:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	ao = cf
a7:
	if 1 < uint32(l2) {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if fK == 0 {
		fl = l2
		goto E
	}
	ba = l2 + 1
	if ba == 2 {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+160+ba<<2)))
	if fL == 0 {
		fl = ba
		goto E
	}
	g = ai
	c = aj
	K = ao
	L = ak
	N = al
	O = am
	P = an
	goto b
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto w
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	goto A
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a0
	goto B
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	goto C
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	goto D
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fM != 0 {
		goto bl
	}
	fN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[44])))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cr != 0 {
		bm = cr
		goto bn
	}
	fO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[45])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bm = ap
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct != 0 {
		bn = ct
		goto bp
	}
	fP = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cu {
		goto bq
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cu + 1
bq:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	bn = cv
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cw != 0 {
		bo = cw
		goto br
	}
	fR = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cx {
		goto bs
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx + 1
bs:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	bo = cy
br:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz != 0 {
		bp = cz
		goto bt
	}
	fT = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cA {
		goto bu
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA + 1
bu:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	bp = cB
bt:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cC != 0 {
		bq = cC
		goto bv
	}
	fV = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cD {
		goto bw
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cD + 1
bw:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	bq = cE
bv:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cF != 0 {
		br = cF
		goto bx
	}
	fX = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cG {
		goto by
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = cG + 1
by:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	br = cH
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cI != 0 {
		g = bm
		c = bn
		K = cI
		L = bo
		N = bp
		O = bq
		P = br
		goto b
	}
	fZ = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cJ {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cK
	g = bm
	c = bn
	K = cK
	L = bo
	N = bp
	O = bq
	P = br
	goto b
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	goto N
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	goto O
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	goto P
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ck {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ci {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ci + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	goto S
U:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ch {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	goto T
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	goto U
az:
	cL = J + 8549
	goto aA
aB:
	cM = 2
	goto aC
d:
	fc = m.G1
	Fn1659(m, fc+9812, aQ, fc+2352)
	a = m.M
	aR = g
	aS = c
	fd = 0
	goto aQ
j:
	aQ = 175
	goto d
aH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bI
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gb == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cS = Fn1665(m, bs)
	a = m.M
	if cS == 0 {
		goto j
	}
	o = cS
	goto F
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cU + 1
bK:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = bt
	B = bu
	cX = b + 112
	cY = 5
	goto aJ
aK:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto W
	}
	gi = m.G20
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c7, gj)
	a = m.M
	if gk != 0 {
		goto bL
	}
	aQ = 177
	goto d
W:
	c8 = Fn1665(m, bv)
	a = m.M
	if c8 != 0 {
		p = c8
		goto I
	}
	aQ = 177
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aL:
	gp = m.Env.PyObject_GetAttr(m, p, c9)
	a = m.M
	l = gp
	goto aM
a:
	e7 = m.G1
	Fn1659(m, e7+9812, F, e7+2352)
	a = m.M
	s = G
	t = 0
	u = h
	v = H
	w = I
	goto c
X:
	F = 179
	G = c
	H = 0
	I = f
	goto a
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	e5 = m.G1
	Fn1659(m, e5+9812, 179, e5+2352)
	a = m.M
	e6 = 0
	s = c
	t = e6
	u = h
	v = e6
	w = f
	goto c
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	bH = 0
	eV = 179
	ha = Fn1738(m)
	a = m.M
	if ha == bH {
		goto bM
	}
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
p:
	F = 183
	G = j
	H = k
	I = f
	goto a
aN:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = m.Env.PyObject_VectorcallMethod(m, gr, b+112, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto q
	}
	bw = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dg = bw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto q
	}
	dg = df
bO:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if h == 0 {
		aQ = 177
		goto d
	}
	gs = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[52])))
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dj == 0 {
		goto bP
	}
	gu = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	f = gu
bQ:
	if f != 0 {
		goto bR
	}
	F = 178
	G = c
	H = 0
	I = g
	goto a
bP:
	gv = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	f = gv
	goto bQ
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ac
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	dm = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[46])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[53])))
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bx, gx)
	a = m.M
	if T == 0 {
		goto bS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		n = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dn + 1
	n = T
ad:
	gB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[54])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dr == 0 {
		goto bT
	}
	gD = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, d, dq)
	a = m.M
	C = gD
bU:
	if C != 0 {
		goto bV
	}
	ds = 0
	aF = c
	aG = n
	aH = h
	aI = ds
	aJ = 179
	aK = f
	aL = ds
	goto aP
bS:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bW
	}
	gy = m.G20
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, do, gz)
	a = m.M
	if gA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dp = Fn1665(m, bx)
	a = m.M
	if dp == 0 {
		goto X
	}
	n = dp
	goto ad
bT:
	gE = m.Env.PyObject_GetAttr(m, d, dq)
	a = m.M
	C = gE
	goto bU
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G32
	if gF == gG {
		goto bX
	}
	dx = b + 112 | 4
	U = n
	D = 0
	dy = -2147483644
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	e = Fn1658(m, U, dx, dy)
	a = m.M
	if D == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if e != 0 {
		goto bZ
	}
	F = 179
	G = c
	H = 0
	I = f
	goto a
bX:
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dt {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
b0:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	dx = b + 112
	U = by
	D = bz
	dy = 5
	goto bY
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G13
	if dF == gH {
		goto b2
	}
	gI = m.G11
	if dF != gI {
		goto b3
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG != 2 {
		V = dG
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		dJ = dH
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = gJ
b4:
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dK <= 1073741823 {
		dQ = as
		bC = bA
		dR = dK
		goto ai
	}
	W = as
	X = bA
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		j = W
		k = X
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		dZ = e
		d0 = W
		d1 = X
		goto ak
	}
	j = W
	k = X
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	au = m.Env.PyObject_VectorcallMethod(m, gV, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if au != 0 {
		goto b6
	}
	F = 180
	G = j
	H = k
	I = f
	goto a
an:
	eJ = f
	eK = eD
	ax = eE
	eL = h
	eM = eF
	eN = eG
	eO = eH
	eP = eI
	goto aO
ak:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	j = d0
	k = d1
	goto f
b3:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	r = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r != 0 {
		goto b7
	}
	eS = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
	W = dQ
	X = bC
	goto aj
b8:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dP {
		W = at
		X = bB
		goto aj
	}
	dQ = at
	bC = bB
	dR = dP
	goto ai
ah:
	if V < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gK = m.G1
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, gK+107363, b+32)
	a = m.M
	goto e
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dL == 2 {
		goto b8
	}
	V = dL
	goto ah
ca:
	if V < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	dM = m.G1
	if V == 1 {
		goto cb
	}
	dN = 29282
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM + dN
	gO = m.G34
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, dM+56102, b+48)
	a = m.M
	goto e
cb:
	dN = 107899
	goto cc
b7:
	Y = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		eS = 1
		goto Z
	}
	dW = 0
	gS = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gT = Fn1741(m, gS)
	a = m.M
	if !(dW <= gT) {
		eD = c
		eE = Y
		eF = 179
		eG = r
		eH = dW
		eI = i
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		j = r
		k = Y
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		j = r
		k = Y
		goto f
	}
	dZ = i
	d0 = r
	d1 = Y
	goto ak
b6:
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	ea = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[56])))
	if x == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
cf:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[57])))
	av = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483645), x)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if av != 0 {
		goto cg
	}
	eg = m.G1
	Fn1659(m, eg+9812, 181, eg+2352)
	a = m.M
	s = j
	t = 0
	u = h
	v = k
	w = f
	goto c
ce:
	eC = 0
	eD = j
	eE = d
	eF = 181
	eG = eC
	eH = k
	eI = eC
	goto an
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[58])))
	g2 = m.Env.PyObject_SetItem(m, d, g1, j)
	a = m.M
	if !(0 <= g2) {
		F = 182
		G = j
		H = k
		I = f
		goto a
	}
	ej = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[46])))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[59])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if Z == 0 {
		goto ch
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		q = Z
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek + 1
	q = Z
at:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G32
	if g8 == g9 {
		goto ci
	}
	aa = q
	E = 0
	er = -2147483643
	es = b + 112 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aw = Fn1658(m, aa, es, er)
	a = m.M
	if E == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	if aw == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA <= 1073741823 {
		goto ck
	}
	s = j
	t = ez
	u = h
	v = k
	w = f
	goto c
ch:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cl
	}
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, el, g6)
	a = m.M
	if g7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	em = Fn1665(m, bE)
	a = m.M
	if em == 0 {
		goto p
	}
	q = em
	goto at
ci:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eo + 1
cn:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	aa = bF
	E = bG
	er = 6
	es = b + 112
	goto cj
ck:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	s = j
	t = eB
	u = h
	v = k
	w = f
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if r != 0 {
		goto co
	}
	eX = 29282
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, eW+56102, b+64)
	a = m.M
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
co:
	eX = 107899
	goto cp
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fO, b, bT, bf, fP, fQ, fR, bU, fS, bV, fT, bW, bX, O, bY int32
	var bZ, b0, fU, fV, fW, fX, fY, ak, b1, b2, bg, fZ, f0, f1, f2, b3 int32
	var f3, f4, ad, f5, f6, v, b4, al, b5, b6, c, b7, f7, f8, b8, aU int32
	var f9, b9, ca, cb, cc, cd, am, aV, ga, gb, gc, ce, d, bh, cf, an int32
	var bi, t, E, s, w, gd, ge, cg, gf, bj, ch, bk, ci, bl, cj, bm int32
	var ck, cl, gg, gh, gi, bn, cm, cn, co, gj, bo, gk, ao, cp, cq, gl int32
	var gm, gn, cr, x, cs, z, ct, cu, gp, gq, gr, cv, bp, gs, gt, gu int32
	var gv, gw, gx, cw, cx, cy, cz, cA, gy, gz, bq, br, cB, cC, cD, cE int32
	var cF, ae, ap, cG, aW, cH, cI, cJ, cK, cL, cM, cN, e, aX, cO, cP int32
	var gA, cQ, gB, cR, gC, gD, g, L, cS, cT, cU, gE, cV, gF, cW, gG int32
	var gH, f, cX, cY, cZ, gI, c0, gJ, c1, gK, gL, P, c2, c3, c4, c5 int32
	var c6, c7, gM, bs, gN, aq, c8, c9, gO, gP, gQ, da, F, gR, db, gS int32
	var dc, gT, gU, G, bt, dd, de, gV, gW, bu, bv, df, dg, dh, di, af int32
	var ar, dj, dk, dl, A, dm, dn, do, dp, as, dq, gX, gY, gZ, g0, dr int32
	var ds, dt, du, dv, dw, g1, bw, g2, at, dx, dy, g3, g4, g5, dz, H int32
	var g6, dA, g7, dB, g8, g9, I, bx, dC, dD, ha, hb, by, bz, dE, dF int32
	var dG, dH, ag, au, dI, dJ, dK, B, dL, dM, dN, dO, bA, hc, hd, he int32
	var hf, dP, dQ, dR, dS, dT, dU, hg, bB, hh, av, dV, dW, hi, hj, hk int32
	var dX, J, hl, hm, bC, bD, dY, dZ, d0, d1, aw, ah, d2, d3, d4, r int32
	var d5, d6, d7, d8, aY, d9, ea, eb, hn, bE, ho, ax, ec, ed, hp, hq int32
	var hr, ee, C, ef, hs, bF, ht, ay, eg, eh, hu, hv, hw, ei, Q, hx int32
	var hy, bG, bH, ej, ek, el, em, R, en, ai, eo, hz, S, ep, bI, eq int32
	var er, es, et, eu, ev, ew, ex, bJ, ey, ez, eA, eB, y, aZ, hA, hB int32
	var eC, hC, eD, hD, hE, T, eE, eF, eG, hF, eH, eI, hG, eJ, hH, eK int32
	var hI, hJ, eL, eM, bK, bL, bM, bN, eN, eO, u, bO, K, eP, eQ, eR int32
	var hK, eS, hL, eT, hM, hN, U, eU, hO, eV, eW, eX, eY, eZ, bP, e0 int32
	var e1, e2, h, i, j, k, l, n, o, p, q, e3, a0, a1, aj, a2 int32
	var az, a3, a4, a5, a6, a7, a8, e4, e5, e6, e7, bQ, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, e8, e9, aK, V, W, aL, a9, aM, aN, X int32
	var Y, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, bR, fl, fm, fn int32
	var fo, fp, aO, aP, aQ, aR, aS, fq, fr, Z, aa, ab, D, ac, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, N, ba, fD, fE, bb, fF, fG int32
	var bc, fH, fI, bd, fJ, fK, be, fL, fM, fN, aT int32
	var hP, hQ int64
	_, _, _ = fY, f2, gc
	bS = 0
	fO = m.G0
	b = fO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bT = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hQ
	if l3 == bS {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto L
	}
	if l2 != 0 {
		goto M
	}
	fP = m.G1
	fQ = Fn3650(m, l3, l1+l2<<2, b+64, b+80, 0, bf, fP+53766)
	a = m.M
	if -1 < fQ {
		goto aF
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = fR
aG:
	if ak == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		goto i
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fL {
		goto j
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fM
	if fM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j:
	fN = m.G1
	Fn3552(m, fN+53747, 433, fN+3459)
	a = m.M
	aT = 0
d:
	m.G0 = b + 96
	return aT
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto l
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		aT = N
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		aT = N
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		aT = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aT = N
	goto d
aH:
	fC = m.G1
	Fn3552(m, fC+53747, 436, fC+3459)
	a = m.M
	N = 0
	goto c
e:
	if ab == 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fs {
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	if ft != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if ac == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if D != 0 {
		goto aI
	}
	N = 0
	goto c
q:
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	Z = aO
	aa = aP
	ab = aQ
	D = aR
	ac = aS
	goto e
N:
	fp = m.G1
	Fn3552(m, fp+53747, fm, fp+3459)
	a = m.M
	aO = fl
	aP = fn
	aQ = c
	aR = 0
	aS = fo
	goto q
O:
	bR = 0
	fl = bR
	fm = fk
	fn = bR
	fo = bR
	goto N
f:
	if V == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if Y == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	fi = m.G1
	Fn3552(m, fi+53747, a9, fi+3459)
	a = m.M
	fj = 0
	if v != 0 {
		aO = aK
		aP = aL
		aQ = aM
		aR = fj
		aS = aN
		goto q
	}
	Z = aK
	aa = aL
	ab = aM
	D = fj
	ac = aN
	goto e
v:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aK = aA
	V = aB
	W = aC
	aL = aD
	a9 = aE
	aM = aF
	aN = aG
	X = aI
	Y = aJ
	goto f
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	if aj == 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto x
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	bQ = 0
	if a6 == bQ {
		aK = a0
		V = a1
		W = bQ
		aL = a2
		a9 = a3
		aM = a4
		aN = a5
		X = a7
		Y = a8
		goto f
	}
	aA = a0
	aB = a1
	aC = bQ
	aD = a2
	aE = a3
	aF = a4
	aG = a5
	aH = a6
	aI = a7
	aJ = a8
	goto v
a:
	e3 = 0
	a0 = h
	a1 = i
	aj = j
	a2 = k
	az = l
	a3 = n
	a4 = o
	a5 = p
	a6 = q
	a7 = e3
	a8 = e3
	goto w
Q:
	an = b + 68
	bi = 0
	t = bi
	E = cf
	s = bi
	w = bi
y:
	if bh != 0 {
		goto aJ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gd != ge {
		goto aK
	}
	if cg <= E {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ch < 1073741824 {
		bl = bj
		cj = ch
		goto R
	}
	bm = bj
S:
	e = bm
	aX = E + 1
aL:
	if w == 0 {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	gA = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[62])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cR == 0 {
		goto aM
	}
	gC = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, e, cQ)
	a = m.M
	g = gC
aN:
	L = 0
	if g != 0 {
		goto aO
	}
	cS = 0
	h = e
	i = cS
	j = cS
	k = t
	l = d
	n = 440
	o = c
	p = s
	q = L
	goto a
T:
	d = O
	bh = ce
	cf = 0
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + 53766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV + 29282
	ga = m.G16
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aV+107279, b+16)
	a = m.M
	goto b
aP:
	b3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	ad = Fn3540(m, f4, b+64, 1)
	a = m.M
	if ad == 0 {
		goto aH
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	v = Fn3541(m, ad, f6)
	a = m.M
	if v != 0 {
		goto aQ
	}
	b4 = 0
	ca = b4
	cb = ad
	cc = 436
	cd = b4
aR:
	am = 0
	h = ca
	i = am
	j = am
	k = am
	l = cb
	n = cc
	o = cd
	p = am
	q = am
	goto a
L:
	if l2 != 0 {
		goto M
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 53766
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, bg+97391, b)
	a = m.M
	goto b
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		bX = bU
		goto aS
	}
	fS = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < bV {
		goto aT
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = bV + 1
aT:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = bW
aS:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O != 0 {
		goto aU
	}
	bZ = b + 64
aV:
	b0 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0 + 53766
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, b0+97391, b+48)
	a = m.M
	ak = O
	goto aG
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bY != 0 {
		goto aP
	}
	bZ = b + 64 | 4
	goto aV
aQ:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
	if al == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		fk = 438
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f7 = m.G11
	if b7 == f7 {
		goto aW
	}
	f8 = m.G13
	if b7 != f8 {
		goto aX
	}
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		ce = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b8 + 1
	ce = 0
	goto T
aX:
	aU = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if aU == 0 {
		fk = 439
		goto O
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	if b9 != 0 {
		d = aU
		bh = b9
		cf = -1
		goto Q
	}
	ca = 0
	cb = aU
	cc = 439
	cd = c
	goto aR
V:
	e2 = 0
	h = e
	i = e2
	j = e2
	k = g
	l = d
	n = 443
	o = c
	p = f
	q = L
	goto a
W:
	e1 = 0
	h = e
	i = e1
	j = as
	k = g
	l = d
	n = 444
	o = c
	p = f
	q = e1
	goto a
B:
	e0 = 0
	h = e
	i = e0
	j = bP
	k = g
	l = d
	n = 446
	o = c
	p = f
	q = e0
	goto a
X:
	eZ = 0
	h = e
	i = eZ
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = eZ
	goto a
aY:
	h = e
	i = 0
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = C
	goto a
g:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	co = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[66])))
	bo = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[67])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ao == 0 {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cp {
		x = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp + 1
	x = ao
Z:
	cs = 453
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto a0
	}
	ct = 0
	cy = ct
	cz = ct
a1:
	cA = 0
	aA = w
	aB = cy
	aC = cA
	aD = t
	aE = cs
	aF = c
	aG = s
	aH = x
	aI = cA
	aJ = cz
	goto v
aJ:
	ck = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ck != 0 {
		e = ck
		aX = E
		goto aL
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto g
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn3576(m, cl, gh)
	a = m.M
	if gi != 0 {
		goto a2
	}
	bn = 0
	h = w
	i = bn
	j = bn
	k = t
	l = d
	n = 439
	o = c
	p = s
	q = bn
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
	bm = bl
	goto S
aK:
	if cg <= E {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		bm = bk
		goto S
	}
	bl = bk
	cj = ci
	goto R
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
C:
	fl = w
	fm = 452
	fn = t
	fo = s
	goto N
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a3
	}
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cq, gm)
	a = m.M
	if gn == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cr = Fn3555(m, bo)
	a = m.M
	if cr == 0 {
		goto C
	}
	x = cr
	goto Z
a4:
	gy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gz = m.G32
	if gy == gz {
		goto a5
	}
	cF = -2147483647
	ae = 0
	ap = x
	cG = an
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aW = m.Env.PyObject_VectorcallDict(m, ap, cG, cF, z)
	a = m.M
	if ae == 0 {
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if aW == 0 {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cN + 1
a7:
	aO = w
	aP = t
	aQ = c
	aR = aW
	aS = s
	goto q
a0:
	cu = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[68])))
	gr = m.Env.PyDict_SetItem(m, z, gq, bX)
	a = m.M
	if !(cu <= gr) {
		cv = 0
		aA = w
		aB = cu
		aC = z
		aD = t
		aE = cs
		aF = c
		aG = s
		aH = x
		aI = cv
		aJ = cv
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	gt = m.G10
	if bp == gt {
		goto ac
	}
	if gs&536870912 != 0 {
		goto ac
	}
	gu = m.G10
	gv = m.Env.PyType_IsSubtype(m, bp, gu)
	a = m.M
	if gv == 0 {
		goto a8
	}
ac:
	gw = Fn3695(m, z, c)
	a = m.M
	cw = gw
a9:
	cx = 0
	if cx <= cw {
		goto a4
	}
	cy = cx
	cz = z
	goto a1
a8:
	gx = Fn3696(m, z, c)
	a = m.M
	cw = gx
	goto a9
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cF = 2
	ae = br
	ap = bq
	cG = b + 64
	goto a6
aM:
	gD = m.Env.PyObject_GetAttr(m, e, cQ)
	a = m.M
	g = gD
	goto aN
aO:
	if t == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	gE = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[69])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cW == 0 {
		goto bc
	}
	gG = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, g, cV)
	a = m.M
	f = gG
bd:
	if f != 0 {
		goto be
	}
	cX = 0
	h = e
	i = cX
	j = cX
	k = g
	l = d
	n = 441
	o = c
	p = s
	q = L
	goto a
bc:
	gH = m.Env.PyObject_GetAttr(m, g, cV)
	a = m.M
	f = gH
	goto bd
be:
	if s == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	gI = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[70])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if c1 == 0 {
		goto bf
	}
	gK = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	P = gK
bg:
	c2 = 442
	if P != 0 {
		goto bh
	}
	c3 = 0
	h = e
	i = c3
	j = c3
	k = g
	l = d
	n = c2
	o = c
	p = f
	q = L
	goto a
bf:
	gL = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	P = gL
	goto bg
bh:
	c4 = m.Env.PyObject_IsInstance(m, g, P)
	a = m.M
	if c4 == -1 {
		h = e
		i = 0
		j = P
		k = g
		l = d
		n = c2
		o = c
		p = f
		q = L
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if c4 != 0 {
		goto bi
	}
	u = g
h:
	bO = 451
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto bj
	}
	eP = 0
	h = e
	i = eP
	j = eP
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
af:
	goto aY
bi:
	c7 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[66])))
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[71])))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bs, gN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		F = aq
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8 + 1
	F = aq
ag:
	gR = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[72])))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dc == 0 {
		goto bl
	}
	gT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, db)
	a = m.M
	G = gT
bm:
	bt = 443
	if G != 0 {
		goto bn
	}
	h = e
	i = F
	j = 0
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = L
	goto a
bk:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bo
	}
	gO = m.G20
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	da = Fn3555(m, bs)
	a = m.M
	if da == 0 {
		goto V
	}
	F = da
	goto ag
bl:
	gU = m.Env.PyObject_GetAttr(m, F, db)
	a = m.M
	G = gU
	goto bm
bn:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gW = m.G32
	if gV == gW {
		goto bp
	}
	af = 0
	ar = G
	dj = -2147483647
	dk = an
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dl = 0
	A = Fn3548(m, ar, dk, dj, dl)
	a = m.M
	if af == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	as = 0
	if A != 0 {
		goto br
	}
	dq = 0
	h = e
	i = dq
	j = as
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = dq
	goto a
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = df + 1
bs:
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	af = bv
	ar = bu
	dj = 2
	dk = b + 64
	goto bq
br:
	gX = m.G26
	if A == gX {
		goto ak
	}
	gY = m.G14
	if A == gY {
		goto ak
	}
	gZ = m.G5
	if A != gZ {
		goto bu
	}
ak:
	g0 = m.G26
	dt = base.B2i32(A == g0)
bv:
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if dt != 0 {
		goto am
	}
	dw = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[66])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[71])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bw, g2)
	a = m.M
	if at == 0 {
		goto bw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		H = at
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dx + 1
	H = at
an:
	g6 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[73])))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dB == 0 {
		goto bx
	}
	g8 = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, H, dA)
	a = m.M
	I = g8
by:
	bx = 444
	if I != 0 {
		goto bz
	}
	h = e
	i = 0
	j = as
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = H
	goto a
bA:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		u = r
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		u = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = r
	goto h
H:
	h = e
	i = bK
	j = bL
	k = bM
	l = d
	n = bN
	o = c
	p = f
	q = 0
	goto a
bu:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bv
	}
	bK = dr
	bL = A
	bM = g
	bN = bt
	goto H
am:
	dU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[66])))
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[74])))
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bB, hh)
	a = m.M
	if av == 0 {
		goto bB
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		J = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dV + 1
	J = av
ao:
	hl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hm = m.G32
	if hl == hm {
		goto bC
	}
	aw = J
	ah = 0
	d2 = -2147483647
	d3 = an
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	d4 = 0
	r = Fn3548(m, aw, d3, d2, d4)
	a = m.M
	if ah == d4 {
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	aY = 0
	if r == aY {
		bP = aY
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	eb = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[66])))
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[75])))
	ho = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bE, ho)
	a = m.M
	if ax == 0 {
		goto bE
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ec {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec + 1
	C = ax
ar:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[66])))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[76])))
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bF, ht)
	a = m.M
	if ay == 0 {
		goto bF
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		Q = ay
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg + 1
	Q = ay
as:
	hx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = m.G32
	if hx == hy {
		goto bG
	}
	R = 0
	en = -2147483648
	ai = C
	eo = an
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	hz = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[77])))
	if S != 0 {
		goto bI
	}
	ey = R
	ez = ai
	eA = Q
bJ:
	eB = 0
	a0 = e
	a1 = ey
	aj = eB
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = ez
	a7 = eA
	a8 = eB
	goto w
bw:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bK
	}
	g3 = m.G20
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dy, g4)
	a = m.M
	if g5 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dz = Fn3555(m, bw)
	a = m.M
	if dz == 0 {
		goto W
	}
	H = dz
	goto an
bx:
	g9 = m.Env.PyObject_GetAttr(m, H, dA)
	a = m.M
	I = g9
	goto by
bz:
	dC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hb = m.G32
	if ha == hb {
		goto bL
	}
	ag = 0
	au = I
	dI = -2147483647
	dJ = an
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dK = 0
	B = Fn3548(m, au, dJ, dI, dK)
	a = m.M
	if ag == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
J:
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	if B != 0 {
		goto bN
	}
	bA = 0
	h = e
	i = bA
	j = bA
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = bA
	goto a
bL:
	by = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE + 1
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dF + 1
bP:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ag = bz
	au = by
	dI = 2
	dJ = b + 64
	goto bM
bN:
	hc = m.G26
	if B == hc {
		goto aw
	}
	hd = m.G14
	if B == hd {
		goto aw
	}
	he = m.G5
	if B != he {
		goto bQ
	}
aw:
	hf = m.G26
	dR = base.B2i32(B == hf)
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto ax
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	if dR != 0 {
		goto am
	}
	u = g
	goto h
bQ:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bR
	}
	bK = dP
	bL = B
	bM = g
	bN = bx
	goto H
bB:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bS
	}
	hi = m.G20
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dW, hj)
	a = m.M
	if hk == 0 {
		bP = as
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dX = Fn3555(m, bB)
	a = m.M
	if dX == 0 {
		bP = as
		goto B
	}
	J = dX
	goto ao
bC:
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dZ + 1
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	aw = bC
	ah = bD
	d2 = 2
	d3 = b + 64
	goto bD
bE:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bV
	}
	hp = m.G20
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, ed, hq)
	a = m.M
	if hr == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ee = Fn3555(m, bE)
	a = m.M
	if ee == 0 {
		goto X
	}
	C = ee
	goto ar
bF:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bW
	}
	hu = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ei = Fn3555(m, bF)
	a = m.M
	if ei == 0 {
		goto af
	}
	Q = ei
	goto as
bG:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ek + 1
bY:
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	R = bH
	en = 1
	ai = bG
	eo = b + 64
	goto bH
bZ:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y != 0 {
		goto b0
	}
	aZ = 0
	a0 = e
	a1 = aZ
	aj = aZ
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = aZ
	a7 = aZ
	a8 = bI
	goto w
bI:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
b1:
	bI = m.Env.PyObject_Vectorcall(m, ai, eo, en, S)
	a = m.M
	if R == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	if bI != 0 {
		goto bZ
	}
	bJ = 0
	ey = bJ
	ez = bJ
	eA = bJ
	goto bJ
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bI
	hB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[78])))
	hC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if eD == 0 {
		goto b2
	}
	hD = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, r, eC)
	a = m.M
	T = hD
b3:
	eE = 449
	if T != 0 {
		goto b4
	}
	eF = 0
	h = e
	i = eF
	j = y
	k = r
	l = d
	n = eE
	o = c
	p = f
	q = eF
	goto a
b2:
	hE = m.Env.PyObject_GetAttr(m, r, eC)
	a = m.M
	T = hE
	goto b3
b4:
	eG = 0
	hF = m.Env.PyList_Extend(m, y, T)
	a = m.M
	if !(eG <= hF) {
		h = e
		i = eG
		j = y
		k = r
		l = d
		n = eE
		o = c
		p = f
		q = T
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	hG = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[78])))
	hH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hH)+76))
	if eK == 0 {
		goto b5
	}
	hI = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, r, eJ, y)
	a = m.M
	eL = hI
b6:
	eM = 0
	if eM <= eL {
		goto bA
	}
	bK = eM
	bL = y
	bM = r
	bN = 447
	goto H
b5:
	hJ = m.Env.PyObject_SetAttr(m, r, eJ, y)
	a = m.M
	eL = hJ
	goto b6
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = u
	hK = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[79])))
	hL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eT == 0 {
		goto b9
	}
	hM = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	U = hM
ca:
	if U != 0 {
		goto cb
	}
	h = e
	i = 0
	j = K
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
b9:
	hN = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	U = hN
	goto ca
cb:
	eU = 0
	hO = m.Env.PyDict_SetItem(m, c, U, K)
	a = m.M
	if !(eU <= hO) {
		h = e
		i = eU
		j = K
		k = u
		l = d
		n = bO
		o = c
		p = f
		q = U
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eY
	if eY != 0 {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = u
	E = aX
	s = f
	w = e
	goto y
aI:
	fA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fA {
		N = D
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		N = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	N = D
	goto c
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gZ, b, cW, g0, bR, cX, g1, g2, c, cY, cZ, c0, g3, g4, g5, g6 int32
	var g7, c1, c2, bS, g8, g9, ha, hb, c3, c4, hc, bT, hd, aC, c5, c6 int32
	var he, hf, hg, c7, x, hh, c8, hi, c9, hj, hk, V, a9, da, db, dc int32
	var y, dd, de, df, dg, dh, hl, bU, hm, aD, di, dj, hn, ho, hp, dk int32
	var z, hq, hr, bV, bW, dl, dm, dn, do, au, dp, aE, dq, dr, w, ds int32
	var dt, du, dv, bX, hs, ht, hu, hv, dw, dx, T, ba, hw, hx, hy, dy int32
	var dz, dA, hz, dB, hA, dC, dD, dE, dF, e, dG, hB, bY, hC, aF, dH int32
	var dI, hD, hE, hF, dJ, A, hG, hH, bZ, b0, dK, dL, dM, dN, dO, aG int32
	var av, dP, dQ, f, dR, dS, dT, dU, b1, dV, dW, hI, hJ, dX, dY, bb int32
	var dZ, hK, d0, b2, d1, d2, aH, hL, hM, hN, hO, b3, d3, d4, d5, hP int32
	var hQ, hR, bc, d6, b4, d7, d8, b5, d9, aI, aJ, ea, eb, n, ec, ed int32
	var hS, b6, W, aK, ee, hT, hU, b7, ef, eg, eh, ei, ej, h, g, ek int32
	var hV, b8, hW, aL, el, em, hX, hY, hZ, en, B, h0, eo, h1, ep, h2 int32
	var h3, X, aw, eq, er, es, et, eu, bd, h4, h5, be, h6, h7, aM, ax int32
	var ev, ew, ex, h8, b9, h9, aN, ey, ez, ia, ib, ic, eA, C, id, ie int32
	var ca, cb, eB, eC, eD, eE, aO, ay, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, d, j, k, l, ig, ih, ii, eP, ij, eQ, ik, il, az, eR int32
	var im, in, eS, eT, io, ip, cc, iq, ir, eU, i, eV, is, cd, it, aP int32
	var eW, eX, iu, iv, iw, eY, D, ix, eZ, iy, e0, iz, iA, Y, ce, cf int32
	var cg, ch, ci, cj, ck, cl, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var cm, fb, fc, fd, fe, ff, iB, fg, iC, fh, iD, iE, p, iF, iG, iH int32
	var iI, fi, fj, fk, fl, fm, iJ, fn, iK, fo, iL, iM, Z, iN, fp, fq int32
	var fr, iO, cn, iP, aQ, fs, ft, iQ, iR, iS, fu, o, iT, fv, iU, fw int32
	var iV, iW, E, co, bf, iX, fx, iY, fy, iZ, i0, F, i1, fz, i2, fA int32
	var i3, i4, U, fB, fC, fD, i5, fE, i6, fF, i7, i8, aa, i9, ja, cp int32
	var cq, fG, fH, fI, fJ, ab, fK, aA, fL, jb, ac, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aB, f2, f3, f4, f5 int32
	var f6, f7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f8, f9, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ga, gb, gc, cE, cF, gd int32
	var ge, gf, jc, gg, gh, jd, je, jf, cG, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, cH, cI, ad, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, gs, gt, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ae, gu, gv int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gw, gx, af, ag, ah, ai, aj, ak, al, am, an, gy int32
	var gz, gA, gB, gC, gD, ao, ap, aq, ar, as, at, gE, gF, cT, cU, cV int32
	var gG, q, r, s, t, u, v, gH, a3, bN, a4, a5, a6, a7, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bO, gS, gT, bP, gU, gV, bQ, gW int32
	var gX, gY, a8 int32
	var jg int64
	_, _, _, _, _, _ = g7, hb, hy, hO, hR, jf
	gZ = m.G0
	b = gZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	jg = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jg
	if l3 == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto d
	}
	if bR == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cX = 0
	g1 = m.G1
	g2 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, cX, bR, g1+11126)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < cX {
		goto aN
	}
	if c != 0 {
		goto aO
	}
	cZ = b + 112
aP:
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0 + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, c0+97391, b+48)
	a = m.M
aN:
	if c == 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gW {
		goto k
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gX
	if gX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	gY = m.G1
	Fn4659(m, gY+11099, 171, gY+1823)
	a = m.M
	a8 = 0
f:
	m.G0 = b + 144
	return a8
H:
	if a6 == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gI {
		goto l
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gJ
	if gJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gK {
		goto m
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gL
	if gL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gM {
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN
	if gN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a7 == 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto I
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bO == 0 {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gS {
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gT
	if gT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP == 0 {
		a8 = a5
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		a8 = a5
		goto f
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gV
	if gV != 0 {
		a8 = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a8 = a5
	goto f
a:
	gH = m.G1
	Fn4659(m, gH+11099, t, gH+1823)
	a = m.M
	a3 = q
	bN = r
	a4 = s
	a5 = 0
	a6 = u
	a7 = v
	goto H
q:
	gG = 0
	q = cT
	r = c
	s = gG
	t = cU
	u = cV
	v = gG
	goto a
J:
	gF = 0
	cT = gF
	cU = gE
	cV = gF
	goto q
K:
	gE = 174
	goto J
L:
	gE = 175
	goto J
r:
	cT = bX
	cU = 175
	cV = 0
	goto q
M:
	cT = bX
	cU = 176
	cV = e
	goto q
b:
	q = ar
	r = ao
	s = as
	t = ap
	u = aq
	v = at
	goto a
g:
	if al == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gC {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gD
	if gD != 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	goto b
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gw {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gx
	if gx != 0 {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bE
	ag = bF
	ah = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	am = bL
	an = bM
	goto g
O:
	if cJ == 0 {
		af = cK
		ag = cL
		ah = cM
		ai = cN
		aj = cO
		ak = cP
		al = cQ
		am = cR
		an = cS
		goto g
	}
	bD = cJ
	bE = cK
	bF = cL
	bG = cM
	bH = cN
	bI = cO
	bJ = cP
	bK = cQ
	bL = cR
	bM = cS
	goto N
h:
	if ae == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cJ = bC
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	cO = bx
	cP = by
	cQ = bz
	cR = bA
	cS = bB
	goto O
c:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bt = G
	bu = H
	bv = J
	bw = K
	bx = L
	by = N
	bz = O
	bA = P
	bB = Q
	bC = R
	ae = S
	goto h
v:
	ad = 0
	G = c
	H = cH
	I = f
	J = e
	K = ad
	L = ad
	N = ad
	O = cI
	P = ad
	Q = ad
	R = ad
	S = ad
	goto c
P:
	gr = 0
	cJ = gi
	cK = gj
	cL = gk
	cM = gl
	cN = gm
	cO = gn
	cP = gp
	cQ = gr
	cR = gr
	cS = gq
	goto O
Q:
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto R
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	jc = Fn4931(m)
	a = m.M
	if jc != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if W != 0 {
		goto aR
	}
	gh = 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+56102, b+96)
	a = m.M
aQ:
	cG = 0
	gi = W
	gj = c
	gk = 176
	gl = e
	gm = 0
	gn = cG
	gp = cG
	gq = cG
	goto P
w:
	q = h
	r = c
	s = g
	t = 181
	u = e
	v = 0
	goto a
x:
	q = k
	r = d
	s = l
	t = cE
	u = j
	v = cF
	goto a
y:
	ao = d
	ap = 186
	aq = j
	ar = k
	as = l
	at = i
	goto b
S:
	gc = 0
	bD = ga
	bE = d
	bF = gb
	bG = j
	bH = k
	bI = l
	bJ = i
	bK = 0
	bL = gc
	bM = gc
	goto N
T:
	ao = d
	ap = 188
	aq = j
	ar = k
	as = l
	at = i
	goto b
aT:
	a3 = k
	bN = d
	a4 = l
	a5 = fN
	a6 = j
	a7 = i
	goto H
i:
	if aT == 0 {
		bt = aR
		bu = aS
		bv = aU
		bw = aV
		bx = aW
		by = aX
		bz = aY
		bA = aZ
		bB = a0
		bC = a1
		ae = a2
		goto h
	}
	G = aR
	H = aS
	I = aT
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	goto c
U:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f8 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f9
	if f9 != 0 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aR = bg
	aS = bi
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	aX = bn
	aY = bo
	aZ = bp
	a0 = bq
	a1 = br
	a2 = bs
	goto i
V:
	cD = 0
	if cs == cD {
		aR = cr
		aS = ct
		aT = cu
		aU = cv
		aV = cw
		aW = cx
		aX = cy
		aY = cz
		aZ = cA
		a0 = cB
		a1 = cD
		a2 = cC
		goto i
	}
	bg = cr
	bh = cs
	bi = ct
	bj = cu
	bk = cv
	bl = cw
	bm = cx
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cD
	bs = cC
	goto U
aU:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	fd = m.Env.PyObject_IsInstance(m, d, Y)
	a = m.M
	if fd != -1 {
		goto aV
	}
	ga = Y
	gb = 186
	goto S
X:
	cm = 0
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = cm
	bp = cm
	bq = cm
	br = e9
	bs = fa
	goto U
z:
	cl = 0
	e1 = ce
	e2 = cf
	e3 = cg
	e4 = cl
	e5 = ch
	e6 = ci
	e7 = cj
	e8 = ck
	e9 = cl
	fa = cl
	goto X
Y:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[83])))
	if ih == 0 {
		goto Z
	}
	ii = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[84])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eQ == 0 {
		goto aW
	}
	ik = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	az = ik
aX:
	eR = 182
	if az != 0 {
		goto aY
	}
	cE = eR
	cF = 0
	goto x
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto ab
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if dy == 0 {
		goto aZ
	}
	hz = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[85])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dC == 0 {
		goto a0
	}
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	if dD == 0 {
		goto r
	}
	e = dD
A:
	dG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
	bY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[87])))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bY, hC)
	a = m.M
	if aF == 0 {
		goto a1
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		A = aF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	A = aF
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hH = m.G32
	if hG == hH {
		goto a2
	}
	dO = b + 116
	aG = A
	av = 0
	dP = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	dQ = 0
	f = Fn4655(m, aG, dO, dP, dQ)
	a = m.M
	if av == dQ {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	b1 = 0
	if f != 0 {
		goto a4
	}
	dV = 0
	q = dV
	r = c
	s = dV
	t = 176
	u = e
	v = b1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 29282
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, ba+107279, b+16)
	a = m.M
	goto d
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
a6:
	c4 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[86])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[88])))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bT, hd)
	a = m.M
	if aC == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		x = aC
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5 + 1
	x = aC
ae:
	hh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[89])))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if c9 == 0 {
		goto a8
	}
	hj = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, x, c8)
	a = m.M
	V = hj
a9:
	if V != 0 {
		goto ba
	}
	a9 = 0
	ce = c
	cf = x
	cg = 174
	ch = a9
	ci = a9
	cj = a9
	ck = a9
	goto z
F:
	if l2 != 0 {
		goto G
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS + 11126
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bS+97391, b)
	a = m.M
	goto d
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto a5
	}
	cZ = b + 112 | 4
	goto aP
a7:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bb
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, c6, hf)
	a = m.M
	if hg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c7 = Fn4666(m, bT)
	a = m.M
	if c7 == 0 {
		goto K
	}
	x = c7
	goto ae
a8:
	hk = m.Env.PyObject_GetAttr(m, x, c8)
	a = m.M
	V = hk
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dc = m.Env.PyObject_IsInstance(m, c, V)
	a = m.M
	if dc == -1 {
		y = 0
		G = c
		H = 174
		I = V
		J = y
		K = y
		L = y
		N = y
		O = y
		P = y
		Q = y
		R = y
		S = y
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	df = 0
	if dc != df {
		dg = 0
		d = c
		j = dg
		k = dg
		l = df
		goto Y
	}
	dh = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[86])))
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[90])))
	hm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bU, hm)
	a = m.M
	if aD == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		z = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = di + 1
	z = aD
ah:
	hq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hr = m.G32
	if hq == hr {
		goto bd
	}
	au = 0
	dp = b + 116
	aE = z
	dq = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	dr = 0
	w = Fn4655(m, aE, dp, dq, dr)
	a = m.M
	if au == dr {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bX = 0
	if w == bX {
		goto r
	}
	hs = m.G26
	if w == hs {
		goto aj
	}
	ht = m.G14
	if w == ht {
		goto aj
	}
	hu = m.G5
	if w != hu {
		goto bf
	}
aj:
	hv = m.G26
	dy = base.B2i32(w == hv)
	goto aa
bc:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bg
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dj, ho)
	a = m.M
	if hp == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dk = Fn4666(m, bU)
	a = m.M
	if dk == 0 {
		goto L
	}
	z = dk
	goto ah
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
bh:
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bi:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	au = bW
	dp = b + 112
	aE = bV
	dq = 2
	goto be
bf:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aa
	}
	T = 0
	cr = c
	cs = w
	ct = 175
	cu = T
	cv = T
	cw = T
	cx = T
	cy = T
	cz = dw
	cA = T
	cB = T
	cC = T
	goto V
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		e = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	e = c
	goto A
a0:
	dE = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	if dE == 0 {
		goto r
	}
	e = dE
	goto A
a1:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bj
	}
	hD = m.G20
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, dI, hE)
	a = m.M
	if hF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dJ = Fn4666(m, bY)
	a = m.M
	if dJ == 0 {
		goto M
	}
	A = dJ
	goto ac
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dK + 1
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
bl:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dO = b + 112
	aG = bZ
	av = b0
	dP = 2
	goto a3
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G13
	if dW == hI {
		goto bm
	}
	hJ = m.G11
	if dW != hJ {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dX != 2 {
		aH = dX
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dZ {
		d0 = dY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hK
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d1 <= 1073741823 {
		d8 = bb
		b5 = b2
		d9 = d1
		goto an
	}
	aI = bb
	aJ = b2
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		h = aI
		g = aJ
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb == 0 {
		eh = aI
		ei = aJ
		ej = f
		goto ap
	}
	h = aI
	g = aJ
j:
	ek = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[86])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[88])))
	hW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b8, hW)
	a = m.M
	if aL == 0 {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		B = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = el + 1
	B = aL
aq:
	h0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[89])))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if ep == 0 {
		goto bq
	}
	h2 = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, B, eo)
	a = m.M
	X = h2
br:
	if X != 0 {
		goto bs
	}
	aw = 0
	G = c
	H = 177
	I = B
	J = e
	K = h
	L = g
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	goto c
ap:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	h = eh
	g = ei
	goto j
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	hS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	W = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if W != 0 {
		goto bu
	}
	gd = 0
	goto Q
as:
	cH = 176
	cI = 0
	goto v
bn:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bt
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + 1
	aI = d8
	aJ = b5
	goto ao
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = d6 + 1
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= d7 {
		aI = bc
		aJ = b4
		goto ao
	}
	d8 = bc
	b5 = b4
	d9 = d7
	goto an
am:
	if aH < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hL = m.G1
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+107363, b+64)
	a = m.M
	goto as
bm:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d2 == 2 {
		goto bv
	}
	aH = d2
	goto am
bx:
	b3 = 0
	d3 = 176
	if aH < b3 {
		cH = d3
		cI = b3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	d4 = m.G1
	if aH == 1 {
		goto by
	}
	d5 = 29282
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + d5
	hP = m.G34
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, d4+56102, b+80)
	a = m.M
	cH = d3
	cI = b3
	goto v
by:
	d5 = 107899
	goto bz
bu:
	aK = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aK == 0 {
		gd = 1
		goto Q
	}
	ee = 0
	hT = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hU = Fn4934(m, hT, 2)
	a = m.M
	if !(ee <= hU) {
		b7 = 0
		e1 = c
		e2 = aK
		e3 = 176
		e4 = b7
		e5 = e
		e6 = ee
		e7 = b7
		e8 = b7
		e9 = W
		fa = n
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		h = W
		g = aK
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		h = W
		g = aK
		goto j
	}
	eh = W
	ei = aK
	ej = n
	goto ap
bp:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto at
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, em, hY)
	a = m.M
	if hZ != 0 {
		goto bA
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
at:
	en = Fn4666(m, b8)
	a = m.M
	if en != 0 {
		B = en
		goto aq
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bq:
	h3 = m.Env.PyObject_GetAttr(m, B, eo)
	a = m.M
	X = h3
	goto br
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	es = m.Env.PyObject_IsInstance(m, g, X)
	a = m.M
	if es == -1 {
		ce = c
		cf = X
		cg = 177
		ch = e
		ci = h
		cj = g
		ck = 0
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	if es != 0 {
		goto bB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h5
	be = 178
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aM = Fn4655(m, h7, b+116, -2147483647, bd)
	a = m.M
	if aM == bd {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = bd
		goto a
	}
	ax = 0
	Fn4693(m, aM, ax, ax, ax)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = h
	r = c
	s = g
	t = be
	u = e
	v = ax
	goto a
bB:
	ex = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[86])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[92])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, h8, b9, h9)
	a = m.M
	if aN == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		C = aN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey + 1
	C = aN
aw:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = m.G32
	if id == ie {
		goto bD
	}
	aO = C
	ay = 0
	eF = b + 116
	eG = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	eH = 0
	eI = Fn4655(m, aO, eF, eG, eH)
	a = m.M
	if ay == eH {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ax:
	if eI == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d = eI
	j = e
	k = h
	l = g
	goto Y
bC:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bF
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ez, ib)
	a = m.M
	if ic == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	eA = Fn4666(m, b9)
	a = m.M
	if eA == 0 {
		goto w
	}
	C = eA
	goto aw
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + 1
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	aO = ca
	ay = cb
	eF = b + 112
	eG = 3
	goto bE
Z:
	eU = 0
	i = m.Env.PyList_New(m, eU)
	a = m.M
	if i != 0 {
		goto bI
	}
	cE = 185
	cF = eU
	goto x
aW:
	il = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	az = il
	goto aX
aY:
	im = *(*int32)(unsafe.Add(a, uint32(az)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aA
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	if in != 0 {
		goto Z
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[93])))
	cc = 0
	iq = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	Fn4693(m, ir, ip, cc, cc)
	a = m.M
	cE = eR
	cF = cc
	goto x
bI:
	eV = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[86])))
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[88])))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, is, cd, it)
	a = m.M
	if aP == 0 {
		goto bJ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		D = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	D = aP
aB:
	ix = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[94])))
	iy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if e0 == 0 {
		goto bK
	}
	iz = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	Y = iz
bL:
	if Y != 0 {
		goto aU
	}
	ce = d
	cf = D
	cg = 186
	ch = j
	ci = k
	cj = l
	ck = i
	goto z
bJ:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto bM
	}
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, eX, iv)
	a = m.M
	if iw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eY = Fn4666(m, cd)
	a = m.M
	if eY == 0 {
		goto y
	}
	D = eY
	goto aB
bK:
	iA = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	Y = iA
	goto bL
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aC
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	if fd == 0 {
		goto e
	}
	iB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[95])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if fh == 0 {
		goto bN
	}
	iD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	p = iD
bO:
	if p == 0 {
		goto y
	}
	iF = m.G26
	if p == iF {
		goto aD
	}
	iG = m.G14
	if p == iG {
		goto aD
	}
	iH = m.G5
	if p != iH {
		goto bP
	}
aD:
	iI = m.G26
	fk = base.B2i32(p == iI)
bQ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	if fk == 0 {
		goto e
	}
	iJ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[95])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fo == 0 {
		goto bR
	}
	iL = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	Z = iL
bS:
	if Z != 0 {
		goto bT
	}
	ao = d
	ap = 187
	aq = j
	ar = k
	as = l
	at = i
	goto b
e:
	fr = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[86])))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[96])))
	iP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cn, iP)
	a = m.M
	if aQ == 0 {
		goto bU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fs {
		o = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs + 1
	o = aQ
aF:
	iT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[84])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if fw == 0 {
		goto bV
	}
	iV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	E = iV
bW:
	co = 0
	if E != 0 {
		goto bX
	}
	bf = 0
	G = d
	H = 190
	I = o
	J = j
	K = k
	L = l
	N = i
	O = bf
	P = bf
	Q = co
	R = bf
	S = bf
	goto c
bN:
	iE = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	p = iE
	goto bO
bP:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fi <= fj {
		fk = fj
		goto bQ
	}
	gi = p
	gj = d
	gk = 186
	gl = j
	gm = k
	gn = l
	gp = i
	gq = fi
	goto P
bR:
	iM = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	Z = iM
	goto bS
bT:
	iN = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if iN == -1 {
		ga = Z
		gb = 187
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
bU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bY
	}
	iQ = m.G20
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ft, iR)
	a = m.M
	if iS == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	fu = Fn4666(m, cn)
	a = m.M
	if fu == 0 {
		goto T
	}
	o = fu
	goto aF
bV:
	iW = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	E = iW
	goto bW
bX:
	iX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[97])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if fy == 0 {
		goto bZ
	}
	iZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	F = iZ
b0:
	if F != 0 {
		goto b1
	}
	fB = 191
	fC = 0
b2:
	fD = 0
	G = d
	H = fB
	I = o
	J = j
	K = k
	L = l
	N = i
	O = fC
	P = fD
	Q = co
	R = fD
	S = E
	goto c
bZ:
	i0 = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	F = i0
	goto b0
b3:
	i5 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[98])))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fF == 0 {
		goto b4
	}
	i7 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	aa = i7
b5:
	if aa != 0 {
		goto b6
	}
	G = d
	H = 193
	I = o
	J = j
	K = k
	L = l
	N = i
	O = F
	P = U
	Q = co
	R = 0
	S = E
	goto c
b1:
	i1 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[99])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fA == 0 {
		goto b7
	}
	i3 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	U = i3
b8:
	if U != 0 {
		goto b3
	}
	fB = 192
	fC = F
	goto b2
b7:
	i4 = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	U = i4
	goto b8
b4:
	i8 = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	aa = i8
	goto b5
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = m.G32
	if i9 == ja {
		goto b9
	}
	ab = 0
	fK = b + 112 | 4
	aA = o
	fL = -2147483648
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	jb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[100])))
	if ac != 0 {
		goto cb
	}
	f2 = ab
	f3 = aA
	f4 = F
	f5 = U
	f6 = aa
	f7 = E
cc:
	cr = d
	cs = f2
	ct = 188
	cu = f3
	cv = j
	cw = k
	cx = l
	cy = i
	cz = f4
	cA = f5
	cB = f6
	cC = f7
	goto V
b9:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aG
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	ab = cq
	fK = b + 112
	aA = cp
	fL = 1
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fM + 1
cf:
	fN = m.Env.PyObject_Vectorcall(m, aA, fK, fL, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fO {
		goto E
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fP
	if fP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aJ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto aL
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f0 {
		goto aM
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f1
	if f1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if fN != 0 {
		goto aT
	}
	aB = 0
	f2 = aB
	f3 = aB
	f4 = aB
	f5 = aB
	f6 = aB
	f7 = aB
	goto cc
aR:
	gh = 107899
	goto aS
}
func Fn7278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, eP, b, c, eQ, eR, a2, bP, eS, eT, eU, eV, bQ, a3, eW, bR int32
	var eX, eY, k, bS, bT, bU, eZ, e0, a4, bV, a5, bW, bX, bY, a6, a7 int32
	var bZ, e1, a8, e2, aa, b0, b1, e3, e4, e5, b2, a9, b3, C, e6, e7 int32
	var aB, aC, b4, b5, b6, b7, b8, ab, P, b9, e8, i, ca, cb, aD, cc int32
	var cd, ce, D, cf, e9, fa, cg, ch, aE, ci, fb, cj, aF, ck, cl, ac int32
	var fc, fd, fe, ff, ba, cm, cn, fg, fh, fi, ad, co, ae, cp, bb, bc int32
	var cq, cr, l, cs, ct, bd, fj, be, Q, af, cu, cv, cw, cx, fk, cy int32
	var cz, fl, fm, fn, cA, fo, fp, cB, cC, aG, aH, cD, ag, fq, fr, fs int32
	var ft, cE, cF, cG, L, cH, aI, fu, fv, p, cI, cJ, cK, bf, fw, ah int32
	var fx, fy, bg, fz, fA, fB, w, fC, fD, fE, fF, fG, bh, cL, cM, cN int32
	var fH, ai, cO, cP, cQ, fI, cR, bi, fJ, cS, fK, fL, q, cT, fM, fN int32
	var fO, fP, cU, cV, cW, fQ, bj, N, fR, cX, bk, cY, bl, cZ, fS, bm int32
	var bn, bo, c0, fT, bp, fU, aj, c1, c2, fV, fW, fX, c3, x, fY, fZ int32
	var bq, br, c4, c5, c6, c7, ak, R, c8, c9, f0, f1, da, db, dc, dd int32
	var E, f2, f3, de, df, f4, bs, f5, bt, dg, dh, di, aJ, dj, dk, f6 int32
	var bu, f7, h, dl, f8, f9, dm, dn, al, do, ga, bv, am, dp, gb, dq int32
	var bw, dr, ds, an, gc, gd, ge, gf, dt, bx, du, dv, dw, gg, gh, gi int32
	var ao, dx, ap, dy, by, dz, dA, dB, bz, dC, bA, bB, bC, dD, dE, aK int32
	var j, dF, dG, dH, gj, aL, aq, gk, ar, gl, gm, as, gn, gp, dI, dJ int32
	var y, aM, aN, dK, gq, gr, gs, gt, dL, dM, dN, aO, dO, bD, gu, gv int32
	var S, aP, T, dP, dQ, gw, gx, z, dR, gy, gz, aQ, bE, dS, dT, dU int32
	var dV, dW, at, aR, dX, gA, gB, gC, F, dY, bF, dZ, d0, d1, d2, d3 int32
	var d4, bG, bH, d5, d6, d7, gD, gE, gF, gG, gH, d8, bI, bJ, A, U int32
	var V, d9, W, ea, G, au, eb, gI, gJ, H, gK, ec, gL, ed, gM, gN int32
	var B, ee, ef, gO, gP, gQ, gR, gS, gT, gU, eg, eh, aS, ei, ej, ek int32
	var bK, el, aT, em, bL, gV, gW, av, en, gX, eo, ep, aw, eq, bM, er int32
	var es, I, gY, gZ, g0, g1, g2, g3, ax, aU, aV, et, eu, ev, aW, ew int32
	var aX, g4, g5, X, aY, Y, ex, ey, Z, O, ez, eA, eB, bN, eC, n int32
	var o, d, e, f, g, aZ, eD, eE, r, s, t, u, a0, eF, eG, ay int32
	var J, az, K, a1, eH, eI, eJ, eK, eL, eM, bO, g6, eN, aA, eO int32
	_, _, _, _, _, _ = ff, fi, fn, gf, gi, gH
	v = 0
	eP = m.G0
	b = eP - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if eQ != 0 {
		eO = v
		goto ag
	}
	eR = m.G5
	if l2 == eR {
		goto ah
	}
	a2 = 0
	bP = 204
	if l2 == a2 {
		n = a2
		o = bP
		goto b
	}
	eS = m.G1
	eT = m.G16
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+68829)
	a = m.M
	n = a2
	o = bP
b:
	d = l1
	e = n
	f = o
	g = 0
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	r = d
	s = e
	t = f
	u = g
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eF {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG
	if eG != 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = r
	J = s
	az = t
	K = u
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto k
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bO = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if g6 == bO {
		aA = bO
		goto f
	}
	eN = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, eN+95387, az, eN+2472)
	a = m.M
	aA = bO
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	eO = aA
ag:
	m.G0 = b + 144
	return eO
ah:
	eV = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[101])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bR == 0 {
		goto ai
	}
	eX = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, a3, bQ)
	a = m.M
	k = eX
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	bS = 207
	if k == 0 {
		bN = bS
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bT + 1
ak:
	bU = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	a4 = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if bV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
m:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a4 == a6 {
		n = a6
		o = bS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	bZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[104])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a8, e2)
	a = m.M
	if aa == a7 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	C = aa
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e7 = m.G32
	if e6 == e7 {
		goto ap
	}
	b8 = b + 100
	ab = C
	P = 0
	b9 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e8
	i = Fn7159(m, ab, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if P == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	D = 208
	if i == ce {
		n = aD
		o = D
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e9 = m.G13
	if cf == e9 {
		goto ar
	}
	fa = m.G11
	if cf != fa {
		goto as
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg != 2 {
		ac = cg
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ci {
		cj = ch
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci + 1
	fb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = fb
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	bb = aE
	bc = aF
x:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aG = bb
	aH = bc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fq = m.G26
	if ag == fq {
		goto z
	}
	fr = m.G14
	if ag == fr {
		goto z
	}
	fs = m.G5
	if ag != fs {
		goto av
	}
z:
	ft = m.G26
	cG = base.B2i32(ag == ft)
aw:
	if cG == 0 {
		goto ax
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cH + 1
ay:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+96, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	bf = 209
	if p == cK {
		n = aI
		o = bf
		goto b
	}
	fw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[107])))
	fx = m.G5
	if ah != fx {
		goto az
	}
	fy = m.G5
	if p != fy {
		goto g
	}
	ai = 0
h:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	if ai == cQ {
		goto aA
	}
ax:
	fI = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[108])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cS == 0 {
		goto aB
	}
	fK = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bi, cR)
	a = m.M
	q = fK
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	if q != 0 {
		goto aD
	}
	cT = 0
	r = l1
	s = cT
	t = 210
	u = cT
	goto c
ai:
	eY = m.Env.PyObject_GetAttr(m, a3, bQ)
	a = m.M
	k = eY
	goto aj
l:
	eC = 0
	d = l1
	e = eC
	f = bN
	g = eC
	goto a
al:
	a5 = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = a5
aF:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
aE:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW
	goto aF
am:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto C
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b1, e4)
	a = m.M
	if e5 != 0 {
		goto aG
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = b2
aH:
	d = l1
	e = b3
	f = 208
	g = 0
	goto a
C:
	a9 = Fn7158(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 != 0 {
		C = a9
		goto ao
	}
	b3 = 0
	goto aH
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b4 + 1
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	b8 = b + 96
	ab = aC
	P = aB
	b9 = 2
	goto aq
as:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		n = aD
		o = D
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	fj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	Q = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q == bd {
		cu = bd
		goto aK
	}
	af = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if af != 0 {
		goto aL
	}
	cu = 1
aK:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto F
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cx = 0
	fk = Fn7272(m)
	a = m.M
	if fk != 0 {
		n = cx
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cy = m.G1
	if Q != 0 {
		goto aM
	}
	cz = 29282
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + cz
	fl = m.G34
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, cy+56102, b+80)
	a = m.M
	d = l1
	e = cx
	f = D
	g = 0
	goto a
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = co + 1
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		bb = ad
		bc = ae
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
	bb = ad
	bc = ae
	goto x
w:
	if ac < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fc = m.G1
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+107363, b+48)
	a = m.M
	d = l1
	e = aD
	f = D
	g = 0
	goto a
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cl == 2 {
		goto aO
	}
	ac = cl
	goto w
aQ:
	ba = 0
	if ac < ba {
		n = ba
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	if ac == 1 {
		goto aR
	}
	cn = 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + cn
	fg = m.G34
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, cm+56102, b+64)
	a = m.M
	d = l1
	e = ba
	f = D
	g = 0
	goto a
aR:
	cn = 107899
	goto aS
aL:
	cA = 0
	fo = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fp = Fn7271(m, fo, 2)
	a = m.M
	if fp < cA {
		d = l1
		e = cA
		f = D
		g = l
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		aG = Q
		aH = af
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		aG = Q
		aH = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = Q
	aH = af
	goto o
aM:
	cz = 107899
	goto aN
av:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if cE <= cF {
		cG = cF
		goto aw
	}
	d = l1
	e = cE
	f = 209
	g = 0
	goto a
aT:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		aA = ez
		goto f
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	aA = eB
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	r = l1
	s = 0
	t = Z
	u = O
	goto c
G:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if et == 0 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew + 1
aU:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[109])))
	X = m.Env.PyObject_VectorcallMethod(m, g5, b+96, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn7137(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = 211
	if X != 0 {
		goto aV
	}
	r = l1
	s = aX
	t = aY
	u = 0
	goto c
aA:
	cW = b + 100
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fQ
aW:
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	if N == 0 {
		goto aX
	}
	fR = m.G5
	if N != fR {
		goto aY
	}
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cX != 0 {
		bj = cX
		goto aW
	}
	bk = 0
	bm = bk
	bn = bk
	bo = bk
aZ:
	c0 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[104])))
	bp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[110])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if aj == 0 {
		goto a0
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		x = aj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1 + 1
	x = aj
I:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fZ = m.G32
	if fY == fZ {
		goto a1
	}
	ak = x
	R = 0
	c8 = cW
	c9 = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f0
	f1 = Fn7159(m, ak, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f1
	if R == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto J
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E != 0 {
		goto a3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bI = f3
	bJ = f2
K:
	Fn7137(m, bI)
	a = m.M
	A = 0
	Fn7137(m, A)
	a = m.M
	Fn7137(m, A)
	a = m.M
	Fn7137(m, bJ)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if U == A {
		G = A
		au = A
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d9 + 1
a4:
	W = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W != 0 {
		goto a5
	}
	G = V
	au = 0
q:
	eb = 216
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[111])))
	H = Fn7149(m, gJ)
	a = m.M
	if H == 0 {
		ax = l1
		aU = A
		aV = eb
		goto r
	}
	gK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[112])))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if ed == 0 {
		goto a6
	}
	gM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, H, ec)
	a = m.M
	B = gM
a7:
	if B != 0 {
		goto a8
	}
	ax = l1
	aU = H
	aV = eb
r:
	Fn7280(m, ax, bn, bm, bo)
	a = m.M
	d = ax
	e = aU
	f = aV
	g = 0
	goto a
a9:
	fH = m.Env.PyUnicode_Equal(m, p, ah)
	a = m.M
	ai = base.B2i32(fH == 0)
	goto h
g:
	w = m.Env.PyObject_RichCompare(m, p, ah, int32(3))
	a = m.M
	if w == 0 {
		n = aI
		o = bf
		goto b
	}
	fC = m.G26
	if w == fC {
		goto L
	}
	fD = m.G14
	if w == fD {
		goto L
	}
	fE = m.G5
	if w != fE {
		goto ba
	}
L:
	fF = m.G26
	bh = base.B2i32(w == fF)
bb:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	cN = 0
	if bh < cN {
		n = cN
		o = bf
		goto b
	}
	ai = bh
	goto h
az:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = m.G25
	if bg == fz {
		goto g
	}
	fA = m.G27
	if bg != fA {
		goto bc
	}
	if p != ah {
		goto g
	}
	ai = 0
	goto h
bc:
	fB = m.G33
	if bg != fB {
		goto g
	}
	if p != ah {
		goto a9
	}
	ai = 0
	goto h
ba:
	fG = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bh = fG
	goto bb
aB:
	fL = m.Env.PyObject_GetAttr(m, bi, cR)
	a = m.M
	q = fL
	goto aC
aD:
	fM = m.G26
	if q == fM {
		goto N
	}
	fN = m.G14
	if q == fN {
		goto N
	}
	fO = m.G5
	if q != fO {
		goto bd
	}
N:
	fP = m.G26
	et = base.B2i32(q == fP)
	goto G
bd:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cU <= cV {
		et = cV
		goto G
	}
	d = l1
	e = cU
	f = 210
	g = 0
	goto a
aY:
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cY + 1
be:
	bl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cZ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cZ + 1
bf:
	fS = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	bm = N
	bn = bl
	bo = fS
	goto aZ
O:
	d8 = 0
	bI = d8
	bJ = d8
	goto K
a0:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bg
	}
	fV = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c2, fW)
	a = m.M
	if fX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	c3 = Fn7158(m, bp)
	a = m.M
	if c3 == 0 {
		goto O
	}
	x = c3
	goto I
a1:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto P
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ak = bq
	R = br
	c8 = b + 96
	c9 = 2
	goto a2
a3:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = de + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	df = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	bs = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[114])))
	bt = m.Env.PyObject_VectorcallMethod(m, f5, b+96, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn7137(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	di = 0
	if bt == di {
		bI = di
		bJ = bs
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	Fn7137(m, bn)
	a = m.M
	Fn7137(m, bm)
	a = m.M
	Fn7137(m, bo)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	dk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f6
	bu = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[116])))
	h = m.Env.PyObject_VectorcallMethod(m, f7, b+96, int32(-2147483646), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	Fn7137(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if h == 0 {
		ay = l1
		J = bu
		az = 218
		K = 0
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G13
	if dl == f8 {
		goto bl
	}
	f9 = m.G11
	if dl != f9 {
		goto bm
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm != 3 {
		an = dm
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		bv = dn
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = do + 1
	ga = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = ga
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dp {
		dq = bv
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dp + 1
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dq = gb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	bw = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dr <= 1073741823 {
		dA = am
		dB = dr
		bz = bw
		dC = al
		goto S
	}
	bA = am
	bB = bw
	bC = al
T:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto U
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	y = bA
	aM = bB
	aN = bC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	gq = m.G26
	if y == gq {
		goto V
	}
	gr = m.G14
	if y == gr {
		goto V
	}
	gs = m.G5
	if y != gs {
		goto bp
	}
V:
	gt = m.G26
	dN = base.B2i32(y == gt)
bq:
	if dN != 0 {
		goto br
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dO {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dO + 1
bs:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[109])))
	S = m.Env.PyObject_VectorcallMethod(m, gv, b+96, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	Fn7137(m, aO)
	a = m.M
	aP = 220
	if S != 0 {
		goto bt
	}
	r = l1
	s = 0
	t = aP
	u = bD
	goto c
t:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	d7 = 0
	gD = Fn7272(m)
	a = m.M
	if gD != 0 {
		n = d7
		o = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	gE = m.G1
	gF = m.G34
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, gE+56102, b+32)
	a = m.M
	d = l1
	e = d7
	f = aK
	g = 0
	goto a
bm:
	aK = 218
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j == 0 {
		bN = aK
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	aq = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	gk = m.G1
	if aq != 0 {
		goto bu
	}
	bG = dH
	bH = gk + 29282
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dB + 1
	bA = dA
	bB = bz
	bC = dC
	goto T
bv:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dx {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx + 1
bw:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
bx:
	by = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= dz {
		bA = ap
		bB = by
		bC = ao
		goto T
	}
	dA = ap
	dB = dz
	bz = by
	dC = ao
	goto S
R:
	if an < 4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+107363, b)
	a = m.M
	dt = 0
	d = l1
	e = dt
	f = 218
	g = dt
	goto a
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ds == 3 {
		goto bv
	}
	an = ds
	goto R
by:
	bx = 0
	du = 218
	if an < bx {
		n = bx
		o = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	dv = m.G1
	if an == 1 {
		goto bz
	}
	dw = 29282
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + dw
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dv+56102, b+16)
	a = m.M
	d = l1
	e = bx
	f = du
	g = 0
	goto a
bz:
	dw = 107899
	goto bA
bu:
	ar = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	gl = m.G1
	if ar == 0 {
		bG = 1
		bH = gl + 107899
		goto t
	}
	gm = m.G1
	as = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if as == 0 {
		bG = 2
		bH = gm + 29282
		goto t
	}
	gn = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gp = Fn7271(m, gn, 3)
	a = m.M
	if gp < 0 {
		d = l1
		e = j
		f = aK
		g = as
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = ar
	aM = as
	aN = aq
	goto s
bp:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bq
	}
	d = l1
	e = dL
	f = 219
	g = 0
	goto a
br:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[117])))
	z = Fn7149(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dR = 221
	if z == 0 {
		bN = dR
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gz = m.G32
	if gy == gz {
		goto bB
	}
	dW = -2147483648
	at = z
	aR = 0
	dX = cW
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	gA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	if F == 0 {
		d4 = aR
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dY + 1
bE:
	bF = m.Env.PyObject_Vectorcall(m, at, dX, dW, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	Fn7137(m, aR)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto Y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bF != 0 {
		aA = bF
		goto f
	}
	d4 = d1
bD:
	d = l1
	e = 0
	f = dR
	g = d4
	goto a
bt:
	T = 0
	Fn7187(m, S, T, T, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		Z = aP
		O = T
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		Z = aP
		O = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	Z = aP
	O = T
	goto d
bB:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
bF:
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	dW = 1
	at = aQ
	aR = bE
	dX = b + 96
	goto bC
a5:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		G = V
		au = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ea + 1
	G = V
	au = W
	goto q
a6:
	gN = m.Env.PyObject_GetAttr(m, H, ec)
	a = m.M
	B = gN
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	gO = m.G34
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn7188(m, G, gP)
	a = m.M
	if gQ != 0 {
		goto ac
	}
	gR = m.G50
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn7188(m, G, gS)
	a = m.M
	if gT != 0 {
		goto ac
	}
	gU = Fn7188(m, G, B)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		goto ad
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eh
	if eh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	Fn7183(m, l1, G, U, au)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if gU == 0 {
		ax = l1
		aU = aS
		aV = 215
		goto r
	}
bH:
	ek = m.G1
	Fn7155(m, ek+95277, 215, ek+2472)
	a = m.M
	Fn7274(m, l1, b+132, b+136, b+140)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	el = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < el {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = el + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = em + 1
bJ:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[109])))
	av = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483647), bL)
	a = m.M
	Fn7137(m, aT)
	a = m.M
	if av == bL {
		goto u
	}
	en = 0
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7187(m, av, en, en, gX)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eq
	Fn7137(m, eq)
	a = m.M
	Fn7279(m, aw, b+116, b+112, b+108)
	a = m.M
	Fn7274(m, aw, b+128, b+124, b+120)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto ae
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = es
	if es != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	gY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn7280(m, aw, gY, gZ, g0)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7183(m, aw, g1, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	ax = aw
	aU = I
	aV = 217
	goto r
ac:
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto af
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	Fn7183(m, l1, G, U, au)
	a = m.M
	goto bH
aV:
	Y = 0
	Fn7187(m, X, Y, Y, Y)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		Z = aY
		O = Y
		goto d
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		Z = aY
		O = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Z = aY
	O = Y
	goto d
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, fo, b, c, fp, fq, bC, fr, fs, ft, fu, aP, J, fv, bD, aQ int32
	var bE, aR, bF, fw, K, t, u, fx, D, bG, fy, fz, fA, E, bH, bI int32
	var bJ, bK, fB, fC, bL, bM, aS, bN, ak, bO, fD, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, fE, fF, fG, V, aT, fH, al, L, F, fI int32
	var b0, fJ, fK, fL, fM, fN, aU, b1, aV, b2, fO, b3, aW, b4, fP, fQ int32
	var aX, b5, b6, am, b7, b8, b9, an, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, fR, fS, e, f, g, d, N, ao, ck, s, fT, fU, cl, fV int32
	var aY, cm, aZ, cn, a0, co, ap, a1, cp, fW, fX, fY, cq, cr, cs, ct int32
	var cu, cv, cw, cx, h, y, cy, fZ, f0, cz, cA, a2, cB, f1, a3, a4 int32
	var cC, f2, cD, a5, cE, cF, aa, f3, f4, f5, f6, a6, cG, cH, cI, f7 int32
	var f8, f9, aq, cJ, a7, cK, a8, cL, a9, cM, cN, ar, p, cO, cP, cQ int32
	var ga, gb, as, O, cR, gc, cS, gd, ge, gf, cT, cU, at, au, cV, cW int32
	var av, gg, cX, cY, aw, gh, cZ, c0, c1, c2, ab, c3, gi, gj, gk, c4 int32
	var gl, c5, gm, gn, z, gp, gq, ax, ay, c6, c7, c8, c9, W, ac, da int32
	var db, gr, v, dc, dd, de, df, ba, dg, gs, gt, gu, gv, dh, di, dj int32
	var dk, dl, dm, gw, dn, gx, gy, bb, P, gz, do, bc, dp, bd, dq, gA int32
	var Q, w, x, R, dr, ds, gB, gC, q, dt, du, dv, gD, gE, gF, gG int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, gH, A, dH, gI, gJ int32
	var gK, dI, az, dJ, dK, dL, dM, dN, dO, dP, gL, S, G, gM, dQ, gN int32
	var gO, gP, gQ, gR, be, dR, dS, bf, gS, dT, bg, dU, gT, gU, bh, dV int32
	var bi, dW, dX, bj, dY, dZ, d0, aA, d1, d2, d3, aB, d4, d5, d6, d7 int32
	var d8, d9, ea, gV, eb, ec, gW, gX, gY, aC, gZ, ed, g0, ee, g1, g2 int32
	var T, ef, g3, g4, g5, bk, eg, eh, ei, ej, aD, bl, ek, el, em, g6 int32
	var aE, en, g7, g8, g9, eo, ha, hb, B, hc, hd, aF, aG, ep, eq, er int32
	var es, X, ad, et, eu, he, hf, hg, U, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, aH, eE, eF, eG, eH, aI, eI, eJ, bm, eK, eL, bn, eM, hh int32
	var eN, aJ, eO, eP, eQ, eR, eS, eT, hi, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, eU, bx, by, eV, eW, eX, hj, hk, hl, hm, hn, eY, eZ, ae int32
	var af, e0, ag, ah, e1, i, j, k, r, l, n, o, e2, aK, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, Y, H, C, ai, I, aL, fb, fc, fd, fe int32
	var aM, ff, fg, aN, fh, fi, fj, fk, ho, fl, aj, aO, bz, hp, bA, bB int32
	var fm, fn int64
	_, _, _, _, _, _, _, _ = fG, f6, f9, gk, gK, gY, g9, hn
	Z = 0
	fo = m.G0
	b = fo - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fp {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
		bA = b
		bB = Z
	}
T:
	m.G0 = bA + 160
	return bB
U:
	hp = *(*int32)(unsafe.Add(a, uint32(bz)+156))
	bA = bz
	bB = hp
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = -1
	Fn9308(m, aj)
	a = m.M
	bz = aO
	goto U
d:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+152))
	if aL == 0 {
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fb {
		goto m
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fc
	if fc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if aM == 0 {
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if aN == 0 {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fh {
		goto p
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fi
	if fi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ho == 0 {
		aj = Y
		aO = C
		goto g
	}
	fl = m.G1
	Fn9465(m)
	a = m.M
	Fn9297(m, fl+75338, ai, fl+3054)
	a = m.M
	aj = Y
	aO = C
	goto g
a:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = r
	if aK == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e9 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fa
	if fa != 0 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = l0
	H = i
	C = b
	ai = j
	I = k
	goto d
e:
	e1 = 0
	i = ag
	j = ah
	k = e1
	r = K
	l = t
	n = u
	o = e1
	goto a
V:
	e0 = 0
	i = e0
	j = 449
	k = e0
	r = e
	l = f
	n = g
	o = d
	goto a
f:
	i = ae
	j = af
	k = 0
	r = e
	l = f
	n = g
	o = d
	goto a
W:
	eZ = 0
	i = eZ
	j = eY
	k = eZ
	r = e
	l = f
	n = g
	o = d
	goto a
u:
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	eX = 0
	hj = Fn9464(m)
	a = m.M
	if hj != 0 {
		i = eX
		j = ar
		k = O
		r = e
		l = f
		n = g
		o = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	hk = m.G1
	hl = m.G34
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+56102, b+112)
	a = m.M
	i = eX
	j = ar
	k = O
	r = e
	l = f
	n = g
	o = d
	goto a
Y:
	eU = 0
	i = eU
	j = 457
	k = eU
	r = e
	l = f
	n = g
	o = d
	goto a
v:
	i = bs
	j = 458
	k = 0
	r = bt
	l = bu
	n = bv
	o = bw
	goto a
w:
	bs = 0
	bt = bo
	bu = bp
	bv = bq
	bw = br
	goto v
b:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		aj = l0
		aO = b
		goto g
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = eT + 1
	aj = l0
	aO = b
	goto g
Z:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	goto b
h:
	ck = b + 136
	s = ao
c:
	if N != 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fT != fU {
		goto aL
	}
	if cl <= s {
		goto i
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(fV+s<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cm < 1073741824 {
		a0 = aY
		co = cm
		goto aa
	}
	ap = aY
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	h = ap
	y = s + 1
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fZ = m.G13
	if cy == fZ {
		goto aN
	}
	f0 = m.G11
	if cy != f0 {
		goto aO
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cz != 3 {
		aa = cz
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		a3 = cA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cB + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = f1
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cC {
		cD = a3
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cD = f2
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cE + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	a9 = a2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	at = a9
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	if au == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gg
	if av == 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gh
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	if aw == cZ {
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c1
	if c1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ab != 0 {
		goto aS
	}
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3 + 58510
	gi = m.G17
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, c3+68239, b+16)
	a = m.M
	c4 = 0
	i = c4
	j = 450
	k = c4
	r = e
	l = f
	n = g
	o = d
	goto a
af:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = cg
	f = ch
	g = ci
	d = cj
	N = fR
	ao = fS
	goto h
ag:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fH = m.G71
	al = 445
	if aT == V {
		ag = V
		ah = al
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	F = *(*int32)(unsafe.Add(a, uint32(fH)))
	if L != F {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	am = aT
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b8
	if b8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = K
	if an == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if u == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf == 0 {
		eR = u
		goto Z
	}
	goto b
aV:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ + 59937
	fE = m.G17
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, bZ+68239, b)
	a = m.M
	goto ag
aJ:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fn
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fn
	if l2 != 0 {
		cg = bU
		ch = bV
		ci = bX
		cj = bW
		goto af
	}
	bY = 0
	i = bY
	j = 460
	k = bY
	r = bU
	l = bV
	n = bX
	o = bW
	goto a
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fm
	bS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fm
	if l2 == 0 {
		bo = bQ
		bp = bR
		bq = bT
		br = bS
		goto w
	}
	cg = bQ
	ch = bR
	ci = bT
	cj = bS
	goto af
aH:
	fq = m.G5
	if l2 == fq {
		goto aW
	}
	bC = 0
	if l2 == bC {
		goto aX
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+38944)
	a = m.M
aX:
	Y = l0
	H = 0
	C = b
	ai = 443
	I = bC
	goto d
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aP = fu
aY:
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	if J == 0 {
		goto aZ
	}
	fv = m.G5
	if J != fv {
		goto a0
	}
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bD != 0 {
		aP = bD
		goto aY
	}
	aQ = 0
	K = aQ
	t = aQ
	u = aQ
a1:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	if D == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
a2:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	E = m.Env.PyObject_VectorcallMethod(m, fA, b+132, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto ah
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	if E == bJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fB = m.G11
	if bK == fB {
		goto a3
	}
	fC = m.G13
	if bK != fC {
		goto a4
	}
a3:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL <= 1073741823 {
		goto a5
	}
	e = K
	f = t
	g = u
	d = E
	N = 0
	ao = 0
	goto h
a0:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bF + 1
a7:
	fw = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	t = aR
	u = fw
	goto a1
a4:
	aS = 0
	bN = 449
	ak = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if ak == aS {
		ag = aS
		ah = bN
		goto e
	}
	bO = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	if bP == bO {
		i = aS
		j = bN
		k = bO
		r = K
		l = t
		n = u
		o = ak
		goto a
	}
	e = K
	f = t
	g = u
	d = ak
	N = bP
	ao = -1
	goto h
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
	bM = 0
	e = K
	f = t
	g = u
	d = E
	N = bM
	ao = bM
	goto h
aT:
	fI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if b0&67108864 == 0 {
		goto a8
	}
	fJ = Fn9457(m, L, F)
	a = m.M
	aX = fJ
ai:
	if aX == 0 {
		ag = V
		ah = al
		goto e
	}
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = b6
	if b5 == b6 {
		goto B
	}
	am = b5
	goto aU
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < fL {
		goto j
	}
	if -1 < b0 {
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fM&1073741824 == 0 {
		goto j
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if fN&64 == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if aU == 0 {
		goto a9
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b1 < 1 {
		ag = V
		ah = al
		goto e
	}
	aV = aU + 16
	b2 = b1
ba:
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fO == F {
		goto aj
	}
	b3 = b2 + -1
	if b3 == 0 {
		ag = V
		ah = al
		goto e
	}
	aV = aV + 4
	b2 = b3
	goto ba
j:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, L, F)
	a = m.M
	aX = fQ
	goto ai
a9:
	aW = L
bb:
	if aW == 0 {
		goto bc
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b4 != F {
		aW = b4
		goto bb
	}
	goto aj
bc:
	fP = m.G23
	aX = base.B2i32(F == fP)
	goto ai
k:
	Fn9456(m, l1, w, Q, x)
	a = m.M
	eQ = 0
	i = eQ
	j = 453
	k = eQ
	r = e
	l = f
	n = g
	o = d
	goto a
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eM {
		eN = bn
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eM + 1
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eN = hh
be:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bA = b
	bB = eN
	goto T
i:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ak
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if f == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if g == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto b
	}
	eR = g
	goto Z
aK:
	a1 = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	if a1 != 0 {
		h = a1
		y = s
		goto aM
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto i
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn9321(m, cp, fX)
	a = m.M
	if fY == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	ap = a0
	goto ab
aL:
	if cl <= s {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16+s<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cn {
		ap = aZ
		goto ab
	}
	a0 = aZ
	co = cn
	goto aa
aO:
	ar = 449
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		eY = ar
		goto W
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cQ
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	O = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if O != 0 {
		goto bf
	}
	bx = ga + 29282
	by = cQ
	goto u
bg:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	cK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cK + 1
bi:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cL {
		a9 = aq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL + 1
	a9 = aq
	goto ad
ac:
	if aa < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	f3 = m.G1
	f4 = m.G34
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+107363, b+80)
	a = m.M
	goto V
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF == 3 {
		goto bg
	}
	aa = cF
	goto ac
bj:
	a6 = 0
	cG = 449
	if aa < a6 {
		ae = a6
		af = cG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	cH = m.G1
	if aa == 1 {
		goto bk
	}
	cI = 29282
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH + cI
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, cH+56102, b+96)
	a = m.M
	ae = a6
	af = cG
	goto f
bk:
	cI = 107899
	goto bl
bf:
	cR = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	gc = m.G1
	if cR == 0 {
		bx = gc + 107899
		by = 1
		goto u
	}
	cS = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cS
	gd = m.G1
	if cS == 0 {
		bx = gd + 29282
		by = 2
		goto u
	}
	ge = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gf = Fn9461(m, ge, 3)
	a = m.M
	if gf < 0 {
		i = p
		j = ar
		k = O
		r = e
		l = f
		n = g
		o = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		at = O
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		at = O
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	at = O
	goto x
aS:
	gl = m.G5
	if ab == gl {
		dn = c2
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		z = ab
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	z = gn
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gq = m.G32
	if gp == gq {
		goto bo
	}
	W = 0
	ac = z
	da = ck
	db = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	gr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gr
	v = Fn9290(m, ac, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if W == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < de {
		goto am
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = df
	if df != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	dg = 450
	if v == ba {
		ae = ba
		af = dg
		goto f
	}
	gs = m.G26
	if v == gs {
		goto an
	}
	gt = m.G14
	if v == gt {
		goto an
	}
	gu = m.G5
	if v != gu {
		goto bq
	}
an:
	gv = m.G26
	dj = base.B2i32(v == gv)
br:
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	if dj == dm {
		s = y
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = gw
bm:
	gx = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if gx == 0 {
		goto bd
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = gy
bs:
	P = *(*int32)(unsafe.Add(a, uint32(bb)))
	if P == 0 {
		goto bt
	}
	gz = m.G5
	if P != gz {
		goto bu
	}
bt:
	do = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if do != 0 {
		bb = do
		goto bs
	}
	bc = 0
	Q = bc
	w = bc
	x = bc
bv:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dr + 1
bw:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ds
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	q = m.Env.PyObject_VectorcallMethod(m, gC, b+132, int32(-2147483647), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	if q == dv {
		goto aq
	}
	gD = m.G26
	if q == gD {
		goto ar
	}
	gE = m.G14
	if q == gE {
		goto ar
	}
	gF = m.G5
	if q != gF {
		goto bx
	}
ar:
	gG = m.G26
	dx = base.B2i32(q == gG)
by:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	if dx == dA {
		goto at
	}
	if w == 0 {
		goto I
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if Q == 0 {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	if A != 0 {
		goto bz
	}
	dH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH + 59937
	gI = m.G17
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, dH+68239, b+32)
	a = m.M
	goto Y
bo:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6 + 1
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto au
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	W = ax
	ac = ay
	da = b + 132
	db = 2
	goto bp
bq:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if di < dh {
		ae = dh
		af = dg
		goto f
	}
	dj = di
	goto br
bu:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dp + 1
bC:
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq + 1
bD:
	gA = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	w = bd
	x = gA
	goto bv
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		aC = A
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ea + 1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(gV)+20))
	if eb != 0 {
		aC = eb
		goto av
	}
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec + 59937
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ec+68239, b+48)
	a = m.M
	goto Y
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = Q
	if aB == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	if w == 0 {
		goto M
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto M
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if x == 0 {
		s = y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		s = y
		goto c
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		s = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = y
	goto c
aq:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == dI {
		goto N
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dL
	if q == dL {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dM {
		goto O
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dN
	if dN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gL = m.G71
	if dP == dO {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gL)))
	if S == G {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if dQ&67108864 == 0 {
		goto bE
	}
	gN = Fn9457(m, S, G)
	a = m.M
	bh = gN
aw:
	if bh == 0 {
		goto k
	}
P:
	dV = m.G1
	Fn9297(m, dV+75302, 453, dV+3054)
	a = m.M
	Fn9471(m, l1, b+152, b+148, b+144)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ay:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == d0 {
		goto Q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto at
bx:
	dw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dw < 0 {
		goto aq
	}
	dx = dw
	goto by
bE:
	gO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if -1 < gP {
		goto l
	}
	if -1 < dQ {
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if gQ&1073741824 == 0 {
		goto l
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gR&64 == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if be == 0 {
		goto bF
	}
	dR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if dR < 1 {
		goto k
	}
	dS = dR
	bf = be + 16
bG:
	gS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gS == G {
		goto P
	}
	dT = dS + -1
	if dT == 0 {
		goto k
	}
	dS = dT
	bf = bf + 4
	goto bG
l:
	gU = m.Env.PyErr_GivenExceptionMatches(m, S, G)
	a = m.M
	bh = gU
	goto aw
bF:
	bg = S
bH:
	if bg == 0 {
		goto bI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if dU != G {
		bg = dU
		goto bH
	}
	goto P
bI:
	gT = m.G23
	bh = base.B2i32(G == gT)
	goto aw
av:
	gZ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[121])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if ee == 0 {
		goto bJ
	}
	g1 = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, aC, ed)
	a = m.M
	T = g1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	ef = 457
	if T == 0 {
		eY = ef
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	bk = m.Env.PyObject_VectorcallMethod(m, g5, b+132, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	if bk == aD {
		ae = aD
		af = ef
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	ek = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aB:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = em
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g6)+16))
	if aE != 0 {
		goto bL
	}
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en + 7323
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, en+68239, b+64)
	a = m.M
	bs = aD
	bt = e
	bu = f
	bv = g
	bw = d
	goto v
bJ:
	g2 = m.Env.PyObject_GetAttr(m, aC, ed)
	a = m.M
	T = g2
	goto bK
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		B = aE
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	B = hb
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	hc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hd = m.G32
	if hc == hd {
		goto bN
	}
	X = 0
	ad = B
	et = -2147483647
	eu = ck
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	he = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hf
	hg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[123])))
	if U == 0 {
		bo = e
		bp = f
		bq = g
		br = d
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ev {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ev + 1
bP:
	ew = m.Env.PyObject_Vectorcall(m, ad, eu, et, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ew
	if X == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eB {
		goto aD
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eC
	if eC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	if ew == eD {
		bo = e
		bp = f
		bq = g
		br = d
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eE = Fn9463(m, l0, aH, b+156)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aE:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eH
	if eE == 1 {
		goto bQ
	}
	if eE == 0 {
		goto bR
	}
	bs = eH
	bt = e
	bu = f
	bv = g
	bw = d
	goto v
bN:
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep + 1
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eq {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eq + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	X = aF
	ad = aG
	et = 2
	eu = b + 132
	goto bO
bR:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = y
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bz = b
	goto U
}
func Fn10273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, aU, d1, ar, as, aV, at, aW, au, d2, d3, aX, d4, aY, d5 int32
	var aZ, av, d6, ad, d7, d8, d9, ae, a0, a1, af, a2, aw, ax, a3, ea int32
	var a4, eb, a5, d, c, a6, a7, ec, a8, ed, a9, ee, E, ef, ba, bb int32
	var bc, eg, eh, ei, ag, bd, be, bf, ej, x, bg, bh, ek, el, ay, bi int32
	var em, en, eo, bj, ep, bk, eq, er, n, bl, es, O, et, eu, az, ev int32
	var ew, ex, bm, u, ey, ez, eA, eB, eC, aA, bn, bo, eD, P, bp, bq int32
	var br, aB, eE, eF, Q, bs, bt, bu, bv, eG, aC, bw, eH, eI, eJ, bx int32
	var eK, by, eL, eM, r, eN, eO, eP, eQ, bz, bA, bB, bC, bD, bE, bF int32
	var eR, eS, bG, aD, bH, bI, eT, bJ, eU, eV, bK, eW, bL, eX, bM, eY int32
	var eZ, y, bN, bO, bP, e0, e1, bQ, e2, bR, e3, e4, v, aE, bS, bT int32
	var bU, e5, bV, e6, bW, e7, e8, ah, bX, bY, f, e9, bZ, fa, b0, fb int32
	var fc, o, b1, fd, fe, e, b2, aF, b3, b4, b5, b6, ff, fg, fh, fi int32
	var b7, fj, b8, fk, b9, fl, fm, z, ca, cb, fn, fo, cc, fp, cd, fq int32
	var fr, p, ce, cf, cg, fs, ft, aG, ch, aH, ci, cj, ck, F, fu, aI int32
	var A, fv, cl, aJ, cm, aK, cn, fw, G, H, I, co, fx, cp, fy, cq int32
	var fz, fA, J, fB, fC, aL, cr, cs, ct, cu, aM, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fD, cF, fE, cG, R, aN, cH, K, cI, L, cJ int32
	var S, ai, fF, fG, T, fH, cK, cL, aO, cM, cN, cO, fI, fJ, aj, cP int32
	var cQ, cR, cS, fK, fL, fM, fN, aP, ak, aQ, fO, cT, B, cU, cV, fP int32
	var fQ, U, cW, cX, cY, cZ, c0, c1, c2, fR, fS, fT, fU, c3, c4, c5 int32
	var c6, fV, fW, V, c7, c8, c9, da, db, fX, dc, fY, dd, fZ, f0, C int32
	var de, df, f1, f2, dg, f3, dh, f4, f5, w, di, N, aR, D, dj, dk int32
	var dl, dm, dn, f6, do, f7, dp, f8, f9, dq, dr, ds, ga, dt, gb, du int32
	var gc, gd, s, dv, ge, gf, gg, gh, dw, dx, dy, dz, dA, dB, gi, gj int32
	var W, dC, dD, dE, dF, dG, dH, dI, X, dJ, dK, g, h, i, dL, Y int32
	var Z, aa, ab, dM, dN, k, j, l, al, dO, dP, am, dQ, dR, dS, gk int32
	var aS, an, ao, aT, dT, q, t, dU, dV, ap, dW, dX, aq, dY, dZ, ac int32
	var gl int64
	_, _, _ = d9, ef, ei
	d0 = m.G0
	b = d0 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	gl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	if l3 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto j
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 79963
	ef = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ba = E + 7868
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto ay
	}
	bb = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aA
	}
	bc = E + 29282
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, E+107279, b)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	bf = m.G1
	Fn10121(m, bf+79865, 487, bf+1036)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto aC
	}
	k = d
	j = 0
	l = 489
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	dS = m.G1
	Fn10121(m, dS+79865, l, dS+1036)
	a = m.M
	if j != 0 {
		goto aD
	}
	q = 0
	t = k
c:
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ac = q
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		ac = q
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		ac = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = q
	goto f
aE:
	ej = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = ej
	goto B
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aF:
	ec = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[126])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a9 == 0 {
		goto aE
	}
	ee = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = ee
	goto B
y:
	switch l2 + -1 {
	case 0:
		aw = 0
		goto D
	case 1:
		goto aG
	default:
		goto av
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
z:
	au = 0
	d2 = m.G1
	d3 = Fn10222(m, l3, l1+l2<<2, b+56, au, b+72, l2, ar, d2+79963, au)
	a = m.M
	if d3 < au {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX != 0 {
		av = aX
		goto aH
	}
	d4 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aY {
		goto aI
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aY + 1
aI:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	av = aZ
aH:
	if l2 != 0 {
		d = av
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d6 != 0 {
		d = av
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 107899
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ad+107279, b+32)
	a = m.M
	goto j
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	goto z
au:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if aw != 0 {
		d = aw
		goto g
	}
	ea = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < a4 {
		goto aM
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = a4 + 1
aM:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	d = a5
	goto g
aG:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	aw = af
	goto D
aw:
	ba = E + 8549
	goto ax
ay:
	bb = 1
	goto az
aA:
	bc = E + 107899
	goto aB
o:
	if 1073741823 < an {
		goto E
	}
	dT = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	q = aS
	t = aT
	goto c
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ek = m.G5
	if x != ek {
		goto aO
	}
	el = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[127])))
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bi {
		q = ay
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[127])))
	q = en
	t = d
	goto c
aO:
	eo = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[128])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bk == 0 {
		goto aP
	}
	eq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	n = eq
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bl = 0
	if n != 0 {
		goto aR
	}
	k = d
	j = bl
	l = 492
	goto b
aP:
	er = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	n = er
	goto aQ
aR:
	es = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[129])))
	et = m.G5
	if O != et {
		goto aS
	}
	eu = m.G5
	if n != eu {
		goto h
	}
	P = 1
i:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if P == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aU:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483647), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if Q != 0 {
		goto aV
	}
	g = d
	h = aB
	i = 493
a:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dL == 0 {
		k = g
		j = h
		l = i
		goto b
	}
	Y = dL
	Z = g
	aa = h
	ab = i
I:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		k = Z
		j = aa
		l = ab
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dN
	if dN != 0 {
		k = Z
		j = aa
		l = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	k = Z
	j = aa
	l = ab
	goto b
J:
	g = f
	h = 0
	i = 503
	goto a
K:
	g = f
	h = e
	i = 504
	goto a
L:
	if c2 != 0 {
		goto M
	}
	fR = m.G26
	if f == fR {
		goto N
	}
	fS = m.G14
	if f == fS {
		goto N
	}
	fT = m.G5
	if f != fT {
		goto aW
	}
N:
	fU = m.G26
	c4 = base.B2i32(f == fU)
aX:
	if c4 == 0 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
aY:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, fW, b+56, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto O
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if V != 0 {
		goto aZ
	}
	k = f
	j = e
	l = 507
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
a0:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fQ, b+56, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if U != 0 {
		goto a1
	}
	g = d
	h = B
	i = 524
	goto a
R:
	if 0 <= cT {
		B = aL
		goto P
	}
	g = d
	h = aL
	i = 523
	goto a
a2:
	fO = m.Env.PyObject_SetAttr(m, c, cE, cD)
	a = m.M
	cT = fO
	goto R
p:
	g = d
	h = 0
	i = aQ
	goto a
a3:
	eD = m.Env.PyUnicode_Equal(m, n, O)
	a = m.M
	P = base.B2i32(eD != 0)
	goto i
h:
	bm = 492
	u = m.Env.PyObject_RichCompare(m, n, O, int32(2))
	a = m.M
	if u == 0 {
		aQ = bm
		goto p
	}
	ey = m.G26
	if u == ey {
		goto S
	}
	ez = m.G14
	if u == ez {
		goto S
	}
	eA = m.G5
	if u != eA {
		goto a4
	}
S:
	eB = m.G26
	aA = base.B2i32(u == eB)
a5:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto T
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if 0 <= aA {
		P = aA
		goto i
	}
	aQ = bm
	goto p
aS:
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = m.G25
	if az == ev {
		goto h
	}
	ew = m.G27
	if az != ew {
		goto a6
	}
	if n != O {
		goto h
	}
	P = 1
	goto i
a6:
	ex = m.G33
	if az != ex {
		goto h
	}
	if n != O {
		goto a3
	}
	P = 1
	goto i
a4:
	eC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = eC
	goto a5
aT:
	eJ = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[131])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if by == 0 {
		goto a7
	}
	eL = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = eL
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r != 0 {
		goto a9
	}
	k = d
	j = bl
	l = 496
	goto b
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[127])))
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		q = aC
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[127])))
	q = eI
	t = d
	goto c
a7:
	eM = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = eM
	goto a8
a9:
	eN = m.G26
	if r == eN {
		goto V
	}
	eO = m.G14
	if r == eO {
		goto V
	}
	eP = m.G5
	if r != eP {
		goto ba
	}
V:
	eQ = m.G26
	bB = base.B2i32(r == eQ)
bb:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bB == bE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bG = 0
	aD = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aD != 0 {
		goto be
	}
	g = d
	h = bG
	i = 497
	goto a
ba:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bz <= bA {
		bB = bA
		goto bb
	}
	g = d
	h = bz
	i = 496
	goto a
bc:
	eT = m.G5
	if d == eT {
		goto Y
	}
	bJ = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[133])))
	bK = Fn10274(m, d, eV)
	a = m.M
	if bJ <= bK {
		goto bf
	}
	g = d
	h = bJ
	i = 499
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	q = aD
	t = d
	goto c
Y:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[134])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto bg
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	z = fl
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bi
	}
	g = d
	h = 0
	i = 515
	goto a
bf:
	if bK == 0 {
		goto Y
	}
	eW = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[134])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bM == 0 {
		goto bj
	}
	eY = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	y = eY
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	bN = 500
	if y != 0 {
		goto bl
	}
	k = d
	j = 0
	l = bN
	goto b
bj:
	eZ = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	y = eZ
	goto bk
bl:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto Z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e0 = m.G5
	if y != e0 {
		goto bm
	}
	f = d
aa:
	e9 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[126])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b0 == 0 {
		goto bn
	}
	fb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = fb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b1 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	e = m.Env.PyObject_VectorcallMethod(m, fe, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b2 < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
q:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if e == b6 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ff = m.G26
	if e == ff {
		goto ab
	}
	fg = m.G14
	if e == fg {
		goto ab
	}
	fh = m.G5
	if e != fh {
		goto br
	}
ab:
	fi = m.G26
	c2 = base.B2i32(e == fi)
	goto L
bm:
	e1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[134])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bR == 0 {
		goto bs
	}
	e3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	v = e3
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	aE = 0
	if v == aE {
		k = d
		j = aE
		l = bN
		goto b
	}
	bS = Fn10275(m, d, v)
	a = m.M
	if 0 <= bS {
		goto bu
	}
	Y = v
	Z = d
	aa = aE
	ab = 500
	goto I
bs:
	e4 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	v = e4
	goto bt
bu:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto ac
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bS == 0 {
		f = d
		goto aa
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[134])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if bW == 0 {
		goto bv
	}
	e7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	ah = e7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto bx
	}
	k = d
	j = 0
	l = 502
	goto b
bv:
	e8 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	ah = e8
	goto bw
bx:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = ah
	goto aa
bn:
	fc = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = fc
	goto bo
bq:
	aF = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = aF
bz:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
by:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3
	goto bz
br:
	b7 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= b7 {
		c2 = b7
		goto L
	}
	goto K
bg:
	fm = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	z = fm
	goto bh
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto ae
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fn = m.G5
	if z != fn {
		goto bA
	}
	fo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[126])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cd == 0 {
		goto bB
	}
	fq = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	p = fq
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	ce = 516
	if p != 0 {
		goto bD
	}
	k = d
	j = 0
	l = ce
	goto b
bA:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aI = fu
bE:
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	if A == 0 {
		goto bF
	}
	fv = m.G5
	if A != fv {
		goto bG
	}
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cl != 0 {
		aI = cl
		goto bE
	}
	aJ = 0
	G = aJ
	H = aJ
	I = aJ
bH:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bI:
	fx = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[134])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cq == 0 {
		goto bJ
	}
	fz = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	J = fz
bK:
	if J == 0 {
		cG = c
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, fC, b+56, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ah
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	if aL == aM {
		cG = aM
		goto af
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	if H == cv {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[133])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[134])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fD)+76))
	if cF == 0 {
		goto a2
	}
	fE = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, cD)
	a = m.M
	cT = fE
	goto R
bB:
	fr = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	p = fr
	goto bC
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, ft, b+56, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch < 1073741824 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if aG != 0 {
		B = aG
		goto P
	}
	k = d
	j = 0
	l = ce
	goto b
bM:
	aH = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cj = aH
bO:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci
	goto bO
bG:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cm + 1
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cn {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cn + 1
bQ:
	fw = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	G = A
	H = aK
	I = fw
	goto bH
bJ:
	fA = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	J = fA
	goto bK
af:
	Fn10088(m, cG)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto bR
	}
	cH = 0
	S = cH
	ai = cH
v:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[137])))
	T = Fn10102(m, fG)
	a = m.M
	if T != 0 {
		goto bS
	}
	ak = 520
w:
	Fn10120(m, F, H, G, I)
	a = m.M
	aQ = ak
	goto p
bR:
	K = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cI + 1
bT:
	L = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == 0 {
		S = K
		ai = 0
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		S = K
		ai = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ + 1
	S = K
	ai = L
	goto v
bS:
	fH = Fn10149(m, S, T)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	Fn10134(m, F, S, R, ai)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	if fH == 0 {
		ak = 519
		goto w
	}
	cM = m.G1
	Fn10121(m, cM+79865, 519, cM+1036)
	a = m.M
	Fn10223(m, F, b+92, b+84, b+88)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bU:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, fJ, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aj == 0 {
		ak = 521
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10134(m, fK, fL, fM, fN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	ak = 522
	goto w
a1:
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(c0 <= 1073741823) {
		q = B
		t = d
		goto c
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	aS = B
	an = c1
	ao = B
	aT = d
	goto o
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ <= 1073741823 {
		goto bV
	}
	q = e
	t = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	goto x
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	X = dH
	goto d
M:
	fX = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[134])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dd == 0 {
		goto bW
	}
	fZ = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	C = fZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		goto bY
	}
	k = f
	j = e
	l = 508
	goto b
aW:
	c3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c3 < 0 {
		goto K
	}
	c4 = c3
	goto aX
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(c9 <= 1073741823) {
		X = b + 92
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	db = b + 92
	if da == 0 {
		dH = db
		dI = V
		goto am
	}
	X = db
	goto d
bW:
	f0 = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	C = f0
	goto bX
bY:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f1 = m.G5
	if C == f1 {
		goto x
	}
	f2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[134])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dh == 0 {
		goto bZ
	}
	f4 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	w = f4
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto b1
	}
	k = f
	j = e
	l = 509
	goto b
bZ:
	f5 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	w = f5
	goto b0
b1:
	di = m.Env.PyObject_Size(m, e)
	a = m.M
	if di == -1 {
		Y = w
		Z = f
		aa = e
		ab = 509
		goto I
	}
	N = m.Env.PyLong_FromSsize_t(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	aR = 509
	if N == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	D = Fn10276(m, w, N, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	if D == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	f6 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[134])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if dp == dn {
		goto b2
	}
	f8 = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, D)
	a = m.M
	dq = f8
b3:
	if 0 <= dq {
		goto b4
	}
	g = f
	h = e
	i = aR
	goto a
b2:
	f9 = m.Env.PyObject_SetAttr(m, c, do, D)
	a = m.M
	dq = f9
	goto b3
b4:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	ga = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[134])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if du == 0 {
		goto b5
	}
	gc = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = gc
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	dv = 510
	if s != 0 {
		goto b7
	}
	g = f
	h = e
	i = dv
	goto a
b5:
	gd = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = gd
	goto b6
b7:
	ge = m.G26
	if s == ge {
		goto ar
	}
	gf = m.G14
	if s == gf {
		goto ar
	}
	gg = m.G5
	if s != gg {
		goto b8
	}
ar:
	gh = m.G26
	dx = base.B2i32(s == gh)
b9:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dx != 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
ca:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, gj, b+56, int32(-2147483647), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if W != 0 {
		goto cb
	}
	g = f
	h = e
	i = 511
	goto a
b8:
	dw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto b9
	}
	g = f
	h = e
	i = dv
	goto a
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(dE <= 1073741823) {
		X = b + 88
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	dG = b + 88
	if dF != 0 {
		X = dG
		goto d
	}
	dH = dG
	dI = W
	goto am
bV:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	aS = e
	an = dK
	ao = e
	aT = f
	goto o
aD:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = 0
	an = gk
	ao = j
	aT = k
	goto o
}
