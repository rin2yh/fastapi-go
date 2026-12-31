//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p70"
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO + 58597
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO + 107070
	fP = m.G16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aO+106450, b+144)
	a = m.M
a:
	fF = m.G1
	Fn780(m, fF+58570, 1324, fF+2244)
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
	Fn780(m, fw+58570, Z, fw+2244)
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
	Fn780(m, fv+58570, bh, fv+2244)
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
	Fn780(m, cp+58570, 1331, cp+2244)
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
	fJ = Fn927(m, l3, l1+l2<<2, b+200, bp, b+196, l2, bn, fI+58597, bp)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aM + 58597
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM + 107070
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aM+106450, b+176)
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
	do = 29262
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn + do
	gy = m.G34
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dn+55352, b+128)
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
	gj = m.Env.PyErr_Format(m, gi, gg+106534, b+96)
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
	cY = 29262
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX + cY
	gk = m.G34
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cX+55352, b+112)
	a = m.M
	bC = by
	bD = cW
	goto C
bH:
	cY = 107070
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
	do = 107070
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
	fj = 29262
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fi + fj
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, fi+55352, b+80)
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
	gO = m.Env.PyErr_Format(m, gN, gL+106534, b+48)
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
	dO = 29262
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + dO
	gP = m.G34
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, dN+55352, b+64)
	a = m.M
	b0 = dM
	b1 = bJ
	goto D
bU:
	dO = 107070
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
	fc = 29262
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	hB = m.G34
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, fb+55352, b+32)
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
	hn = m.Env.PyErr_Format(m, hm, hk+106534, b)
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
	eL = 29262
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	ho = m.G34
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, eK+55352, b+16)
	a = m.M
	bX = bT
	bY = eJ
	goto H
ch:
	eL = 107070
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
	fc = 107070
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
	fj = 107070
	goto bO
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
	hy = *(*int64)(unsafe.Add(a, uint32(fo)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 23479
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 107070
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, aK+106450, b+16)
	a = m.M
c:
	fl = m.G1
	Fn1332(m, fl+23461, 108, fl+2799)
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
	bU = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[8])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	bh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[12])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[13])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[8])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[8])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[8])))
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
	Fn1332(m, fa+23461, ad, fa+2799)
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
	bL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[8])))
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
	fq = Fn1408(m, l3, l1+l2<<2, b+72, bc, b+68, l2, ba, fp+23479, bc)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 23479
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 107070
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aI+106450, b+48)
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
	cH = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ + 21344
	gh = m.G4
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cJ+106710, b)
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
	cL = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[15])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[8])))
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
	df = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[8])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[10])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[13])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[16])))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[17])))
	if dw < 1 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gO != 44 {
		goto ae
	}
	dx = m.G1
	dy = dw + -1
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[17]))) = dy
	I = *(*int32)(unsafe.Add(a, uint32(dx+916468+dy<<2)+980))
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
	aU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	aV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	aW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	gR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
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
	Fn1332(m, dS+34626, aZ, dS+2799)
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
	hi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[11])))
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[12])))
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
	el = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[8])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[8])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[8])))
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
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, eZ, e0, e1, e2, bB, bC int64
	var e3, b, aV, e4, aW, aX, bD, aY, bE, aZ, bF, a0, bG, e5, e6, bH int32
	var e7, bI, e8, bJ, a1, bK, e9, af, bL, a2, bM, fa, bN, fb, bO, a3 int32
	var fc, ag, fd, fe, ff, ah, bP, bQ, E, ai, bR, bS, aj, bT, bU, bV int32
	var ak, bW, a4, a5, a6, a7, bX, fg, bY, fh, bZ, a8, fi, al, b0, a9 int32
	var fj, b1, fk, b2, y, g, s, f, b3, fl, b4, fm, ba, fn, Q, b5 int32
	var F, fo, b6, b7, b8, fp, fq, fr, am, b9, ca, an, cb, cc, ao, cd int32
	var ce, cf, cg, fs, ft, fu, fv, fw, ch, t, fx, ci, fy, cj, fz, fA int32
	var R, fB, ck, cl, cm, fC, cn, fD, co, fE, d, cp, fF, fG, cq, bb int32
	var cr, cs, ct, fH, fI, fJ, fK, fL, fM, fN, fO, S, cu, z, fP, fQ int32
	var c, bc, cv, cw, cx, bd, fR, fS, e, cy, cz, cA, cB, fT, ap, fU int32
	var fV, fW, cC, fX, cD, cE, fY, fZ, f0, f1, cF, cG, f2, cH, cI, f3 int32
	var cJ, f4, cK, f5, cL, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, be int32
	var gg, cM, gh, cN, cO, cP, gi, cQ, cR, gj, gk, cS, gl, cT, cU, gm int32
	var gn, cV, gp, cW, cX, gq, gr, cY, cZ, gs, c0, gt, c1, gu, c2, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, p, bf, T, gF, bg, bh, aq int32
	var c3, u, c4, c5, gG, A, c6, gH, gI, ar, c7, c8, c9, da, db, dc int32
	var gJ, gK, gL, gM, dd, de, df, dg, bi, gN, gO, w, dh, di, gP, bj int32
	var gQ, dj, gR, gS, gT, gU, B, dk, dl, bk, gV, C, dm, gW, gX, as int32
	var dn, do, dp, dq, dr, ds, dt, bl, gY, D, du, gZ, g0, at, dv, dw int32
	var dx, dy, dz, dA, bm, g1, g2, q, dB, dC, g3, g4, g5, g6, dD, dE int32
	var au, av, bn, dF, dG, dH, dI, dJ, dK, bo, g7, g8, n, dL, dM, dN int32
	var g9, ha, dO, dP, dQ, dR, aw, hb, dS, hc, ax, bp, ay, az, dT, l int32
	var aA, U, o, v, hd, he, dU, hf, bq, dV, br, dW, dX, bs, bt, dY int32
	var dZ, hg, hh, hi, d0, d1, aB, x, d2, d3, d4, hj, bu, hk, V, d5 int32
	var d6, hl, hm, hn, d7, r, d8, ho, hp, G, bv, d9, ea, eb, hq, hr int32
	var hs, ht, hu, hv, hw, hx, ec, ed, hy, H, I, hz, hA, bw, bx, ee int32
	var ef, eg, eh, W, J, ei, ej, aC, ek, el, em, en, eo, ep, eq, er int32
	var X, es, et, eu, K, aD, aE, aF, aG, ev, ew, aH, aI, aJ, aK, aL int32
	var ex, ey, ez, eA, eB, Y, L, Z, aa, ab, ac, eC, eD, aM, aN, aO int32
	var aP, aQ, eE, eF, eG, eH, h, i, j, k, eI, N, ad, O, P, eJ int32
	var eK, eL, eM, eN, eO, aR, eP, eQ, aS, eR, eS, aT, eT, eU, aU, eV int32
	var eW, ae int32
	var hB, hC, hD, eX, by, hE, eY, bz, hF, hG float64
	_, _, _, _, _ = ff, fo, fr, ge, gD
	bA = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	aV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e4
	eZ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto r
	}
	if aW == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 65792
	fo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	b6 = F + 7868
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto aM
	}
	b7 = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aO
	}
	b8 = F + 29262
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fp = m.G16
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, F+106450, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	cf = m.G1
	Fn2454(m, cf+65776, 56, cf+1298)
	a = m.M
	ae = 0
g:
	m.G0 = b + 144
	return ae
v:
	if P == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eL {
		goto x
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eM
	if eM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto z
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto A
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		ae = N
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		ae = N
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		ae = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ae = N
	goto g
a:
	eI = m.G1
	Fn2454(m, eI+65776, j, eI+1298)
	a = m.M
	N = 0
	ad = h
	O = i
	P = k
	goto v
T:
	eH = 0
	h = eG
	i = eH
	j = 59
	k = eH
	goto a
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	h = aN
	i = aO
	j = aP
	k = aQ
	goto a
h:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if Y == 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		goto a
	}
	aM = Y
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto U
W:
	Y = 0
	L = ex
	Z = ey
	aa = eB
	ab = ez
	ac = eA
	goto h
B:
	if aH != 0 {
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		goto W
	}
	h = aI
	i = aL
	j = aJ
	k = aK
	goto a
i:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
	aL = 0
	goto B
j:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = m.G27
	fG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[26])))
	if cp != fF {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb&1 == 0 {
		goto aR
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		z = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
	z = g
Y:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[27])))
	c = m.Env.PyNumber_Multiply(m, fQ, z)
	a = m.M
	if c != 0 {
		goto aS
	}
	bc = 0
	Y = bc
	L = z
	Z = d
	aa = bc
	ab = 60
	ac = bc
	goto h
C:
	fx = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[28])))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cj == 0 {
		goto aT
	}
	fz = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	R = fz
aU:
	fB = m.G5
	if R != 0 {
		goto aV
	}
	ck = 0
	K = t
	aD = ck
	aE = fB
	aF = 59
	aG = ck
	goto i
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	fs = m.G20
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.G5
	fv = m.Env.PyErr_GivenExceptionMatches(m, cg, ft)
	a = m.M
	if fv == 0 {
		eG = fu
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	fw = m.G5
	ch = Fn2477(m, ba)
	a = m.M
	if ch == 0 {
		eG = fw
		goto T
	}
	t = ch
	goto C
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
aY:
	fl = m.G5
	if y != fl {
		d = y
		goto j
	}
	b4 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
	ba = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[30])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fm, ba, fn)
	a = m.M
	if Q == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		t = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	t = Q
	goto C
N:
	E = 0
	switch l2 + -1 {
	case 0:
		a4 = E
		a5 = E
		a6 = E
		goto Z
	case 1:
		bU = E
		bV = E
		goto aa
	case 2:
		bS = E
		goto ab
	case 3:
		goto aZ
	default:
		goto aJ
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
O:
	e5 = m.G1
	e6 = Fn2544(m, l3, l1+l2<<2, b+112, b+96, l2, aW, e5+65792)
	a = m.M
	if e6 < 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		a1 = bH
		goto a0
	}
	e7 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < bI {
		goto a1
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bI + 1
a1:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	a1 = bJ
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		a2 = bK
		goto a2
	}
	e9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[31])))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a2 = af
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM != 0 {
		a3 = bM
		goto a4
	}
	fa = m.G14
	bN = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bN {
		goto a5
	}
	fb = m.G14
	*(*int32)(unsafe.Add(a, uint32(fb))) = bN + 1
a5:
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	a3 = bO
a4:
	if l2 != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fc != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 65792
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 107070
	fd = m.G16
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+106450, b+64)
	a = m.M
	goto r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	goto O
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto P
R:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	goto Q
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	goto R
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	if a4 != 0 {
		a8 = a4
		goto bb
	}
	fg = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bY {
		goto bc
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY + 1
bc:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	a8 = bZ
bb:
	if a5 != 0 {
		a9 = a5
		goto bd
	}
	fi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[31])))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	a9 = al
bd:
	if a6 != 0 {
		y = a8
		g = a9
		s = a6
		goto k
	}
	fj = m.G14
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < b1 {
		goto bf
	}
	fk = m.G14
	*(*int32)(unsafe.Add(a, uint32(fk))) = b1 + 1
bf:
	b2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	y = a8
	g = a9
	s = b2
	goto k
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	a4 = ak
	a5 = bU
	a6 = bV
	goto Z
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	bU = aj
	bV = bS
	goto aa
aZ:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bS = ai
	goto ab
aK:
	b6 = F + 8549
	goto aL
aM:
	b7 = 1
	goto aN
aO:
	b8 = F + 107070
	goto aP
aT:
	fA = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	R = fA
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	fC = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cn {
		d = R
		goto j
	}
	fD = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = co
	if co != 0 {
		d = R
		goto j
	}
	fE = m.G5
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	d = R
	goto j
l:
	if S != 0 {
		z = S
		goto Y
	}
	cu = 0
	h = d
	i = cu
	j = 60
	k = cu
	goto a
aQ:
	fM = m.G25
	if cp != fM {
		goto bj
	}
	hB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fN = m.Env.PyFloat_FromDouble(m, base.F64_mul(hB, float64(4)))
	a = m.M
	S = fN
	goto l
aR:
	if bb&-8 != 8 {
		goto bk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb&2 != 0 {
		goto bl
	}
	ct = cs
bm:
	fH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ct)<<2)
	a = m.M
	S = fH
	goto l
bk:
	fI = m.G27
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	S = fL
	goto l
bl:
	ct = 0 - cs
	goto bm
