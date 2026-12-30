//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p82"
	"unsafe"
)

func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dF, b, a3, W, a4, ax, a5, ay, a6, az, a7, dG, dH, aA, a8 int32
	var aB, a9, aC, ba, X, dI, dJ, dK, dL, dM, bb, bc, aD, aE, dN, aF int32
	var aG, v, w, dO, dP, dQ, dR, bd, be, G, r, d, dS, aH, dT, H int32
	var bf, bg, dU, dV, dW, bh, j, dX, dY, aI, aJ, bi, bj, bk, bl, bm int32
	var I, x, bn, g, bo, bp, bq, br, dZ, d0, d1, d2, bs, bt, bu, bv int32
	var bw, bx, d3, aK, d4, J, by, bz, d5, d6, d7, bA, d8, bB, d9, bC int32
	var ea, eb, s, bD, bE, bF, bG, ec, bH, ed, bI, ee, ef, t, bJ, bK int32
	var bL, p, bM, eg, aL, eh, K, bN, bO, ei, ej, ek, bP, u, bQ, bR int32
	var bS, bT, bU, bV, bW, el, aM, em, L, bX, bY, en, eo, ep, bZ, eq int32
	var b0, er, b1, es, et, f, b2, b3, b4, eu, ev, c, b5, aN, b6, b7 int32
	var b8, b9, ew, ex, ey, aO, Y, ca, cb, cc, cd, N, ce, cf, q, ez int32
	var cg, ch, eA, eB, y, ci, cj, eC, ck, cl, cm, eD, aP, eE, O, cn int32
	var co, eF, eG, eH, cp, k, eI, eJ, aQ, aR, cq, cr, cs, ct, cu, P int32
	var z, cv, cw, cx, cy, cz, cA, aS, aT, cB, h, eK, cC, eL, cD, eM int32
	var eN, l, Z, cE, eO, eP, aU, aV, cF, cG, cH, cI, A, Q, cJ, cK int32
	var eQ, eR, aa, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ab, aW, aX, aY int32
	var ac, ad, ae, af, cU, cV, n, eS, cW, eT, cX, eU, eV, o, cY, ag int32
	var ah, ai, aj, cZ, c0, c1, c2, eW, eX, aZ, a0, c3, c4, c5, c6, B int32
	var R, c7, c8, eY, eZ, ak, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, C, D, E, al, am, an, dk, dl, ao, S, dm, ap, a1, F, T int32
	var dn, do, dp, dq, e, dr, i, aq, ds, dt, ar, du, dv, as, dw, dx int32
	var U, at, e0, e1, e2, au, dy, dz, av, dA, dB, aw, dC, dD, dE, V int32
	var e3, e4 int64
	_, _ = dK, e2
	a2 = 0
	dF = m.G0
	b = dF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == a2 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto x
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 60129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27538
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+124398, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dE = m.G1
	Fn2443(m, dE+60093, 313, dE+3187)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 60129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27538
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, at+124398, b+32)
	a = m.M
	goto d
ap:
	U = w + 2
	goto c
aq:
	U = w + 3
	goto c
ar:
	U = l2 + aE
	goto c
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if H == 0 {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		j = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	j = H
A:
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G12
	if dX == dY {
		goto at
	}
	bm = b + 84
	I = j
	x = 0
	bn = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	g = Fn2432(m, I, bm, bn)
	a = m.M
	if x == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	dZ = m.G18
	if g == dZ {
		goto C
	}
	d0 = m.G17
	if g == d0 {
		goto C
	}
	d1 = m.G5
	if g != d1 {
		goto av
	}
C:
	d2 = m.G18
	bu = base.B2i32(g == d2)
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if bu != 0 {
		goto ax
	}
	bx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aK, d4)
	a = m.M
	if J == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		n = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = by + 1
	n = J
E:
	eS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[8])))
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cX == 0 {
		goto az
	}
	eU = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, n, cW)
	a = m.M
	o = eU
aA:
	if o != 0 {
		goto aB
	}
	cY = 0
	ag = n
	ah = 338
	ai = cY
	aj = cY
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		C = ah
		D = ai
		E = aj
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 == 0 {
		dg = ag
		dh = ah
		di = ai
		dj = aj
		goto F
	}
	C = ah
	D = ai
	E = aj
h:
	if E == 0 {
		ao = C
		S = D
		goto n
	}
	al = C
	am = D
	an = E
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		ao = al
		S = am
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		ao = al
		S = am
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = al
	S = am
n:
	dm = m.G1
	Fn2443(m, dm+60093, ao, dm+3187)
	a = m.M
	ap = 0
	if S == ap {
		i = ap
		goto b
	}
	a1 = ap
	F = ap
	T = S
G:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	if F == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	i = a1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		V = i
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		V = i
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		V = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	V = i
	goto f
I:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aG = l2
		goto aE
	}
	aD = b + 64 + l2<<2
	aE = 0
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dN == 0 {
		goto ar
	}
	aF = aE + 1
	if bc^aF != 3 {
		aD = aD + 4
		aE = aF
		goto aF
	}
	aG = l2 + aF
aE:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 64 + aG<<2
	w = aG
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if dO == 0 {
		U = w
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dP != 0 {
		goto aH
	}
	U = w + 1
	goto c
am:
	dL = m.G1
	dM = Fn2528(m, l3, a4, b+80, b+64, l2, W, dL+60129)
	a = m.M
	if dM < 0 {
		goto d
	}
	goto I
x:
	if l2 != 3 {
		goto ao
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto g
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	dG = m.G1
	dH = Fn2528(m, l3, a4, b+80, b+64, l2, W, dG+60129)
	a = m.M
	if dH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto I
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto y
an:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto z
aH:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dR == 0 {
		goto aq
	}
	bd = w + 4
	if bd != 3 {
		v = v + 16
		w = bd
		goto aG
	}
	goto g
J:
	i = 0
	goto b
a:
	dr = m.G1
	Fn2443(m, dr+60093, e, dr+3187)
	a = m.M
	goto J
m:
	e = 337
	goto a
as:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aO
	}
	dU = m.G22
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bh = Fn2446(m, aH)
	a = m.M
	if bh == 0 {
		goto m
	}
	j = bh
	goto A
at:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bm = b + 80
	I = aI
	x = aJ
	bn = 3
	goto au
F:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	C = dh
	D = di
	E = dj
	goto h
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G12
	if eW == eX {
		goto aR
	}
	B = 0
	R = o
	c7 = b + 80 | 4
	c8 = -2147483645
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	ak = Fn2432(m, R, c7, c8)
	a = m.M
	if B == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	if ak != 0 {
		goto aT
	}
	e = 338
	goto a
N:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		C = ad
		D = ae
		E = af
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		C = ad
		D = ae
		E = af
		goto h
	}
	dg = ac
	dh = ad
	di = ae
	dj = af
	goto F
s:
	ac = aW
	ad = aX
	ae = aY
	af = 0
	goto N
av:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aw
	}
	aW = g
	aX = 337
	aY = bs
	goto s
ax:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[10])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bC == 0 {
		goto aU
	}
	ea = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	s = ea
aV:
	if s != 0 {
		goto aW
	}
	e = 343
	goto a
ay:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	d5 = m.G22
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bz, d6)
	a = m.M
	if d7 != 0 {
		goto aX
	}
	e = 338
	goto a
O:
	bA = Fn2446(m, aK)
	a = m.M
	if bA != 0 {
		n = bA
		goto E
	}
	e = 338
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	eb = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	s = eb
	goto aV
aW:
	bD = 0
	bE = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bE < bD {
		ab = s
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bE != 0 {
		goto Q
	}
	ec = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[10])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bI == 0 {
		goto aY
	}
	ee = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	t = ee
aZ:
	if t != 0 {
		goto a0
	}
	e = 343
	goto a
i:
	aW = ab
	aX = 343
	aY = bD
	goto s
t:
	eK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[8])))
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cD == 0 {
		goto a1
	}
	eM = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	l = eM
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto a3
	}
	if 1073741823 < Z {
		goto R
	}
	cE = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G12
	if eO == eP {
		goto a4
	}
	A = 0
	Q = l
	cJ = b + 84
	cK = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	aa = Fn2432(m, Q, cJ, cK)
	a = m.M
	if A == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if aa != 0 {
		goto a6
	}
	e = 344
	goto a
Q:
	eq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[10])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b1 == 0 {
		goto a7
	}
	es = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	f = es
a8:
	b2 = 346
	if f == 0 {
		e = b2
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
a9:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto v
	}
	aN = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		b7 = aN
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6
ba:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		e = b2
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bb:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aO = 0
	Y = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), aO)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if Y != 0 {
		goto bc
	}
	aS = 347
	aT = aO
U:
	cB = m.G1
	Fn2443(m, cB+60093, aS, cB+3187)
	a = m.M
	a1 = 0
	F = aT
	T = c
	goto G
aY:
	ef = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	t = ef
	goto aZ
a0:
	bJ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bJ == -1 {
		ab = t
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto V
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	p = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	if p == 0 {
		e = 343
		goto a
	}
	bM = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[5])))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[14])))
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aL, eh)
	a = m.M
	if K == 0 {
		goto bd
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		u = K
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bN + 1
	u = K
W:
	bQ = 0
	bR = Fn2568(m, p, u)
	a = m.M
	if bQ <= bR {
		goto be
	}
	ac = p
	ad = 343
	ae = bQ
	af = u
	goto N
bd:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bf
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bO, ej)
	a = m.M
	if ek == 0 {
		ab = p
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bP = Fn2446(m, aL)
	a = m.M
	if bP == 0 {
		ab = p
		goto i
	}
	u = bP
	goto W
be:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if bR == 0 {
		goto Q
	}
	bW = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7])))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, el, aM, em)
	a = m.M
	if L == 0 {
		goto bg
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		h = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bX + 1
	h = L
	goto t
bg:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Z
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bY, eo)
	a = m.M
	if ep != 0 {
		goto bh
	}
	e = 344
	goto a
Z:
	bZ = Fn2446(m, aM)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto t
	}
	e = 344
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a7:
	et = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	f = et
	goto a8
bc:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		aS = 348
		aT = aO
		goto U
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = G
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aW = N
		aX = 348
		aY = c
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(ez))) = N
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bk:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	y = m.Env.PyObject_VectorcallMethod(m, eB, b+80, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if y == 0 {
		al = 348
		am = c
		an = q
		goto aD
	}
	eC = m.Env.PyList_Extend(m, q, y)
	a = m.M
	if !(0 <= eC) {
		ag = y
		ah = 348
		ai = c
		aj = q
		goto aC
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cm = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[16])))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aP, eE)
	a = m.M
	if O == 0 {
		goto bl
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		k = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cn + 1
	k = O
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = m.G12
	if eI == eJ {
		goto bm
	}
	cu = b + 84
	P = k
	z = 0
	cv = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	cw = Fn2432(m, P, cu, cv)
	a = m.M
	if z == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if cw != 0 {
		a1 = cw
		F = q
		T = c
		goto G
	}
af:
	aS = 349
	aT = q
	goto U
bl:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bo
	}
	eF = m.G22
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, co, eG)
	a = m.M
	if eH == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cp = Fn2446(m, aP)
	a = m.M
	if cp == 0 {
		goto af
	}
	k = cp
	goto ad
bm:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cq {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq + 1
bp:
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cr + 1
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	cu = b + 80
	P = aQ
	z = aR
	cv = 2
	goto bn
a1:
	eN = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	l = eN
	goto a2
a3:
	if 1073741823 < Z {
		goto ah
	}
	cS = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	cT = m.G1
	Fn2443(m, cT+60093, 344, cT+3187)
	a = m.M
	goto J
a4:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cF + 1
br:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG + 1
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	A = aV
	Q = aU
	cJ = b + 80
	cK = 2
	goto a5
a6:
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
	i = d
	goto b
az:
	eV = m.Env.PyObject_GetAttr(m, n, cW)
	a = m.M
	o = eV
	goto aA
aR:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3 + 1
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
bu:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	B = a0
	R = aZ
	c7 = b + 80
	c8 = 4
	goto aS
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	i = d
	goto b
}
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aP, dV, aQ, aR, bi, dW, dX, bj, dY, bk, dZ, bl, aS, bm int32
	var d0, bn, d1, bo, aT, bp, d2, bq, d3, br, aU, d4, au, d5, d6, d7 int32
	var av, bs, bt, aV, bu, d8, aw, d9, bv, ea, eb, ec, bw, ed, bx, by int32
	var aW, aX, ax, d, bz, bA, ee, ef, J, bB, ay, eg, eh, ei, az, bC int32
	var bD, aA, bE, bF, aB, bG, bH, bI, ej, ek, e, bJ, S, bK, bL, aY int32
	var el, em, en, v, aZ, bM, eo, bN, bO, ep, f, bP, T, h, U, bQ int32
	var bR, bS, eq, er, K, bT, es, et, c, V, bU, bV, bW, eu, a0, ev int32
	var W, bX, bY, ew, ex, ey, bZ, r, ez, b0, eA, b1, eB, eC, s, b2 int32
	var b3, b4, eD, eE, a1, a2, b5, b6, b7, b8, b9, X, ca, L, o, cb int32
	var cc, cd, ce, t, a3, eF, eG, eH, eI, cf, cg, ch, ci, eJ, cj, eK int32
	var eL, Y, Z, ck, cl, a4, a5, cm, cn, aC, w, z, aD, p, co, cp int32
	var cq, cr, eM, eN, eO, eP, cs, ct, cu, cv, eQ, cw, eR, cx, eS, eT int32
	var a6, cy, cz, n, eU, eV, cA, eW, cB, eX, eY, a7, cC, cD, g, cE int32
	var eZ, a8, e0, aa, cF, cG, e1, e2, e3, cH, q, e4, e5, N, A, cI int32
	var cJ, cK, cL, e6, cM, a9, e7, cN, B, cO, cP, ab, ac, cQ, O, cR int32
	var cS, cT, cU, cV, cW, cX, e8, e9, ad, ae, cY, cZ, ba, bb, c0, c1 int32
	var x, aE, u, aF, fa, C, c2, aG, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, bc, bd, de, df, be, aH, bf, bg, bh, dg, dh, D, E int32
	var F, G, di, dj, aI, aJ, aK, i, j, k, l, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, P, H, Q, R, af, dw, dx, dy, ag int32
	var ah, ai, aj, ak, al, am, dz, dA, an, ao, ap, aq, ar, as, dB, dC int32
	var dD, dE, dF, dG, dH, dI, I, y, dJ, dK, aL, dL, dM, aM, dN, dO int32
	var aN, dP, dQ, aO, dR, dS, at int32
	var dT, fb, fc int64
	_, _ = d7, ei
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fb = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == 0 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto h
	}
	if aQ == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 82664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 124857
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ay+124398, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	bI = m.G1
	Fn4792(m, bI+82633, 123, bI+1970)
	a = m.M
	at = 0
e:
	m.G0 = b + 112
	return at
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		at = y
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dR {
		at = y
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dS
	if dS != 0 {
		at = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	at = y
	goto e
am:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	e = Fn4788(m, J, ek)
	a = m.M
	if e != 0 {
		goto an
	}
	bJ = 0
	ds = J
	dt = bJ
	du = bJ
	dv = 141
ao:
	P = 0
	H = ds
	Q = dt
	R = du
	af = dv
f:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	dy = m.G1
	Fn4792(m, dy+82633, af, dy+1970)
	a = m.M
	ag = 0
	if e == ag {
		an = P
		ao = d
		ap = ag
		aq = Q
		ar = R
		as = ag
		goto ap
	}
	ah = P
	ai = d
	aj = Q
	ak = R
	al = ag
	am = ag
g:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dz {
		goto H
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	if dA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	an = ah
	ao = ai
	ap = al
	aq = aj
	ar = ak
	as = am
ap:
	if ar == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	if aq == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	if an == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	if as == 0 {
		I = ao
		y = ap
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dH {
		I = ao
		y = ap
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dI
	if dI != 0 {
		I = ao
		y = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	I = ao
	y = ap
	goto b
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aq:
	bA = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[21])))
	J = Fn4787(m, ef, b+64, 1)
	a = m.M
	if J != 0 {
		goto am
	}
	bB = m.G1
	Fn4792(m, bB+82633, 141, bB+1970)
	a = m.M
	I = d
	y = 0
	goto b
D:
	if l2 != 1 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	d8 = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(d8)))
	if aw < 1073741824 {
		goto as
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
I:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bw {
		goto at
	}
	ed = m.G18
	*(*int32)(unsafe.Add(a, uint32(ed))) = bw + 1
at:
	bx = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = m.G5
	aW = by
	aX = by
	ax = bx
	goto r
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
E:
	dW = m.G1
	dX = Fn4833(m, l3, l1+l2<<2, b+64, b+96, l2, aQ, dW+82664)
	a = m.M
	if dX < 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj != 0 {
		aS = bj
		goto au
	}
	dY = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bk {
		goto av
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bk + 1
av:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	aS = bl
au:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		aT = bm
		goto aw
	}
	d0 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bn {
		goto ax
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bn + 1
ax:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	aT = bo
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp != 0 {
		aU = bp
		goto ay
	}
	d2 = m.G18
	bq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bq {
		goto az
	}
	d3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d3))) = bq + 1
az:
	br = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	aU = br
ay:
	if l2 != 0 {
		aW = aS
		aX = aT
		ax = aU
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d4 != 0 {
		aW = aS
		aX = aT
		ax = aU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 82664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 124857
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, au+124398, b+32)
	a = m.M
	goto h
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	goto E
as:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if aw == 1073741823 {
		goto I
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = aw + 2
	goto I
an:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	aY = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	v = Fn4787(m, en, b+64, 2)
	a = m.M
	if v != 0 {
		goto aB
	}
	aZ = 0
	dl = aZ
	dm = d
	dn = 144
	do = aZ
	dp = aZ
	dq = 0
aC:
	dr = m.G1
	Fn4792(m, dr+82633, dn, dr+1970)
	a = m.M
	ah = dl
	ai = dm
	aj = do
	ak = dp
	al = 0
	am = dq
	goto g
aB:
	bM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[23])))
	bN = 144
	bO = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[22])))
	f = Fn4788(m, v, ep)
	a = m.M
	if f == 0 {
		bP = 0
		P = bO
		H = v
		Q = bP
		R = bP
		af = bN
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	if T == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	h = Fn4788(m, v, eo)
	a = m.M
	if h == 0 {
		P = bO
		H = v
		Q = 0
		R = f
		af = bN
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	if U == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bS = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[26])))
	K = Fn4787(m, er, b+64, 1)
	a = m.M
	if K != 0 {
		goto aD
	}
	bT = 0
	i = bT
	j = d
	k = bT
	l = 145
a:
	dk = m.G1
	Fn4792(m, dk+82633, l, dk+1970)
	a = m.M
	ah = i
	ai = j
	aj = h
	ak = f
	al = 0
	am = k
	goto g
aD:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[25])))
	c = Fn4788(m, K, et)
	a = m.M
	if c == 0 {
		ds = K
		dt = h
		du = f
		dv = 145
		goto ao
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	if V == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[27])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[28])))
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eu, a0, ev)
	a = m.M
	if W == 0 {
		goto aE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		r = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	r = W
M:
	ez = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[29])))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b1 == 0 {
		goto aF
	}
	eB = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, r, b0)
	a = m.M
	s = eB
aG:
	if s != 0 {
		goto aH
	}
	b2 = 0
	be = d
	aH = r
	bf = b2
	bg = 147
	bh = b2
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if bh != 0 {
		D = be
		E = bf
		F = bg
		G = bh
		goto c
	}
	aI = be
	aJ = bf
	aK = bg
w:
	i = c
	j = aI
	k = aJ
	l = aK
	goto a
O:
	i = c
	j = d
	k = 0
	l = 147
	goto a
aE:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aJ
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bY, ex)
	a = m.M
	if ey == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bZ = Fn4794(m, a0)
	a = m.M
	if bZ == 0 {
		goto O
	}
	r = bZ
	goto M