bj:
	fO = m.Env.PyNumber_Multiply(m, g, cq)
	a = m.M
	S = fO
	goto l
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
bn:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	e = m.Env.PyObject_VectorcallMethod(m, fS, b+112, int32(-2147483647), bd)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cA = 61
	if e == 0 {
		h = d
		i = bd
		j = cA
		k = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = m.G25
	if cB != fT {
		goto bo
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G25
	if ap != fU {
		goto bp
	}
	hC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fV = m.Env.PyFloat_FromDouble(m, base.F64_add(hC, hD))
	a = m.M
	p = fV
b:
	if p == 0 {
		goto c
	}
	T = p
m:
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = gF
	aq = T
bq:
	if 1073741823 < bh {
		u = aq
		goto n
	}
	c3 = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		u = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = aq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c5 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gG
	A = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[34])))
	if A == c4 {
		goto br
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bs:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[35])))
	ar = m.Env.PyObject_Vectorcall(m, gI, b+112|4, int32(-2147483647), A)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto af
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	if ar != 0 {
		goto bt
	}
	h = d
	i = 0
	j = cA
	k = c
	goto a
c:
	aM = e
	aN = d
	aO = 0
	aP = 61
	aQ = c
	goto U
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
	aq = e
	goto bq
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	T = c
	goto m
bo:
	gf = m.G27
	if cB != gf {
		goto bu
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = m.G27
	if be != gg {
		goto bv
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = gh * (1 - cM&3)
	if cN != 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO <= 1073741823 {
		goto by
	}
	u = e
	goto n
bp:
	fW = m.G27
	if ap != fW {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = fX * (1 - cC&3)
	if cD != 0 {
		goto bB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE < 1073741824 {
		bf = cE
		goto D
	}
	T = c
	goto m
bz:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if f0&1 == 0 {
		goto E
	}
	f1 = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+48))
	if cF == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		goto E
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = f2
	goto b
F:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_add(by, hE))
	a = m.M
	p = fZ
	goto b
bB:
	by = base.F64_convert_i32_s(cD)
	goto F
bA:
	eX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		by = eX
		goto F
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		by = float64(-1)
		goto F
	}
	goto c
E:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if cH == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		goto o
	}
	f3 = m.G39
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if f3 != cJ {
		p = cJ
		goto b
	}
	f4 = m.G39
	cK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cK {
		goto o
	}
	f5 = m.G39
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cL
	if cL != 0 {
		goto o
	}
	f6 = m.G39
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+106850, b+32)
	a = m.M
	goto c
bu:
	gE = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	p = gE
	goto b
G:
	cY = *(*int32)(unsafe.Add(a, uint32(be)+48))
	if cY == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == 0 {
		goto p
	}
	gs = m.G39
	c0 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gs != c0 {
		p = c0
		goto b
	}
	gt = m.G39
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < c1 {
		goto p
	}
	gu = m.G39
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = c2
	if c2 != 0 {
		goto p
	}
	gv = m.G39
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	gB = m.G16
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+106850, b+48)
	a = m.M
	goto c
bv:
	gn = m.G25
	if be != gn {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cV) {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = gp * (1 - cV&3)
	if cW != 0 {
		goto bD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX <= 1073741823 {
		goto bE
	}
	u = e
	goto n
ai:
	gl = m.G27
	cT = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	if cT == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto G
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = gm
	goto b
bw:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gk&1 == 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS < 1073741824 {
		bf = cS
		goto D
	}
	T = c
	goto m
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cP) {
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = gi * (1 - cP&3)
	if cQ != 0 {
		goto bF
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cR {
		T = c
		goto m
	}
	bf = cR
	goto D
by:
	bg = cO + 1
	goto ah
bF:
	gj = m.Env.PyLong_FromSsize_t(m, cQ+cN)
	a = m.M
	p = gj
	goto b
H:
	hF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, hF))
	a = m.M
	p = gr
	goto b
bD:
	bz = base.F64_convert_i32_s(cW)
	goto H
bC:
	eY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eY, float64(-1)) != 0 {
		bz = eY
		goto H
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	bz = float64(-1)
	goto H
bE:
	bg = cX + 1
	goto ah
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	if dH != 0 {
		goto bG
	}
	X = 0
I:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		N = es
		ad = d
		O = X
		P = c
		goto v
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	N = eu
	ad = d
	O = X
	P = c
	goto v
al:
	bn = 0
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = d
	i = bn
	j = au
	k = c
	goto a
am:
	if df == 0 {
		goto bH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
bI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	w = m.Env.PyObject_VectorcallMethod(m, gO, b+112, int32(-2147483647), bi)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if w != 0 {
		goto bJ
	}
	h = d
	i = bi
	j = 63
	k = c
	goto a
br:
	au = 61
	av = u
	goto al
bt:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	gJ = m.G26
	if s == gJ {
		goto ap
	}
	gK = m.G14
	if s == gK {
		goto ap
	}
	gL = m.G5
	if s != gL {
		goto bK
	}
ap:
	gM = m.G26
	df = base.B2i32(s == gM)
	goto am
bK:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dd <= de {
		df = de
		goto am
	}
	h = d
	i = dd
	j = 62
	k = c
	goto a
d:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
bL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	q = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483647), bm)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if q != 0 {
		goto bM
	}
	h = d
	i = bm
	j = 66
	k = c
	goto a
ar:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	gY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[38])))
	if D == bl {
		goto bN
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = du + 1
bO:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[35])))
	at = m.Env.PyObject_Vectorcall(m, g0, b+116, int32(-2147483648), D)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	if at != 0 {
		goto bP
	}
bN:
	h = d
	i = bl
	j = 65
	k = c
	goto a
bJ:
	gP = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[39])))
	gQ = m.G5
	if bj == gQ {
		goto bQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	gS = m.G33
	if dj == gS {
		goto at
	}
	if gR&268435456 == 0 {
		goto at
	}
bQ:
	gT = m.Env.PyNumber_Remainder(m, bj, w)
	a = m.M
	B = gT
bR:
	if B != 0 {
		goto bS
	}
	au = 63
	av = w
	goto al
at:
	gU = m.Env.PyUnicode_Format(m, bj, w)
	a = m.M
	B = gU
	goto bR
bS:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	gV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[38])))
	if C == bk {
		dr = B
		goto bT
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
bU:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[35])))
	as = m.Env.PyObject_Vectorcall(m, gX, b+116, int32(-2147483647), C)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto aw
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	if as != 0 {
		goto bV
	}
	dr = 0
bT:
	aH = dr
	aI = d
	aJ = 63
	aK = c
	aL = bk
	goto B
bV:
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ds {
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dt
	if dt == 0 {
		dz = as
		goto ar
	}
	goto d
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto d
	}
	dz = at
	goto ar
bM:
	g3 = m.G26
	if q == g3 {
		goto ax
	}
	g4 = m.G14
	if q == g4 {
		goto ax
	}
	g5 = m.G5
	if q != g5 {
		goto bW
	}
ax:
	g6 = m.G26
	dH = base.B2i32(q == g6)
	goto aj
bW:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dD <= dE {
		dH = dE
		goto aj
	}
	K = q
	aD = dD
	aE = d
	aF = 66
	aG = c
	goto i
ay:
	ex = l
	ey = d
	ez = 68
	eA = c
	eB = x
	goto W
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bX:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, g8, b+112, int32(-2147483647), bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if n == 0 {
		h = d
		i = bo
		j = 67
		k = c
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G11
	if dN == g9 {
		goto bY
	}
	ha = m.G13
	if dN != ha {
		goto bZ
	}
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if dO <= 1073741823 {
		goto b0
	}
	l = n
	aA = 0
	U = 0
J:
	o = 0
	v = aA
K:
	if U != 0 {
		goto b1
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != he {
		goto b2
	}
	if dU <= v {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(hf+v<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV < 1073741824 {
		dX = dV
		bs = bq
		goto aA
	}
	bt = bq
aB:
	aB = v + 1
	x = bt
b3:
	if o == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d4 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[29])))
	bu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[41])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if V == 0 {
		goto b4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		r = V
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
	r = V
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ho = m.G27
	hp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[42])))
	if d8 != ho {
		goto b5
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bv&1 == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d9 {
		I = G
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d9 + 1
	I = G
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hA = m.G32
	if hz == hA {
		goto b7
	}
	W = r
	J = 0
	ei = -2147483644
	ej = b + 112 | 4
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	aC = Fn2476(m, W, ej, ei)
	a = m.M
	if J == 0 {
		goto M
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto M
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	if aC != 0 {
		goto b9
	}
	aH = l
	aI = d
	aJ = 68
	aK = c
	aL = x
	goto B
aG:
	if 1073741823 < bp {
		l = ax
		aA = ay
		U = az
		goto J
	}
	dT = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		l = ax
		aA = ay
		U = az
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = ax
	aA = ay
	U = az
	goto J
bZ:
	dR = 67
	aw = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aw != 0 {
		goto ca
	}
	K = n
	aD = 0
	aE = d
	aF = dR
	aG = c
	goto i
b0:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	dQ = 0
	ax = n
	bp = dP
	ay = dQ
	az = dQ
	goto aG
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hb)+112))
	if dS == 0 {
		K = n
		aD = aw
		aE = d
		aF = dR
		aG = c
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw
	bp = hc
	ay = -1
	az = dS
	goto aG
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		X = o
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		X = o
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = o
	goto I
b1:
	dY = m.T0[U].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dY != 0 {
		aB = v
		x = dY
		goto b3
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto q
	}
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn2478(m, dZ, hh)
	a = m.M
	if hi != 0 {
		goto cb
	}
	Y = 0
	L = l
	Z = d
	aa = o
	ab = 67
	ac = c
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dX + 1
	bt = bs
	goto aB
b2:
	if dU <= v {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+16+v<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		bt = br
		goto aB
	}
	dX = dW
	bs = br
	goto aA
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b4:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cc
	}
	hl = m.G20
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, d6, hm)
	a = m.M
	if hn == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d7 = Fn2477(m, bu)
	a = m.M
	if d7 == 0 {
		goto ay
	}
	r = d7
	goto aC
e:
	if H != 0 {
		I = H
		goto aD
	}
	Y = r
	L = l
	Z = d
	aa = x
	ab = 68
	ac = c
	goto h
cd:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ea != 0 {
		goto ce
	}
	ed = ec
cf:
	hy = m.Env.PyLong_FromLong(m, ed+1)
	a = m.M
	H = hy
	goto e
b5:
	hv = m.G25
	if d8 != hv {
		goto cg
	}
	hG = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hw = m.Env.PyFloat_FromDouble(m, base.F64_add(hG, float64(1)))
	a = m.M
	H = hw
	goto e
b6:
	ea = bv & 2
	eb = int32(uint32(bv) >> 3)
	if eb == 1 {
		goto cd
	}
	if eb != 2 {
		goto ch
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bB = e1<<30 | e2
	if ea != 0 {
		goto ci
	}
	bC = bB
cj:
	hq = m.Env.PyLong_FromLongLong(m, bC+1)
	a = m.M
	H = hq
	goto e
ch:
	hr = m.G27
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	H = hu
	goto e
ci:
	bC = 0 - bB
	goto cj
cg:
	hx = m.Env.PyNumber_Add(m, g, G)
	a = m.M
	H = hx
	goto e
ce:
	ed = 0 - ec
	goto cf
b7:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cl:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	W = bw
	J = bx
	ei = 5
	ej = b + 112
	goto b8
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		o = x
		v = aB
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		o = x
		v = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	o = x
	v = aB
	goto K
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
	hP = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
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
	fQ = Fn3650(m, l3, l1+l2<<2, b+64, b+80, 0, bf, fP+53276)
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
	Fn3552(m, fN+53257, 433, fN+3459)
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
	Fn3552(m, fC+53257, 436, fC+3459)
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
	Fn3552(m, fp+53257, fm, fp+3459)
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
	Fn3552(m, fi+53257, a9, fi+3459)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + 53276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV + 29262
	ga = m.G16
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aV+106450, b+16)
	a = m.M
	goto b