aF:
	eC = m.Env.PyObject_GetAttr(m, r, b0)
	a = m.M
	s = eC
	goto aG
c:
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		aI = D
		aJ = E
		aK = F
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		aI = D
		aJ = E
		aK = F
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aI = D
	aJ = E
	aK = F
	goto w
aK:
	D = g
	E = 0
	F = 151
	G = q
	goto c
aH:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G12
	if eD == eE {
		goto aL
	}
	b9 = b + 68
	X = s
	ca = -2147483647
	L = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	o = Fn4813(m, X, b9, ca)
	a = m.M
	if L == 0 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	t = 0
	a3 = 147
	if o == t {
		i = c
		j = d
		k = t
		l = a3
		goto a
	}
	eF = m.G18
	if o == eF {
		goto R
	}
	eG = m.G17
	if o == eG {
		goto R
	}
	eH = m.G5
	if o != eH {
		goto aN
	}
R:
	eI = m.G18
	cg = base.B2i32(o == eI)
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if cg == 0 {
		goto T
	}
	eJ = m.Env.PyObject_IsSubclass(m, d, f)
	a = m.M
	switch eJ + 1 {
	case 0:
		i = c
		j = d
		k = t
		l = a3
		goto a
	case 1:
		goto T
	default:
	}
aP:
	eQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cx == 0 {
		goto aQ
	}
	eS = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	a6 = eS
aR:
	if a6 != 0 {
		goto aS
	}
	i = c
	j = d
	k = t
	l = 148
	goto a
aL:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	b9 = b + 64
	X = a1
	ca = 2
	L = a2
	goto aM
aN:
	cf = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto aO
	}
	P = c
	H = o
	Q = h
	R = f
	af = 147
	goto f
V:
	eU = m.Env.PyObject_IsInstance(m, n, h)
	a = m.M
	switch eU + 1 {
	case 0:
		i = c
		j = n
		k = t
		l = 149
		goto a
	case 1:
		g = n
		goto W
	default:
	}
	eV = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cB == 0 {
		goto aV
	}
	eX = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	a7 = eX
aW:
	if a7 != 0 {
		goto aX
	}
	i = c
	j = n
	k = t
	l = 150
	goto a
T:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aY:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G12
	if eK == eL {
		goto aZ
	}
	aC = b + 68
	w = 0
	z = c
	aD = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	p = Fn4813(m, z, aC, aD)
	a = m.M
	if w == 0 {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	if p != 0 {
		goto a0
	}
	i = c
	j = d
	k = 0
	l = a3
	goto a
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl + 1
a2:
	a4 = 2
	a5 = b + 64
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		aC = a5
		w = Z
		z = Y
		aD = a4
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		aC = a5
		w = Z
		z = Y
		aD = a4
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = a5
	w = Z
	z = Y
	aD = a4
	goto y
a0:
	eM = m.G18
	if p == eM {
		goto Y
	}
	eN = m.G17
	if p == eN {
		goto Y
	}
	eO = m.G5
	if p != eO {
		goto a3
	}
Y:
	eP = m.G18
	ct = base.B2i32(p == eP)
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if ct == 0 {
		n = d
		goto V
	}
	goto aP
a3:
	cs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cs {
		ct = cs
		goto a4
	}
	P = c
	H = p
	Q = h
	R = f
	af = 147
	goto f
aQ:
	eT = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	a6 = eT
	goto aR
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	n = a6
	goto V
W:
	cE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[27])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[32])))
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, a8, e0)
	a = m.M
	if aa == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		q = aa
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF + 1
	q = aa
ab:
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e5 = m.G12
	if e4 != e5 {
		goto a6
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cI + 1
a7:
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ + 1
a8:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	e6 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[33])))
	if cM == 0 {
		goto a9
	}
	B = cM
	cO = b + 64
	cP = 2
	ab = N
	ac = A
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
bb:
	O = m.Env.PyObject_Vectorcall(m, ab, cO, cP, B)
	a = m.M
	if ac == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if O != 0 {
		goto bc
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
aV:
	eY = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	a7 = eY
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	g = a7
	goto W
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ag
	}
	e1 = m.G22
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cG, e2)
	a = m.M
	if e3 != 0 {
		goto bd
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
ag:
	cH = Fn4794(m, a8)
	a = m.M
	if cH != 0 {
		q = cH
		goto ab
	}
	i = c
	j = g
	k = t
	l = 151
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
be:
	be = g
	aH = x
	bf = O
	bg = 153
	bh = u
	goto aI
a9:
	bc = 0
	bd = 151
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de <= 1073741823 {
		goto bf
	}
	D = g
	E = bc
	F = bd
	G = N
	goto c
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	e7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[33])))
	if cN == a9 {
		goto aK
	}
	B = cN
	cO = b + 68
	cP = -2147483647
	ab = q
	ac = a9
	goto ba
bc:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bg:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G12
	if e8 == e9 {
		goto bh
	}
	x = e
	aE = b + 64 | 4
	u = 0
	aF = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	fa = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[34])))
	if C == 0 {
		goto be
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c2 + 1
bi:
	aG = m.Env.PyObject_Vectorcall(m, x, aE, aF, C)
	a = m.M
	if u == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	if aG != 0 {
		goto bj
	}
	dl = c
	dm = g
	dn = 153
	do = h
	dp = f
	dq = O
	goto aC
bh:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ + 1
bl:
	ba = 2
	bb = b + 64
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		x = ad
		aE = bb
		u = ae
		aF = ba
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		x = ad
		aE = bb
		u = ae
		aF = ba
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	x = ad
	aE = bb
	u = ae
	aF = ba
	goto B
bj:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	db = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if !(dc <= 1073741823) {
		ah = c
		ai = g
		aj = h
		ak = f
		al = db
		am = O
		goto g
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	ah = c
	ai = g
	aj = h
	ak = f
	al = dd
	am = O
	goto g
bf:
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = df
	if df != 0 {
		D = g
		E = bc
		F = bd
		G = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = g
	E = bc
	F = bd
	G = N
	goto c
}
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, en, b, aV, aW, aX, bz, aY, bA, aZ, bB, a0, bC, eo, ep, bD int32
	var eq, bE, er, bF, F, es, a1, et, a2, eu, a3, ev, a4, bG, a5, bH int32
	var a6, bI, a7, bJ, ew, bK, ex, bL, au, ey, ez, eA, o, eB, c, eC int32
	var G, bM, eD, eE, d, bN, bO, bP, bQ, eF, eG, bR, bS, av, bT, eH int32
	var bU, a8, bV, bW, W, eI, eJ, eK, eL, bX, bY, eM, eN, eO, aw, bZ int32
	var a9, b0, b1, b2, ba, X, Y, b3, b4, e, b5, b6, eP, bb, s, Z int32
	var b7, eQ, eR, aa, b8, b9, ca, cb, cc, h, i, cd, eS, bc, eT, ab int32
	var ce, cf, eU, eV, eW, cg, l, eX, ch, eY, ci, eZ, e0, f, H, cj int32
	var ck, cl, bd, e1, e2, j, cm, cn, co, e3, e4, e5, e6, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, be, cy, cz, cA, bf, p, e7, cB, e8, cC int32
	var e9, fa, g, bg, bh, cD, fb, bi, fc, ac, cE, cF, fd, fe, ff, cG int32
	var k, fg, cH, fh, cI, fi, fj, I, cJ, fk, fl, bj, bk, cK, cL, cM int32
	var cN, ad, cO, cP, J, q, cQ, cR, cS, cT, cU, cV, cW, fm, cX, fn int32
	var cY, fo, fp, r, cZ, c0, fq, c1, fr, c2, fs, ft, t, fu, fv, bl int32
	var bm, c3, c4, c5, c6, c7, K, c8, u, fw, v, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, w, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, ae, af, ag, ah, ai, dA, dB, dC, fx int32
	var dD, dE, fy, fz, fA, x, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var L, N, O, P, Q, R, S, T, U, V, dF, dG, aj, ak, al, am int32
	var an, ao, ap, aq, y, dH, dI, ax, ay, az, aA, aB, aC, aD, aE, dJ int32
	var dK, z, A, B, ar, as, aF, C, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, bx, aG, aH, aI, dU, dV, D, E, dW, dX, dY, dZ, d0, n, aJ int32
	var d1, d2, aK, d3, d4, aL, d5, d6, aM, d7, d8, aN, d9, ea, aO, aP int32
	var fB, fC, fD, aQ, eb, ec, aR, ed, ee, aS, ef, eg, aT, eh, ei, aU int32
	var ej, ek, el, at int32
	var em, fE, fF, fG int64
	_, _, _, _, _ = eA, eL, eO, fA, fD
	by = 0
	en = m.G0
	b = en - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	aV = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fG
	if l3 == by {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto i
	}
	if aW == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 84598
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au + 27538
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, au+124398, b+48)
	a = m.M
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ej {
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ek
	if ek != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
m:
	el = m.G1
	Fn5680(m, el+84547, 1281, el+3791)
	a = m.M
	at = 0
e:
	m.G0 = b + 176
	return at
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP + 84598
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP + 27538
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aP+124398, b+80)
	a = m.M
	goto i
a:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eC
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	d = m.Env.PyObject_VectorcallMethod(m, eE, b+144, int32(-2147483644), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if d != 0 {
		goto ar
	}
	bP = m.G1
	Fn5680(m, bP+84547, 1290, bP+3791)
	a = m.M
	n = 0
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 0 {
		at = n
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		at = n
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		at = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = n
	goto e
C:
	if l2 != 4 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	ew = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bK {
		goto aw
	}
	ex = m.G18
	*(*int32)(unsafe.Add(a, uint32(ex))) = bK + 1
aw:
	bL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	o = bL
	goto a
D:
	eo = m.G1
	ep = Fn5882(m, l3, l1+l2<<2, b+144, b+112, l2, aW, eo+84598)
	a = m.M
	if ep < 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD != 0 {
		F = bD
		goto ax
	}
	eq = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto ay
	}
	er = m.G18
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
ay:
	bF = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	F = bF
ax:
	if 3 < uint32(l2) {
		o = F
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if es != 0 {
		goto az
	}
	aO = l2
	goto f
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	goto D
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	goto E
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	goto F
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	goto G
az:
	a1 = l2 + 1
	if a1 == 4 {
		o = F
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if et == 0 {
		aO = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		o = F
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if eu == 0 {
		aO = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		o = F
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if ev == 0 {
		aO = a3
		goto f
	}
	o = F
	goto a
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G13
	if bQ == eF {
		goto aE
	}
	eG = m.G14
	if bQ != eG {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR != 2 {
		W = bR
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		bU = bS
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = eH
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bV <= 1073741823 {
		b1 = bV
		b2 = av
		ba = a8
		goto J
	}
	X = av
	Y = a8
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		h = X
		i = Y
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 == 0 {
		ca = d
		cb = X
		cc = Y
		goto L
	}
	h = X
	i = Y
g:
	cd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[39])))
	bc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40])))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eS, bc, eT)
	a = m.M
	if ab == 0 {
		goto aH
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		l = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	l = ab
M:
	eX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[41])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if ci == 0 {
		goto aI
	}
	eZ = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l, ch)
	a = m.M
	f = eZ
aJ:
	if f != 0 {
		goto aK
	}
	H = 0
	L = H
	N = l
	O = H
	P = H
	Q = H
	R = h
	S = i
	T = 1291
	U = H
	V = H
r:
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		aj = L
		ak = O
		al = P
		am = Q
		an = R
		ao = S
		ap = T
		aq = U
		y = V
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dG
	if dG != 0 {
		aj = L
		ak = O
		al = P
		am = Q
		an = R
		ao = S
		ap = T
		aq = U
		y = V
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aj = L
	ak = O
	al = P
	am = Q
	an = R
	ao = S
	ap = T
	aq = U
	y = V
s:
	if y == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if am == 0 {
		z = aj
		A = ak
		B = al
		ar = an
		as = ao
		aF = ap
		C = aq
		goto u
	}
	ax = aj
	ay = ak
	az = al
	aA = am
	aB = an
	aC = ao
	aD = ap
	aE = aq
aL:
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dJ {
		z = ax
		A = ay
		B = az
		ar = aB
		as = aC
		aF = aD
		C = aE
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dK
	if dK != 0 {
		z = ax
		A = ay
		B = az
		ar = aB
		as = aC
		aF = aD
		C = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	z = ax
	A = ay
	B = az
	ar = aB
	as = aC
	aF = aD
	C = aE
u:
	if z == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	dT = m.G1
	Fn5680(m, dT+84547, aF, dT+3791)
	a = m.M
	bx = 0
	if ar == bx {
		D = bx
		E = as
		goto z
	}
	aG = bx
	aH = ar
	aI = as
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dU {
		D = aG
		E = aI
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV
	if dV != 0 {
		D = aG
		E = aI
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	D = aG
	E = aI
z:
	if E == 0 {
		n = D
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		n = D
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dX
	if dX != 0 {
		n = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = D
	goto b
h:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d0 = m.G1
	Fn5680(m, d0+84547, 1290, d0+3791)
	a = m.M
	n = 0
	goto b
O:
	if bo == 0 {
		aj = bn
		ak = bp
		al = bq
		am = br
		an = bs
		ao = bt
		ap = bu
		aq = bv
		y = bw
		goto s
	}
	L = bn
	N = bo
	O = bp
	P = bq
	Q = br
	R = bs
	S = bt
	T = bu
	U = bv
	V = bw
	goto r
P:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	fx = Fn5898(m)
	a = m.M
	if fx != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA
	dD = m.G1
	if s != 0 {
		goto aO
	}
	dE = 27538
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dD + dE
	fy = m.G9
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, dD+52812, b+32)
	a = m.M
aN:
	x = 0
	bn = x
	bo = s
	bp = x
	bq = x
	br = x
	bs = 0
	bt = x
	bu = 1290
	bv = x
	bw = x
	goto O
L:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = cb
	i = cc
	goto g
aF:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	s = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s != 0 {
		goto aQ
	}
	dA = 0
	goto P
J:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	X = b2
	Y = ba
	goto K
aR:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bZ + 1
aS:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b0 {
		X = aw
		Y = a9
		goto K
	}
	b1 = b0
	b2 = aw
	ba = a9
	goto J
I:
	if W < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eI = m.G1
	eJ = m.G9
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+124482, b)
	a = m.M
	goto h
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bW == 2 {
		goto aR
	}
	W = bW
	goto I
aT:
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	bX = m.G1
	if W == 1 {
		goto aU
	}
	bY = 27538
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX + bY
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, bX+52812, b+16)
	a = m.M
	goto h
aU:
	bY = 124857
	goto aV
aQ:
	Z = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if Z == 0 {
		dA = 1
		goto P
	}
	b7 = 0
	eQ = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	eR = Fn5901(m, eQ, 2)
	a = m.M
	if !(b7 <= eR) {
		aa = 0
		L = b7
		N = s
		O = aa
		P = aa
		Q = e
		R = aa
		S = aa
		T = 1290
		U = aa
		V = Z
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		h = s
		i = Z
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		h = s
		i = Z
		goto g
	}
	ca = e
	cb = s
	cc = Z
	goto L
c:
	L = ae
	N = p
	O = af
	P = ag
	Q = f
	R = h
	S = i
	T = ah
	U = ai
	V = 0
	goto r
S:
	dz = 0
	ae = g
	af = dz
	ag = bg
	ah = 1295
	ai = dz
	goto c
T:
	aG = dy
	aH = h
	aI = i
	goto aM
U:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if cv != 0 {
		goto aW
	}
	be = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(be)))
	if cy < 1073741824 {
		cA = cy
		bf = be
		goto W
	}
	p = be
X:
	e7 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[43])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cC == 0 {
		goto aX
	}
	e9 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	g = e9
aY:
	bg = 0
	if g != 0 {
		goto aZ
	}
	bh = 0
	ae = bh
	af = bh
	ag = bg
	ah = 1294
	ai = bh
	goto c
Y:
	cu = m.G1
	Fn5680(m, cu+84547, 1291, cu+3791)
	a = m.M
	dy = 0
	goto T
aH:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a0
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cf, eV)
	a = m.M
	if eW == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cg = Fn5683(m, bc)
	a = m.M
	if cg == 0 {
		goto Y
	}
	l = cg
	goto M
aI:
	e0 = m.Env.PyObject_GetAttr(m, l, ch)
	a = m.M
	f = e0
	goto aJ
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
a1:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	j = m.Env.PyObject_VectorcallMethod(m, e2, b+144, int32(-2147483647), bd)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if j != 0 {
		goto a2
	}
	co = 0
	cr = co
	cs = bd
	ct = co
a3:
	ax = cr
	ay = cs
	az = ct
	aA = f
	aB = h
	aC = i
	aD = 1293
	aE = 0
	goto aL
a2:
	e3 = m.G18
	if j == e3 {
		goto ab
	}
	e4 = m.G17
	if j == e4 {
		goto ab
	}
	e5 = m.G5
	if j != e5 {
		goto a4
	}
ab:
	e6 = m.G18
	cv = base.B2i32(j == e6)
	goto U
a4:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cp <= cq {
		cv = cq
		goto U
	}
	cr = j
	cs = 0
	ct = cp
	goto a3
W:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cA + 1
	p = bf
	goto X
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		p = o
		goto X
	}
	cA = cz
	bf = o
	goto W
aX:
	fa = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	g = fa
	goto aY
aZ:
	cD = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	bi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[44])))
	fc = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bi, fc)
	a = m.M
	if ac == 0 {
		goto a5
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		k = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE + 1
	k = ac
ac:
	fg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[45])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cI == 0 {
		goto a6
	}
	fi = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	I = fi
a7:
	cJ = 1295
	if I != 0 {
		goto a8
	}
	ae = g
	af = k
	ag = bg
	ah = cJ
	ai = 0
	goto c
a5:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto a9
	}
	fd = m.G22
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cF, fe)
	a = m.M
	if ff == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cG = Fn5683(m, bi)
	a = m.M
	if cG == 0 {
		goto S
	}
	k = cG
	goto ac
a6:
	fj = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	I = fj
	goto a7
a8:
	fk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fl = m.G12
	if fk == fl {
		goto ba
	}
	ad = k
	cO = b + 148
	cP = -2147483647
	J = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	q = Fn5667(m, ad, cO, cP)
	a = m.M
	if J == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cU {
		goto ae
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV
	if cV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	cW = 0
	if q != 0 {
		goto bc
	}
	cZ = 0
	c0 = cJ
bd:
	ae = g
	af = 0
	ag = cZ
	ah = c0
	ai = cW
	goto c
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK + 1
be:
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL + 1
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	ad = bj
	cO = b + 144
	cP = 2
	J = bk
	goto bb
bg:
	fq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[46])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if c2 == 0 {
		goto bh
	}
	fs = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	t = fs
bi:
	if t != 0 {
		goto bj
	}
	ae = g
	af = r
	ag = q
	ah = 1297
	ai = cW
	goto c
bc:
	fm = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[47])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cY == 0 {
		goto bk
	}
	fo = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	r = fo
bl:
	if r != 0 {
		goto bg
	}
	cZ = q
	c0 = 1296
	goto bd
bk:
	fp = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	r = fp
	goto bl
bh:
	ft = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	t = ft
	goto bi
bj:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fv = m.G12
	if fu == fv {
		goto bm
	}
	c7 = b + 144 | 4
	K = f
	c8 = -2147483647
	u = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	fw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[48])))
	if v != 0 {
		goto bo
	}
	dr = g
	ds = p
	dt = r
	du = q
	dv = K
	dw = t
	dx = u
bp:
	bn = dr
	bo = ds
	bp = dt
	bq = du
	br = dv
	bs = h
	bt = i
	bu = 1291
	bv = dw
	bw = dx
	goto O
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c4 + 1
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	c7 = b + 144
	K = bl
	c8 = 2
	u = bm
	goto bn
bo:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
bs:
	da = m.Env.PyObject_Vectorcall(m, K, c7, c8, v)
	a = m.M
	if u == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ak
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	if da != 0 {
		dy = da
		goto T
	}
	w = 0
	dr = w
	ds = w
	dt = w
	du = w
	dv = w
	dw = w
	dx = w
	goto bp
aO:
	dE = 124857
	goto aP
}
func Fn6099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dB, b, aV, d, dC, as, dD, N, aW, aX, dE, dF, dG, aY, r, dH int32
	var dI, at, au, aZ, a0, a1, a2, O, a3, A, a4, e, a5, a6, a7, a8 int32
	var P, av, dJ, dK, dL, dM, aw, a9, ba, bb, bc, aj, bd, dN, dO, dP int32
	var be, dQ, f, ax, ak, dR, bf, dS, bg, dT, dU, j, bh, bi, bj, bk int32
	var dV, dW, dX, dY, h, bl, bm, dZ, d0, d1, ay, az, bn, bo, bp, bq int32
	var B, Q, br, bs, d2, R, bt, bu, bv, bw, bx, d3, d4, aA, aB, by int32
	var bz, bA, bB, C, bC, bD, S, bE, bF, bG, bH, bI, bJ, bK, bL, d5 int32
	var aC, d6, T, bM, bN, d7, d8, d9, bO, s, ea, eb, aD, aE, bP, bQ int32
	var bR, bS, D, bT, U, bU, c, bV, bW, bX, bY, E, ec, bZ, ed, ee int32
	var k, b0, ef, eg, eh, ei, b1, b2, ej, ek, b3, aF, b4, b5, b6, el int32
	var b7, em, b8, en, eo, y, b9, ep, eq, er, es, ca, et, eu, cb, al int32
	var cc, cd, ev, ew, ce, ex, cf, ey, i, cg, ez, aG, eA, V, ch, ci int32
	var eB, eC, eD, cj, t, eE, ck, cl, cm, aH, F, eF, eG, aI, aJ, cn int32
	var co, cp, cq, G, cr, W, cs, w, ct, cu, cv, cw, cx, cy, eH, cz int32
	var eI, aK, eJ, X, cA, cB, eK, eL, eM, cC, g, am, cD, eN, eO, eP int32
	var eQ, cE, eR, cF, eS, eT, H, eU, eV, aL, aM, cG, cH, cI, cJ, cK int32
	var Y, I, cL, Z, cM, cN, cO, cP, cQ, cR, cS, z, cT, eW, eX, eY int32
	var cU, eZ, e0, an, cV, cW, cX, cY, ao, ap, cZ, e1, e2, e3, c0, e4 int32
	var x, e5, e6, aN, aO, c1, c2, c3, c4, aa, c5, J, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, e7, e8, e9, K, L, dg, dh, di, dj, ab int32
	var aq, dk, dl, dm, fa, fb, fc, dn, fd, aP, do, fe, ff, ac, ar, dp int32
	var dq, aQ, aR, u, v, aS, aT, aU, dr, l, n, o, p, q, ds, ad int32
	var ae, af, ag, ah, dt, du, dv, dw, dx, dy, dz, dA, ai int32
	_, _, _, _, _, _, _, _ = dP, eh, er, eP, eY, e3, e9, fc
	dB = m.G0
	b = dB - 128
	m.G0 = b
	aV = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[49])))
	dD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dC, as, dD)
	a = m.M
	if N == 0 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		r = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
	r = N
v:
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G12
	if dH == dI {
		goto an
	}
	O = r
	a3 = b + 120
	A = 0
	a4 = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	e = Fn5667(m, O, a3, a4)
	a = m.M
	if A == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = 0
	av = 2358
	if e == P {
		u = P
		v = av
		goto b
	}
	dJ = m.G18
	if e == dJ {
		goto x
	}
	dK = m.G17
	if e == dK {
		goto x
	}
	dL = m.G5
	if e != dL {
		goto ap
	}
x:
	dM = m.G18
	ba = base.B2i32(e == dM)
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if ba == 0 {
		goto ar
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto as
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd + 78393
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bd+62460, b+96)
	a = m.M
	u = P
	v = 2359
b:
	aS = u
	aT = 0
	aU = v
z:
	dr = 0
	l = aS
	n = dr
	o = aT
	p = dr
	q = aU
a:
	ds = m.G1
	Fn5680(m, ds+42160, q, ds+3791)
	a = m.M
	ad = l
	ae = 0
	af = n
	ag = o
	ah = p
at:
	if af == 0 {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = du
	if du != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	if ah == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	if ag == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if ad == 0 {
		ai = ae
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		ai = ae
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ai = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ai = ae
c:
	m.G0 = b + 128
	return ai
A:
	u = 0
	v = 2358
	goto b
am:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto au
	}
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, aX, dF)
	a = m.M
	if dG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aY = Fn5683(m, as)
	a = m.M
	if aY == 0 {
		goto A
	}
	r = aY
	goto v
an:
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	O = at
	a3 = b + 116
	A = au
	a4 = 2
	goto ao
j:
	u = aR
	v = 2361
	goto b
k:
	l = aQ
	n = c
	o = 0
	p = i
	q = 2372
	goto a
l:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
C:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
E:
	l = ao
	n = c
	o = w
	p = i
	q = 2377
	goto a
F:
	aS = 0
	aT = aw
	aU = av
	goto z
d:
	l = E
	n = ac
	o = 0
	p = ac
	q = ar
	goto a
ax:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm + 61741
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dm+62460, b+16)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	fd = m.G5
	aP = 2366
	if 1073741823 < dn {
		ac = fd
		ar = aP
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	fe = m.G5
	if do != 0 {
		ac = fe
		ar = aP
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ff = m.G5
	ac = ff
	ar = aP
	goto d
m:
	if f == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	ab = 0
	aq = 2359
	if K == ab {
		u = ab
		v = aq
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		u = ab
		v = aq
		goto b
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		u = ab
		v = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = ab
	v = aq
	goto b
G:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = df + 56813
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, df+62460, b+112)
	a = m.M
	K = de
	L = ax
	goto m
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aS = 0
	aT = aw
	aU = av
	goto z
ap:
	aw = 0
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a9 < aw {
		goto ay
	}
	ba = a9
	goto aq
ar:
	bL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[39])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aC, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		s = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	s = T
H:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G12
	if ea == eb {
		goto aA
	}
	D = 0
	bT = b + 120
	U = s
	bU = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	c = Fn5667(m, U, bT, bU)
	a = m.M
	if D == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	E = 0
	if c == E {
		aR = E
		goto j
	}
	ec = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bZ {
		goto aC
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bZ + 1
aC:
	ee = m.G5
	if c != ee {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto aD
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 56813
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, b0+62460, b)
	a = m.M
	ei = m.G5
	ac = ei
	ar = 2366
	goto d
as:
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		f = aj
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = dQ
aE:
	ax = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == ax {
		de = ax
		goto G
	}
	dR = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[51])))
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bg == 0 {
		goto aF
	}
	dT = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, ak, bf)
	a = m.M
	j = dT
aG:
	if j == 0 {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bj == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto L
	}
	dV = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	h = dV
M:
	if h != 0 {
		goto aH
	}
	K = 0
	L = j
	goto m
aF:
	dU = m.Env.PyObject_GetAttr(m, ak, bf)
	a = m.M
	j = dU
	goto aG
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G12
	if d3 == d4 {
		goto aJ
	}
	C = 0
	bC = -2147483647
	bD = b + 120
	S = f
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bE = Fn5667(m, S, bD, bC)
	a = m.M
	if C == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	if bE != 0 {
		ai = bE
		goto c
	}
	u = 0
	v = 2359
	goto b
K:
	bx = 0
	K = bx
	L = bx
	goto m
L:
	if bi == 0 {
		goto aL
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if dW != 0 {
		dX = Fn5684(m, j, l1)
		a = m.M
		h = dX
		goto M
	}
aL:
	dY = Fn5685(m, j, l1)
	a = m.M
	h = dY
	goto M
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ == 0 {
		de = h
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aM
	}
	B = 0
	Q = h
	br = b + 120
	bs = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	R = Fn5667(m, Q, br, bs)
	a = m.M
	if B == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R != 0 {
		goto aI
	}
	goto K
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	B = az
	Q = ay
	br = b + 116
	bs = 3
	goto aN
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	C = aB
	bC = 2
	bD = b + 116
	S = aA
	goto aK
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aS
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bN, d8)
	a = m.M
	if d9 == 0 {
		aR = P
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bO = Fn5683(m, aC)
	a = m.M
	if bO == 0 {
		aR = P
		goto j
	}
	s = bO
	goto H
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ + 1
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	D = aE
	bT = b + 116
	U = aD
	bU = 2
	goto aB
e:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[39])))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[52])))
	eA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aG, eA)
	a = m.M
	if V == 0 {
		goto aV
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
	t = V
U:
	eE = m.G5
	if c == eE {
		goto aW
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck < 1073741824 {
		cm = ck
		aH = c
		goto V
	}
	F = c
W:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eG = m.G12
	if eF == eG {
		goto aX
	}
	G = 0
	cr = b + 120
	W = t
	cs = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	w = Fn5667(m, W, cr, cs)
	a = m.M
	if G == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	if w != 0 {
		goto aZ
	}
	aQ = 0
	goto k
J:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto a0
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9 + 56813
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+62460, b+32)
	a = m.M
	es = m.G5
	l = E
	n = c
	o = 0
	p = es
	q = 2369
	goto a
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b2 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	b3 = 0
	aF = m.Env.PyObject_VectorcallMethod(m, ek, b+116, int32(-2147483645), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	b6 = m.G5
	if aF == 0 {
		l = 0
		n = b6
		o = b3
		p = b6
		q = 2366
		goto a
	}
	el = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < b7 {
		goto aa
	}
	em = m.G5
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = b8
	if b8 != 0 {
		goto aa
	}
	en = m.G5
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aa:
	eo = m.G5
	if aF != eo {
		i = aF
		goto e
	}
	goto J
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cb = 0
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+116, int32(-2147483645), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	ev = m.G5
	if al == 0 {
		l = 0
		n = c
		o = cb
		p = ev
		q = 2369
		goto a
	}
	ew = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ce {
		i = al
		goto e
	}
	ex = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = cf
	if cf != 0 {
		i = al
		goto e
	}
	ey = m.G5
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	i = al
	goto e
aV:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a3
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		aQ = E
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cj = Fn5683(m, aG)
	a = m.M
	if cj == 0 {
		aQ = E
		goto k
	}
	t = cj
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
	F = aH
	goto W
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		F = l1
		goto W
	}
	cm = cl
	aH = l1
	goto V
aX:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn + 1
a4:
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	G = aJ
	cr = b + 116
	W = aI
	cs = 2
	goto aY
aZ:
	eH = m.G5
	if w != eH {
		goto a6
	}
	ao = 0
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto a7
	}
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ + 78393
	e1 = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, cZ+62460, b+48)
	a = m.M
	goto E
a6:
	cz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[39])))
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[55])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aK, eJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		g = X
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cA + 1
	g = X
ae:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am != 0 {
		goto a9
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD + 56813
	eN = m.G11
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, cD+62460, b+64)
	a = m.M
	goto C
a8:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ba
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cB, eL)
	a = m.M
	if eM == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cC = Fn5683(m, aK)
	a = m.M
	if cC == 0 {
		goto l
	}
	g = cC
	goto ae
a9:
	eQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[56])))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cF == 0 {
		goto bb
	}
	eS = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, am, cE)
	a = m.M
	H = eS
bc:
	if H == 0 {
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G12
	if eU == eV {
		goto bd
	}
	cK = b + 120
	Y = g
	I = 0
	cL = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	Z = Fn5667(m, Y, cK, cL)
	a = m.M
	if I == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if Z == 0 {
		goto l
	}
	cS = m.G5
	if Z == cS {
		ao = cS
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 0 {
		goto bf
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT + 56813
	eW = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, cT+62460, b+80)
	a = m.M
bg:
	l = Z
	n = c
	o = w
	p = i
	q = 2376
	goto a
bb:
	eT = m.Env.PyObject_GetAttr(m, am, cE)
	a = m.M
	H = eT
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cG + 1
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH + 1
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cK = b + 116
	Y = aL
	I = aM
	cL = 3
	goto be
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	ao = Z
	goto ad
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	an = m.Env.PyObject_VectorcallMethod(m, e0, b+116, int32(-2147483645), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto aj
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if an != 0 {
		goto bj
	}
	goto bg
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		x = ap
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = e4
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = m.G12
	if e5 == e6 {
		goto bm
	}
	aa = x
	c5 = b + 120
	J = 0
	c6 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	c7 = Fn5667(m, aa, c5, c6)
	a = m.M
	if J == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto u
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	if c7 == 0 {
		goto E
	}
	ad = ao
	ae = c7
	af = c
	ag = w
	ah = i
	goto at
bm:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c2 + 1
bp:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	aa = aN
	c5 = b + 116
	J = aO
	c6 = 2
	goto bn
}
func Fn6104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, eN, b, b6, aq, b7, bo, b8, bp, b9, bq, ca, eO, eP, br, cb int32
	var bs, cc, bt, cd, ar, eQ, eR, eS, eT, eU, ce, cf, bu, bv, eV, bw int32
	var bx, x, y, eW, eX, eY, eZ, cg, k, ch, F, z, ci, e0, by, e1 int32
	var G, cj, ck, e2, e3, e4, cl, l, e5, e6, bz, bA, cm, cn, co, cp int32
	var H, A, cq, cr, cs, B, ct, cu, cv, cw, n, e7, e8, cx, e9, cy int32
	var fa, fb, f, bB, cz, fc, fd, cA, cB, cC, cD, cE, as, bC, fe, cF int32
	var at, ff, bD, au, av, aw, cG, ax, g, I, d, c, o, fg, fh, cH int32
	var fi, bE, cI, bF, cJ, cK, bG, bH, cL, cM, fj, fk, fl, cN, cO, cP int32
	var fm, bI, fn, J, cQ, cR, fo, fp, fq, cS, p, fr, fs, bJ, bK, cT int32
	var cU, cV, cW, C, K, cX, cY, e, cZ, c0, c1, c2, c3, ft, fu, c4 int32
	var c5, ay, c6, fv, c7, bL, c8, c9, L, fw, fx, fy, fz, bM, da, db int32
	var dc, fA, fB, fC, az, dd, bN, de, df, bO, dg, N, O, dh, di, h int32
	var dj, dk, fD, bP, s, P, dl, fE, fF, bQ, dm, dn, do, dp, dq, i int32
	var j, dr, Q, ds, fG, fH, R, dt, du, dv, dw, dx, fI, bR, fJ, S int32
	var dy, dz, fK, fL, fM, dA, q, fN, fO, bS, bT, dB, dC, dD, dE, D int32
	var dF, t, dG, fP, u, dH, aA, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, fQ, dT, dU, fR, fS, fT, aB, bU, E, aC, dV, dW, dX, fU int32
	var fV, aD, dY, dZ, d0, d1, T, U, V, W, bV, X, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ef, eg, Y, Z int32
	var aa, v, ab, ac, ad, ae, af, eh, ei, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, ej, ek, aW, aX, w, aY, aZ, a0, a1, el, em, a2, a3, a4, a5 int32
	var a6, a7, ag, a8, a9, ba, bb, bc, bd, be, bf, en, ah, bg, ai, r int32
	var aj, ak, al, am, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var bh, eA, eB, bi, eC, eD, bj, eE, eF, an, bk, fW, fX, fY, bl, eG int32
	var eH, bm, eI, eJ, bn, eK, eL, eM, ao, ap int32
	var fZ, f0 int64
	_, _, _, _, _ = eS, fz, fC, fT, fY
	b5 = 0
	eN = m.G0
	b = eN - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b6 = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f0
	if l3 == b5 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto H
	}
	b7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 79421
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 27538
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ar+124398, b+48)
	a = m.M
c:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm == 0 {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eJ
	if eJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
l:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn == 0 {
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eK {
		goto m
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eL
	if eL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
m:
	eM = m.G1
	Fn5680(m, eM+79370, 2484, eM+3791)
	a = m.M
	ao = 0
	ap = b
d:
	m.G0 = ap + 144
	return ao
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 79421
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 27538
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, bk+124398, b+80)
	a = m.M
	goto b
at:
	an = y + 2
	goto a
au:
	an = y + 3
	goto a
av:
	an = l2 + bv
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ch + 1
aw:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	by = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[60])))
	e1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, e0, by, e1)
	a = m.M
	if G == 0 {
		goto ax
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		l = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cj + 1
	l = G
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e6 = m.G12
	if e5 == e6 {
		goto ay
	}
	H = l
	A = 0
	cq = b + 132
	cr = -2147483648
az:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	B = Fn5667(m, H, cq, cr)
	a = m.M
	if A == cs {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	if B == 0 {
		goto o
	}
	n = 0
	e7 = m.Env.PyObject_IsInstance(m, F, B)
	a = m.M
	switch e7 + 1 {
	case 0:
		a8 = n
		a9 = k
		ba = b
		bb = n
		bc = n
		bd = n
		be = B
		bf = 2489
		goto p
	case 1:
		X = k
		d2 = n
		d3 = n
		d4 = n
		d5 = n
		goto M
	default:
	}
	e8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[61])))
	e9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cy == 0 {
		goto aA
	}
	fa = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, F, cx)
	a = m.M
	f = fa
aB:
	if f != 0 {
		goto aC
	}
	bB = 0
	a8 = bB
	a9 = k
	ba = b
	bb = bB
	bc = bB
	bd = n
	be = B
	bf = 2490
p:
	en = m.G1
	Fn5680(m, en+79370, bf, en+3791)
	a = m.M
	ah = a8
	bg = a9
	ai = 0
	r = ba
	aj = bb
	ak = bc
	al = bd
	am = be