aP:
	b3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[47])))
	ad = Fn3540(m, f4, b+64, 1)
	a = m.M
	if ad == 0 {
		goto aH
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 53276
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, bg+96562, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0 + 53276
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, b0+96562, b+48)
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
	gj = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[51])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[52])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[53])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[49])))
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[54])))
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
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[54])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[49])))
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[49])))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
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
	S = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[60])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[61])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[61])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[62])))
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
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fy, b, co, fz, aI, cp, bu, cq, fA, fB, bv, fC, fD, fE, fF, aJ int32
	var fG, fH, fI, fJ, fK, fL, aK, fM, fN, fO, cr, cs, fP, fQ, fR, fS int32
	var fT, aL, ct, cu, aM, cv, cw, cx, d, bw, fU, fV, cy, cz, fW, bx int32
	var fX, aN, cA, cB, fY, fZ, f0, cC, cD, cE, cF, e, cG, f1, cH, f2 int32
	var f3, f4, by, f5, f6, cI, cJ, f7, bz, B, cK, cL, f8, cM, cN, cO int32
	var f9, ga, bA, bB, cP, cQ, gb, T, t, cR, l, bC, bD, C, D, E int32
	var cS, gc, gd, U, cT, cU, h, cV, cW, cX, cY, ge, cZ, V, c0, gf int32
	var gg, bE, u, gh, gi, c1, c2, c3, c4, bF, c5, gj, c6, gk, aO, bG int32
	var aP, c7, aQ, af, F, G, v, gl, gm, c8, gn, bH, c9, bI, da, bJ int32
	var db, aR, bK, dc, gp, gq, gr, dd, de, gs, df, W, dg, dh, n, di int32
	var dj, gt, bL, gu, bM, dk, dl, aS, dm, dn, H, gv, gw, gx, aT, bN int32
	var do, dp, dq, dr, ds, ag, bO, dt, du, X, dv, dw, dx, dy, dz, g int32
	var gy, gz, o, bP, gA, gB, p, dA, gC, gD, Y, ah, dB, dC, bQ, bR int32
	var dD, dE, I, ai, aU, aV, dF, aj, dG, dH, J, gE, gF, Z, ak, dI int32
	var dJ, bS, bT, dK, dL, aW, K, al, aX, k, dM, dN, dO, dP, bU, dQ int32
	var gG, gH, dR, dS, bV, gI, dT, bW, dU, dV, aY, w, x, y, z, gJ int32
	var gK, dW, aa, gL, bX, dX, bY, dY, bZ, dZ, gM, aZ, b0, b1, d0, gN int32
	var gO, gP, d1, d2, a0, gQ, gR, A, a1, gS, q, r, gT, gU, am, d3 int32
	var d4, d5, i, d6, d7, gV, gW, gX, gY, gZ, g0, d8, d9, ea, eb, ec int32
	var ed, ee, g1, ef, eg, c, eh, g2, g3, ei, ej, b2, ek, g4, b3, b4 int32
	var el, g5, em, b5, en, eo, an, g6, g7, g8, g9, b6, ep, eq, ha, hb int32
	var hc, a2, er, a3, es, b7, et, ao, ap, eu, f, ev, ew, ex, hd, he int32
	var a4, aq, hf, ab, ey, hg, hh, hi, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, L, N, ar, eI, eJ, eK, eL, eM, eN, eO, eP, b8, hj, a5, b9 int32
	var ca, eQ, eR, hk, hl, hm, hn, ho, cb, a6, a7, a8, a9, ac, as, at int32
	var ad, au, ae, eS, cc, av, cd, ce, cf, cg, ch, eT, eU, eV, ba, bb int32
	var ci, cj, ck, cl, bc, bd, be, bf, eW, eX, O, P, Q, eY, eZ, aw int32
	var e0, e1, ax, ay, az, aA, cm, e2, e3, bg, bh, bi, e4, e5, e6, e7 int32
	var e8, cn, bj, bk, bl, R, bm, S, bn, bo, e9, fa, bp, fb, fc, fd int32
	var fe, ff, fg, bq, fh, fi, br, fj, fk, fl, aB, aC, aD, aE, aF, fm int32
	var fn, fo, fp, fq, fr, fs, ft, j, s, bs, fu, fv, bt, fw, fx, aG int32
	var aH int32
	var hp int64
	_, _, _, _, _, _, _, _ = fF, fI, fO, fT, f4, g9, hc, ho
	fy = m.G0
	b = fy - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	co = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fz
	hp = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hp
	if l3 == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto a
	}
	if aI == 0 {
		goto T
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 53480
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ + 107070
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aJ+106450, b+16)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	cx = m.G1
	Fn4659(m, cx+53453, 1143, cx+1823)
	a = m.M
	aG = b
	aH = 0
e:
	m.G0 = aG + 208
	return aH
az:
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bw
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+87)))
	if fV&32 == bw {
		goto aA
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	cz = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[65])))
	bx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[66])))
	fX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bx, fX)
	a = m.M
	if aN == cy {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
aD:
	cF = 0
	e = m.Env.PyList_New(m, cF)
	a = m.M
	if e != 0 {
		goto aE
	}
	bh = cF
	bi = 1147
n:
	e4 = 0
	e5 = bh
	e6 = e4
	e7 = bi
	e8 = e4
aF:
	cn = 0
	bj = cn
	bk = e5
	bl = e6
	R = cn
	bm = e7
	S = cn
	bn = e8
o:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bo == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bp == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if S == 0 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto s
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fh {
		goto t
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi
	if fi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fj {
		goto u
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fk
	if fk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
u:
	fl = m.G1
	Fn4659(m, fl+53453, bm, fl+1823)
	a = m.M
	aB = bj
	aC = bk
	aD = bl
	aE = 0
	aF = bn
aG:
	if aC == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aD == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	if aB == 0 {
		j = b
		s = aE
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fs {
		j = b
		s = aE
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft
	if ft != 0 {
		j = b
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	j = b
	s = aE
c:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if bs == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
y:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if bt == 0 {
		aG = j
		aH = s
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fw {
		aG = j
		aH = s
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fx
	if fx != 0 {
		aG = j
		aH = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = j
	aH = s
	goto e
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cr != 0 {
		goto az
	}
	cs = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs + 53480
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cs+96562, b+48)
	a = m.M
	goto a
aw:
	fJ = m.G1
	fK = Fn4926(m, l3, cp, b+168, b+160, l2, aI, fJ+53480)
	a = m.M
	if fK < 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK + 53480
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK + 107070
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aK+106450, b+128)
	a = m.M
	goto a
T:
	if l2 != 1 {
		goto ay
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 53480
	fC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	fD = m.G16
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, bv+96562, b)
	a = m.M
	goto a
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	fA = m.G1
	fB = Fn4926(m, l3, cp, b+168, b+160, l2, aI, fA+53480)
	a = m.M
	if fB < 0 {
		goto a
	}
	goto U
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		j = b
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	j = b
	s = d
	goto c
aB:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto V
	}
	fY = m.G20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cB, fZ)
	a = m.M
	if f0 != 0 {
		goto aI
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cC
	bh = cC
	bi = 1146
	goto n
V:
	cD = Fn4666(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	if cD != 0 {
		goto aD
	}
	bh = 0
	bi = 1146
	goto n
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aE:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cG
	f1 = m.G5
	if d != f1 {
		goto aJ
	}
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH + 21344
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cH+106710, b+64)
	a = m.M
	cL = cG
aK:
	e2 = cL
	e3 = 1149
aL:
	bg = 0
	bj = bg
	bk = e2
	bl = bg
	R = e
	bm = e3
	S = bg
	bn = bg
	goto o
W:
	bC = b + 172
	bD = 0
	C = bD
	D = bD
	E = bD
	cS = cR
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gd = Fn4957(m, l, gc, b+196, b+184, b+180, cS)
	a = m.M
	switch gd + 1 {
	case 0:
		ci = C
		cj = D
		ck = E
		cl = 1149
		goto X
	case 1:
		goto aN
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E == 0 {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if C == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if ge&2 == cX {
		goto aO
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	bE = cY
	u = h
aQ:
	gh = m.G11
	if bE == gh {
		goto aR
	}
	gi = m.G13
	if bE != gi {
		goto aS
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		aQ = c1
		af = c1
		goto B
	}
	c3 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	c4 = 0
	aO = c4
	bG = c3
	aP = c4
aT:
	if 1073741823 < bG {
		aQ = aO
		af = aP
		goto B
	}
	c7 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		aQ = aO
		af = aP
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aQ = aO
	af = aP
B:
	F = aQ
	G = D
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if af != 0 {
		goto aV
	}
	gl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gm = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gl != gm {
		goto aW
	}
	if c8 <= F {
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gn+F<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c9 < 1073741824 {
		bJ = bH
		db = c9
		goto Y
	}
	aR = bH
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	df = F + 1
	W = aR
aX:
	if G == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	if n != 0 {
		goto aY
	}
	eV = 1148
aZ:
	bc = h
	bd = W
	be = U
	bf = eV
a0:
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		O = bc
		P = be
		Q = bf
		goto D
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eX
	if eX != 0 {
		O = bc
		P = be
		Q = bf
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	O = bc
	P = be
	Q = bf
D:
	if O == 0 {
		goto E
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	aw = 0
	if P == aw {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ax = aw
	ay = e
	az = Q
	aA = l
g:
	cm = 0
	bj = cm
	bk = ax
	bl = cm
	R = ay
	bm = az
	S = aA
	bn = cm
	goto o
aa:
	cR = 0
	l = B
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	if t != 0 {
		cR = T
		l = t
		goto W
	}
	e2 = 0
	e3 = 1149
	goto aL
a1:
	gb = m.Env.PyObject_GetIter(m, d)
	a = m.M
	T = bz
	t = gb
	goto b
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f9 = m.G13
	if cO == f9 {
		goto aa
	}
	ga = m.G11
	if cO == ga {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, B)
	a = m.M
	bB = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		T = bB
		t = bA
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		T = bB
		t = bA
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = bB
	t = bA
	goto b
ab:
	f8 = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f8
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		T = 1
		t = d
		goto b
	}
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + cN
	T = cN
	t = d
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	goto ab
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G9
	f6 = m.G1
	if by == f5 {
		goto a3
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[68])))
	cJ = m.G10
	f7 = base.B2i32(by == cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	if by == cJ {
		goto ab
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bz
	if cI == bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	B = m.Env.PyObject_VectorcallMethod(m, cI, b+168, int32(-2147483647), int32(0))
	a = m.M
	if B != 0 {
		goto a2
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = cK
	goto aK
X:
	if cj == 0 {
		O = ci
		P = ck
		Q = cl
		goto D
	}
	bc = ci
	bd = cj
	be = ck
	bf = cl
	goto a0
h:
	ci = h
	cj = ba
	ck = U
	cl = bb
	goto X
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	Fn4616(m, D)
	a = m.M
	Fn4616(m, C)
	a = m.M
	Fn4616(m, E)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gw = m.G32
	if gv == gw {
		goto a4
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ds = -2147483647
	ag = H
	bO = gx
	dt = bC
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	du = 0
	X = Fn4655(m, ag, dt, ds, du)
	a = m.M
	Fn4616(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto ad
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	if X != 0 {
		goto a6
	}
	bh = dz
	bi = 1146
	goto n
a7:
	eV = 1147
	goto aZ
aO:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == 0 {
		ba = D
		bb = 1150
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	gf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gf))) = h
	gg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bE = gg
	u = V
	goto aQ
aS:
	bF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bF
	c5 = 1150
	if bF == 0 {
		ba = D
		bb = c5
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if c6 == 0 {
		ba = D
		bb = c5
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = -1
	bG = gk
	aP = c6
	goto aT
f:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C = h
	D = G
	E = U
	cS = gs
	goto aM
aV:
	bK = m.T0[af].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	if bK != 0 {
		df = F
		W = bK
		goto aX
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto f
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn4694(m, dc, gq)
	a = m.M
	if gr != 0 {
		goto a9
	}
	ba = G
	bb = 1150
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = db + 1
	aR = bJ
	goto Z
aW:
	if c8 <= F {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v+F<<2+16)))
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < da {
		aR = bI
		goto Z
	}
	bJ = bI
	db = da
	goto Y
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aY:
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = di + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	dj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dj + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = W
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gt <= bL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL + 1
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gu+bL<<2))) = n
	aS = 0
F:
	if aS == 0 {
		F = df
		G = W
		goto aU
	}
	goto a7
bc:
	bM = m.Env.PyList_Append(m, e, n)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		aS = bM
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		aS = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = bM
	goto F
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < do {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = do + 1
bd:
	dp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dp + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aT
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	ds = 2
	ag = aT
	bO = bN
	dt = b + 168
	goto a5
a6:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bf
	}
	a7 = 1153
	a8 = 0
G:
	a9 = 0
	ac = a9
	as = a9
	at = a9
	ad = a7
	au = a9
	ae = a8
i:
	Fn4616(m, as)
	a = m.M
	Fn4616(m, au)
	a = m.M
	Fn4616(m, at)
	a = m.M
	eS = 0
	if g != 0 {
		cc = eS
		av = g
		cd = eS
		ce = ac
		cf = ad
		cg = ae
		ch = 0
		goto H
	}
	ax = X
	ay = ac
	az = ad
	aA = ae
	goto g
H:
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	bj = cc
	bk = X
	bl = cd
	R = ce
	bm = cf
	S = cg
	bn = ch
	goto o
bf:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[69])))
	o = Fn4654(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	if o == 0 {
		a7 = 1155
		a8 = 0
		goto G
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[70])))
	p = Fn4654(m, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	dA = 1156
	if p == bP {
		a7 = dA
		a8 = bP
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G32
	if gC == gD {
		goto bg
	}
	I = p
	ai = 0
	aU = -2147483647
	aV = bC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	dF = 0
	aj = Fn4655(m, I, aV, aU, dF)
	a = m.M
	Fn4616(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	if aj == J {
		ac = J
		as = J
		at = J
		ad = dA
		au = J
		ae = J
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gF = m.G32
	if gE == gF {
		goto bh
	}
	aW = -2147483646
	K = o
	al = 0
	aX = bC
J:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	k = Fn4655(m, K, aX, aW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	Fn4616(m, al)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto ak
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bU
	if k == bU {
		goto K
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G11
	if dQ == gG {
		goto bi
	}
	gH = m.G13
	if dQ != gH {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dR + 1
bk:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	bW = dS
bl:
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	w = aY
	x = aY
	y = aY
bm:
	z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bW != 0 {
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gJ != gK {
		goto bo
	}
	if dW <= aa {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gL+aa<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dX < 1073741824 {
		bZ = bX
		dZ = dX
		goto am
	}
	aZ = bX
	b0 = aa
an:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0 + 1
	c = aZ
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G13
	if eh == g2 {
		goto bq
	}
	g3 = m.G11
	if eh != g3 {
		goto br
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ei != 3 {
		an = ei
		goto ao
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ek {
		b3 = ej
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ek + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = g4
bs:
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	el = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < el {
		em = b3
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = el + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	em = g5
bt:
	b5 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < en {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = en + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b5
	ao = b2
	ap = b4
ap:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu <= 1073741823 {
		goto bv
	}
	L = ao
	N = ap
	ar = b + 200
k:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if w == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if y == 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto N
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto N
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	hj = m.Env.PyDict_SetItem(m, g, L, N)
	a = m.M
	if hj == b8 {
		w = L
		x = eN
		y = N
		goto bm
	}
	ac = 0
	as = eN
	at = N
	ad = 1154
	au = L
	ae = b8
	goto i
bg:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB + 1
bw:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	bQ = 2
	bR = b + 168
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = Y
	ai = ah
	aU = bQ
	aV = bR
	goto I
bh:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
by:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Z
	bS = 3
	bT = b + 168
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aW = bS
	K = Z
	al = ak
	aX = bT
	goto J
K:
	a7 = 1155
	a8 = bU
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	bV = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	if bV == 0 {
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	if dT == 0 {
		goto K
	}
	bW = dT
	goto bl
l:
	ac = 0
	as = x
	at = y
	ad = 1155
	au = w
	ae = a6
	goto i
aq:
	a6 = 0
	goto l
O:
	ac = cb
	as = x
	at = y
	ad = 1155
	au = w
	ae = aq
	goto i
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto ar
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hk = Fn4931(m)
	a = m.M
	if hk != 0 {
		cb = a5
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	hl = m.G1
	hm = m.G34
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, hl+55352, b+112)
	a = m.M
	cb = a5
	goto O
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a0
	Fn4616(m, x)
	a = m.M
	Fn4616(m, w)
	a = m.M
	Fn4616(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[68])))
	A = Fn4959(m, d, a0, gR, b+196, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	if A != 0 {
		goto bA
	}
	e5 = X
	e6 = a0
	e7 = 1160
	e8 = g
	goto aF
bn:
	b1 = m.T0[bW].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b1
	if b1 != 0 {
		c = b1
		goto bp
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto j
	}
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = Fn4694(m, d0, gO)
	a = m.M
	if gP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dZ + 1
	gM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aZ = bZ
	b0 = gM
	goto an
bo:
	if dW <= aa {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z+aa<<2+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dY {
		aZ = bY
		b0 = aa
		goto an
	}
	bZ = bY
	dZ = dY
	goto am
bA:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a1
	gS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q = a1
	r = a1
Q:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gU = Fn4957(m, A, gT, b+192, b+204, b+200, gS)
	a = m.M
	switch gU + 1 {
	case 0:
		cc = q
		av = A
		cd = r
		ce = a1
		cf = 1160
		cg = 0
		ch = g
		goto H
	case 1:
		goto bB
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if r == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d5
	i = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if q == d5 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gV = m.G5
	if i == gV {
		goto bC
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+87)))
	if gX&2 == 0 {
		q = i
		r = am
		goto Q
	}
	gY = m.G26
	if i == gY {
		goto bD
	}
	gZ = m.G14
	if i != gZ {
		goto bE
	}
bD:
	g0 = m.G26
	ed = base.B2i32(i == g0)
bF:
	if ed != 0 {
		q = i
		r = am
		goto Q
	}
bC:
	ee = 0
	g1 = m.Env.PyDict_SetItem(m, g, am, i)
	a = m.M
	if ee <= g1 {
		q = i
		r = am
		goto Q
	}
	ef = 1162
	eg = ee
bG:
	cc = i
	av = A
	cd = am
	ce = 0
	cf = ef
	cg = eg
	ch = g
	goto H
bB:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ec {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ec + 1
bH:
	aB = q
	aC = X
	aD = r
	aE = g
	aF = g
	goto aG
bE:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if d8 <= d9 {
		ed = d9
		goto bF
	}
	ef = 1161
	eg = d8
	goto bG
au:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	L = eE
	N = eG
	ar = eH
	goto k
bv:
	eC = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	eD = b + 200
	if eC != 0 {
		L = ao
		N = ap
		ar = eD
		goto k
	}
	eE = ao
	eF = c
	eG = ap
	eH = eD
	goto au
br:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	if f == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto av
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(he)+112))
	aq = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aq != 0 {
		goto bI
	}
	a5 = ex
	b9 = hd + 29262
	ca = 0
	goto P
bJ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = er + 1
bK:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < es {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = es + 1
bL:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	et = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < et {
		ao = a2
		ap = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = et + 1
	ao = a2
	ap = a3
	goto ap
ao:
	if an < 4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	g6 = m.G1
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+106534, b+80)
	a = m.M
	a6 = 0
	goto l
bq:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo == 3 {
		goto bJ
	}
	an = eo
	goto ao
bM:
	b6 = 0
	if an < b6 {
		a6 = b6
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ep = m.G1
	if an == 1 {
		goto bN
	}
	eq = 29262
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep + eq
	ha = m.G34
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, ep+55352, b+96)
	a = m.M
	a6 = b6
	goto l
bN:
	eq = 107070
	goto bO
bI:
	hf = m.G1
	ab = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ab == 0 {
		a5 = 0
		b9 = hf + 107070
		ca = 1
		goto P
	}
	ey = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	hg = m.G1
	if ey == 0 {
		a5 = ab
		b9 = hg + 29262
		ca = 2
		goto P
	}
	hh = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hi = Fn4934(m, hh, 3)
	a = m.M
	if hi < 0 {
		cb = ab
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ez <= 1073741823) {
		L = aq
		N = ab
		ar = b + 184
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	eB = b + 184
	if eA == 0 {
		eE = aq
		eF = f
		eG = ab
		eH = eB
		goto au
	}
	L = aq
	N = ab
	ar = eB
	goto k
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
	m.Env.PyErr_SetString(m, eU, eS+68036)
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
	Fn7155(m, eN+94558, az, eN+2472)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[71])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[73])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[74])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[75])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[76])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[77])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[78])))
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
	cz = 29262
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + cz
	fl = m.G34
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, cy+55352, b+80)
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
	ff = m.Env.PyErr_Format(m, fe, fc+106534, b+48)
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
	cn = 29262
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + cn
	fg = m.G34
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, cm+55352, b+64)
	a = m.M
	d = l1
	e = ba
	f = D
	g = 0
	goto a
aR:
	cn = 107070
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
	cz = 107070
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[79])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[74])))
	bp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[80])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[81])))
	H = Fn7149(m, gJ)
	a = m.M
	if H == 0 {
		ax = l1
		aU = A
		aV = eb
		goto r
	}
	gK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[82])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	bs = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[84])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f6
	bu = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[86])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[79])))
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
	gH = m.Env.PyErr_Format(m, gG, gE+55352, b+32)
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
	bH = gk + 29262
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
	gf = m.Env.PyErr_Format(m, ge, gc+106534, b)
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
	dw = 29262
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + dw
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dv+55352, b+16)
	a = m.M
	d = l1
	e = bx
	f = du
	g = 0
	goto a