aD:
	if am == 0 {
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if ah == 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eq {
		goto r
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = er
	if er != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto s
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eu {
		goto t
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ev
	if ev != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if al == 0 {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ew {
		goto u
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ex
	if ex != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	ey = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if bh == 0 {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eA {
		goto v
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eB
	if eB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if bi == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eC {
		goto w
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD
	if eD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if bj == 0 {
		ao = ai
		ap = r
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eE {
		ao = ai
		ap = r
		goto d
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eF
	if eF != 0 {
		ao = ai
		ap = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ao = ai
	ap = r
	goto d
O:
	ce = 3
	cf = l2 & ce
	if cf == ce {
		bx = l2
		goto aE
	}
	bu = b + 112 + l2<<2
	bv = 0
aF:
	eV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eV == 0 {
		goto av
	}
	bw = bv + 1
	if cf^bw != 3 {
		bu = bu + 4
		bv = bw
		goto aF
	}
	bx = l2 + bw
aE:
	if uint32(l2) < 3 {
		goto e
	}
	x = b + 112 + bx<<2
	y = bx
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(x)))
	if eW == 0 {
		an = y
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if eX != 0 {
		goto aH
	}
	an = y + 1
	goto a
aq:
	eT = m.G1
	eU = Fn5882(m, l3, b7, b+128, b+112, l2, aq, eT+79421)
	a = m.M
	if eU < 0 {
		goto b
	}
	goto O
H:
	if l2 != 3 {
		goto as
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cc + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	goto e
I:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ca + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eO = m.G1
	eP = Fn5882(m, l3, b7, b+128, b+112, l2, aq, eO+79421)
	a = m.M
	if eP < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto O
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	goto I
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	goto J
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if eY == 0 {
		goto at
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if eZ == 0 {
		goto au
	}
	cg = y + 4
	if cg != 3 {
		x = x + 16
		y = cg
		goto aG
	}
	goto e
o:
	ag = 0
	a8 = ag
	a9 = k
	ba = b
	bb = ag
	bc = ag
	bd = ag
	be = ag
	bf = 2487
	goto p
ax:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aO
	}
	e2 = m.G22
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, ck, e3)
	a = m.M
	if e4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	cl = Fn5683(m, by)
	a = m.M
	if cl == 0 {
		goto o
	}
	l = cl
	goto K
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cm + 1
aP:
	cn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cn + 1
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	H = bz
	A = bA
	cq = b + 128
	cr = 1
	goto az
f:
	a8 = a2
	a9 = a5
	ba = b
	bb = a3
	bc = a4
	bd = a6
	be = B
	bf = a7
	goto p
g:
	if w == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	a2 = aW
	a3 = a1
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	goto f
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ej {
		aW = aO
		aX = aP
		w = aQ
		aY = aR
		aZ = aT
		a0 = aU
		a1 = aV
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ek
	if ek != 0 {
		aW = aO
		aX = aP
		w = aQ
		aY = aR
		aZ = aT
		a0 = aU
		a1 = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aO
	aX = aP
	w = aQ
	aY = aR
	aZ = aT
	a0 = aU
	a1 = aV
	goto g
h:
	if v == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if ac == 0 {
		aW = Y
		aX = Z
		w = aa
		aY = ab
		aZ = ad
		a0 = ae
		a1 = af
		goto g
	}
	aO = Y
	aP = Z
	aQ = aa
	aR = ab
	aS = ac
	aT = ad
	aU = ae
	aV = af
	goto Q
R:
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		Y = aE
		Z = aF
		aa = aG
		v = aI
		ab = aJ
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		Y = aE
		Z = aF
		aa = aG
		v = aI
		ab = aJ
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	Y = aE
	Z = aF
	aa = aG
	v = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	af = aN
	goto h
z:
	aE = bW
	aF = bX
	aG = 0
	aH = bY
	aI = bZ
	aJ = b0
	aK = b1
	aL = b2
	aM = b3
	aN = b4
	goto R
S:
	ee = 0
	bW = d7
	bX = d8
	bY = d9
	bZ = ee
	b0 = ea
	b1 = ee
	b2 = eb
	b3 = ec
	b4 = ed
	goto z
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = d6 + 1
aR:
	ah = d5
	bg = X
	ai = X
	r = b
	aj = d2
	ak = d4
	al = d3
	am = B
	goto aD
aA:
	fb = m.Env.PyObject_GetAttr(m, F, cx)
	a = m.M
	f = fb
	goto aB
aC:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G14
	if cz == fc {
		goto aS
	}
	fd = m.G13
	if cz != fd {
		goto aT
	}
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA <= 1073741823 {
		goto aU
	}
	ax = 0
	g = f
	I = 0
A:
	d = 0
	c = k
	o = ax
B:
	if I != 0 {
		goto aV
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fh = m.G14
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fg != fh {
		goto aW
	}
	if cH <= o {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(fi+o<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cI < 1073741824 {
		cK = cI
		bG = bE
		goto T
	}
	bH = bE
U:
	E = bH
	aC = o + 1
aX:
	if d == 0 {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto C
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dX + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	aD = m.Env.PyObject_VectorcallMethod(m, fV, b+128, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto V
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if aD != 0 {
		goto aZ
	}
	T = E
	U = 0
	V = g
	W = 2491
j:
	bV = 0
	aO = T
	aP = U
	aQ = bV
	aR = c
	aS = V
	aT = bV
	aU = W
	aV = bV
	goto Q
W:
	if 1073741823 < bD {
		ax = au
		g = av
		I = aw
		goto A
	}
	cG = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		ax = au
		g = av
		I = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ax = au
	g = av
	I = aw
	goto A
aT:
	cD = 2490
	cE = 0
	as = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if as != 0 {
		goto a0
	}
	bC = 0
	d7 = cE
	d8 = bC
	d9 = f
	ea = k
	eb = bC
	ec = cD
	ed = bC
	goto S
aU:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	cC = 0
	bD = cB
	au = cC
	av = f
	aw = cC
	goto W
a0:
	fe = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if cF == 0 {
		at = 0
		bW = cE
		bX = at
		bY = f
		bZ = at
		b0 = k
		b1 = as
		b2 = at
		b3 = cD
		b4 = at
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = ff
	au = -1
	av = as
	aw = cF
	goto W
i:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	cP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[39])))
	bI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[63])))
	fn = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bI, fn)
	a = m.M
	if J == 0 {
		goto a1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		p = J
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ + 1
	p = J
Y:
	fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fs = m.G12
	if fr == fs {
		goto a2
	}
	C = 0
	K = p
	cX = -2147483647
	cY = b + 132
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	e = Fn5667(m, K, cY, cX)
	a = m.M
	if C == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	if e == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ft = m.G13
	if c3 == ft {
		goto a4
	}
	fu = m.G14
	if c3 != fu {
		goto a5
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 != 2 {
		L = c4
		goto aa
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		c7 = c5
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c6 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c7 = fv
a6:
	bL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 <= 1073741823 {
		df = c8
		bO = bL
		dg = ay
		goto ab
	}
	N = bL
	O = ay
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		i = N
		j = O
		goto k
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di == 0 {
		do = N
		dp = O
		dq = e
		goto ad
	}
	i = N
	j = O
k:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
a7:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto a8
	}
	d7 = d
	d8 = j
	d9 = c
	ea = c
	eb = 0
	ec = 2494
	ed = i
	goto S
aV:
	cL = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cL != 0 {
		E = cL
		aC = o
		goto aX
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto i
	}
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn5704(m, cM, fk)
	a = m.M
	if fl != 0 {
		goto a9
	}
	T = d
	U = 0
	V = g
	W = 2490
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cK + 1
	bH = bG
	goto U
aW:
	if cH <= o {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+16+o<<2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cJ {
		bH = bF
		goto U
	}
	cK = cJ
	bG = bF
	goto T
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	bU = 0
	a2 = d
	a3 = bU
	a4 = bU
	a5 = c
	a6 = bU
	a7 = 2493
	goto f
a1:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ba
	}
	fo = m.G22
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cR, fp)
	a = m.M
	if fq == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cS = Fn5683(m, bI)
	a = m.M
	if cS == 0 {
		goto E
	}
	p = cS
	goto Y
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cT + 1
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	C = bK
	K = bJ
	cX = 2
	cY = b + 128
	goto a3
af:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto ag
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fQ = Fn5898(m)
	a = m.M
	if fQ != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if s != 0 {
		goto be
	}
	dU = 27538
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	fR = m.G9
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, dT+52812, b+32)
	a = m.M
bd:
	aB = 0
	Y = d
	Z = 0
	aa = aB
	v = s
	ab = c
	ac = aB
	ad = aB
	ae = 2493
	af = aB
	goto h
ad:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	i = do
	j = dp
	goto k
bg:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	s = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s != 0 {
		goto bh
	}
	dQ = 0
	goto af
ai:
	T = d
	U = 0
	V = e
	W = 2493
	goto j
a5:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto bg
	}
	goto ai
ab:
	*(*int32)(unsafe.Add(a, uint32(bO))) = df + 1
	N = bO
	O = dg
	goto ac
bi:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dd {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dd + 1
bj:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741824 <= de {
		N = bN
		O = az
		goto ac
	}
	df = de
	bO = bN
	dg = az
	goto ab
aa:
	if L < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = m.G1
	fx = m.G9
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, fw+124482, b)
	a = m.M
	goto ai
a4:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c9 == 2 {
		goto bi
	}
	L = c9
	goto aa
bk:
	bM = 0
	da = 2493
	if L < bM {
		T = d
		U = bM
		V = e
		W = da
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	db = m.G1
	if L == 1 {
		goto bl
	}
	dc = 27538
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db + dc
	fA = m.G9
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, db+52812, b+16)
	a = m.M
	T = d
	U = bM
	V = e
	W = da
	goto j
bl:
	dc = 124857
	goto bm
bh:
	P = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		dQ = 1
		goto af
	}
	dl = 0
	fE = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fF = Fn5901(m, fE, 2)
	a = m.M
	if !(dl <= fF) {
		bQ = 0
		aE = d
		aF = dl
		aG = h
		aH = P
		aI = s
		aJ = c
		aK = bQ
		aL = bQ
		aM = 2493
		aN = bQ
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dm {
		i = P
		j = s
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	if dn != 0 {
		i = P
		j = s
		goto k
	}
	do = P
	dp = s
	dq = h
	goto ad
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	ds = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	R = m.Env.PyObject_VectorcallMethod(m, fH, b+128, int32(-2147483645), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if R == 0 {
		a2 = d
		a3 = i
		a4 = j
		a5 = c
		a6 = 0
		a7 = 2494
		goto f
	}
	dx = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[39])))
	bR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bR, fJ)
	a = m.M
	if S == 0 {
		goto bn
	}
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		q = S
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dy + 1
	q = S
al:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G12
	if fN == fO {
		goto bo
	}
	D = q
	dF = -2147483647
	t = 0
	dG = b + 128 | 4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	fP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[66])))
	if u == 0 {
		goto bq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dH + 1
br:
	aA = m.Env.PyObject_Vectorcall(m, D, dG, dF, u)
	a = m.M
	if t == 0 {
		goto F
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto F
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto an
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if aA == 0 {
		goto G
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	X = c
	d2 = i
	d3 = R
	d4 = j
	d5 = d
	goto M
G:
	a2 = d
	a3 = i
	a4 = j
	a5 = c
	a6 = R
	a7 = 2495
	goto f
bn:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bs
	}
	fK = m.G22
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dz, fL)
	a = m.M
	if fM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dA = Fn5683(m, bR)
	a = m.M
	if dA == 0 {
		goto G
	}
	q = dA
	goto al
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dB {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dB + 1
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dC {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dC + 1
bu:
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	D = bS
	dF = 2
	t = bT
	dG = b + 128
	goto bp
bq:
	bW = d
	bX = j
	bY = D
	bZ = t
	b0 = c
	b1 = 0
	b2 = R
	b3 = 2495
	b4 = i
	goto z
be:
	dU = 124857
	goto bf
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		d = E
		c = aD
		o = aC
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		d = E
		c = aD
		o = aC
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = E
	c = aD
	o = aC
	goto B
}
func Fn6346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bt, d0, ai, bu, aL, bv, aM, bw, d1, d2, aN, bx, aO, by int32
	var aj, d3, d4, d5, d6, d7, bz, aP, aQ, bA, d8, bB, bC, aR, C, D int32
	var d9, ea, eb, ec, bD, h, i, ak, al, x, ed, aS, y, ee, bE, aT int32
	var bF, aU, bG, ef, E, j, k, bH, eg, eh, F, G, bI, bJ, aV, aW int32
	var bK, bL, z, p, am, an, bM, l, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, N, q, aX, bX, H, bY, I, bZ, n, c, b0, ei, aY, ej int32
	var O, b1, b2, ek, el, em, b3, d, en, eo, ep, eq, b4, er, b5, aZ int32
	var b6, a0, a1, b7, b8, a2, b9, es, P, ca, a3, a4, cb, et, cc, a5 int32
	var J, eu, ev, ew, ao, a6, cd, a7, ce, ex, cf, a8, cg, ey, ch, Q int32
	var a9, ez, ap, ci, cj, eA, eB, aq, ck, cl, cm, cn, co, cp, ba, cq int32
	var e, ar, bb, eC, eD, K, cr, cs, bc, as, r, ct, cu, cv, eE, eF int32
	var cw, eG, eH, eI, A, bd, cx, cy, cz, eJ, eK, cA, cB, cC, s, cD int32
	var eL, eM, eN, be, eO, cE, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, R, f, bf, e1, cF, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, at, bg, g, t, cG, fd, fe, ff, bh, fg, cH, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, S, u, au, ft, fu, fv, fw int32
	var cI, av, fx, fy, fz, cJ, bi, bj, bk, cK, T, cL, cM, cN, cO, cP int32
	var cQ, bl, fA, fB, U, cR, cS, aw, V, cT, cU, v, w, bm, bn, bo int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bp, W, X, Y, Z int32
	var aa, ab, ac, ax, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, o int32
	var bq, fC, dh, di, br, dj, ad, dk, bs, dl, ae, af, dm, dn, do, dp int32
	var ay, dq, dr, ds, dt, du, dv, L, az, aA, fD, fE, aB, dw, dx, dy int32
	var dz, dA, dB, B, dC, aC, dD, dE, dF, dG, dH, dI, aD, dJ, dK, aE int32
	var dL, dM, aF, dN, dO, dP, aG, dQ, dR, aH, dS, dT, ag, aI, fF, fG int32
	var fH, aJ, dU, dV, aK, dW, dX, dY, ah int32
	var fI int64
	_, _, _, _, _, _ = d5, eB, eN, ff, fE, fH
	dZ = m.G0
	b = dZ - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d0
	fI = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fI
	if l3 == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto g
	}
	if ai == 0 {
		goto T
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto U
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 46138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27538
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+124398, b+32)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	dY = m.G1
	Fn6224(m, dY+46072, 236, dY+3705)
	a = m.M
	ah = 0
i:
	m.G0 = b + 176
	return ah
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 46138
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 27538
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aI+124398, b+64)
	a = m.M
	goto g
ax:
	ag = C + 2
	goto c
ay:
	ag = C + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aS = ed
az:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if y == 0 {
		goto aA
	}
	ee = m.G5
	if y != ee {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto az
	}
	aT = 0
	E = aT
	j = aT
	k = aT
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G12
	if eg == eh {
		goto aE
	}
	z = h
	p = 0
	am = -2147483647
	an = b + 132
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bM = 0
	l = Fn6217(m, z, an, am, bM)
	a = m.M
	if p == bM {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if l == 0 {
		goto aF
	}
	if j == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		ah = l
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		ah = l
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		ah = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ah = l
	goto i
W:
	bz = (2 - l2) & 3
	if bz == 0 {
		aR = l2
		goto aG
	}
	aP = l2
	aQ = b + 96 + l2<<2
	bA = bz
aH:
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d8 == 0 {
		ag = aP
		goto c
	}
	bB = aP + 1
	bC = bA + -1
	if bC != 0 {
		aP = bB
		aQ = aQ + 4
		bA = bC
		goto aH
	}
	aR = bB
aG:
	if uint32(l2+1) < 3 {
		goto j
	}
	C = aR
	D = b + 96 + aR<<2
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d9 == 0 {
		ag = C
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ea != 0 {
		goto aJ
	}
	ag = C + 1
	goto c
au:
	d6 = m.G1
	d7 = Fn6319(m, l3, bu, b+128, b+96, l2, ai, d6+46138)
	a = m.M
	if d7 < 0 {
		goto g
	}
	goto W
T:
	if l2 != 2 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto j
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	d1 = m.G1
	d2 = Fn6319(m, l3, bu, b+128, b+96, l2, ai, d1+46138)
	a = m.M
	if d2 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto U
aJ:
	eb = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eb == 0 {
		goto ax
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ec == 0 {
		goto ay
	}
	bD = C + 4
	if bD != 2 {
		C = bD
		D = D + 16
		goto aI
	}
	goto j
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bF + 1
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aP:
	ef = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	E = y
	j = aU
	k = ef
	goto aC
aE:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	aV = 2
	aW = b + 128
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = G
	p = F
	am = aV
	an = aW
	goto m
aF:
	q = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	if q != 0 {
		goto aS
	}
	bX = 0
	n = bX
	c = bX
s:
	b0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	aY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[70])))
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aY, ej)
	a = m.M
	if O == 0 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		d = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	d = O
X:
	if c == d {
		ap = 1
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto u
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ep&64 == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < b4 {
		goto Y
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if er&64 == 0 {
		goto Y
	}
	b5 = 1
	if c == d {
		P = b5
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aZ == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if 1 <= b6 {
		goto aV
	}
	ca = 0
aW:
	ap = ca
t:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eA == n {
		goto aa
	}
	eB = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = q
	if aq == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	if ap != 0 {
		goto aX
	}
	B = 240
b:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	if aC == 0 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		goto y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	if dE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto A
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aD == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF == 0 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	dP = m.G1
	Fn6224(m, dP+46072, B, dP+3705)
	a = m.M
	goto k
aS:
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bY + 1
aY:
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	if I == 0 {
		n = 0
		c = H
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		n = I
		c = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ + 1
	n = I
	c = H
	goto s
aT:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ab
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b2, el)
	a = m.M
	if em != 0 {
		goto aZ
	}
	B = 241
	goto b
ab:
	b3 = Fn6227(m, aY)
	a = m.M
	if b3 != 0 {
		d = b3
		goto X
	}
	B = 241
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
u:
	ez = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ap = ez
	goto t
Y:
	if b4&67108864 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= a3 {
		goto a0
	}
	a9 = 0
ac:
	ap = a9
	goto t
d:
	ca = P
	goto aW
aU:
	a2 = c
a1:
	if a2 == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if b9 != d {
		a2 = b9
		goto a1
	}
	P = b5
	goto d
aV:
	a0 = aZ + 16
	a1 = b6 + -1
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b8 = base.B2i32(b7 == d)
	if b7 == d {
		P = b8
		goto d
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto a3
	}
	P = b8
	goto d
a2:
	es = m.G24
	P = base.B2i32(d == es)
	goto d
a0:
	a4 = d + 16
	cb = a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == et {
		goto a5
	}
	cc = cb + -1
	if cc != 0 {
		a4 = a4 + 4
		cb = cc
		goto a4
	}
	a5 = 0
a6:
	J = *(*int32)(unsafe.Add(a, uint32(d+16+a5<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ew&64 == 0 {
		goto e
	}
	ao = 1
	if c == J {
		Q = ao
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto a7
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cd < 1 {
		goto e
	}
	a7 = a6 + 16
	ce = cd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ex == J {
		Q = ao
		goto f
	}
	cf = ce + -1
	if cf == 0 {
		goto e
	}
	a7 = a7 + 4
	ce = cf
	goto a8
a5:
	a9 = 1
	goto ac
f:
	a9 = Q
	goto ac
a9:
	Q = 0
	goto f
e:
	ch = a5 + 1
	if ch != a3 {
		a5 = ch
		goto a6
	}
	goto a9
a7:
	a8 = c
ba:
	if a8 == 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cg != J {
		a8 = cg
		goto ba
	}
	Q = ao
	goto f
bb:
	ey = m.G24
	if J == ey {
		Q = ao
		goto f
	}
	goto e
aX:
	cq = m.G1
	Fn6224(m, cq+46072, 240, cq+3705)
	a = m.M
	Fn6328(m, x, b+168, b+164, b+172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	if ar == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 2
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	K = m.Env.PyObject_VectorcallMethod(m, eD, b+128, int32(-2147483647), bb)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	bc = 247
	if K == 0 {
		v = bb
		w = bc
		goto a
	}
	as = 0
	r = Fn6314(m, K, as, as)
	a = m.M
	if r == as {
		c4 = K
		c5 = as
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = m.G16
	eF = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[72])))
	if cv == eE {
		goto bc
	}
	eG = m.G35
	if cv != eG {
		goto bd
	}
bc:
	eH = Fn6333(m, r, cw)
	a = m.M
	A = eH
be:
	if A != 0 {
		goto bf
	}
	bd = 0
	cZ = bd
	c0 = r
	c1 = bd
	c2 = bc
	c3 = bd
bg:
	W = 0
	X = cZ
	Y = c0
	Z = c1
	aa = c2
	ab = c3
bh:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if Y == ax {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto G
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dg)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = bq
	if o == bq {
		goto bi
	}
	fC = m.G5
	if o != fC {
		goto bj
	}
bi:
	if o == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dl = 0
	ae = dl
	af = dl
	dm = bq
bk:
	Fn6328(m, ac, b+124, b+120, b+116)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if ay == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if af == 0 {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fD == L {
		goto ai
	}
	fE = m.Env.PyException_SetTraceback(m, aA, L)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = aA
	if aB == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	if az == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if L == 0 {
		B = aa
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		B = aa
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		B = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = aa
	goto b
af:
	bp = 0
	W = c4
	X = bp
	Y = bp
	Z = c5
	aa = bc
	ab = bp
	goto bh
aj:
	cZ = cV
	c0 = 0
	c1 = cW
	c2 = cX
	c3 = cY
	goto bg
P:
	cV = bm
	cW = bn
	cX = bo
	cY = 0
	goto aj
a:
	bm = 0
	bn = v
	bo = w
	goto P
bd:
	eI = m.Env.PyObject_GetItem(m, r, cw)
	a = m.M
	A = eI
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cz = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[72])))
	cA = m.Env.PySequence_Contains(m, A, eK)
	a = m.M
	if cA < cz {
		c4 = A
		c5 = cz
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if cA != 1 {
		goto bl
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if s != 0 {
		goto bm
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 7618
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cD+62460, b)
	a = m.M
bn:
	v = 0
	w = 249
	goto a
Q:
	t = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if t != 0 {
		goto bo
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG + 62136
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cG+62460, b+16)
	a = m.M
	bm = g
	bn = f
	bo = 249
	goto P
bl:
	bg = 0
	Fn6261(m, e, bg, bg)
	a = m.M
	v = bg
	w = 251
	goto a
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = m.G27
	if bf != e1 {
		goto bp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cF + 1
	g = i
	goto Q
bm:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eO = m.G27
	if be != eO {
		goto bq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		f = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + 1
	eP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = eP
R:
	if R != 0 {
		f = R
		goto am
	}
	goto bn
bq:
	eQ = m.G26
	if be == eQ {
		eR = m.G26
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eT
		goto R
	}
	eU = m.G10
	if be == eU {
		eV = m.G10
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[73])))
	e0 = m.Env.PyObject_Format(m, s, eZ)
	a = m.M
	R = e0
	goto R
bp:
	e2 = m.G26
	if bf != e2 {
		goto br
	}
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	at = e5
an:
	if at != 0 {
		g = at
		goto Q
	}
	v = f
	w = 249
	goto a
br:
	e6 = m.G10
	if bf == e6 {
		e7 = m.G10
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		at = e9
		goto an
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[73])))
	fc = m.Env.PyObject_Format(m, i, fb)
	a = m.M
	at = fc
	goto an
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G27
	if bh != fg {
		goto bs
	}
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		u = t
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cH + 1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+20))
	S = fh
S:
	if S != 0 {
		u = S
		goto ao
	}
	bm = g
	bn = f
	bo = 249
	goto P
ao:
	au = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	av = 7
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = 25
	bj = 31
	bk = 2
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	T = Fn6342(m, b+128, av, fx+fy+fz+70, cJ<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cJ)>>(uint(bk)%32))&av|(cI<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cI)>>(uint(bk)%32))&av)|(cK<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cK)>>(uint(bk)%32))&av))
	a = m.M
	if T != 0 {
		goto bt
	}
	cV = g
	cW = f
	cX = 249
	cY = u
	goto aj
bs:
	fi = m.G26
	if bh == fi {
		fj = m.G26
		fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
		fl = m.T0[fk].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fl
		goto S
	}
	fm = m.G10
	if bh == fm {
		fn = m.G10
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fp
		goto S
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[73])))
	fs = m.Env.PyObject_Format(m, t, fr)
	a = m.M
	S = fs
	goto S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ap
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aq
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ar
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	U = Fn6217(m, fB, b+112, -2147483647, bl)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aw = 248
	if U == 0 {
		v = bl
		w = aw
		goto a
	}
	V = 0
	Fn6261(m, U, V, V)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		v = V
		w = aw
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		v = V
		w = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = aw
	goto a