bz:
	dw = 107070
	goto bA
bu:
	ar = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	gl = m.G1
	if ar == 0 {
		bG = 1
		bH = gl + 107070
		goto t
	}
	gm = m.G1
	as = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if as == 0 {
		bG = 2
		bH = gm + 29262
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[87])))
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
	F = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[88])))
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
	Fn7155(m, ek+94448, 215, ek+2472)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[79])))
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
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gW, b, cS, gX, cc, cd, cT, ce, cU, gY, gZ, cV, g0, by, cW, cf int32
	var g1, bz, g2, g3, g4, bA, cX, cY, bB, cZ, cg, ch, c0, g5, bC, c1 int32
	var k, g6, n, g7, c2, av, g8, c3, c4, c5, g9, ha, hb, bD, c6, c7 int32
	var c8, c9, hc, hd, bE, he, hf, aV, da, db, dc, hg, dd, hh, de, hi int32
	var hj, J, df, dg, A, dh, di, dj, hk, ci, hl, aW, dk, dl, hm, hn int32
	var ho, dm, hp, aX, dn, hq, aw, do, hr, bF, dp, aY, hs, aZ, dq, ht int32
	var dr, hu, ds, hv, hw, ax, cj, hx, dt, hy, du, hz, hA, a0, ay, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, e, ck, a1, cl, h, cm, c, cn int32
	var i, co, g, cp, d, cq, j, cr, K, cs, dE, dF, dG, az, f, bG int32
	var dH, dI, dJ, dK, a2, dL, dM, dN, dO, aA, a3, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, aB, bH, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, hB, hC, ec, hD, ed, ee, hE, hF, hG, hH, ef, eg int32
	var hI, hJ, eh, hK, ei, hL, ej, hM, hN, ek, el, hO, hP, em, en, hQ int32
	var eo, ep, hR, hS, hT, eq, hU, er, es, hV, hW, et, eu, hX, ev, hY int32
	var ew, hZ, ex, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, L, ct, aC int32
	var l, bI, ey, ez, eA, ia, ib, eB, cu, eC, eD, eE, ic, id, ie, ig int32
	var ih, ii, ij, ik, a4, B, eF, aD, aE, eG, eH, eI, N, eJ, eK, eL int32
	var eM, il, eN, im, eO, in, io, O, cv, eP, eQ, eR, eS, eT, eU, eV int32
	var ip, bJ, iq, C, eW, eX, ir, is, it, eY, D, iu, eZ, iv, e0, iw int32
	var ix, E, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, iy, iz, cw, cx int32
	var fb, fc, fd, fe, a5, ff, aF, fg, fh, fi, fj, fk, fl, fm, fn, iA int32
	var iB, iC, fo, I, iD, fp, iE, fq, iF, iG, o, cy, fr, fs, ft, aG int32
	var P, fu, fv, fw, aH, a6, fx, fy, iH, iI, cz, cA, fz, fA, fB, fC int32
	var a7, aI, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, p, q, r int32
	var s, t, u, v, w, x, y, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var Q, R, S, T, U, V, W, F, iJ, iK, cB, cC, fX, fY, fZ, f0 int32
	var f1, a8, aJ, f2, f3, f4, f5, f6, f7, bK, bL, bM, a9, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, f8, f9, ba, ga, gb, gc, gd, ge, gf, gg int32
	var gh, bW, gi, gj, gk, gl, gm, gn, gp, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, gq, gr, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gs, gt, bn int32
	var bo, bp, bq, br, ak, b9, bs, bt, bu, bv, gu, gv, gw, cQ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, gx, gy, al, am, an, ao, ap int32
	var aq, ar, as, at, au, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, G, gP, z, H, ca, gQ, gR, cb, gS, gT, bw int32
	var bx int32
	var iL int64
	var gU, cR, iM, gV float64
	_, _, _, _ = g4, g8, hb, h8
	gW = m.G0
	b = gW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gX
	iL = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iL
	if l3 == 0 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto m
	}
	if cc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 39050
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aH
	}
	c3 = av + 7868
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if l2 < 1 {
		goto aJ
	}
	c4 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if l2 < 1 {
		goto aL
	}
	c5 = av + 29262
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, av+106450, b)
	a = m.M
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bD == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
n:
	c8 = m.G1
	Fn8579(m, c8+39031, 384, c8+1614)
	a = m.M
	bw = b
	bx = 0
g:
	m.G0 = bw + 96
	return bx
d:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if ca == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if cb == 0 {
		bw = z
		bx = H
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gS {
		bw = z
		bx = H
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gT
	if gT != 0 {
		bw = z
		bx = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bw = z
	bx = H
	goto g
b:
	gP = m.G1
	Fn8579(m, gP+39031, G, gP+1614)
	a = m.M
	z = b
	H = 0
	goto d
aN:
	if c2 == 0 {
		goto aO
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	bE = 417
	he = m.G34
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aV = Fn8565(m, hf, b+84, -2147483647)
	a = m.M
	if aV == c9 {
		G = bE
		goto b
	}
	da = 0
	Fn8611(m, aV, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		G = bE
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc
	if dc != 0 {
		G = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	G = bE
	goto b
h:
	g6 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[92])))
	c2 = Fn8710(m, k, g7)
	a = m.M
	if 0 <= c2 {
		goto aN
	}
	G = 416
	goto b
L:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto O
	case 1:
		goto aP
	default:
		goto aG
	}
m:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
M:
	gY = m.G1
	gZ = Fn8680(m, l3, l1+l2<<2, b+80, b+72, l2, cc, gY+39050)
	a = m.M
	if gZ < 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cV != 0 {
		cf = cV
		goto aQ
	}
	g0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[93])))
	cW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	cf = by
aQ:
	if l2 != 0 {
		k = cf
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 != 0 {
		k = cf
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 39050
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 107070
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, bz+106450, b+48)
	a = m.M
	goto m
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	goto M
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	if cg != 0 {
		k = cg
		goto h
	}
	g5 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[93])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	k = bC
	goto h
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	cg = bB
	goto O
aH:
	c3 = av + 8549
	goto aI
aJ:
	c4 = 1
	goto aK
aL:
	c5 = av + 107070
	goto aM
aO:
	hg = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[94])))
	hh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if de == 0 {
		goto aX
	}
	hi = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	J = hi
aY:
	if J != 0 {
		goto aZ
	}
	G = 418
	goto b
aX:
	hj = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	J = hj
	goto aY
aZ:
	df = 0
	dg = Fn8724(m, J, k)
	a = m.M
	if df <= dg {
		goto a0
	}
	A = 0
	bK = A
	bL = A
	bM = A
	a9 = J
	bN = A
	bO = df
	bP = 418
	bQ = A
	bR = A
	bS = A
	bT = A
	bU = A
	bV = A
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f8 {
		goto Q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f9
	if f9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ba = 0
	if bQ == ba {
		cD = bT
		cE = bK
		cF = bN
		cG = bL
		cH = bM
		cI = ba
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bU
		cO = bV
		cP = ba
		goto a1
	}
	ga = bK
	gb = bL
	gc = bM
	gd = ba
	ge = bN
	gf = ba
	gg = bO
	gh = bP
	bW = bQ
	gi = bR
	gj = bS
	gk = bT
	gl = bU
	gm = bV
a2:
	gn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
R:
	cD = gk
	cE = ga
	cF = ge
	cG = gb
	cH = gc
	cI = gd
	cJ = gg
	cK = gh
	cL = gi
	cM = gj
	cN = gl
	cO = gm
	cP = gf
a1:
	if cJ == 0 {
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cK
		bi = cL
		bj = cM
		bk = cN
		bl = cO
		bm = cP
		goto p
	}
	X = cD
	Y = cE
	Z = cF
	aa = cG
	ab = cH
	ac = cI
	ad = cJ
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
i:
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bb = X
	bc = Y
	bd = Z
	be = aa
	bf = ab
	bg = ac
	bh = ae
	bi = af
	bj = ag
	bk = ah
	bl = ai
	bm = aj
p:
	if bm == 0 {
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		ak = bg
		b9 = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		goto q
	}
	bX = bb
	bY = bc
	bZ = bd
	b0 = be
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gs {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gt
	if gt != 0 {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bn = bX
	bo = bY
	bp = bZ
	bq = b0
	br = b1
	ak = b2
	b9 = b3
	bs = b4
	bt = b5
	bu = b6
	bv = b7
q:
	if ak == 0 {
		goto r
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gu {
		goto r
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	if gv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	gw = m.G1
	Fn8579(m, gw+39031, b9, gw+1614)
	a = m.M
	cQ = 0
	if bv == cQ {
		al = bn
		am = bo
		an = bp
		ao = b
		ap = bq
		aq = br
		ar = cQ
		as = bs
		at = bt
		au = bu
		goto s
	}
	aK = bn
	aL = bo
	aM = bp
	aN = b
	aO = bq
	aP = br
	aQ = cQ
	aR = bs
	aS = bt
	aT = bu
	aU = bv
t:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	at = aS
	au = aT
s:
	if au == 0 {
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto u
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto w
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gJ {
		goto z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gK
	if gK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if ap == 0 {
		goto A
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gL {
		goto A
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gM
	if gM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if as == 0 {
		z = ao
		H = ar
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gN {
		z = ao
		H = ar
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gO
	if gO != 0 {
		z = ao
		H = ar
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = ao
	H = ar
	goto d
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if dg == 0 {
		goto a4
	}
	dj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[95])))
	ci = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[96])))
	hl = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hk, ci, hl)
	a = m.M
	if aW == 0 {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dk {
		F = aW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dk + 1
	F = aW
T:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G32
	if iJ == iK {
		goto a6
	}
	f1 = b + 84
	a8 = F
	aJ = 0
	f2 = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	f3 = Fn8565(m, a8, f1, f2)
	a = m.M
	if aJ == 0 {
		goto B
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto B
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f5
	if f5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
U:
	if f3 != 0 {
		z = b
		H = f3
		goto d
	}
	G = 419
	goto b
a4:
	hp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[97])))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dn + 1
a8:
	hq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[92])))
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		aY = aw
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = do + 1
	hr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[92])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		aY = bF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
	aY = bF
V:
	hs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[97])))
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dq + 1
a9:
	ht = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[98])))
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ds == 0 {
		goto ba
	}
	hv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	ax = hv
bb:
	if ax != 0 {
		goto bc
	}
	cj = 0
	dx = cj
	dy = cj
	dz = cj
	dA = 422
bd:
	dB = 0
	p = aY
	q = dx
	r = aZ
	s = dB
	t = dy
	u = dB
	v = dz
	w = aw
	x = aX
	y = dA
a:
	fO = m.G1
	Fn8579(m, fO+39031, y, fO+1614)
	a = m.M
	aK = p
	aL = q
	aM = r
	aN = b
	aO = s
	aP = t
	aQ = 0
	aR = u
	aS = v
	aT = w
	aU = x
	goto t
a5:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto W
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dl, hn)
	a = m.M
	if ho != 0 {
		goto be
	}
	G = 419
	goto b
W:
	dm = Fn8575(m, ci)
	a = m.M
	if dm != 0 {
		F = dm
		goto T
	}
	G = 419
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ba:
	hw = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	ax = hw
	goto bb
c:
	ga = c
	gb = Q
	gc = h
	gd = R
	ge = e
	gf = S
	gg = T
	gh = U
	bW = V
	gi = W
	gj = i
	gk = g
	gl = d
	gm = j
	goto a2
X:
	Q = f
	R = fT
	S = 0
	T = fU
	U = fV
	V = fW
	W = l
	goto c
Y:
	bK = c
	bL = f
	bM = h
	a9 = fP
	bN = e
	bO = fQ
	bP = fR
	bQ = fS
	bR = l
	bS = i
	bT = g
	bU = d
	bV = j
	goto P
bf:
	dC = b + 84
	dD = 0
	ck = aZ
	cl = dD
	cm = dw
	cn = a0
	co = ax
	cp = aY
	cq = aw
	cr = aX
	cs = dD
	e = ck
	a1 = cl
	h = cm
	c = cn
	i = co
	g = cp
	d = cq
	j = cr
	K = cs
bg:
	if a1 == 0 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	dG = 0
	az = Fn8696(m, h, e, dG)
	a = m.M
	if az != 0 {
		goto bh
	}
	p = g
	q = c
	r = e
	s = K
	t = h
	u = dG
	v = i
	w = d
	x = j
	y = 425
	goto a
bc:
	hx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[94])))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if du == 0 {
		goto bi
	}
	hz = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	a0 = hz
bj:
	if a0 != 0 {
		goto bk
	}
	ay = 0
	bX = aY
	bY = ay
	bZ = aZ
	b0 = ay
	b1 = ay
	b2 = ay
	b3 = 422
	b4 = ay
	b5 = ay
	b6 = aw
	b7 = aX
	b8 = ax
	goto a3
bi:
	hA = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	a0 = hA
	goto bj
bk:
	dv = 424
	dw = m.Env.PyNumber_FloorDivide(m, ax, a0)
	a = m.M
	if dw != 0 {
		goto bf
	}
	dx = a0
	dy = 0
	dz = ax
	dA = dv
	goto bd
Z:
	iD = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[99])))
	iE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if fq == 0 {
		goto bl
	}
	iF = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, I, fp)
	a = m.M
	o = iF
bm:
	if o != 0 {
		goto bn
	}
	cy = 0
	Q = f
	R = cy
	S = cy
	T = cy
	U = 439
	V = I
	W = l
	goto c
D:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 437
	goto a
bo:
	if C == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fm + 1