bj:
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dj + 1
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ad != 0 {
		goto bv
	}
	bs = 0
at:
	ae = bs
	af = br
	dm = o
	goto bk
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		bs = ad
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk + 1
	bs = ad
	goto at
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, dU, b, dV, aJ, aK, bl, aL, dW, dX, y, at, dY, dZ, d0, au int32
	var bm, e, bn, d1, bo, d2, bp, d3, av, d4, d5, d6, bq, br, d7, q int32
	var bs, bt, bu, d8, aM, d9, af, bv, bw, ea, eb, ec, bx, aN, by, z int32
	var ed, bz, ee, bA, ef, eg, X, bB, bC, bD, bE, bF, eh, aO, ei, ag int32
	var bG, bH, ej, ek, el, bI, aP, bJ, bK, d, em, bL, en, bM, eo, ep int32
	var t, bN, bO, bP, eq, aQ, er, ah, bQ, bR, es, et, eu, aR, aS, aT int32
	var A, ev, bS, ew, bT, ex, ey, Y, bU, bV, bW, bX, bY, bZ, b0, ez int32
	var aU, eA, ai, b1, b2, eB, eC, eD, b3, eE, b4, eF, b5, eG, eH, aV int32
	var f, c, b6, b7, eI, b8, eJ, b9, eK, eL, h, aW, eM, ca, eN, eO int32
	var eP, cb, eQ, eR, cc, eS, cd, ce, cf, cg, B, ch, ci, eT, eU, aX int32
	var aY, cj, ck, eV, aw, ax, aj, aZ, a0, Z, cl, cm, cn, co, ay, r int32
	var s, eW, aa, cp, cq, cr, ak, cs, ct, cu, eX, az, eY, al, cv, cw int32
	var eZ, e0, e1, e2, e3, e4, cx, e5, e6, e7, e8, e9, cy, cz, cA, cB int32
	var cC, cD, cE, fa, a1, fb, am, cF, cG, fc, fd, fe, cH, u, ff, cI int32
	var fg, cJ, fh, fi, w, aA, cK, cL, fj, fk, v, fl, fm, fn, fo, fp int32
	var a2, cM, cN, cO, cP, cQ, fq, cR, fr, cS, fs, ft, ab, cT, cU, cV int32
	var fu, fv, cW, fw, cX, fx, fy, C, cY, cZ, fz, fA, fB, c0, c1, c2 int32
	var fC, a3, fD, an, c3, c4, fE, fF, fG, c5, g, a4, c6, a5, fH, fI int32
	var fJ, fK, a6, fL, fM, fN, fO, c7, fP, c8, fQ, fR, D, fS, c9, p int32
	var fT, fU, da, db, dc, a7, fV, fW, fX, fY, fZ, f0, dd, f1, de, f2 int32
	var df, f3, f4, dg, f5, f6, f7, f8, a8, dh, di, dj, dk, dl, dm, dn int32
	var E, do, dp, dq, f9, ac, ad, dr, ds, dt, du, ao, ap, dv, dw, dx int32
	var dy, dz, aB, aC, dA, a9, ba, bb, bc, dB, i, j, k, l, n, o int32
	var ga, aq, bd, be, bf, bg, bh, bi, dC, dD, F, G, H, I, J, K int32
	var dE, dF, L, N, O, P, Q, dG, dH, R, S, ae, T, aD, dI, dJ int32
	var dK, bj, aE, aF, aG, aH, dL, dM, U, x, V, W, dN, dO, dP, dQ int32
	var aI, dR, dS, dT, ar, as int32
	var gb int64
	_, _, _, _, _ = d0, d6, eP, e4, e9
	bk = 0
	dU = m.G0
	b = dU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dV = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gb
	if l3 == bk {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 69907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 124857
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, av+124398, b+32)
	a = m.M
b:
	dT = m.G1
	Fn8298(m, dT+69881, 818, dT+2515)
	a = m.M
	ar = 0
	as = b
e:
	m.G0 = as + 112
	return ar
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bs = 0
	if q != 0 {
		goto ap
	}
	bt = 0
	R = bt
	S = bs
	ae = 831
	T = bt
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto i
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	dK = m.G1
	Fn8298(m, dK+69881, ae, dK+2515)
	a = m.M
	bj = 0
	if R == bj {
		U = bj
		x = b
		V = S
		W = T
		goto j
	}
	aE = bj
	aF = R
	aG = S
	aH = T
aq:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		U = aE
		x = b
		V = aG
		W = aH
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		U = aE
		x = b
		V = aG
		W = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	U = aE
	x = b
	V = aG
	W = aH
j:
	if V == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if aI == 0 {
		ar = U
		as = x
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		ar = U
		as = x
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		ar = U
		as = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ar = U
	as = x
	goto e
ar:
	d7 = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	q = d7
	goto z
as:
	if y == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
m:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	d1 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[79])))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bp == bn {
		goto ar
	}
	d3 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, e, bo)
	a = m.M
	q = d3
	goto z
x:
	if l2 != 1 {
		goto ao
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	e = au
	goto m
y:
	aL = 0
	dW = m.G1
	dX = Fn8423(m, l3, l1+l2<<2, b+88, aL, b+96, l2, aJ, dW+69907, aL)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX < aL {
		goto as
	}
	if l2 != 0 {
		e = y
		goto m
	}
	if y != 0 {
		e = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at + 69907
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, at+124398, b+64)
	a = m.M
	goto b
an:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	goto y
ap:
	bu = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	aM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[81])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aM, d9)
	a = m.M
	if af == 0 {
		goto av
	}
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bv + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	z = af
ax:
	ed = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[82])))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bA == 0 {
		goto ay
	}
	ef = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, z, bz)
	a = m.M
	X = ef
az:
	if X != 0 {
		goto aA
	}
	aB = q
	aC = 832
n:
	dA = 0
	a9 = dA
	ba = dA
	bb = aB
	bc = aC
A:
	dB = 0
	i = a9
	j = ba
	k = bb
	l = dB
	n = bc
	o = dB
a:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = ga
	bd = i
	be = j
	bf = k
	bg = l
	bh = n
	bi = o
aB:
	if aq == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	if be == 0 {
		L = bd
		N = bf
		O = bg
		P = bh
		Q = bi
		goto p
	}
	F = bd
	G = be
	H = bf
	I = bg
	J = bh
	K = bi
f:
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		L = F
		N = H
		O = I
		P = J
		Q = K
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		L = F
		N = H
		O = I
		P = J
		Q = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	L = F
	N = H
	O = I
	P = J
	Q = K
p:
	if L == 0 {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		R = N
		S = O
		ae = P
		T = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	R = N
	S = O
	ae = P
	T = Q
	goto c
av:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto B
	}
	ea = m.G22
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bw, eb)
	a = m.M
	if ec != 0 {
		goto aC
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	by = bx
aD:
	R = q
	S = by
	ae = 832
	T = 0
	goto c
B:
	aN = Fn8301(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	if aN != 0 {
		z = aN
		goto ax
	}
	by = bs
	goto aD
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ay:
	eg = m.Env.PyObject_GetAttr(m, z, bz)
	a = m.M
	X = eg
	goto az
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bD {
		goto D
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	if q != X {
		d = q
		goto aE
	}
	bF = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[80])))
	aO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[83])))
	ei = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aO, ei)
	a = m.M
	if ag == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		aP = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG + 1
	aP = ag
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	d = aP
aE:
	em = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[84])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bM == 0 {
		goto aG
	}
	eo = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	t = eo
aH:
	bN = 835
	bO = 0
	if t != 0 {
		goto aI
	}
	a9 = bO
	ba = 0
	bb = d
	bc = bN
	goto A
G:
	aB = q
	aC = 833
	goto n
aF:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aJ
	}
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bH, ek)
	a = m.M
	if el == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bI = Fn8301(m, aO)
	a = m.M
	if bI == 0 {
		goto G
	}
	aP = bI
	goto E
aG:
	ep = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	t = ep
	goto aH
aI:
	bP = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[80])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[81])))
	er = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aQ, er)
	a = m.M
	if ah == 0 {
		goto aK
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	A = ah
aM:
	ev = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[82])))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bT == 0 {
		goto aN
	}
	ex = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, A, bS)
	a = m.M
	Y = ex
aO:
	if Y == 0 {
		a9 = bO
		ba = t
		bb = d
		bc = bN
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	if t != Y {
		goto aP
	}
	b0 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[83])))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aU, eA)
	a = m.M
	if ai == 0 {
		goto aQ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		f = ai
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b1 + 1
	f = ai
q:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aR
	}
	b6 = 0
	ao = b6
	ap = b6
g:
	i = ao
	j = ap
	k = d
	l = f
	n = 841
	o = 0
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	F = dv
	G = dw
	H = d
	I = dx
	J = dy
	K = dz
	goto f
aK:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto L
	}
	es = m.G22
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bR, et)
	a = m.M
	if eu != 0 {
		goto aS
	}
	aR = 0
	dv = aR
	dw = t
	dx = aR
	dy = 835
	dz = aR
	goto K
L:
	aS = Fn8301(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	if aS != 0 {
		A = aS
		goto aM
	}
	aT = 0
	F = aT
	G = t
	H = d
	I = aT
	J = 835
	K = aT
	goto f
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aN:
	ey = m.Env.PyObject_GetAttr(m, A, bS)
	a = m.M
	Y = ey
	goto aO
M:
	aB = d
	aC = 836
	goto n
aP:
	eE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[84])))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b5 == 0 {
		goto aT
	}
	eG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, e, b4)
	a = m.M
	aV = eG
aU:
	if aV != 0 {
		f = aV
		goto q
	}
	aB = d
	aC = 838
	goto n
aQ:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aV
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b2, eC)
	a = m.M
	if eD == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b3 = Fn8301(m, aU)
	a = m.M
	if b3 != 0 {
		f = b3
		goto q
	}
	goto M
aT:
	eH = m.Env.PyObject_GetAttr(m, e, b4)
	a = m.M
	aV = eH
	goto aU
aR:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	eI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[85])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b9 == b7 {
		goto aW
	}
	eK = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, e, b8)
	a = m.M
	h = eK
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aW = 0
	if h == aW {
		goto N
	}
	eM = m.G5
	if h != eM {
		goto aY
	}
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 20011
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ca+124562, b)
	a = m.M
	ao = c
	ap = aW
	goto g
aW:
	eL = m.Env.PyObject_GetAttr(m, e, b8)
	a = m.M
	h = eL
	goto aX
N:
	ao = c
	ap = aW
	goto g
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eQ = m.G16
	eR = m.G1
	if cb == eQ {
		goto aZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[86])))
	eS = m.G35
	if cb != eS {
		goto a0
	}
aZ:
	cd = m.Env.PyDict_Size(m, h)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce <= 1073741823 {
		goto a1
	}
	aj = h
	aZ = 1
	a0 = cd
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	if aj == 0 {
		goto N
	}
	Z = aj
	cl = aZ
	cm = a0
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	r = ay
	s = ay
Q:
	eW = Fn8429(m, Z, cm, b+104, b+100, b+108, cl)
	a = m.M
	switch eW + 1 {
	case 0:
		ac = r
		ad = s
		goto R
	case 1:
		goto a3
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == cr {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cu = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[80])))
	az = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[87])))
	eY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, eX, az, eY)
	a = m.M
	if al == 0 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		E = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv + 1
	E = al
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	do = m.Env.PySequence_Contains(m, E, aa)
	a = m.M
	if do < 0 {
		goto T
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto U
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if do != 1 {
		r = aa
		s = ak
		goto Q
	}
	f9 = m.Env.PyDict_SetItem(m, c, aa, ak)
	a = m.M
	if f9 == 0 {
		r = aa
		s = ak
		goto Q
	}
	ac = aa
	ad = ak
R:
	if ac == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ao = c
	ap = Z
	goto g
V:
	Z = B
	cl = cg
	cm = 0
	goto a2
a0:
	if cc == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	cg = 0
	B = m.Env.PyObject_VectorcallMethod(m, cc, b+88, int32(-2147483647), cg)
	a = m.M
	if B != 0 {
		goto a6
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ao = c
	ap = ch
	goto g
a1:
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + cf
	aj = h
	aZ = cf
	a0 = cd
	goto O
h:
	aj = aw
	aZ = 0
	a0 = ax
	goto O
a5:
	eV = m.Env.PyObject_GetIter(m, h)
	a = m.M
	aw = eV
	ax = 0
	goto h
a6:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eT = m.G13
	if ci == eT {
		goto V
	}
	eU = m.G14
	if ci == eU {
		goto V
	}
	aX = m.Env.PyObject_GetIter(m, B)
	a = m.M
	aY = 0
	cj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cj {
		aw = aX
		ax = aY
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ck
	if ck != 0 {
		aw = aX
		ax = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aw = aX
	ax = aY
	goto h
T:
	ac = aa
	ad = ak
	goto R
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if r == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cE = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[80])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[88])))
	fb = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a1, fb)
	a = m.M
	if am == 0 {
		goto a7
	}
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		u = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cF + 1
	u = am
X:
	ff = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[89])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cJ == 0 {
		goto a8
	}
	fh = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, u, cI)
	a = m.M
	w = fh
a9:
	aA = 842
	if w != 0 {
		goto ba
	}
	i = u
	j = 0
	k = d
	l = f
	n = aA
	o = c
	goto a
a4:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bb
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cw, e0)
	a = m.M
	if e1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[90])))
	e4 = m.Env.PyObject_GetOptionalAttr(m, e3, az, b+88)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cx != 0 {
		E = cx
		goto S
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	e6 = m.G1
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+71259, b+16)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto T
Z:
	dn = 0
	i = dn
	j = dn
	k = d
	l = f
	n = dm
	o = c
	goto a
a7:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bc
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cG, fd)
	a = m.M
	if fe == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cH = Fn8301(m, a1)
	a = m.M
	if cH != 0 {
		u = cH
		goto X
	}
bd:
	dm = 842
	goto Z
a8:
	fi = m.Env.PyObject_GetAttr(m, u, cI)
	a = m.M
	w = fi
	goto a9
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[91])))
	v = m.Env.PyObject_RichCompare(m, w, fk, int32(5))
	a = m.M
	if v == 0 {
		i = 0
		j = w
		k = d
		l = f
		n = aA
		o = c
		goto a
	}
	fl = m.G18
	if v == fl {
		goto ab
	}
	fm = m.G17
	if v == fm {
		goto ab
	}
	fn = m.G5
	if v != fn {
		goto be
	}
ab:
	fo = m.G18
	a2 = base.B2i32(v == fo)
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	cO = 0
	if a2 < cO {
		i = cO
		j = w
		k = d
		l = f
		n = aA
		o = c
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto ad
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if a2 == 0 {
		goto d
	}
	fq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[92])))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cS == 0 {
		goto bg
	}
	fs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, e, cR)
	a = m.M
	ab = fs
bh:
	cT = 0
	if ab != 0 {
		goto bi
	}
	i = 0
	j = cT
	k = d
	l = f
	n = aA
	o = c
	goto a
be:
	fp = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	a2 = fp
	goto bf
d:
	c2 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[80])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[93])))
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a3, fD)
	a = m.M
	if an == 0 {
		goto bj
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		g = an
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	g = an
ae:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if a4 != 0 {
		goto bk
	}
	F = 0
	G = g
	H = d
	I = f
	J = 844
	K = c
	goto f
bg:
	ft = m.Env.PyObject_GetAttr(m, e, cR)
	a = m.M
	ab = ft
	goto bh
bi:
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	fu = m.G5
	if ab == fu {
		goto d
	}
	fv = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[92])))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cX == 0 {
		goto bl
	}
	fx = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	C = fx
bm:
	cY = 843
	if C != 0 {
		goto bn
	}
	i = 0
	j = cT
	k = d
	l = f
	n = cY
	o = c
	goto a
bl:
	fy = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	C = fy
	goto bm
bn:
	cZ = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[94])))
	fB = m.Env.PyDict_SetItem(m, c, fA, C)
	a = m.M
	if !(cZ <= fB) {
		i = cZ
		j = C
		k = d
		l = f
		n = cY
		o = c
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto d
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
ag:
	dm = 844
	goto Z
bj:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bo
	}
	fE = m.G22
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, c4, fF)
	a = m.M
	if fG == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	c5 = Fn8301(m, a3)
	a = m.M
	if c5 == 0 {
		goto ag
	}
	g = c5
	goto ae
bk:
	c6 = 0
	a5 = 844
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[79])))
	fJ = m.Env.PyDict_SetItem(m, a4, fI, d)
	a = m.M
	if fJ < c6 {
		i = c6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fK = m.G1
	a6 = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[84])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, f)
	a = m.M
	if fN < a6 {
		i = a6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fO = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[95])))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c8 == 0 {
		goto bp
	}
	fQ = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, e, c7)
	a = m.M
	D = fQ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if D == 0 {
		i = a6
		j = g
		k = d
		l = f
		n = a5
		o = c
		goto a
	}
	fS = m.G1
	c9 = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[95])))
	fU = m.Env.PyDict_SetItem(m, p, fT, D)
	a = m.M
	if c9 <= fU {
		goto br
	}
	aq = p
	bd = c9
	be = g
	bf = d
	bg = f
	bh = 844
	bi = c
	goto aB
bp:
	fR = m.Env.PyObject_GetAttr(m, e, c7)
	a = m.M
	D = fR
	goto bq
br:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	fW = m.G35
	if a7 == fW {
		goto ai
	}
	if fV&536870912 != 0 {
		goto ai
	}
	fX = m.G35
	fY = m.Env.PyType_IsSubtype(m, a7, fX)
	a = m.M
	if fY == 0 {
		goto bs
	}
ai:
	fZ = Fn8440(m, p, c)
	a = m.M
	dd = fZ
bt:
	if 0 <= dd {
		goto bu
	}
	i = p
	j = g
	k = d
	l = f
	n = 844
	o = c
	goto a
bs:
	f0 = Fn8441(m, p, c)
	a = m.M
	dd = f0
	goto bt
bu:
	f1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[96])))
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f2)+64))
	if df == 0 {
		goto bv
	}
	f3 = m.G1
	f4 = m.Env.Py_EnterRecursiveCall(m, f3+12755)
	a = m.M
	if f4 != 0 {
		goto aj
	}
	dg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, g, de, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dg != 0 {
		dh = dg
		goto ak
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 != 0 {
		goto aj
	}
	f6 = m.G1
	f7 = m.G20
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.Env.PyErr_SetString(m, f8, f6+51292)
	a = m.M
aj:
	dv = p
	dw = g
	dx = f
	dy = 844
	dz = c
	goto K
ak:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto al
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aE = dh
	aF = d
	aG = f
	aH = c
	goto aq
bv:
	a8 = m.Env.PyObject_Call(m, g, de, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 != 0 {
		dh = a8
		goto ak
	}
	F = p
	G = g
	H = d
	I = f
	J = 844
	K = c
	goto f
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, dx, b, a0, al, a1, aD, a2, aE, a3, aF, a4, dy, dz, aG, a5 int32
	var aH, a6, aI, a7, am, dA, dB, dC, dD, dE, a8, a9, aJ, aK, dF, aL int32
	var aM, N, O, dG, dH, dI, dJ, ba, P, ae, c, Q, bb, bc, l, bd int32
	var dK, dL, be, bf, an, dM, bg, af, g, bh, aN, aO, r, h, f, e int32
	var dN, dO, bi, dP, aP, bj, aQ, bk, aR, bl, aS, bm, bn, dQ, dR, dS int32
	var bo, bp, bq, i, br, bs, dT, dU, dV, bt, dW, dX, dY, dZ, bu, d0 int32
	var d1, d2, d3, d4, d5, d6, bv, bw, bx, by, d7, d8, bz, o, bA, bB int32
	var d9, ea, eb, ec, bC, aT, ed, ee, ef, eg, bD, eh, ei, ej, bE, bF int32
	var bG, d, ao, bH, bI, bJ, ek, el, j, bK, bL, bM, bN, bO, bP, bQ int32
	var em, en, bR, eo, ep, eq, R, bS, er, es, p, bT, bU, bV, bW, bX int32
	var bY, et, eu, n, bZ, aU, b0, b1, b2, b3, b4, ag, ap, ev, ew, b5 int32
	var b6, b7, ex, ey, b8, ez, eA, eB, S, eC, eD, q, b9, ca, cb, cc int32
	var eE, eF, eG, eH, cd, ce, cf, cg, ch, ci, eI, eJ, T, cj, ck, cl int32
	var cm, eK, eL, eM, cn, co, U, eN, cp, eO, eP, cq, eQ, eR, eS, s int32
	var aq, cr, eT, eU, cs, eV, eW, eX, k, ct, cu, eY, ah, eZ, e0, aV int32
	var e1, e2, e3, t, cv, e4, e5, e6, e7, e8, aW, cw, cx, cy, cz, e9 int32
	var ai, cA, cB, cC, ar, cD, fa, fb, cE, cF, cG, cH, cI, cJ, cK, V int32
	var W, cL, cM, v, w, x, y, z, A, B, cN, C, D, X, as, at int32
	var au, av, E, F, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aX int32
	var cZ, aY, c0, c1, c2, c3, c4, G, H, I, J, K, L, c5, Y, Z int32
	var aa, ab, ac, ad, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, u, aw, dk, dl, ax, dm, dn, ay, do, dp, aj, az, fc, fd int32
	var fe, aA, dq, dr, aB, ds, dt, aC, du, dv, dw, ak int32
	var ff, fg int64
	_, _ = dC, fe
	aZ = 0
	dx = m.G0
	b = dx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	if l3 == aZ {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto G
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 76622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27538
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, am+124398, b)
	a = m.M
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	dw = m.G1
	Fn8736(m, dw+76582, 2078, dw+3760)
	a = m.M
	ak = 0
h:
	m.G0 = b + 96
	return ak
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 76622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27538
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, az+124398, b+32)
	a = m.M
	goto f
as:
	aj = O + 2
	goto d
at:
	aj = O + 3
	goto d
au:
	aj = l2 + aK
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto av
	}
	bb = m.G1
	Fn8736(m, bb+76582, 2089, bb+3760)
	a = m.M
	u = 0
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		ak = u
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		ak = u
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		ak = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ak = u
	goto h
J:
	a8 = 3
	a9 = l2 & a8
	if a9 == a8 {
		aM = l2
		goto aw
	}
	aJ = b + 80 + l2<<2
	aK = 0
ax:
	dF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dF == 0 {
		goto au
	}
	aL = aK + 1
	if a9^aL != 3 {
		aJ = aJ + 4
		aK = aL
		goto ax
	}
	aM = l2 + aL
aw:
	if uint32(l2) < 3 {
		goto i
	}
	N = b + 80 + aM<<2
	O = aM
ay:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if dG == 0 {
		aj = O
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dH != 0 {
		goto az
	}
	aj = O + 1
	goto d
ap:
	dD = m.G1
	dE = Fn8873(m, l3, a1, b+64, b+80, l2, al, dD+76622)
	a = m.M
	if dE < 0 {
		goto f
	}
	goto J
G:
	if l2 != 3 {
		goto ar
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	goto i
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	dy = m.G1
	dz = Fn8873(m, l3, a1, b+64, b+80, l2, al, dy+76622)
	a = m.M
	if dz < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto J
I:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a3 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	goto H
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	goto I
az:
	dI = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dI == 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dJ == 0 {
		goto at
	}
	ba = O + 4
	if ba != 3 {
		N = N + 16
		O = ba
		goto ay
	}
	goto i
av:
	bc = 0
	l = m.Env.PyList_New(m, bc)
	a = m.M
	if l != 0 {
		goto aG
	}
	cZ = 2090
aH:
	aY = 0
	c0 = cZ
	c1 = aY
	c2 = aY
	c3 = aY
aI:
	c4 = 0
	G = c0
	H = c4
	I = c4
	J = c1
	K = c2
	L = c3
a:
	c5 = m.G1
	Fn8736(m, c5+76582, G, c5+3760)
	a = m.M
	Y = H
	Z = I
	aa = bc
	ab = J
	ac = K
	ad = L
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto L
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if l == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ab == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if Y == 0 {
		u = aa
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		u = aa
		goto j
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dj
	if dj != 0 {
		u = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	u = aa
	goto j
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = m.G14
	if bd == dK {
		goto aJ
	}
	dL = m.G13
	if bd != dL {
		goto aK
	}
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		bf = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
	bf = 0
aL:
	g = ae
	bh = bf
	aN = 0
aM:
	aO = 0
	r = bh
	h = aO
	f = aO
	e = aO
w:
	if aN != 0 {
		goto aN
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = m.G14
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dN != dO {
		goto aO
	}
	if bi <= r {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(dP+r<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bj < 1073741824 {
		aR = aP
		bl = bj
		goto M
	}
	aS = aP
N:
	d = aS
	ao = r + 1
aP:
	if h == 0 {
		goto x
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto x
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bM = 0
	if j != 0 {
		goto aR
	}
	cL = 2092
	cM = f
aS:
	v = g
	w = cL
	x = d
	y = cM
	z = e
	A = 0
	B = bM
b:
	cN = 0
	C = cN
	D = cN
	X = v
	as = w
	at = x
	au = y
	av = z
	E = A
	F = B
y:
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	if C == 0 {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	cY = m.G1
	Fn8736(m, cY+76582, as, cY+3760)
	a = m.M
	aX = 0
	Y = aX
	Z = aX
	aa = aX
	ab = at
	ac = au
	ad = av
	goto K
aK:
	an = m.Env.PyObject_GetIter(m, ae)
	a = m.M
	if an == 0 {
		cZ = 2091
		goto aH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dM)+112))
	if bg != 0 {
		g = an
		bh = -1
		aN = bg
		goto aM
	}
	af = 0
	v = an
	w = 2091
	x = af
	y = af
	z = af
	A = af
	B = af
	goto b
Q:
	cL = bS
	cM = j
	goto aS
c:
	v = g
	w = V
	x = d
	y = j
	z = n
	A = W
	B = 0
	goto b
R:
	C = cH
	D = 0
	X = g
	as = cI
	at = d
	au = j
	av = n
	E = cJ
	F = cK
	goto y
S:
	cH = cE
	cI = cF
	cJ = cG
	cK = 0
	goto R
T:
	V = 2102
	W = U
	goto c
k:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aT
	}
	c0 = 2104
	c1 = h
	c2 = f
	c3 = e
	goto aI
aN:
	bm = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bm != 0 {
		d = bm
		ao = r
		goto aP
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto k
	}
	dQ = m.G25
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = Fn8760(m, bn, dR)
	a = m.M
	if dS != 0 {
		goto aU
	}
	bo = 0
	v = g
	w = 2091
	x = h
	y = f
	z = e
	A = bo
	B = bo
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
	aS = aR
	goto N
aO:
	if bi <= r {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		aS = aQ
		goto N
	}
	aR = aQ
	bl = bk
	goto M
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aT:
	br = 0
	bs = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	dU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	dV = m.Env.PyDict_SetItem(m, i, dT, dU)
	a = m.M
	if dV < br {
		bG = br
		goto V
	}
	bt = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[102])))
	dY = m.Env.PyDict_SetItem(m, i, dX, Q)
	a = m.M
	if dY < bt {
		bG = bt
		goto V
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dZ == 0 {
		goto W
	}
	bu = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[103])))
	d2 = m.Env.PyDict_SetItem(m, i, d1, l)
	a = m.M
	if bu <= d2 {
		goto W
	}
	G = 2106
	H = bu
	I = i
	J = h
	K = f
	L = e
	goto a
V:
	v = i
	w = 2104
	x = h
	y = f
	z = e
	A = bG
	B = 0
	goto b
W:
	d3 = m.G18
	if P == d3 {
		goto X
	}
	d4 = m.G17
	if P == d4 {
		goto X
	}
	d5 = m.G5
	if P != d5 {
		goto aV
	}
X:
	d6 = m.G18
	bx = base.B2i32(P == d6)
aW:
	if bx == 0 {
		goto aX
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = 0
	o = m.Env.PyObject_VectorcallMethod(m, d8, b+64, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto Y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if o != 0 {
		goto aZ
	}
	G = 2109
	H = bz
	I = i
	J = h
	K = f
	L = e
	goto a
aV:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aW
	}
	G = 2108
	H = bv
	I = i
	J = h
	K = f
	L = e
	goto a
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
a0:
	Y = bE
	Z = i
	aa = i
	ab = h
	ac = f
	ad = e
	goto K
aa:
	if bD == 0 {
		goto ab
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[105])))
	ej = m.Env.PyDict_SetItem(m, i, ei, o)
	a = m.M
	if 0 <= ej {
		goto ab
	}
	G = 2111
	H = o
	I = i
	J = h
	K = f
	L = e
	goto a
aX:
	aT = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[105])))
	ef = m.G17
	eg = m.Env.PyDict_SetItem(m, i, ee, ef)
	a = m.M
	if aT <= eg {
		bE = aT
		goto Z
	}
	G = 2113
	H = aT
	I = i
	J = h
	K = f
	L = e
	goto a
aZ:
	d9 = m.G18
	if o == d9 {
		goto ac
	}
	ea = m.G17
	if o == ea {
		goto ac
	}
	eb = m.G5
	if o != eb {
		goto a1
	}
ac:
	ec = m.G18
	bD = base.B2i32(o == ec)
	goto aa
a1:
	bC = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aa
	}
	G = 2110
	H = o
	I = i
	J = h
	K = f
	L = e
	goto a
ab:
	bE = o
	goto Z
aR:
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G16
	en = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[106])))
	if bQ == em {
		goto a3
	}
	eo = m.G35
	if bQ != eo {
		goto a4
	}
a3:
	ep = Fn8894(m, d, bR)
	a = m.M
	R = ep
a5:
	bS = 2093
	if R != 0 {
		goto a6
	}
	v = g
	w = bS
	x = d
	y = j
	z = e
	A = c
	B = bM
	goto b
a4:
	eq = m.Env.PyObject_GetItem(m, d, bR)
	a = m.M
	R = eq
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto ad
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if p == 0 {
		goto Q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
a7:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	n = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto E
	}
	aU = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		b1 = aU
		goto a8
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0
a8:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if n == 0 {
		goto Q
	}
	if e == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto F
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ag = 0
	ap = 2094
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[108])))
	b5 = m.Env.PySequence_Contains(m, n, ew)
	a = m.M
	if b5 < ag {
		V = ap
		W = ag
		goto c
	}
	if b5 != 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G16
	ey = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[106])))
	if b7 == ex {
		goto ba
	}
	ez = m.G35
	if b7 != ez {
		goto bb
	}
ba:
	eA = Fn8894(m, d, b8)
	a = m.M
	S = eA
bc:
	if S != 0 {
		goto bd
	}
	v = g
	w = ap
	x = d
	y = j
	z = n
	A = ag
	B = c
	goto b
e:
	U = 0
	eN = m.Env.PyDict_SetItem(m, Q, j, n)
	a = m.M
	if U <= eN {
		goto be
	}
	V = 2096
	W = U
	goto c
bb:
	eB = m.Env.PyObject_GetItem(m, d, b8)
	a = m.M
	S = eB
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto af
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if q == 0 {
		V = ap
		W = ag
		goto c
	}
	eE = m.G18
	if q == eE {
		goto ah
	}
	eF = m.G17
	if q == eF {
		goto ah
	}
	eG = m.G5
	if q != eG {
		goto bf
	}
ah:
	eH = m.G18
	cf = base.B2i32(q == eH)
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if cf == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, eJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cl = 2095
	if T == 0 {
		V = cl
		W = ag
		goto c
	}
	cm = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[108])))
	eM = m.Env.PyObject_SetItem(m, n, eL, T)
	a = m.M
	if eM < cm {
		cE = T
		cF = cl
		cG = cm
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
bf:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cd <= ce {
		cf = ce
		goto bg
	}
	cH = q
	cI = ap
	cJ = 0
	cK = cd
	goto R
be:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G16
	eP = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[106])))
	if cp == eO {
		goto bi
	}
	eQ = m.G35
	if cp != eQ {
		goto bj
	}
bi:
	eR = Fn8894(m, d, cq)
	a = m.M
	s = eR
bk:
	aq = 2098
	if s == 0 {
		V = aq
		W = U
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eT = m.G16
	eU = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[100])))
	if cr == eT {
		goto bl
	}
	eV = m.G35
	if cr != eV {
		goto bm
	}
bl:
	eW = Fn8894(m, s, cs)
	a = m.M
	k = eW
bn:
	if k == 0 {
		cE = s
		cF = aq
		cG = U
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	eY = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[111])))
	eZ = m.G5
	if ah != eZ {
		goto bo
	}
	e0 = m.G5
	if k != e0 {
		goto l
	}
	ai = 0
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto al
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if ai == 0 {
		r = ao
		h = d
		f = j
		e = n
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cC <= ar {
		goto am
	}
	if ar <= cC>>1 {
		goto am
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar + 1
	fa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+ar<<2))) = j
	r = ao
	h = d
	f = j
	e = n
	goto w
bj:
	eS = m.Env.PyObject_GetItem(m, d, cq)
	a = m.M
	s = eS
	goto bk
bm:
	eX = m.Env.PyObject_GetItem(m, s, cs)
	a = m.M
	k = eX
	goto bn
bq:
	e9 = m.Env.PyUnicode_Equal(m, k, ah)
	a = m.M
	ai = base.B2i32(e9 == 0)
	goto m
l:
	t = m.Env.PyObject_RichCompare(m, k, ah, int32(3))
	a = m.M
	if t != 0 {
		goto br
	}
	cv = 0
	C = cv
	D = k
	X = g
	as = aq
	at = d
	au = j
	av = n
	E = U
	F = cv
	goto y
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G10
	if aV == e1 {
		goto l
	}
	e2 = m.G26
	if aV != e2 {
		goto bs
	}
	if k != ah {
		goto l
	}
	ai = 0
	goto m
bs:
	e3 = m.G27
	if aV != e3 {
		goto l
	}
	if k != ah {
		goto bq
	}
	ai = 0
	goto m
br:
	e4 = m.G18
	if t == e4 {
		goto an
	}
	e5 = m.G17
	if t == e5 {
		goto an
	}
	e6 = m.G5
	if t != e6 {
		goto bt
	}
an:
	e7 = m.G18
	aW = base.B2i32(t == e7)
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto ao
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	cy = 0
	if cy <= aW {
		ai = aW
		goto m
	}
	cz = 0
	C = cz
	D = k
	X = g
	as = aq
	at = d
	au = j
	av = n
	E = cz
	F = cy
	goto y
bt:
	e8 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aW = e8
	goto bu
am:
	fb = m.Env.PyList_Append(m, l, j)
	a = m.M
	if fb != -1 {
		r = ao
		h = d
		f = j
		e = n
		goto w
	}
	goto T
	goto T
}
func Fn9836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ea, b, bA, aK, aL, bB, aM, bC, aN, bD, eb, ec, bE, ed, bF int32
	var ee, bG, aO, bH, ef, ab, bI, aP, eg, ac, eh, ei, ej, ad, bJ, bK int32
	var ae, bL, bM, af, bN, aQ, aR, aS, bO, ek, bP, el, bQ, aT, em, ag int32
	var bR, x, d, en, ah, eo, ep, eq, I, er, bS, bT, bU, es, et, eu int32
	var ai, bV, bW, aj, bX, bY, bZ, b0, b1, b2, b3, ev, aU, b4, ew, ex int32
	var aV, ey, aW, b5, ez, eA, aX, b6, aY, b7, eB, aZ, b8, eC, eD, a0 int32
	var eE, a1, b9, eF, eG, a2, ca, a3, cb, cc, cd, ce, cf, cg, eH, f int32
	var e, g, ch, eI, eJ, eK, a4, ci, cj, eL, ck, J, a5, cl, c, cm int32
	var cn, eM, eN, co, eO, eP, eQ, eR, a6, cp, cq, K, cr, p, eS, eT int32
	var a7, cs, eU, ct, a8, q, eV, eW, eX, eY, eZ, ak, cu, cv, e0, e1 int32
	var T, cw, cx, cy, L, cz, cA, e2, e3, e4, e5, U, a9, cB, cC, e6 int32
	var cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, V, al, N, fe, ff, r int32
	var cG, cH, cI, ba, fg, cJ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, am, an, O, fs, ft, s, cK, cL, bb, fu, cM, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, ao, bc, P, y, cN, cO, fG, fH, fI int32
	var cP, cQ, cR, cS, fJ, fK, bd, Q, cT, R, cU, cV, fL, fM, t, be int32
	var cW, cX, bf, fN, cY, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var ap, bg, u, cZ, c0, fZ, f0, f1, bh, bi, bj, bk, c1, c2, c3, c4 int32
	var c5, c6, c7, bl, bm, v, f2, f3, f4, n, c8, c9, da, f5, f6, f7 int32
	var bn, bo, bp, bq, db, aq, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, w, f8, f9, ga, o, dn, do, dp, gb, gc, gd, br, bs, bt, bu int32
	var dq, ar, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, z, A, B, C, D, E, as, W, at, au, av, aw, ax, dG, dH int32
	var ay, az, aA, aB, aC, aD, dI, dJ, F, aE, aF, G, H, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, bv, bw, bx, by, bz, dU, h, i, j int32
	var k, l, dV, dW, dX, dY, dZ, d0, d1, d2, aG, d3, d4, aH, d5, d6 int32
	var aI, d7, d8, X int32
	var ge, gf int64
	var gg, gh, gi, Y, Z, S, gj, gk, aJ, d9 float64
	_, _, _, _ = ej, er, eu, eR
	aa = 0
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bA = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gf
	if l3 == aa {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto j
	}
	if aK == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 65660
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bS = I + 6718
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto ax
	}
	bT = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto az
	}
	bU = I + 27538
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, I+124398, b)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	bZ = m.G1
	Fn9626(m, bZ+65636, 2182, bZ+2429)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