bq:
	I = C
	goto Z
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G32
	if iy == iz {
		goto bs
	}
	a5 = E
	ff = -2147483646
	aF = 0
	fg = dC
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	fh = Fn8565(m, a5, fg, ff)
	a = m.M
	if aF == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if fh == 0 {
		goto D
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fh
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
ac:
	e8 = 0
	X = e1
	Y = c
	Z = e2
	aa = f
	ab = h
	ac = e8
	ad = e3
	ae = e4
	af = e5
	ag = i
	ah = e6
	ai = e7
	aj = e8
	goto i
bu:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = m.G25
	if eb != hB {
		goto bv
	}
	hC = m.G5
	if d == hC {
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ec) {
		goto bx
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = hD * (1 - ec&3)
	if ed != 0 {
		goto by
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if ee < 1073741824 {
		ct = ee
		goto F
	}
G:
	aC = k
bz:
	l = m.Env.PyNumber_FloorDivide(m, aC, e)
	a = m.M
	if l != 0 {
		goto bA
	}
	bI = 0
	Q = f
	R = bI
	S = bI
	T = bI
	U = 430
	V = aC
	W = bI
	goto c
bB:
	p = a3
	q = bH
	r = f
	s = f
	t = h
	u = 0
	v = c
	w = e
	x = g
	y = dv
	goto a
bh:
	f = Fn8701(m, d, az)
	a = m.M
	if f == 0 {
		bG = 0
		Q = K
		R = bG
		S = bG
		T = bG
		U = 425
		V = az
		W = bG
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if K == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	a2 = 0
	dL = Fn8725(m, f, k)
	a = m.M
	if !(a2 <= dL) {
		p = g
		q = c
		r = e
		s = f
		t = h
		u = a2
		v = i
		w = d
		x = j
		y = 426
		goto a
	}
	if dL != 0 {
		goto bu
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
bC:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bD:
	dO = 0
	aA = Fn8696(m, h, g, dO)
	a = m.M
	if aA != 0 {
		goto bE
	}
	dP = 0
bF:
	Q = f
	R = dO
	S = g
	T = dP
	U = 428
	V = e
	W = 0
	goto c
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dS + 1
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		goto ai
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bI:
	d2 = 0
	aB = Fn8696(m, h, c, d2)
	a = m.M
	if aB != 0 {
		goto bJ
	}
	e1 = a3
	e2 = f
	e3 = c
	e4 = 429
	e5 = d2
	e6 = e
	e7 = g
	goto ac
bE:
	a3 = Fn8697(m, j, aA)
	a = m.M
	if a3 != 0 {
		goto bG
	}
	dP = aA
	goto bF
bJ:
	bH = Fn8702(m, i, aB)
	a = m.M
	if bH == 0 {
		d3 = 0
		bK = c
		bL = f
		bM = h
		a9 = aB
		bN = f
		bO = c
		bP = 429
		bQ = d3
		bR = d3
		bS = i
		bT = a3
		bU = e
		bV = g
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto al
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	ea = m.Env.PyNumber_FloorDivide(m, c, bH)
	a = m.M
	if ea != 0 {
		ck = f
		cl = h
		cm = ea
		cn = bH
		co = c
		cp = a3
		cq = e
		cr = g
		cs = f
		e = ck
		a1 = cl
		h = cm
		c = cn
		i = co
		g = cp
		d = cq
		j = cr
		K = cs
		goto bg
	}
	goto bB
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = ct + 1
	goto G
e:
	if L != 0 {
		aC = L
		goto bz
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bv:
	hO = m.G27
	if eb != hO {
		goto bK
	}
	hP = m.G5
	if d == hP {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(em) {
		goto bL
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(en) {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = hQ * (1 - en&3)
	if eo != 0 {
		goto bM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= ep {
		goto G
	}
	ct = ep
	goto F
bw:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	if ef == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto j
	}
	hI = m.G39
	hJ = m.G5
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, k, hJ)
	a = m.M
	if hI != eh {
		L = eh
		goto e
	}
	hK = m.G39
	ei = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < ei {
		goto j
	}
	hL = m.G39
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = ej
	if ej != 0 {
		goto j
	}
	hM = m.G39
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
j:
	hN = m.G1
	ek = 0
	el = m.G5
	Fn8694(m, k, el, hN+106362, ek)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = ek
	v = i
	w = el
	x = j
	y = 430
	goto a
J:
	iM = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hF = m.Env.PyFloat_FromDouble(m, base.F64_sub(iM, cR))
	a = m.M
	L = hF
	goto e
by:
	cR = base.F64_convert_i32_s(ed)
	goto J
bx:
	gU = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(gU, float64(-1)) != 0 {
		cR = gU
		goto J
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		cR = float64(-1)
		goto J
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bK:
	h9 = m.Env.PyNumber_Subtract(m, k, d)
	a = m.M
	L = h9
	goto e
I:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	if et == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto k
	}
	hX = m.G39
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	if hX != ev {
		L = ev
		goto e
	}
	hY = m.G39
	ew = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ew {
		goto k
	}
	hZ = m.G39
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ex
	if ex != 0 {
		goto k
	}
	h0 = m.G39
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+106850, b+32)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
am:
	hU = m.G27
	er = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	if er == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto I
	}
	hV = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = hV
	goto e
bL:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if hT&1 == 0 {
		goto am
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if eq < 1073741824 {
		ct = eq
		goto F
	}
	goto G
bM:
	hR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hS = m.Env.PyLong_FromSsize_t(m, hR*(1-em&3)-eo)
	a = m.M
	L = hS
	goto e
bA:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = m.G27
	ib = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[100])))
	if eA != ia {
		goto bN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu&1 == 0 {
		goto bO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
	B = c
ao:
	eF = 0
	aD = Fn8696(m, l, e, eF)
	a = m.M
	if aD != 0 {
		goto bP
	}
	X = g
	Y = c
	Z = e
	aa = f
	ab = h
	ac = 0
	ad = B
	ae = 436
	af = l
	ag = i
	ah = d
	ai = j
	aj = eF
	goto i
l:
	if a4 != 0 {
		B = a4
		goto ao
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 436
	goto a
bN:
	ii = m.G25
	if eA != ii {
		goto bQ
	}
	gV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ij = m.Env.PyFloat_FromDouble(m, base.F64_add(gV, gV))
	a = m.M
	a4 = ij
	goto l
bO:
	if cu&-8 != 8 {
		goto bR
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu&2 != 0 {
		goto bS
	}
	eE = eD
bT:
	ic = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eE)<<1)
	a = m.M
	a4 = ic
	goto l
bR:
	id = m.G27
	ie = *(*int32)(unsafe.Add(a, uint32(id)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ih = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, eB, c)
	a = m.M
	a4 = ih
	goto l
bS:
	eE = 0 - eD
	goto bT
bQ:
	ik = m.Env.PyNumber_Multiply(m, eB, c)
	a = m.M
	a4 = ik
	goto l
bP:
	aE = Fn8697(m, d, aD)
	a = m.M
	if aE == 0 {
		fT = 0
		fU = B
		fV = 436
		fW = aD
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	eI = 0
	N = Fn8696(m, B, aE, eI)
	a = m.M
	if N == 0 {
		fP = aE
		fQ = B
		fR = 436
		fS = eI
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto aq
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eL {
		goto ar
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eM
	if eM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	il = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[94])))
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if eO == 0 {
		goto bU
	}
	in = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, n, eN)
	a = m.M
	O = in
bV:
	if O != 0 {
		goto bW
	}
	cv = 0
	Q = f
	R = cv
	S = cv
	T = cv
	U = 436
	V = N
	W = l
	goto c
bU:
	io = m.Env.PyObject_GetAttr(m, n, eN)
	a = m.M
	O = io
	goto bV
bW:
	eP = 0
	eQ = Fn8724(m, N, O)
	a = m.M
	if !(eP <= eQ) {
		fP = O
		fQ = eP
		fR = 436
		fS = N
		goto Y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	eV = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[95])))
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[96])))
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bJ, iq)
	a = m.M
	if eQ == 0 {
		goto bo
	}
	if C == 0 {
		goto bX
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		D = C
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW + 1
	D = C
au:
	iu = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[99])))
	iv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e0 == 0 {
		goto bY
	}
	iw = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	E = iw
bZ:
	if E != 0 {
		goto br
	}
	e1 = g
	e2 = e
	e3 = D
	e4 = 437
	e5 = l
	e6 = d
	e7 = j
	goto ac
bX:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto b0
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eX, is)
	a = m.M
	if it == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eY = Fn8575(m, bJ)
	a = m.M
	if eY == 0 {
		goto D
	}
	D = eY
	goto au
bY:
	ix = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	E = ix
	goto bZ
bs:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fb {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fb + 1
b1:
	fc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fc {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fc + 1
b2:
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fd {
		goto av
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fe
	if fe != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	a5 = cw
	ff = 3
	aF = cx
	fg = b + 80
	goto bt
bp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aw
	}
	iA = m.G20
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fn, iB)
	a = m.M
	if iC != 0 {
		goto b3
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
aw:
	fo = Fn8575(m, bJ)
	a = m.M
	if fo != 0 {
		I = fo
		goto Z
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bl:
	iG = m.Env.PyObject_GetAttr(m, I, fp)
	a = m.M
	o = iG
	goto bm
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	ft = 0
	aG = Fn8696(m, l, g, ft)
	a = m.M
	if aG == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = 0
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = ft
		goto i
	}
	P = Fn8697(m, j, aG)
	a = m.M
	if P == 0 {
		fT = 0
		fU = o
		fV = 439
		fW = aG
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	fw = 0
	aH = Fn8696(m, l, e, fw)
	a = m.M
	if aH == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = P
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = fw
		goto i
	}
	a6 = Fn8697(m, d, aH)
	a = m.M
	if a6 == 0 {
		Q = f
		R = P
		S = 0
		T = o
		U = 439
		V = aH
		W = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fx {
		goto az
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fy
	if fy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	iH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iI = m.G32
	if iH == iI {
		goto b4
	}
	a7 = o
	aI = 0
	fD = -2147483646
	fE = dC
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	fF = Fn8565(m, a7, fE, fD)
	a = m.M
	if aI == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto aA
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto aB
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if fF == 0 {
		goto b6
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fF
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
b4:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz + 1
b7:
	fA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fA + 1
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto aD
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aD:
	a7 = cz
	aI = cA
	fD = 3
	fE = b + 80
	goto b5
b6:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fX + 1
b9:
	fY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fY + 1
ca:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto aE
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	f1 = b + 80
	a8 = cB
	aJ = cC
	f2 = 2
	goto a7
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9210(m, aj)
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
	Fn9367(m)
	a = m.M
	Fn9199(m, fl+74509, ai, fl+3054)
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
	hj = Fn9366(m)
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
	hn = m.Env.PyErr_Format(m, hm, hk+55352, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3 + 57760
	gi = m.G17
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, c3+67446, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ + 59187
	fE = m.G17
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, bZ+67446, b)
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
	m.Env.PyErr_SetString(m, ft, fr+38840)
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[101])))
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
	fJ = Fn9359(m, L, F)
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
	Fn9358(m, l1, w, Q, x)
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
	fY = Fn9223(m, cp, fX)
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
	bx = ga + 29262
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
	f6 = m.Env.PyErr_Format(m, f5, f3+106534, b+80)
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
	cI = 29262
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH + cI
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, cH+55352, b+96)
	a = m.M
	ae = a6
	af = cG
	goto f
bk:
	cI = 107070
	goto bl
bf:
	cR = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	gc = m.G1
	if cR == 0 {
		bx = gc + 107070
		by = 1
		goto u
	}
	cS = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cS
	gd = m.G1
	if cS == 0 {
		bx = gd + 29262
		by = 2
		goto u
	}
	ge = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gf = Fn9363(m, ge, 3)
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
	v = Fn9192(m, ac, da, db)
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH + 59187
	gI = m.G17
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, dH+67446, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec + 59187
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ec+67446, b+48)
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
	gN = Fn9359(m, S, G)
	a = m.M
	bh = gN
aw:
	if bh == 0 {
		goto k
	}
P:
	dV = m.G1
	Fn9199(m, dV+74473, 453, dV+3054)
	a = m.M
	Fn9373(m, l1, b+152, b+148, b+144)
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
	ed = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[103])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[104])))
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
	g9 = m.Env.PyErr_Format(m, g8, en+67446, b+64)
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
	U = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[105])))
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
	eE = Fn9365(m, l0, aH, b+156)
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
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, O, aN, t, P, C, Q, D, R, aO, aP, E, S, F, T int32
	var u, aQ, aR, aS, aT, aU, U, G, H, V, aV, W, X, I, l, n int32
	var aW, aX, aY, aZ, Y, a0, Z, d, c, a1, aa, a2, a3, g, ab, J int32
	var ac, ad, ae, K, af, a4, ag, a5, ah, a6, a7, h, ai, aj, ak, al int32
	var L, am, a8, an, a9, ao, ba, bb, i, ap, aq, ar, as, N, at, bc int32
	var au, bd, av, be, bf, j, aw, ax, ay, az, bg, bh, v, aA, w, o int32
	var x, p, q, aB, aC, e, f, aD, aE, k, y, aF, aG, r, z, bi int32
	var bj, bk, A, aH, aI, B, aJ, aK, aL, s int32
	var bl int64
	_, _ = aS, bk
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 20555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29262
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+106450, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aL = m.G1
	Fn11792(m, aL+20532, 743, aL+1278)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 20555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106450, b+32)
	a = m.M
	goto d
v:
	r = l + 2
	goto a
w:
	r = l + 3
	goto a
g:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[108])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto x
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = a2
y:
	ab = 745
	J = 0
	if g == J {
		x = ab
		goto h
	}
	ac = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if ac < 0 {
		p = g
		q = ab
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ac != 1 {
		goto z
	}
	K = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		w = af
		o = K
		goto i
	}
	e = c
	f = K
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = f
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		k = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = k
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		s = k
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = k
	goto f
o:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto A
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
B:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if aV == 0 {
		r = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto B
	}
	I = W
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
C:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW == 0 {
		r = l
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aX != 0 {
		goto D
	}
	r = l + 1
	goto a
s:
	aT = m.G1
	aU = Fn11978(m, l3, P, b+56, b+72, l2, t, aT+20555)
	a = m.M
	if aU < 0 {
		goto d
	}
	goto o
l:
	if l2 != 2 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aO = m.G1
	aP = Fn11978(m, l3, P, b+56, b+72, l2, t, aO+20555)
	a = m.M
	if aP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
D:
	aY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aZ == 0 {
		goto w
	}
	Y = l + 4
	if Y != 2 {
		l = Y
		n = n + 16
		goto C
	}
	goto g
x:
	a3 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = a3
	goto y
b:
	Fn11751(m, p)
	a = m.M
	aB = m.G1
	Fn11792(m, aB+20532, q, aB+1278)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		k = J
		goto k
	}
	e = aC
	f = J
	goto c
h:
	p = 0
	q = x
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	e = c
	f = o
	goto c
z:
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ah == 0 {
		goto I
	}
	a6 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a6
J:
	ai = 746
	if h == 0 {
		x = ai
		goto h
	}
	aj = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if aj < 0 {
		p = h
		q = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aj != 1 {
		goto K
	}
	L = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am < 1073741824 {
		w = am
		o = L
		goto i
	}
	e = c
	f = L
	goto c
I:
	a7 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a7
	goto J
K:
	a8 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[108])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ao == 0 {
		goto L
	}
	ba = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	i = ba
M:
	ap = 747
	if i == 0 {
		x = ap
		goto h
	}
	aq = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if aq < 0 {
		p = i
		q = ap
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if aq != 1 {
		goto N
	}
	N = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if at < 1073741824 {
		w = at
		o = N
		goto i
	}
	e = c
	f = N
	goto c
L:
	bb = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	i = bb
	goto M
N:
	bc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if av == 0 {
		goto O
	}
	be = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	j = be
P:
	aw = 748
	if j == 0 {
		x = aw
		goto h
	}
	ax = m.Env.PySequence_Contains(m, c, j)
	a = m.M
	if ax < 0 {
		p = j
		q = aw
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bg = m.G14
	bh = m.G26
	if ax == 1 {
		goto Q
	}
	v = bg
R:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aA {
		e = c
		f = v
		goto c
	}
	w = aA
	o = v
	goto i
O:
	bf = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	j = bf
	goto P
Q:
	v = bh
	goto R
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cq, fR, a6, cr, bE, cs, bF, ct, fS, fT, bG, cu, bH, cv int32
	var a7, fU, fV, fW, fX, fY, cw, bI, bJ, cx, fZ, cy, cz, bK, ag, ah int32
	var f0, f1, f2, f3, cA, j, cB, f4, bL, cC, f5, f6, a8, f7, bM, cD int32
	var cE, f8, f9, a9, ba, cF, cG, ga, gb, ay, bN, cH, gc, az, cI, gd int32
	var ge, bb, bc, cJ, gf, gg, cK, cL, cM, bd, gh, cN, cO, cP, be, bO int32
	var x, cQ, e, o, h, p, i, q, d, P, c, Q, f, r, g, s int32
	var v, t, gi, gj, cR, gk, bP, cS, bQ, cT, bR, cU, bS, cV, cW, gl int32
	var gm, gn, cX, cY, cZ, c0, gp, gq, ai, gr, bT, aA, bU, c1, bV, c2 int32
	var c3, c4, c5, aB, c6, bW, bX, bY, gs, gt, bZ, c7, c8, gu, c9, gv int32
	var gw, aC, da, bf, db, dc, gx, gy, dd, gz, de, df, gA, gB, gC, gD int32
	var dg, dh, gE, gF, di, gG, dj, gH, dk, gI, gJ, dl, dm, gK, gL, dn int32
	var gM, do, dp, dq, gN, dr, ds, gO, gP, dt, gQ, du, dv, gR, gS, dw int32
	var dx, gT, dy, gU, dz, gV, dA, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, L, b0, k, dB, dC, I, g6, g7, dD, g8, g9, ha, bg, b1, dE int32
	var dF, dG, dH, dI, aD, dJ, b2, b3, b4, hb, hc, b5, dK, hd, he, b6 int32
	var dL, hf, hg, b7, R, dM, dN, S, hh, b8, dO, hi, hj, dP, hk, dQ int32
	var dR, dS, dT, dU, w, N, hl, b9, dV, hm, hn, dW, ho, dX, ca, hp int32
	var dY, hq, aE, hr, hs, dZ, d0, d1, d2, ht, d3, d4, hu, hv, hw, hx int32
	var d5, hy, hz, hA, hB, hC, cb, T, hD, cc, d6, hE, hF, d7, hG, d8 int32
	var d9, ea, eb, ec, O, aj, ed, l, K, ee, ef, eg, eh, ei, ej, hH int32
	var hI, ak, cd, ek, el, em, hJ, hK, hL, hM, hN, hO, hP, hQ, en, eo int32
	var hR, al, J, ep, eq, hS, er, hT, hU, hV, hW, aF, ce, es, et, hX int32
	var eu, hY, hZ, h0, h1, h2, ev, h3, ew, h4, aG, ex, h5, ey, ez, h6 int32
	var h7, am, cf, eA, eB, eC, h8, h9, ia, ib, ic, id, ie, ig, eD, eE int32
	var ih, an, n, eF, eG, ii, eH, eI, ij, ik, il, im, eJ, in, eK, cg int32
	var eL, eM, eN, u, io, ip, aH, ch, eO, ci, eP, eQ, eR, eS, aI, eT int32
	var eU, cj, ck, cl, iq, ir, cm, eV, eW, is, eX, it, iu, aJ, eY, bh int32
	var eZ, e0, e1, e2, e3, e4, e5, bi, bj, bk, bl, iv, cn, e6, iw, ix int32
	var bm, e7, e8, iy, co, e9, iz, iA, bn, fa, fb, fc, fd, fe, ff, fg int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, fh, fi, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fj, fk, y, z int32
	var A, B, C, D, E, F, G, H, fl, aV, aW, af, aX, aY, aZ, by int32
	var a0, a1, a2, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, bz, fC, fD, bA, fE, fF, a3, bB, iB, iC, iD, bC, fG int32
	var fH, bD, fI, fJ, fK, a4, a5 int32
	var iE, iF, iG, fL, fM, iH, iI, fN, fO int64
	var fP, cp, iJ, iK, iL, iM, iN float64
	_, _, _, _ = fW, g4, hC, iD
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	iE = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	if l3 == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto j
	}
	if a6 == 0 {
		goto Q
	}
	cr = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto R
	case 2:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 18003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 29262
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, a7+106450, b+32)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	fK = m.G1
	Fn11792(m, fK+17985, 1787, fK+1278)
	a = m.M
	a4 = 0
	a5 = b
l:
	m.G0 = a5 + 112
	return a4
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bC == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 18003
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29262
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, bB+106450, b+64)
	a = m.M
	goto j
aE:
	a3 = ag + 2
	goto e
aF:
	a3 = ag + 3
	goto e
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cB + 1
aG:
	f4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[112])))
	cC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cC {
		a8 = bL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cC + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[112])))
	a8 = f6
aH:
	f7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[113])))
	cD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cD <= 1073741823 {
		goto aI
	}
	a9 = bM
	ba = a8
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cF <= 1073741823 {
		goto aK
	}
	ay = a9
	bN = ba
aL:
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH <= 1073741823 {
		goto aM
	}
	bb = ay
	bc = ay
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G11
	if cJ == gf {
		goto aN
	}
	gg = m.G13
	if cJ != gg {
		goto aO
	}
aN:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		be = cK
		bO = cK
		x = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cL + 1
	cM = 0
	be = cM
	bO = cM
	x = j
T:
	cQ = 0
	o = bb
	p = cQ
	q = cQ
	P = a8
	Q = a9
	r = bN
	s = bc
	t = bO
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
b:
	if be != 0 {
		goto aP
	}
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gi != gj {
		goto aQ
	}
	if cR <= v {
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gk+v<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cS < 1073741824 {
		bR = bP
		cU = cS
		goto U
	}
	bS = bP
V:
	l = bS
	K = v + 1
aR:
	if h == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
aS:
	if i == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hH = m.G27
	hI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[114])))
	if ej != hH {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cd&1 == 0 {
		goto aU
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		J = ak
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek + 1
	J = ak
W:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	hS = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[115])))
	if l == er {
		goto Y
	}
	hT = m.G5
	if l == hT {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G33
	if hU != hV {
		goto aV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW != 1 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aF & 32
	es = int32(uint32(aF)>>2) & 7
	if es == 1 {
		goto aW
	}
	if es != 2 {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if aF&64 != 0 {
		goto aZ
	}
	et = 28
a0:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aG = hX
p:
	if aG != 48 {
		goto o
	}
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G27
	h7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[114])))
	if ez != h6 {
		goto a1
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf&1 == 0 {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		n = am
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
	n = am
Z:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aa
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ii = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[112])))
	if f == eH {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ij = m.G27
	if eI != ij {
		goto a3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ik&-6 != 10 {
		goto a4
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = base.B2i32(il == 1)
ac:
	if cg != 0 {
		goto ab
	}
a4:
	u = f
z:
	io = m.G5
	if c == io {
		goto ad
	}
	ip = m.G5
	if n == ip {
		goto ad
	}
	if n == c {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != ch {
		goto a5
	}
	aI = int32(uint32(aH) >> 3)
a6:
	if aI == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aI == 1 {
		goto a7
	}
	eT = aI << 2
	eU = 8
	cj = n + eT + eU
	ck = aI
	cl = c + eT + eU
a8:
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = iq - ir
	if uint32(ck) < 2 {
		aJ = cm
		goto ae
	}
	eV = -4
	if cm == 0 {
		cj = cj + eV
		ck = ck + -1
		cl = cl + eV
		goto a8
	}
	aJ = cm
ae:
	if aJ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aH&2 != 0 {
		goto a9
	}
	eY = aJ
ba:
	bh = eY
A:
	eZ = base.B2i32(0 < bh)
bb:
	if eZ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e0 + 1
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e3 + 1
bd:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	fc = n
	fd = d
	fe = n
	ff = u
	fg = u
be:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	o = fc
	p = l
	q = g
	P = fg
	Q = fe
	r = ff
	s = J
	t = K
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
	goto b
ag:
	cw = (2 - l2) & 3
	if cw == 0 {
		bK = l2
		goto bf
	}
	bI = l2
	bJ = b + 104 + l2<<2
	cx = cw
bg:
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fZ == 0 {
		a3 = bI
		goto e
	}
	cy = bI + 1
	cz = cx + -1
	if cz != 0 {
		bI = cy
		bJ = bJ + 4
		cx = cz
		goto bg
	}
	bK = cy
bf:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bK
	ah = b + 104 + bK<<2
bh:
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f0 == 0 {
		a3 = ag
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if f1 != 0 {
		goto bi
	}
	a3 = ag + 1
	goto e
aB:
	fX = m.G1
	fY = Fn11978(m, l3, cr, b+88, b+104, l2, a6, fX+18003)
	a = m.M
	if fY < 0 {
		goto j
	}
	goto ag
Q:
	if l2 != 2 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto m
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ct + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	fS = m.G1
	fT = Fn11978(m, l3, cr, b+88, b+104, l2, a6, fS+18003)
	a = m.M
	if fT < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ag
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cs {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cs + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	goto R
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if f2 == 0 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if f3 == 0 {
		goto aF
	}
	cA = ag + 4
	if cA != 2 {
		ag = cA
		ah = ah + 16
		goto bh
	}
	goto m
aI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cD + 1
	cE = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[113])))
	a9 = f9
	ba = f8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	cG = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[113])))
	gb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[112])))
	ay = ga
	bN = gb
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH + 1
	gc = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[113])))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(cI <= 1073741823) {
		bb = az
		bc = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cI + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[113])))
	bb = az
	bc = ge
	goto S