a:
	if h == 0 {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto m
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto o
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		X = j
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		X = j
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		X = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	X = j
	goto e
s:
	dU = m.G1
	Fn9626(m, dU+65636, bx, dU+2429)
	a = m.M
	h = bv
	i = bw
	j = 0
	k = by
	l = bz
	goto a
H:
	bv = dQ
	bw = 0
	bx = dR
	by = dS
	bz = dT
	goto s
I:
	if b3 == 0 {
		goto aB
	}
	ev = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[114])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		aV = aU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[114])))
	aV = ex
aC:
	ey = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[115])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		aX = aW
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b5 + 1
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[115])))
	aX = eA
aD:
	b6 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[116])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= b7 {
		f = aV
		e = aX
		g = aY
		goto J
	}
	cc = aV
	cd = b7
	ce = b6 + 1040784
	cf = aX
	cg = aY
aE:
	*(*int32)(unsafe.Add(a, uint32(cg))) = cd + 1
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cc
	e = cf
	g = eH
J:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eI = m.G10
	if ch != eI {
		goto aF
	}
	gg = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	Y = gg
K:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto L
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto L
	}
	dQ = f
	dR = 2202
	dS = e
	dT = g
	goto H
aG:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto I
	}
	b2 = 0
	dQ = b0
	dR = 2193
	dS = b2
	dT = b2
	goto H
f:
	en = m.G18
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == en {
		goto M
	}
	eo = m.G17
	if x == eo {
		goto M
	}
	ep = m.G5
	if x != ep {
		goto aG
	}
M:
	eq = m.G18
	b3 = base.B2i32(x == eq)
	goto I
D:
	switch l2 + -1 {
	case 0:
		aQ = 0
		aR = aa
		goto N
	case 1:
		bM = aa
		goto O
	case 2:
		goto aH
	default:
		goto au
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
E:
	eb = m.G1
	ec = Fn9730(m, l3, l1+l2<<2, b+80, b+96, l2, aK, eb+65660)
	a = m.M
	if ec < 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE != 0 {
		aO = bE
		goto aI
	}
	ed = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto aJ
	}
	ee = m.G17
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
aJ:
	bG = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aO = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		aP = bH
		goto aK
	}
	ef = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[117])))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	aP = ab
aK:
	if l2 != 0 {
		x = aO
		d = aP
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg != 0 {
		x = aO
		d = aP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 65660
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 124857
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ac+124398, b+48)
	a = m.M
	goto j
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto E
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto F
at:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto G
N:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	if aQ != 0 {
		aT = aQ
		goto aQ
	}
	ek = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bP {
		goto aR
	}
	el = m.G17
	*(*int32)(unsafe.Add(a, uint32(el))) = bP + 1
aR:
	bQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	aT = bQ
aQ:
	if aR != 0 {
		x = aT
		d = aR
		goto f
	}
	em = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	x = aT
	d = ag
	goto f
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	aQ = af
	aR = bM
	goto N
aH:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bM = ae
	goto O
av:
	bS = I + 7192
	goto aw
ax:
	bT = 1
	goto ay
az:
	bU = I + 124857
	goto aA
aB:
	eB = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[118])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		a0 = aZ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[118])))
	a0 = eD
aV:
	eE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[119])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		a2 = a1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[119])))
	a2 = eG
aW:
	ca = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[120])))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		f = a0
		e = a2
		g = a3
		goto J
	}
	cc = a0
	cd = cb
	ce = ca + 1040788
	cf = a2
	cg = a3
	goto aE
aF:
	eJ = m.G26
	if ch == eJ {
		gh = m.Env.PyLong_AsDouble(m, ah)
		a = m.M
		Y = gh
		goto K
	}
	gi = Fn9837(m, ah)
	a = m.M
	Y = gi
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		cj = a4
		goto aX
	}
	ci = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	cj = ci
aX:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= eL {
		goto aY
	}
	bd = cj
	Q = 0
	d9 = Y
aZ:
	if 1073741823 < bd {
		goto P
	}
	cT = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	R = m.Env.PyFloat_FromDouble(m, d9)
	a = m.M
	if R != 0 {
		goto a0
	}
	bv = f
	bw = Q
	bx = 2211
	by = e
	bz = g
	goto s
g:
	if F == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bv = f
	bw = aE
	bx = aF
	by = e
	bz = g
	goto s
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	F = az
	aE = aA
	aF = aB
	G = aC
	H = aD
	goto g
w:
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if as == 0 {
		F = at
		aE = au
		aF = av
		G = aw
		H = ax
		goto g
	}
	ay = as
	az = at
	aA = au
	aB = av
	aC = aw
	aD = ax
	goto Q
b:
	as = z
	W = e
	at = A
	au = B
	av = C
	aw = D
	ax = E
	goto w
S:
	dF = 0
	z = dF
	A = dF
	B = c
	C = dC
	D = dD
	E = dE
	goto b
T:
	dC = dA
	dD = dB
	dE = 0
	goto S
U:
	dA = dz
	dB = 0
	goto T
x:
	f8 = m.G5
	if c != f8 {
		o = c
		goto a1
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[121])))
	o = ga
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	do = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	dp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = 25
	bs = 31
	bt = 2
	bu = 7
	dq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ar = Fn9751(m, b+80, 3, gb+gc+gd, dp<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dp)>>(uint(bt)%32))&bu|(do<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(do)>>(uint(bt)%32))&bu)|(dq<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dq)>>(uint(bt)%32))&bu))
	a = m.M
	if ar != 0 {
		goto a3
	}
	z = w
	A = r
	B = c
	C = al
	D = 0
	E = o
	goto b
V:
	dm = 0
	z = dm
	A = dk
	B = c
	C = dl
	D = dm
	E = K
	goto b
y:
	f2 = m.G5
	if c != f2 {
		n = c
		goto a4
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[121])))
	n = f4
a4:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	da = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	db = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aq = Fn9751(m, b+80, 3, f5+f6+f7, da<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(da)>>(uint(bp)%32))&bq|(c9<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(c9)>>(uint(bp)%32))&bq)|(db<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(db)>>(uint(bp)%32))&bq))
	a = m.M
	if aq != 0 {
		goto a6
	}
	z = n
	A = 0
	B = c
	C = an
	D = v
	E = s
	goto b
z:
	dC = bl
	dD = 0
	dE = bm
	goto S
aY:
	ck = 0
	J = ck
	a5 = e + 16
	Z = Y
	cl = ck
a7:
	c = *(*int32)(unsafe.Add(a, uint32(a5)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G27
	if cn == eM {
		goto W
	}
	eN = m.G5
	if c == eN {
		goto W
	}
	co = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, co+27439, b+32)
	a = m.M
	a6 = 0
	z = c
	A = a6
	B = J
	C = 2203
	D = a6
	E = a6
	goto b
a9:
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = fK
	Q = c
	d9 = aJ
	goto aZ
W:
	if J == 0 {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	K = 0
	cr = 2204
	p = m.Env.PyFloat_FromDouble(m, base.F64_abs(Z))
	a = m.M
	if p == K {
		dz = cr
		goto U
	}
	eS = m.G5
	if f == eS {
		goto X
	}
	eT = m.G5
	if p == eT {
		goto X
	}
	S = *(*float64)(unsafe.Add(a, uint32(p)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a7) {
		goto ba
	}
	cs = 1
	eU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_lt(S, base.F64_convert_i32_s(eU*(cs-a7&3))) != 0 {
		L = cs
		goto c
	}
B:
	L = 0
c:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if L == 0 {
		goto bb
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[122])))
	if c == e3 {
		goto bc
	}
	e4 = m.G5
	if c == e4 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e5 != 1 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = U & 32
	cB = int32(uint32(U)>>2) & 7
	if cB == 1 {
		goto bd
	}
	if cB != 2 {
		goto be
	}
	if a9 == 0 {
		goto bf
	}
	if U&64 != 0 {
		goto bg
	}
	cC = 28
bh:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cC))))
	V = e6
h:
	if V != 66 {
		goto C
	}
bc:
	al = 2206
	N = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if N == 0 {
		bl = al
		bm = K
		goto z
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[123])))
	r = m.Env.PyObject_Format(m, N, ff)
	a = m.M
	if r != 0 {
		goto bi
	}
	cG = 0
	z = N
	A = cG
	B = c
	C = al
	D = cG
	E = K
	goto b
Z:
	cy = 0
	z = p
	A = cy
	B = c
	C = cr
	D = cx
	E = cy
	goto b
i:
	cw = 0
	if cw <= T {
		L = T
		goto c
	}
	cx = cw
	goto Z
X:
	e0 = m.Env.PyObject_RichCompare(m, p, f, int32(0))
	a = m.M
	e1 = Fn9753(m, e0)
	a = m.M
	T = e1
	goto i
ba:
	if uint64(base.I64_reinterpret_f64(S)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(S, float64(0)) == 0 {
		goto B
	}
	L = 1
	goto c
bj:
	ct = a7 & 3
	if base.F64_ge(S, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(ct) {
		goto B
	}
	if base.F64_lt(S, float64(1.073741824e+09)) != 0 {
		L = 1
		goto c
	}
bl:
	a8 = 0
	q = m.Env.PyObject_RichCompare(m, p, f, a8)
	a = m.M
	if q == a8 {
		cx = a8
		goto Z
	}
	eV = m.G18
	if q == eV {
		goto aa
	}
	eW = m.G17
	if q == eW {
		goto aa
	}
	eX = m.G5
	if q != eX {
		goto bm
	}
aa:
	eY = m.G18
	ak = base.B2i32(q == eY)
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		T = ak
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		T = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = ak
	goto i
bk:
	if ct == 0 {
		L = 1
		goto c
	}
	if base.F64_gt(S, float64(-1.073741824e+09)) != 0 {
		goto B
	}
	goto bl
bm:
	eZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ak = eZ
	goto bn
bb:
	bc = 2209
	P = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if P == 0 {
		bl = bc
		bm = K
		goto z
	}
	y = m.Env.PyNumber_InPlaceTrueDivide(m, P, f)
	a = m.M
	if y == 0 {
		dk = P
		dl = bc
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	fG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fH = m.G10
	if fG != fH {
		goto bo
	}
	gj = *(*float64)(unsafe.Add(a, uint32(y)+8))
	aJ = gj
bp:
	if base.F64_ne(aJ, float64(-1)) != 0 {
		goto ac
	}
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto ac
	}
	cP = 0
	z = y
	A = cP
	B = c
	C = bc
	D = cP
	E = K
	goto b
C:
	an = 2208
	O = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if O == 0 {
		dz = an
		goto U
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[124])))
	s = m.Env.PyObject_Format(m, O, ft)
	a = m.M
	if s != 0 {
		goto bq
	}
	dA = an
	dB = O
	goto T
be:
	if a9 == 0 {
		goto br
	}
	if U&64 != 0 {
		goto bs
	}
	cE = 28
bt:
	cF = c + cE
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	V = fd
	goto h
bf:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	V = fb
	goto h
bd:
	if a9 == 0 {
		goto bv
	}
	if U&64 != 0 {
		goto bw
	}
	cD = 28
bx:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+cD))))
	V = e7
	goto h
bg:
	cC = 20
	goto bh
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	V = e9
	goto h
bw:
	cD = 20
	goto bx
br:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fc
	goto bu
bs:
	cE = 20
	goto bt
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G27
	if ba != fg {
		goto by
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		w = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
	w = d
	goto x
by:
	fh = m.G26
	if ba != fh {
		goto bz
	}
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = fk
ae:
	if am != 0 {
		w = am
		goto x
	}
	dk = r
	dl = al
	goto V
bz:
	fl = m.G10
	if ba == fl {
		fm = m.G10
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = fo
		goto ae
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[125])))
	fr = m.Env.PyObject_Format(m, d, fq)
	a = m.M
	am = fr
	goto ae
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G27
	if bb != fu {
		goto bA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		v = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
	v = d
	goto y
bA:
	fv = m.G26
	if bb != fv {
		goto bB
	}
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = fy
ag:
	if ao != 0 {
		v = ao
		goto y
	}
	bl = an
	bm = s
	goto z
bB:
	fz = m.G10
	if bb == fz {
		fA = m.G10
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ao = fC
		goto ag
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[125])))
	fF = m.Env.PyObject_Format(m, d, fE)
	a = m.M
	ao = fF
	goto ag
bo:
	gk = m.Env.PyFloat_AsDouble(m, y)
	a = m.M
	aJ = gk
	goto bp
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cl + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS < fJ {
		J = c
		a5 = a5 + 4
		Z = aJ
		cl = cS
		goto a7
	}
	goto a9
a0:
	cU = 0
	cV = 2211
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[124])))
	t = m.Env.PyObject_Format(m, R, fM)
	a = m.M
	if t == 0 {
		be = 0
		as = be
		W = R
		at = be
		au = Q
		av = cV
		aw = cU
		ax = be
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G27
	if bf != fN {
		goto bC
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		u = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
	u = d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = 25
	bi = 31
	bj = 2
	bk = 7
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c2 = Fn9751(m, b+80, 3, fZ+f0+f1, c0<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c0)>>(uint(bj)%32))&bk|(cZ<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(cZ)>>(uint(bj)%32))&bk)|(c1<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c1)>>(uint(bj)%32))&bk))
	a = m.M
	if c2 != 0 {
		goto bD
	}
	c3 = 0
	as = t
	W = u
	at = c3
	au = Q
	av = cV
	aw = cU
	ax = c3
	goto w
bC:
	fO = m.G26
	if bf != fO {
		goto bE
	}
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ap = fR
ak:
	if ap != 0 {
		u = ap
		goto aj
	}
	bg = 0
	ay = t
	az = bg
	aA = Q
	aB = 2211
	aC = bg
	aD = bg
	goto Q
bE:
	fS = m.G10
	if bf == fS {
		fT = m.G10
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ap = fV
		goto ak
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[125])))
	fY = m.Env.PyObject_Format(m, d, fX)
	a = m.M
	ap = fY
	goto ak
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto am
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	h = f
	i = Q
	j = c2
	k = e
	l = g
	goto a
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < de {
		goto ao
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = df
	if df != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto ap
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = aq
	k = e
	l = g
	goto a
a3:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = ar
	k = e
	l = g
	goto a
}
func Fn10191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 20695
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27538
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+124398, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn10027(m, c5+20666, 288, c5+1596)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 20695
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27538
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+124398, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[128])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+1044740+a8<<2)+1564))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[130])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 291
a:
	cO = m.G1
	Fn10027(m, cO+20666, e, cO+1596)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn10147(m, l3, aV, c+80, c+56, l2, ad, dc+20695)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn10147(m, l3, aV, c+80, c+56, l2, ad, c7+20695)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn10027(m, bb+20666, 288, bb+1596)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 293
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[131])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 295
	goto a
av:
	bh = 293
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[130])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 295
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn10030(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G18
	if o == dA {
		goto G
	}
	dB = m.G17
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G18
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 296
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[134])))
	n = Fn10020(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G27
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 297
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 295
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn10166(m, c+80, 5, fi+fj+132, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 297
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	bD = Fn10022(m, R+917032, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G27
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G26
	if aD == dI {
		dJ = m.G26
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G10
	if aD == dM {
		dN = m.G10
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[141])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G26
	if aE != dU {
		goto aI
	}
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 297
	goto d
aI:
	dY = m.G10
	if aE == dY {
		dZ = m.G10
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[141])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 303
	goto a
aG:
	d = b
	e = 302
	goto a
aJ:
	bE = 303
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G18
	if t == d9 {
		goto K
	}
	ea = m.G17
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G18
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	bJ = Fn10022(m, S+917048, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 305
	goto a
aN:
	d = b
	e = 304
	goto a
aO:
	aG = 305
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[143])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G18
	if v == el {
		goto N
	}
	em = m.G17
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G18
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	bO = Fn10022(m, T+917064, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 307
	goto a
aS:
	d = b
	e = 306
	goto a
aT:
	bP = 307
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[145])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn10174(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	bT = Fn10022(m, U+917080, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 309
	goto a
aV:
	d = b
	e = 308
	goto a
aW:
	bU = 309
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[147])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn10174(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	bY = Fn10022(m, V+917096, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 311
	goto a
aY:
	d = b
	e = 310
	goto a
aZ:
	aI = 311
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[143])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[145])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn10174(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	b2 = Fn10022(m, W+917112, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 313
	goto a
a1:
	d = b
	e = 312
	goto a
a2:
	aJ = 313
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[143])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[147])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn10174(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[131])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	b6 = Fn10022(m, X+917128, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 315
	goto a
a4:
	d = b
	e = 314
	goto a
a5:
	aK = 315
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[145])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[147])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn10174(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[139])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[138])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[151])))
	ce = Fn10022(m, cd+917144, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[152])))
	cg = Fn10022(m, cf+917160, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 316
	goto a
a8:
	d = b
	e = 319
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G12
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn10026(m, Z, cv, cw)
	a = m.M
	Fn10003(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn10062(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 296
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn10201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 73424
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27538
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+124398, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn10027(m, c5+73395, 322, c5+1596)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 73424
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27538
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+124398, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[154])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[154]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+1044740+a8<<2)+1600))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[130])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 324
a:
	cO = m.G1
	Fn10027(m, cO+73395, e, cO+1596)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn10147(m, l3, aV, c+80, c+56, l2, ad, dc+73424)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn10147(m, l3, aV, c+80, c+56, l2, ad, c7+73424)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn10027(m, bb+73395, 322, bb+1596)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 326
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[131])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 328
	goto a