ah:
	if a2 == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto D
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fs {
		goto E
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ft
	if ft != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto F
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if bz == 0 {
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	bA = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if bA == 0 {
		a4 = aW
		a5 = af
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		a4 = aW
		a5 = af
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		a4 = aW
		a5 = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a4 = aW
	a5 = af
	goto l
a:
	fl = m.G1
	Fn11792(m, fl+17985, F, fl+1278)
	a = m.M
	aV = y
	aW = 0
	af = z
	aX = A
	aY = B
	aZ = C
	by = D
	a0 = E
	a1 = G
	a2 = H
	goto ah
f:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ac
	G = ad
	H = ae
	goto a
q:
	if aR == 0 {
		y = aK
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		goto a
	}
	U = aK
	V = aL
	W = aM
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto f
r:
	fh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fh {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fi
	if fi != 0 {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aK = ao
	aL = b
	aM = aq
	aN = ar
	aO = as
	aP = j
	aQ = at
	aR = au
	aS = av
	aT = aw
	aU = ax
	goto q
J:
	if bp == 0 {
		aK = bo
		aL = b
		aM = bq
		aN = br
		aO = bs
		aP = j
		aQ = bt
		aR = bu
		aS = bv
		aT = bw
		aU = bx
		goto q
	}
	ao = bo
	ap = bp
	aq = bq
	ar = br
	as = bs
	at = bt
	au = bu
	av = bv
	aw = bw
	ax = bx
	goto r
aO:
	bd = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bd != 0 {
		goto bn
	}
	cO = 0
bo:
	cP = 0
	bo = bb
	bp = bc
	bq = bN
	br = cP
	bs = cP
	bt = a9
	bu = cO
	bv = 1808
	bw = 0
	bx = a8
	goto J
bn:
	gh = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cN != 0 {
		be = cN
		bO = -1
		x = bd
		goto T
	}
	cO = bd
	goto bo
n:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ak
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	gp = m.G5
	gq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[114])))
	if c == gp {
		goto al
	}
	gr = m.G5
	if ai == gr {
		goto al
	}
	bT = 0
	if c == ai {
		O = j
		aj = bT
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aA != bU {
		goto bp
	}
	aB = int32(uint32(aA) >> 3)
bq:
	if aB == 0 {
		O = j
		aj = bT
		goto g
	}
	if aB == 1 {
		goto br
	}
	c6 = aB<<2 + 8
	bW = c + c6
	bX = aB
	bY = ai + c6
bs:
	gs = *(*int32)(unsafe.Add(a, uint32(bW)))
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gs - gt
	if uint32(bX) < 2 {
		aC = bZ
		goto am
	}
	c7 = -4
	if bZ == 0 {
		bW = bW + c7
		bX = bX + -1
		bY = bY + c7
		goto bs
	}
	aC = bZ
am:
	if aC == 0 {
		O = j
		aj = bT
		goto g
	}
	if aA&2 != 0 {
		goto bt
	}
	da = aC
bu:
	bf = da
K:
	db = base.B2i32(0 < bf)
bv:
	if db != 0 {
		goto bw
	}
	O = j
	aj = 0
g:
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ed {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ed + 1
bx:
	aV = e
	aW = O
	af = b
	aX = f
	aY = h
	aZ = i
	by = O
	a0 = c
	a1 = aj
	a2 = d
	goto ah
aP:
	cV = m.T0[be].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cV != 0 {
		l = cV
		K = v
		goto aR
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto n
	}
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn11815(m, cW, gm)
	a = m.M
	if gn != 0 {
		goto by
	}
	bo = e
	bp = g
	bq = f
	br = h
	bs = i
	bt = c
	bu = x
	bv = 1808
	bw = 0
	bx = d
	goto J
U:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
	bS = bR
	goto V
aQ:
	if cR <= v {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x+16+v<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		bS = bQ
		goto V
	}
	bR = bQ
	cU = cT
	goto U
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1823
	G = 0
	H = d
	goto a
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aC = gv - gw
	goto am
al:
	c8 = 0
	gu = m.Env.PyObject_RichCompare(m, c, ai, int32(4))
	a = m.M
	c9 = Fn12007(m, gu)
	a = m.M
	if c8 <= c9 {
		db = c9
		goto bv
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1822
	G = c8
	H = d
	goto a
bp:
	c1 = 3
	bV = aA & c1
	c2 = bU & c1
	if !(uint32(bV) <= uint32(c2)) {
		bf = -1
		goto K
	}
	if !(uint32(c2) <= uint32(bV)) {
		bf = 1
		goto K
	}
	c3 = 3
	c4 = int32(uint32(aA) >> (uint(c3) % 32))
	c5 = (c4 - int32(uint32(bU)>>(uint(c3)%32))) * (1 - bV)
	if c5 != 0 {
		bf = c5
		goto K
	}
	aB = c4
	goto bq
bt:
	da = 0 - aC
	goto bu
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = m.G25
	if dc != gx {
		goto bz
	}
	gy = m.G5
	if c == gy {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dd) {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = gz * (1 - dd&3)
	if de != 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df < 1073741824 {
		b0 = df
		goto M
	}
	k = d
s:
	dB = 1826
	dC = m.Env.PyObject_Size(m, j)
	a = m.M
	if dC == -1 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if I == 0 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	g6 = m.G5
	if I != g6 {
		goto bD
	}
	g7 = m.G5
	if k != g7 {
		goto an
	}
	R = 1
d:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if R == 0 {
		w = j
		goto ap
	}
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S != 0 {
		goto bE
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1827
	G = k
	H = d
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	k = d
	goto s
c:
	if L == 0 {
		goto L
	}
	k = L
	goto s
bz:
	gK = m.G27
	if dc != gK {
		goto bF
	}
	gL = m.G5
	if c == gL {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dn) {
		goto bG
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = gM * (1 - dn&3)
	if do != 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		L = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
	L = c
	goto c
bA:
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+48))
	if dg == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto t
	}
	gE = m.G39
	gF = m.G5
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, gF)
	a = m.M
	if gE != di {
		L = di
		goto c
	}
	gG = m.G39
	dj = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < dj {
		goto t
	}
	gH = m.G39
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	if dk != 0 {
		goto t
	}
	gI = m.G39
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
t:
	gJ = m.G1
	dl = 0
	dm = m.G5
	Fn12017(m, d, dm, gJ+106364, dl)
	a = m.M
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = dm
	F = 1823
	G = dl
	H = d
	goto a
O:
	iJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(cp, iJ))
	a = m.M
	L = gB
	goto c
bC:
	cp = base.F64_convert_i32_s(de)
	goto O
bB:
	fP = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(fP, float64(-1)) != 0 {
		cp = fP
		goto O
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		cp = float64(-1)
		goto O
	}
	goto L
bF:
	g5 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	L = g5
	goto c
N:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dw == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto u
	}
	gT = m.G39
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gT != dy {
		L = dy
		goto c
	}
	gU = m.G39
	dz = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dz {
		goto u
	}
	gV = m.G39
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dA
	if dA != 0 {
		goto u
	}
	gW = m.G39
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+106850, b+16)
	a = m.M
	goto L
aq:
	gQ = m.G27
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if du == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto N
	}
	gR = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	L = gR
	goto c
bG:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gP&1 == 0 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt < 1073741824 {
		b0 = dt
		goto M
	}
	k = d
	goto s
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dq) {
		goto aq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = gN * (1 - dq&3)
	if dr != 0 {
		goto bI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ds {
		k = d
		goto s
	}
	b0 = ds
	goto M
bI:
	gO = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	L = gO
	goto c
P:
	R = base.B2i32(b7 == 0)
	goto d
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b7 = hf - hg
	goto P
ar:
	dL = 0
	if dL <= b6 {
		R = b6
		goto d
	}
	bo = e
	bp = I
	bq = f
	br = h
	bs = i
	bt = c
	bu = dL
	bv = 1826
	bw = k
	bx = d
	goto J
an:
	hd = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	he = Fn12007(m, hd)
	a = m.M
	b6 = he
	goto ar
bD:
	if k == I {
		R = 1
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g8 = m.G25
	if dD == g8 {
		g9 = Fn12039(m, k, I)
		a = m.M
		b6 = g9
		goto ar
	}
	ha = m.G27
	if dD != ha {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bg != b1 {
		goto bK
	}
	aD = int32(uint32(bg) >> 3)
bL:
	if aD == 0 {
		R = 1
		goto d
	}
	if aD == 1 {
		goto bJ
	}
	dJ = aD<<2 + 8
	b2 = aD
	b3 = k + dJ
	b4 = I + dJ
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b3)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = hb - hc
	if uint32(b2) < 2 {
		b7 = b5
		goto P
	}
	dK = -4
	if b5 == 0 {
		b2 = b2 + -1
		b3 = b3 + dK
		b4 = b4 + dK
		goto bM
	}
	b7 = b5
	goto P
bK:
	dE = 3
	dF = bg & dE
	if dF != b1&dE {
		R = 0
		goto d
	}
	dG = 0
	dH = 3
	dI = int32(uint32(bg) >> (uint(dH) % 32))
	if base.B2i32(dI-int32(uint32(b1)>>(uint(dH)%32)) != dG)&base.B2i32(dF != 1) != 0 {
		R = dG
		goto d
	}
	aD = dI
	goto bL
ap:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N != 0 {
		goto bN
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1828
	G = k
	H = d
	goto a
bE:
	hh = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[116])))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		dP = b8
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dO + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[116])))
	dP = hj
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dP
	dQ = m.Env.PyNumber_InPlaceAdd(m, j, S)
	a = m.M
	if dQ == 0 {
		ao = e
		ap = S
		aq = f
		ar = h
		as = i
		at = c
		au = 0
		av = 1827
		aw = k
		ax = d
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	w = dQ
	goto ap
bN:
	hl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[116])))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dV {
		dW = b9
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV + 1
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[116])))
	dW = hn
bP:
	ho = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if ca == 0 {
		goto au
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if hp == 0 {
		goto au
	}
	dY = 1828
	hq = m.G5
	aE = m.Env.PySlice_New(m, d, k, hq)
	a = m.M
	if aE == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, w, aE, N)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if hs < 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[113])))
	if d == d3 {
		goto bQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hu = m.G27
	if d4 != hu {
		goto bR
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = hv & 1
ax:
	if cb == 0 {
		O = w
		aj = k
		goto g
	}
bQ:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto bS
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1831
	G = k
	H = d
	goto a
au:
	hy = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+10760, b)
	a = m.M
	U = e
	V = b
	W = f
	X = h
	Y = i
	Z = w
	aa = c
	ab = N
	ac = 1828
	ad = k
	ae = d
	goto f
bR:
	hw = m.G25
	if d4 == hw {
		iK = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cb = base.F64_eq(iK, float64(0))
		goto ax
	}
	hx = m.Env.PyObject_RichCompare(m, d, d3, int32(2))
	a = m.M
	d5 = Fn12007(m, hx)
	a = m.M
	if 0 <= d5 {
		cb = d5
		goto ax
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1830
	G = k
	H = d
	goto a
bS:
	hD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[116])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d6 {
		d7 = cc
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d6 + 1
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[116])))
	d7 = hF
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(hG))) = d7
	d8 = m.Env.PyNumber_Add(m, T, w)
	a = m.M
	if d8 == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = T
		ac = 1831
		ad = k
		ae = d
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	O = d8
	aj = k
	goto g
h:
	if al != 0 {
		J = al
		goto W
	}
	ao = e
	ap = g
	aq = f
	ar = l
	as = g
	at = c
	au = x
	av = 1808
	aw = 0
	ax = d
	goto r
bU:
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if el != 0 {
		goto bV
	}
	eo = en
bW:
	hR = m.Env.PyLong_FromLong(m, eo+1)
	a = m.M
	al = hR
	goto h
aT:
	hO = m.G25
	if ej != hO {
		goto bX
	}
	iL = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	al = hP
	goto h
aU:
	el = cd & 2
	em = int32(uint32(cd) >> 3)
	if em == 1 {
		goto bU
	}
	if em != 2 {
		goto bY
	}
	iF = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fL = iF<<30 | iG
	if el != 0 {
		goto bZ
	}
	fM = fL
b0:
	hJ = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	al = hJ
	goto h
bY:
	hK = m.G27
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	al = hN
	goto h
bZ:
	fM = 0 - fL
	goto b0
bX:
	hQ = m.Env.PyNumber_Add(m, g, ak)
	a = m.M
	al = hQ
	goto h
bV:
	eo = 0 - en
	goto bW
o:
	iv = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[113])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		bm = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[113])))
	bm = ix
b1:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	iy = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[112])))
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		bn = co
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[112])))
	bn = iA
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fc = bm
	fd = f
	fe = c
	ff = bn
	fg = d
	goto be
v:
	ao = bi
	ap = J
	aq = bj
	ar = l
	as = g
	at = c
	au = x
	av = bk
	aw = bl
	ax = d
	goto r
aV:
	ex = 0
	h5 = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn12007(m, h5)
	a = m.M
	if ex <= ey {
		goto b3
	}
	bi = e
	bj = f
	bk = 1809
	bl = ex
	goto v
aX:
	if ce == 0 {
		goto b4
	}
	if aF&64 != 0 {
		goto b5
	}
	ev = 28
b6:
	ew = l + ev
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = h4
	goto p
aY:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	aG = h2
	goto p
aW:
	if ce == 0 {
		goto b8
	}
	if aF&64 != 0 {
		goto b9
	}
	eu = 28
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aG = hY
	goto p
aZ:
	et = 20
	goto a0
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	aG = h0
	goto p
b9:
	eu = 20
	goto ca
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = h3
	goto b7
b5:
	ev = 20
	goto b6
b3:
	if ey == 0 {
		goto o
	}
	goto Y
i:
	if an != 0 {
		n = an
		goto Z
	}
	bi = e
	bj = f
	bk = 1810
	bl = 0
	goto v
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eB != 0 {
		goto cc
	}
	eE = eD
cd:
	ih = m.Env.PyLong_FromLong(m, eE+1)
	a = m.M
	an = ih
	goto i
a1:
	id = m.G25
	if ez != id {
		goto ce
	}
	iM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(iM, float64(1)))
	a = m.M
	an = ie
	goto i
a2:
	eB = cf & 2
	eC = int32(uint32(cf) >> 3)
	if eC == 1 {
		goto cb
	}
	if eC != 2 {
		goto cf
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fN = iH<<30 | iI
	if eB != 0 {
		goto cg
	}
	fO = fN
ch:
	h8 = m.Env.PyLong_FromLongLong(m, fO+1)
	a = m.M
	an = h8
	goto i
cf:
	h9 = m.G27
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	an = ic
	goto i
cg:
	fO = 0 - fN
	goto ch
ce:
	ig = m.Env.PyNumber_InPlaceAdd(m, e, am)
	a = m.M
	an = ig
	goto i
cc:
	eE = 0 - eD
	goto cd
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		u = g
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		u = g
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto z
a3:
	im = m.G25
	if eI == im {
		iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cg = base.F64_eq(iN, float64(-1))
		goto ac
	}
	eJ = 0
	in = m.Env.PyObject_RichCompare(m, f, eH, int32(2))
	a = m.M
	eK = Fn12007(m, in)
	a = m.M
	if eJ <= eK {
		cg = eK
		goto ac
	}
	bi = n
	bj = f
	bk = 1811
	bl = eJ
	goto v
a7:
	it = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = it - iu
	goto ae
ad:
	eW = 0
	is = m.Env.PyObject_RichCompare(m, n, c, int32(4))
	a = m.M
	eX = Fn12007(m, is)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bb
	}
	bi = n
	bj = u
	bk = 1814
	bl = eW
	goto v
a5:
	eO = 3
	ci = aH & eO
	eP = ch & eO
	if !(uint32(ci) <= uint32(eP)) {
		bh = -1
		goto A
	}
	if !(uint32(eP) <= uint32(ci)) {
		bh = 1
		goto A
	}
	eQ = 3
	eR = int32(uint32(aH) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(ch)>>(uint(eQ)%32))) * (1 - ci)
	if eS != 0 {
		bh = eS
		goto A
	}
	aI = eR
	goto a6
a9:
	eY = 0 - aJ
	goto ba
}