av:
	bh = 326
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[130])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 328
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn10030(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G18
	if o == dA {
		goto G
	}
	dB = m.G17
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G18
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 329
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[134])))
	n = Fn10020(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G27
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 330
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 328
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn10166(m, c+80, 5, fi+fj+127, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 330
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	bD = Fn10022(m, R+917200, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G27
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G26
	if aD == dI {
		dJ = m.G26
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G10
	if aD == dM {
		dN = m.G10
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[141])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G26
	if aE != dU {
		goto aI
	}
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 330
	goto d
aI:
	dY = m.G10
	if aE == dY {
		dZ = m.G10
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[141])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 336
	goto a
aG:
	d = b
	e = 335
	goto a
aJ:
	bE = 336
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G18
	if t == d9 {
		goto K
	}
	ea = m.G17
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G18
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[158])))
	bJ = Fn10022(m, S+917216, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 338
	goto a
aN:
	d = b
	e = 337
	goto a
aO:
	aG = 338
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[143])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G18
	if v == el {
		goto N
	}
	em = m.G17
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G18
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[156])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	bO = Fn10022(m, T+917232, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 340
	goto a
aS:
	d = b
	e = 339
	goto a
aT:
	bP = 340
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[145])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn10174(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	bT = Fn10022(m, U+917248, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 342
	goto a
aV:
	d = b
	e = 341
	goto a
aW:
	bU = 342
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[147])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn10174(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	bY = Fn10022(m, V+917264, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 344
	goto a
aY:
	d = b
	e = 343
	goto a
aZ:
	aI = 344
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[143])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[145])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn10174(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[162])))
	b2 = Fn10022(m, W+917280, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 346
	goto a
a1:
	d = b
	e = 345
	goto a
a2:
	aJ = 346
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[143])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[147])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn10174(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[131])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[163])))
	b6 = Fn10022(m, X+917296, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 348
	goto a
a4:
	d = b
	e = 347
	goto a
a5:
	aK = 348
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[145])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[147])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn10174(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[139])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[164])))
	ce = Fn10022(m, cd+917312, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[165])))
	cg = Fn10022(m, cf+917328, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 349
	goto a
a8:
	d = b
	e = 352
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G12
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn10026(m, Z, cv, cw)
	a = m.M
	Fn10003(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn10062(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 329
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn10822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, d2, c, d3, a3, a4, by, d4, d5, x, aA, d6, d7, d8, aB, bz int32
	var b, bA, bB, d9, a5, ea, O, bC, aC, eb, ec, ed, bD, bE, bF, ee int32
	var ef, eg, bG, bH, y, aD, bI, bJ, bK, eh, bL, ei, a6, ej, P, bM int32
	var bN, ek, el, em, bO, en, a7, eo, Q, bP, bQ, ep, eq, er, bR, z int32
	var e, bS, bT, R, es, bU, et, eu, a8, bV, ev, bW, bX, a9, n, ew int32
	var ex, ey, ez, eA, aE, bY, bZ, eB, b0, eC, S, ba, b1, bb, b2, b3 int32
	var b4, b5, T, bc, b6, bd, be, bf, eD, eE, bg, b7, eF, bh, b8, eG int32
	var b9, ca, eH, eI, eJ, cb, eK, eL, cc, eM, eN, eO, eP, eQ, cd, eR int32
	var eS, eT, eU, bi, o, eV, eW, eX, eY, eZ, aF, ce, cf, e0, e1, bj int32
	var p, e2, e3, e4, e5, e6, aG, cg, ch, bk, bl, v, ci, U, cj, aH int32
	var f, ck, cl, d, e7, e8, e9, cm, fa, fb, bm, w, cn, fc, bn, fd int32
	var V, co, cp, fe, ff, fg, cq, A, cr, cs, ct, cu, cv, cw, cx, fh int32
	var fi, cy, cz, cA, cB, fj, fk, fl, fm, fn, fo, fp, fq, B, cC, cD int32
	var cE, fr, bo, fs, W, cF, cG, ft, fu, fv, cH, q, cI, fw, bp, fx int32
	var X, cJ, cK, fy, fz, fA, cL, r, fB, fC, bq, br, cM, cN, cO, cP int32
	var cQ, C, cR, J, fD, D, cS, K, cT, cU, cV, cW, cX, cY, bs, cZ int32
	var c0, h, c1, c2, c3, c4, c5, c6, fE, bt, fF, Y, c7, c8, fG, fH int32
	var fI, c9, s, fJ, da, fK, db, fL, fM, E, dc, dd, fN, F, de, fO int32
	var fP, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bu, dq, fQ, bv int32
	var fR, Z, dr, ds, fS, fT, fU, dt, t, fV, du, fW, dv, fX, fY, aa int32
	var dw, dx, aI, dy, dz, dA, aJ, u, fZ, dB, f0, dC, f1, f2, ab, dD int32
	var dE, k, l, dF, ac, ad, ae, dG, dH, dI, dJ, dK, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, dL, dM, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, dN, dO, av, aw, ax int32
	var G, H, aX, I, dP, dQ, dR, dS, dT, dU, dV, bw, aY, aZ, a0, a1 int32
	var dW, dX, i, j, g, dY, dZ, a2, d0, d1, ay, az int32
	var f3 int64
	var f4, f5, L, N, f6 float64
	_, _ = d8, ed
	bx = 0
	d2 = m.G0
	c = d2 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	d3 = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f3
	if l3 == bx {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto f
	}
	if a3 == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 25851
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 124857
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+124398, c)
	a = m.M
f:
	bH = m.G1
	Fn10755(m, bH+25824, 77, bH+3402)
	a = m.M
	ay = 0
	az = c
i:
	m.G0 = az + 64
	return ay
c:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a2 == 0 {
		ay = i
		az = g
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d0 {
		ay = i
		az = g
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1
	if d1 != 0 {
		ay = i
		az = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ay = i
	az = g
	goto i
C:
	dW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dW {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dX
	if dX != 0 {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	i = aY
	j = aZ
	g = a0
	goto c
j:
	if G == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	dV = m.G1
	Fn10755(m, dV+25824, aX, dV+3402)
	a = m.M
	bw = 0
	if ax == bw {
		i = bw
		j = av
		g = aw
		goto c
	}
	aY = bw
	aZ = av
	a0 = aw
	a1 = ax
	goto C
r:
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	av = ao
	aw = ap
	ax = aq
	G = ar
	H = as
	aX = at
	I = au
	goto j
k:
	if af == 0 {
		av = ag
		aw = ah
		ax = ai
		G = aj
		H = ak
		aX = al
		I = am
		goto j
	}
	an = af
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
	goto r
D:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	af = aQ
	ag = aS
	ah = c
	ai = aT
	aj = aU
	ak = aD
	al = aV
	am = aW
	goto k
l:
	aQ = aK
	aR = aL
	aS = aM
	aT = 0
	aU = aN
	aV = aO
	aW = aP
	goto D
E:
	dK = 0
	aK = dK
	aL = dG
	aM = dH
	aN = dI
	aO = dJ
	aP = dK
	goto l
h:
	dG = ac
	dH = ad
	dI = 0
	dJ = ae
	goto E
d:
	dF = m.G1
	Fn10755(m, dF+25824, k, dF+3402)
	a = m.M
	i = 0
	j = l
	g = c
	goto c
s:
	aD = 0
	bI = Fn10823(m, b, y)
	a = m.M
	if aD <= bI {
		goto aq
	}
	ac = y
	ad = b
	ae = 78
	goto h
ar:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto as
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bG = Fn10757(m, a5)
	a = m.M
	if bG != 0 {
		y = bG
		goto s
	}
at:
	k = 78
	l = b
	goto d
au:
	if x == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
av:
	bB = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[167])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[168])))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d9, a5, ea)
	a = m.M
	if O == 0 {
		goto ar
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		y = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bC + 1
	y = O
	goto s
z:
	if l2 != 1 {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	b = aB
	goto t
A:
	d4 = m.G1
	d5 = Fn10802(m, l3, l1+l2<<2, c+56, c+52, l2, a3, d4+25851)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d5 < 0 {
		goto au
	}
	if l2 != 0 {
		b = x
		goto t
	}
	if x != 0 {
		b = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 25851
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 124857
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aA+124398, c+32)
	a = m.M
	goto f
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	goto A
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	eh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[167])))
	if bI == 0 {
		goto ay
	}
	ei = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[169])))
	ej = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a6, ej)
	a = m.M
	if P == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		u = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bM + 1
	u = P
G:
	fZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[170])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dC == 0 {
		goto aA
	}
	f1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, u, dB)
	a = m.M
	ab = f1
aB:
	if ab != 0 {
		goto aC
	}
	ac = u
	ad = b
	ae = 79
	goto h
ay:
	en = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[168])))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a7, eo)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		z = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
	z = Q
H:
	e = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if e != 0 {
		goto aE
	}
	dy = z
	dz = b
	dA = 80
aF:
	aJ = 0
	an = dy
	ao = dz
	ap = c
	aq = aJ
	ar = aJ
	as = aJ
	at = dA
	au = aJ
	goto r
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto I
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bN, el)
	a = m.M
	if em != 0 {
		goto aG
	}
	k = 79
	l = b
	goto d
I:
	bO = Fn10757(m, a6)
	a = m.M
	if bO != 0 {
		u = bO
		goto G
	}
	k = 79
	l = b
	goto d
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto J
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bQ, eq)
	a = m.M
	if er != 0 {
		goto aH
	}
	k = 80
	l = b
	goto d
J:
	bR = Fn10757(m, a7)
	a = m.M
	if bR != 0 {
		z = bR
		goto H
	}
	k = 80
	l = b
	goto d
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	es = m.G10
	if R != es {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G10
	if bU != et {
		goto aJ
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(f4, f5) == 0 {
		goto b
	}
	f = 1
a:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if f != 0 {
		goto aK
	}
	d = b
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G26
	if e7 != e8 {
		goto aL
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e9&2 != 0 {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		w = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	w = d
M:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[167])))
	bn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[171])))
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bn, fd)
	a = m.M
	if V == 0 {
		goto aN
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		A = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = co + 1
	A = V
N:
	cr = 0
	cs = Fn10823(m, w, A)
	a = m.M
	if cr <= cs {
		goto aO
	}
	aK = w
	aL = A
	aM = d
	aN = cr
	aO = 83
	aP = 0
	goto l
m:
	dG = e
	dH = b
	dI = aI
	dJ = 80
	goto E
n:
	f = int32(uint32(aH) >> 31)
	goto a
v:
	if U == 0 {
		f = bc
		goto a
	}
	if S&2 != 0 {
		goto aP
	}
	cj = U
aQ:
	aH = cj
	goto n
b:
	f = 0
	goto a
e:
	ci = 0
	if v < ci {
		aI = ci
		goto m
	}
	f = v
	goto a
w:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	v = bl
	goto e
O:
	bj = 0
	p = m.Env.PyObject_RichCompare(m, b, e, bj)
	a = m.M
	if p == bj {
		aI = bj
		goto m
	}
	e2 = m.G18
	if p == e2 {
		goto P
	}
	e3 = m.G17
	if p == e3 {
		goto P
	}
	e4 = m.G5
	if p != e4 {
		goto aR
	}
P:
	e5 = m.G18
	aG = base.B2i32(p == e5)
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		v = aG
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		v = aG
		goto e
	}
	bk = p
	bl = aG
	goto w
aT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = e0 - e1
	goto v
Q:
	f = int32(uint32(cb) >> 31)
	goto a
g:
	bi = 0
	o = m.Env.PyObject_RichCompare(m, b, e, bi)
	a = m.M
	if o == bi {
		aI = bi
		goto m
	}
	eV = m.G18
	if o == eV {
		goto R
	}
	eW = m.G17
	if o == eW {
		goto R
	}
	eX = m.G5
	if o != eX {
		goto aU
	}
R:
	eY = m.G18
	aF = base.B2i32(o == eY)
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		v = aF
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		v = aF
		goto e
	}
	bk = o
	bl = aF
	goto w
aI:
	eB = m.G26
	if R != eB {
		goto aW
	}
	if b == e {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G26
	if b0 != eC {
		goto aX
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != ba {
		goto aY
	}
	T = int32(uint32(S) >> 3)
aZ:
	bc = 0
	if T == bc {
		f = bc
		goto a
	}
	if T == 1 {
		goto aT
	}
	b6 = T<<2 + 8
	bd = T
	be = b + b6
	bf = e + b6
a0:
	eD = *(*int32)(unsafe.Add(a, uint32(be)))
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = eD - eE
	if uint32(bd) < 2 {
		U = bg
		goto v
	}
	b7 = -4
	if bg == 0 {
		bd = bd + -1
		be = be + b7
		bf = bf + b7
		goto a0
	}
	U = bg
	goto v
aJ:
	eu = m.G26
	if bU != eu {
		goto g
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a8) {
		goto a1
	}
	bV = 1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(ev*(bV-a8&3))) == 0 {
		goto b
	}
	f = bV
	goto a
a1:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto a2
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a2:
	bW = a8 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto a3
	}
	bX = 1
	if uint32(bX) < uint32(bW) {
		goto b
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		f = bX
		goto a
	}
a4:
	a9 = 0
	n = m.Env.PyObject_RichCompare(m, b, e, a9)
	a = m.M
	if n == a9 {
		aI = a9
		goto m
	}
	ew = m.G18
	if n == ew {
		goto S
	}
	ex = m.G17
	if n == ex {
		goto S
	}
	ey = m.G5
	if n != ey {
		goto a5
	}
S:
	ez = m.G18
	aE = base.B2i32(n == ez)
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		v = aE
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ == 0 {
		bk = n
		bl = aE
		goto w
	}
	v = aE
	goto e
a3:
	if bW == 0 {
		f = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto a4
a5:
	eA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aE = eA
	goto a6
aW:
	eH = m.G27
	if R != eH {
		goto a7
	}
	if b == e {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eJ = m.G27
	if eI != eJ {
		goto g
	}
	cb = m.Env.PyUnicode_Compare(m, b, e)
	a = m.M
	if cb != -1 {
		goto Q
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto Q
	}
	ac = e
	ad = b
	ae = 80
	goto h
aX:
	eF = m.G10
	if b0 != eF {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bh) {
		goto a8
	}
	b8 = 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(N, base.F64_convert_i32_s(eG*(b8-bh&3))) != 0 {
		f = b8
		goto a
	}
	goto b
aY:
	b1 = 3
	bb = S & b1
	b2 = ba & b1
	if !(uint32(bb) <= uint32(b2)) {
		aH = -1
		goto n
	}
	if !(uint32(b2) <= uint32(bb)) {
		aH = 1
		goto n
	}
	b3 = 3
	b4 = int32(uint32(S) >> (uint(b3) % 32))
	b5 = (b4 - int32(uint32(ba)>>(uint(b3)%32))) * (1 - bb)
	if b5 != 0 {
		aH = b5
		goto n
	}
	T = b4
	goto aZ
a8:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto a9
	}
	if base.F64_gt(N, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a9:
	b9 = bh & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto ba
	}
	ca = 1
	if uint32(ca) < uint32(b9) {
		f = ca
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto O
ba:
	if b9 == 0 {
		goto b
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto O
	}
	f = 1
	goto a
a7:
	eL = m.G31
	if R != eL {
		goto bb
	}
	if b == e {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G31
	if cc != eM {
		goto bc
	}
	eN = Fn10824(m, b, e)
	a = m.M
	f = eN
	goto a
bb:
	eQ = m.G32
	if R != eQ {
		goto g
	}
	if b == e {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G32
	if cd != eR {
		goto bd
	}
	eS = Fn10826(m, b, e)
	a = m.M
	f = eS
	goto a
bc:
	eO = m.G32
	if cc != eO {
		goto g
	}
	eP = Fn10825(m, b, e)
	a = m.M
	f = eP
	goto a
bd:
	eT = m.G31
	if cd != eT {
		goto g
	}
	eU = Fn10827(m, b, e)
	a = m.M
	f = eU
	goto a
aU:
	eZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = eZ
	goto aV
aR:
	e6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aG = e6
	goto aS
aP:
	cj = 0 - U
	goto aQ
aK:
	dq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[167])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[169])))
	fR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bv, fR)
	a = m.M
	if Z == 0 {
		goto be
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		t = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr + 1
	t = Z
T:
	fV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[172])))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dv == 0 {
		goto bf
	}
	fX = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	aa = fX
bg:
	if aa != 0 {
		goto bh
	}
	ac = t
	ad = b
	ae = 81
	goto h
U:
	dy = w
	dz = d
	dA = 83
	goto aF
bi:
	cE = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[167])))
	bo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[173])))
	fs = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fr, bo, fs)
	a = m.M
	if W == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cF + 1
	q = W
V:
	cI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[167])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[174])))
	fx = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bp, fx)
	a = m.M
	if X == 0 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		r = X
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	r = X
W:
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G12
	if fB == fC {
		goto bl
	}
	cQ = -2147483648
	C = 0
	cR = c + 60
	J = r
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	fD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[175])))
	if D == 0 {
		cZ = C
		c0 = J
		goto bn
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cS + 1
bo:
	K = m.Env.PyObject_Vectorcall(m, J, cR, cQ, D)
	a = m.M
	if C == 0 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	bs = 0
	if K != 0 {
		goto bp
	}
	cZ = bs
	c0 = 0
bn:
	aK = 0
	aL = q
	aM = d
	aN = cZ
	aO = 85
	aP = c0
	goto l
Z:
	if bm != 0 {
		w = bm
		goto M
	}
	k = 83
	l = d
	goto d
aL:
	fb = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	bm = fb
	goto Z
aM:
	fa = Fn10828(m, d)
	a = m.M
	bm = fa
	goto Z
aN:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn10757(m, bn)
	a = m.M
	if cq == 0 {
		goto U
	}
	A = cq
	goto N
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if cs == 0 {
		goto bi
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G26
	fi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[176])))
	if cx != fh {
		goto br
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz&-8 != 8 {
		goto bs
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cz&3 != 0 {
		goto bt
	}
	cB = cA
bu:
	fj = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(cB), float64(1000)))
	a = m.M
	B = fj
y:
	if B != 0 {
		goto bv
	}
	k = 84
	l = d
	goto d
br:
	fo = m.G10
	if cx != fo {
		goto bw
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fp = m.Env.PyFloat_FromDouble(m, base.F64_div(f6, float64(1000)))
	a = m.M
	B = fp
	goto y
bs:
	fk = m.G26
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+120))
	fn = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	B = fn
	goto y
bt:
	cB = 0 - cA
	goto bu
bw:
	fq = m.Env.PyNumber_InPlaceTrueDivide(m, d, cy)
	a = m.M
	B = fq
	goto y
bv:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		d = B
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		d = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = B
	goto u
bj:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	ft = m.G22
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cG, fu)
	a = m.M
	if fv != 0 {
		goto bx
	}
	k = 85
	l = d
	goto d
ac:
	cH = Fn10757(m, bo)
	a = m.M
	if cH != 0 {
		q = cH
		goto V
	}
	k = 85
	l = d
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	ac = q
	ad = d
	ae = 85
	goto h
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto by
	}
	fy = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cK, fz)
	a = m.M
	if fA == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cL = Fn10757(m, bp)
	a = m.M
	if cL == 0 {
		goto ad
	}
	r = cL
	goto W
bl:
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cM + 1
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cN + 1
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cQ = 1
	C = br
	cR = c + 56
	J = bq
	goto bm
bp:
	h = Fn10829(m, q, K)
	a = m.M
	if h == 0 {
		aK = K
		aL = q
		aM = d
		aN = bs
		aO = 85
		aP = 0
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + 1
bB:
	c6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[167])))
	bt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[177])))
	fF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bt, fF)
	a = m.M
	if Y == 0 {
		goto bC
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		s = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7 + 1
	s = Y
ah:
	fJ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[178])))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if db == 0 {
		goto bD
	}
	fL = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	E = fL
bE:
	if E != 0 {
		goto bF
	}
	aQ = h
	aR = s
	aS = d
	aT = h
	aU = bs
	aV = 86
	aW = 0
	goto D
ai:
	bu = 0
	an = h
	ao = d
	ap = c
	aq = h
	ar = bu
	as = bu
	at = 86
	au = bu
	goto r
bC:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	fG = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, c8, fH)
	a = m.M
	if fI == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn10757(m, bt)
	a = m.M
	if c9 == 0 {
		goto ai
	}
	s = c9
	goto ah
bD:
	fM = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	E = fM
	goto bE
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	fN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[179])))
	if F != 0 {
		goto bH
	}
	dn = h
	do = E
bI:
	dp = 0
	af = dn
	ag = d
	ah = c
	ai = h
	aj = dp
	ak = do
	al = 86
	am = dp
	goto k
bH:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = de + 1
bJ:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[180])))
	df = m.Env.PyObject_VectorcallMethod(m, fP, c+56, int32(-2147483647), F)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto al
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	if df != 0 {
		aY = df
		aZ = d
		a0 = c
		a1 = h
		goto C
	}
	dm = 0
	dn = dm
	do = dm
	goto bI
be:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto an
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ds, fT)
	a = m.M
	if fU != 0 {
		goto bK
	}
	k = 81
	l = b
	goto d
an:
	dt = Fn10757(m, bv)
	a = m.M
	if dt != 0 {
		t = dt
		goto T
	}
	k = 81
	l = b
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bf:
	fY = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	aa = fY
	goto bg
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		i = aa
		j = b
		g = c
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		i = aa
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = aa
	j = b
	g = c
	goto c
aA:
	f2 = m.Env.PyObject_GetAttr(m, u, dB)
	a = m.M
	ab = f2
	goto aB
aC:
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		i = ab
		j = b
		g = c
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		i = ab
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = ab
	j = b
	g = c
	goto c
}
