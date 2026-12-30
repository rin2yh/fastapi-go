//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p92"
	"unsafe"
)

func Fn375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn252(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+65405, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aW, cT, ai, aX, ax, aY, ay, aZ, cU, cV, az, a0, aA, a1 int32
	var aj, cW, cX, cY, cZ, c0, a2, aB, aC, a3, c1, a4, a5, aD, B, C int32
	var c2, c3, c4, c5, a6, c, a7, p, c6, F, c7, a8, aE, c8, c9, da int32
	var db, a9, l, ba, dc, dd, de, df, dg, aF, bb, bc, bd, be, aG, aH int32
	var dh, di, bf, dj, dk, bg, bh, bi, dl, dm, bj, e, bk, bl, bm, dn int32
	var do, bn, bo, ak, bp, dp, aI, al, bq, dq, br, aJ, bs, bt, G, dr int32
	var ds, dt, du, bu, bv, bw, dv, dw, dx, am, bx, an, by, aK, bz, bA int32
	var bB, aL, bC, H, I, J, bD, bE, k, bF, bG, bH, dy, dz, ao, q int32
	var bI, dA, D, dB, K, dC, dD, bJ, bK, bL, bM, bN, bO, u, j, d int32
	var bP, bQ, dE, L, dF, dG, aM, dH, dI, dJ, dK, bR, bS, n, dL, dM int32
	var dN, dO, dP, aN, bT, bU, bV, bW, dQ, N, dR, dS, aO, dT, dU, dV int32
	var dW, bX, o, dX, dY, dZ, d0, d1, aP, bY, bZ, b0, b1, d2, d3, r int32
	var d4, d5, aQ, aR, b2, b3, b4, b5, O, aS, b6, b7, d6, d7, b8, b9 int32
	var ca, cb, cc, aT, v, s, w, d8, d9, E, ap, P, Q, R, S, T int32
	var cd, ce, cf, cg, aq, aU, aV, ch, ci, ea, eb, ec, ed, ee, U, cj int32
	var ck, cl, cm, cn, V, W, X, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var ar, cx, cy, cz, cA, cB, f, g, h, i, cC, Y, Z, aa, ab, ac int32
	var ad, ae, af, cD, cE, x, y, z, cF, cG, t, A, cH, cI, as, cJ int32
	var cK, at, cL, cM, ag, au, ef, eg, eh, av, cN, cO, aw, cP, cQ, cR int32
	var ah int32
	var ei int64
	_, _, _, _, _ = cY, du, dx, ee, eh
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	ei = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ei
	if l3 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto x
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 42735
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 27538
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aj+124398, b+48)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cR = m.G1
	Fn248(m, cR+42728, 375, cR+3496)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 42735
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 27538
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, au+124398, b+80)
	a = m.M
	goto c
af:
	ag = B + 2
	goto b
ag:
	ag = B + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c6 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[3])))
	c7 = m.G5
	if F != c7 {
		goto ai
	}
	a8 = m.G5
	if p == a8 {
		aG = a8
		goto z
	}
m:
	a9 = 376
	l = m.Env.PyObject_RichCompare(m, p, F, int32(2))
	a = m.M
	if l != 0 {
		goto aj
	}
	ba = 0
	f = ba
	g = c
	h = ba
	i = a9
a:
	cC = m.G1
	Fn248(m, cC+42728, i, cC+3496)
	a = m.M
	Y = 0
	Z = f
	aa = g
	ab = h
n:
	if Z == 0 {
		x = Y
		y = aa
		z = ab
		goto o
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
A:
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		x = ac
		y = ae
		z = af
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		x = ac
		y = ae
		z = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = ac
	y = ae
	z = af
o:
	if z == 0 {
		t = x
		A = y
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		t = x
		A = y
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		t = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = x
	A = y
g:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ah = t
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		ah = t
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		ah = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ah = t
	goto e
C:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ak
	}
	aB = l2
	aC = b + 104 + l2<<2
	a3 = a2
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c1 == 0 {
		ag = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto al
	}
	aD = a4
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aD
	C = b + 104 + aD<<2
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c2 == 0 {
		ag = B
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c3 != 0 {
		goto an
	}
	ag = B + 1
	goto b
ac:
	cZ = m.G1
	c0 = Fn344(m, l3, aX, b+112, b+104, l2, ai, cZ+42735)
	a = m.M
	if c0 < 0 {
		goto c
	}
	goto C
x:
	if l2 != 2 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto f
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	cU = m.G1
	cV = Fn344(m, l3, aX, b+112, b+104, l2, ai, cU+42735)
	a = m.M
	if cV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto y
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c4 == 0 {
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c5 == 0 {
		goto ag
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto am
	}
	goto f
D:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	f = cx
	g = cy
	h = cA
	i = cB
	goto a
E:
	if V == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if X == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	cs = 381
	ct = 0
	if W != 0 {
		goto as
	}
	f = ct
	g = c
	h = 0
	i = cs
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	V = cj
	W = cl
	X = ck
	goto E
s:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto H
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ea = Fn255(m)
	a = m.M
	if ea != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	eb = m.G1
	ec = m.G9
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+52812, b+32)
	a = m.M
at:
	U = 0
	if q == U {
		V = aq
		W = U
		X = U
		goto E
	}
	cj = aq
	ck = U
	cl = U
	goto F
au:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Y = ap
	Z = v
	aa = s
	ab = w
	goto n
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		f = P
		g = Q
		h = S
		i = T
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce == 0 {
		cx = P
		cy = Q
		cz = R
		cA = S
		cB = T
		goto D
	}
	f = P
	g = Q
	h = S
	i = T
	goto a
u:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[4])))
	E = m.Env.PyNumber_Add(m, s, d9)
	a = m.M
	if E != 0 {
		goto av
	}
	f = v
	g = s
	h = w
	i = 386
	goto a
aw:
	dQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[5])))
	dR = m.G5
	if N != dR {
		goto ax
	}
	dS = m.G5
	if d != dS {
		goto h
	}
v:
	b1 = 385
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[6])))
	r = Fn251(m, d3)
	a = m.M
	if r == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d5 = m.G12
	if d4 == d5 {
		goto ay
	}
	O = r
	aS = 0
	b6 = b + 116
	b7 = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	b8 = Fn252(m, O, b6, b7)
	a = m.M
	Fn232(m, aS)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if b8 == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	aT = aG
	v = j
	s = b8
	w = d
	goto u
i:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW <= 1073741823 {
		goto aA
	}
	ac = c
	ad = j
	ae = c
	af = d
	goto A
K:
	if bV == 0 {
		goto aw
	}
	goto i
j:
	bS = 382
	n = m.Env.PyObject_RichCompare(m, d, L, int32(2))
	a = m.M
	if n == 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	dL = m.G18
	if n == dL {
		goto L
	}
	dM = m.G17
	if n == dM {
		goto L
	}
	dN = m.G5
	if n != dN {
		goto aB
	}
L:
	dO = m.G18
	aN = base.B2i32(n == dO)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if aN < 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	bV = aN
	goto K
aD:
	bR = 0
	aT = p
	v = bR
	s = c
	w = bR
	goto u
z:
	aH = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[8])))
	bf = m.Env.PySequence_Contains(m, c, di)
	a = m.M
	if aH <= bf {
		goto aE
	}
	f = aH
	g = c
	h = 0
	i = 377
	goto a
w:
	aG = p
	goto z
N:
	if be == 0 {
		goto aD
	}
	goto w
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = m.G10
	if aE == c8 {
		goto m
	}
	c9 = m.G26
	if aE != c9 {
		goto aF
	}
	if p != F {
		goto m
	}
	goto w
aF:
	da = m.G27
	if aE != da {
		goto m
	}
	if p == F {
		goto w
	}
	db = m.Env.PyUnicode_Equal(m, p, F)
	a = m.M
	be = base.B2i32(db != 0)
	goto N
aj:
	dc = m.G18
	if l == dc {
		goto O
	}
	dd = m.G17
	if l == dd {
		goto O
	}
	de = m.G5
	if l != de {
		goto aG
	}
O:
	df = m.G18
	aF = base.B2i32(l == df)
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bd = 0
	if bd <= aF {
		be = aF
		goto N
	}
	f = bd
	g = c
	h = 0
	i = a9
	goto a
aG:
	dg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aF = dg
	goto aH
aE:
	if bf != 0 {
		goto aI
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[9])))
	bg = m.Env.PyNumber_Add(m, c, dk)
	a = m.M
	if bg != 0 {
		t = bg
		A = c
		goto g
	}
	f = aH
	g = c
	h = 0
	i = 380
	goto a
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aJ:
	bi = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bj = 0
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+112, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if e == 0 {
		f = bj
		g = c
		h = 0
		i = 381
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = m.G13
	if bm == dn {
		goto aK
	}
	do = m.G14
	if bm != do {
		goto aL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn != 3 {
		G = bn
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		aI = bo
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = dp
aM:
	al = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		br = aI
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = dq
aN:
	aJ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs <= 1073741823 {
		bA = ak
		bB = al
		aL = aJ
		bC = bs
		goto S
	}
	H = ak
	I = al
	J = aJ
T:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		u = H
		j = I
		d = J
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE == 0 {
		bL = H
		bM = I
		bN = e
		bO = J
		goto U
	}
	u = H
	j = I
	d = J
k:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	dE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[11])))
	dF = m.G5
	if L != dF {
		goto aO
	}
	dG = m.G5
	if d != dG {
		goto j
	}
	goto i
U:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	u = bL
	j = bM
	d = bO
	goto k
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	q = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if q != 0 {
		goto aQ
	}
	bI = 0
	aq = bI
	aU = dy + 27538
	aV = bI
	goto s
X:
	bF = 0
	P = bF
	Q = c
	R = e
	S = bF
	T = 381
	goto t
aL:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto aP
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
	H = bA
	I = bB
	J = aL
	goto T
aR:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
aS:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bz {
		H = am
		I = an
		J = aK
		goto T
	}
	bA = am
	bB = an
	aL = aK
	bC = bz
	goto S
R:
	if G < 4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dr = m.G1
	ds = m.G9
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+124482, b)
	a = m.M
	goto X
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt == 3 {
		goto aR
	}
	G = bt
	goto R
aU:
	bu = 0
	if G < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bv = m.G1
	if G == 1 {
		goto aW
	}
	bw = 27538
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv + bw
	dv = m.G9
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bv+52812, b+16)
	a = m.M
aV:
	P = bu
	Q = c
	R = e
	S = 0
	T = 381
	goto t
aW:
	bw = 124857
	goto aX
aQ:
	dA = m.G1
	D = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D == 0 {
		aq = 0
		aU = dA + 124857
		aV = 1
		goto s
	}
	dB = m.G1
	K = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if K == 0 {
		aq = D
		aU = dB + 27538
		aV = 2
		goto s
	}
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dD = Fn256(m, dC, 3)
	a = m.M
	if dD < 0 {
		cj = D
		ck = K
		cl = k
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		u = q
		j = D
		d = K
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		u = q
		j = D
		d = K
		goto k
	}
	bL = q
	bM = D
	bN = k
	bO = K
	goto U
aO:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G10
	if aM == dH {
		goto j
	}
	dI = m.G26
	if aM != dI {
		goto aY
	}
	if d == L {
		goto i
	}
	goto j
aY:
	dJ = m.G27
	if aM != dJ {
		goto j
	}
	if d == L {
		goto i
	}
	dK = m.Env.PyUnicode_Equal(m, d, L)
	a = m.M
	bV = base.B2i32(dK != 0)
	goto K
aB:
	dP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = dP
	goto aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
	ac = c
	ad = j
	ae = c
	af = d
	goto A
Y:
	if b0 != 0 {
		goto v
	}
	aT = aG
	v = j
	s = c
	w = d
	goto u
h:
	bX = 384
	o = m.Env.PyObject_RichCompare(m, d, N, int32(2))
	a = m.M
	if o == 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	dX = m.G18
	if o == dX {
		goto Z
	}
	dY = m.G17
	if o == dY {
		goto Z
	}
	dZ = m.G5
	if o != dZ {
		goto aZ
	}
Z:
	d0 = m.G18
	aP = base.B2i32(o == d0)
a0:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if aP < 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	b0 = aP
	goto Y
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G10
	if aO == dT {
		goto h
	}
	dU = m.G26
	if aO != dU {
		goto a1
	}
	if d == N {
		goto v
	}
	goto h
a1:
	dV = m.G27
	if aO != dV {
		goto h
	}
	if d == N {
		goto v
	}
	dW = m.Env.PyUnicode_Equal(m, d, N)
	a = m.M
	b0 = base.B2i32(dW != 0)
	goto Y
aZ:
	d1 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = d1
	goto a0
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b2 + 1
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3 + 1
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto ab
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	O = aQ
	aS = aR
	b6 = b + 112
	b7 = 3
	goto az
av:
	ap = Fn377(m, E, aT, 0)
	a = m.M
	if ap != 0 {
		goto au
	}
	P = v
	Q = s
	R = E
	S = w
	T = 386
	goto t
as:
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(cu <= 1073741823) {
		f = ct
		g = c
		h = 0
		i = cs
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	cw = 381
	ar = 0
	if cv != 0 {
		f = ar
		g = c
		h = ar
		i = cw
		goto a
	}
	cx = ar
	cy = c
	cz = W
	cA = ar
	cB = cw
	goto D
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, cI, b, Y, D, Z, aI, aa, aJ, ab, aK, ac, aL, ad, aM, cJ int32
	var cK, ae, aN, af, ag, ah, aO, aP, aQ, ai, aj, cL, aR, aS, cM, cN int32
	var ak, aT, al, aU, cO, aV, cP, cQ, aW, cR, aX, cS, aY, E, aZ, cT int32
	var a0, cU, a1, F, a2, cV, a3, cW, a4, G, a5, am, an, a6, cX, a7 int32
	var a8, ao, p, q, cY, cZ, c0, c1, a9, ap, H, ba, bb, I, bc, bd int32
	var be, J, bf, aq, ar, as, at, bg, au, bh, c2, bi, c3, bj, av, c4 int32
	var bk, c5, bl, aw, c6, bm, c7, bn, r, s, t, bo, bp, c8, ax, c9 int32
	var x, bq, y, da, br, bs, db, dc, dd, bt, de, df, dg, bu, d, dh int32
	var di, dj, dk, dl, bv, ay, az, bw, bx, dm, by, dn, aA, do, z, bz int32
	var bA, dp, dq, dr, bB, ds, aB, dt, A, bC, bD, du, dv, dw, bE, bF int32
	var bG, f, dx, dy, aC, aD, bH, bI, bJ, bK, j, u, bL, bM, dz, k int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, g, dA, bV, dB, bW, dC, dD, h int32
	var bX, bY, dE, dF, aE, aF, bZ, b0, b1, b2, i, b3, b4, e, dG, l int32
	var b5, b6, b7, b8, b9, ca, cb, cc, K, cd, ce, aG, L, aH, cf, cg int32
	var n, o, ch, ci, cj, ck, c, cl, v, N, cm, cn, O, co, cp, P int32
	var cq, cr, Q, cs, ct, R, cu, cv, B, S, dH, dI, dJ, T, cw, cx int32
	var U, cy, cz, V, cA, cB, W, cC, cD, X, cE, cF, cG, C int32
	var cH, dK, dL, dM int64
	_, _, _ = da, dd, dJ
	w = 0
	cI = m.G0
	b = cI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	Y = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == w {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42994
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	br = y + 6718
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 2 {
		goto W
	}
	bs = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, y+124398, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	cG = m.G1
	Fn1382(m, cG+42791, 433, cG+4195)
	a = m.M
	C = 0
f:
	m.G0 = b + 128
	return C
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 42994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27538
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, S+124398, b+32)
	a = m.M
	goto d
Y:
	B = q + 2
	goto b
Z:
	B = q + 3
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		C = v
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		C = v
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		C = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = v
	goto f
a:
	cl = m.G1
	Fn1382(m, cl+42791, c, cl+4195)
	a = m.M
	v = 0
	goto l
q:
	dh = m.G18
	if d == dh {
		goto A
	}
	di = m.G17
	if d == di {
		goto A
	}
	dj = m.G5
	if d != dj {
		goto aa
	}
A:
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	az = dl
	bw = base.B2i32(d == dk)
ab:
	if 1073741823 < az {
		goto B
	}
	bx = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dm = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[15])))
	if bw == 0 {
		goto ac
	}
	dn = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[16])))
	do = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, by, aA, do)
	a = m.M
	if z == 0 {
		goto ad
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		g = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
	g = z
C:
	dA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[17])))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bW == 0 {
		goto ae
	}
	dC = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, g, bV)
	a = m.M
	h = dC
af:
	if h != 0 {
		goto ag
	}
	aG = 0
	L = g
	aH = 442
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aG == 0 {
		c = aH
		goto a
	}
	n = aG
	o = aH
g:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		c = o
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		c = o
		goto a
	}
	cj = n
	ck = o
ai:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = ck
	goto a
aj:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto E
	}
	de = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bt, df)
	a = m.M
	if dg != 0 {
		goto ak
	}
	c = 441
	goto a
c:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[16])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if x == 0 {
		goto aj
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		d = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
	d = x
	goto q
u:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = w
		ar = ap
		as = ap
		goto F
	case 1:
		bd = ap
		be = w
		goto G
	case 2:
		bb = w
		goto H
	case 3:
		goto al
	default:
		goto T
	}
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+87)))
	if cK&4 == 0 {
		goto am
	}
	ae = l2 << 2
	aN = l1 + ae
	af = b + 64 + ae
	ag = 0
an:
	ah = ag << 2
	aO = *(*int32)(unsafe.Add(a, uint32(l3+16+ah)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if aP == 0 {
		goto ao
	}
	aQ = aP
	ai = af + 4
	aj = b + 96 + ae
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cL == aO {
		goto aq
	}
	aR = 4
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS != 0 {
		aQ = aS
		ai = ai + aR
		aj = aj + aR
		goto ap
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cM = m.G1
	cN = Fn1429(m, aO, b+64, af, b+124, cM+42994)
	a = m.M
	switch cN + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ar
	}
I:
	aV = ag + 1
	if aV != D {
		ag = aV
		goto an
	}
as:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		E = aW
		goto at
	}
	cR = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aX {
		goto au
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX + 1
au:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	E = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		F = aZ
		goto av
	}
	cT = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a0 {
		goto aw
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a0 + 1
aw:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	F = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		G = a2
		goto ax
	}
	cV = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a3 {
		goto ay
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	G = a4
ax:
	if 1 < l2 {
		r = G
		s = E
		t = F
		goto c
	}
	a5 = (2 - l2) & 3
	if a5 == 0 {
		ao = l2
		goto az
	}
	am = b + 96 + l2<<2
	an = l2
	a6 = a5
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if cX == 0 {
		B = an
		goto b
	}
	a7 = an + 1
	a8 = a6 + -1
	if a8 != 0 {
		am = am + 4
		an = a7
		a6 = a8
		goto aA
	}
	ao = a7
az:
	if uint32(l2+1) < 3 {
		r = G
		s = E
		t = F
		goto c
	}
	p = b + 96 + ao<<2
	q = ao
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY == 0 {
		B = q
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cZ != 0 {
		goto aC
	}
	B = q + 1
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto v
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto y
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto z
am:
	cP = m.G1
	cQ = Fn1430(m, l3, b+64, b+96, l2, D, cP+42994, 1)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto as
ar:
	al = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cO<<2))) = al
	goto I
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	goto I
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if c0 == 0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c1 == 0 {
		goto Z
	}
	a9 = q + 4
	if a9 != 2 {
		p = p + 16
		q = a9
		goto aB
	}
	r = G
	s = E
	t = F
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	if ar != 0 {
		av = ar
		goto aM
	}
	c2 = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < bi {
		goto aN
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = bi + 1
aN:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	av = bj
aM:
	if as != 0 {
		aw = as
		goto aO
	}
	c4 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < bk {
		goto aP
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = bk + 1
aP:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	aw = bl
aO:
	if aq != 0 {
		r = aq
		s = av
		t = aw
		goto c
	}
	c6 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bm {
		goto aQ
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	r = bn
	s = av
	t = aw
	goto c
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bf + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	aq = be
	ar = J
	as = bd
	goto F
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bd = I
	be = bb
	goto G
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = H
	goto H
U:
	br = y + 7192
	goto V
W:
	bs = 2
	goto X
E:
	bu = Fn1384(m, ax)
	a = m.M
	if bu != 0 {
		d = bu
		goto q
	}
	c = 441
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
r:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dy = m.G12
	if dx == dy {
		goto aU
	}
	j = 0
	u = f
	bL = b + 64 | 4
	bM = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	dz = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[18])))
	if k == 0 {
		goto aW
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aX:
	bO = m.Env.PyObject_Vectorcall(m, u, bL, bM, k)
	a = m.M
	if j == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bO != 0 {
		v = bO
		goto l
	}
	c = 448
	goto a
aY:
	if ay <= 1073741823 {
		goto aZ
	}
	c = 441
	goto a
aa:
	bv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv < 0 {
		goto aY
	}
	az = ay
	bw = bv
	goto ab
ac:
	ds = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[19])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, by, aB, dt)
	a = m.M
	if A == 0 {
		goto a0
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		f = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bC + 1
	f = A
	goto r
ad:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto L
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bA, dq)
	a = m.M
	if dr != 0 {
		goto a1
	}
	c = 442
	goto a
L:
	bB = Fn1384(m, aA)
	a = m.M
	if bB != 0 {
		g = bB
		goto C
	}
	c = 442
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
a0:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto M
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bD, dv)
	a = m.M
	if dw != 0 {
		goto a2
	}
	c = 448
	goto a
M:
	bE = Fn1384(m, aB)
	a = m.M
	if bE != 0 {
		f = bE
		goto r
	}
	c = 448
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aZ:
	bF = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	bG = 441
	if bF == 0 {
		cj = d
		ck = bG
		goto ai
	}
	c = bG
	goto a
aU:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a4:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aD
	u = aC
	bL = b + 64
	bM = 2
	goto aV
aW:
	aG = j
	L = u
	aH = 448
	goto ah
ae:
	dD = m.Env.PyObject_GetAttr(m, g, bV)
	a = m.M
	h = dD
	goto af
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G12
	if dE == dF {
		goto a5
	}
	i = h
	b3 = b + 64 | 4
	b4 = -2147483647
	e = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dG = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[18])))
	if l == 0 {
		goto a7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b5 + 1
a8:
	b6 = m.Env.PyObject_Vectorcall(m, i, b3, b4, l)
	a = m.M
	if e == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if b6 != 0 {
		v = b6
		goto l
	}
	c = 442
	goto a
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ + 1
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0 + 1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	i = aE
	b3 = b + 64
	b4 = 2
	e = aF
	goto a6
a7:
	K = 442
	if e == 0 {
		n = i
		o = K
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		n = i
		o = K
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		n = i
		o = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = i
	o = K
	goto g
}
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cC, b, l, aF, v, N, aG, O, aH, P, aI, Q, aJ, R, aK int32
	var S, aL, T, aM, U, aN, V, aO, W, aP, cD, cE, X, aQ, Y, Z int32
	var aa, aR, aS, aT, ab, ac, cF, aU, aV, cG, cH, ad, aW, ae, aX, cI int32
	var aY, cJ, cK, cL, cM, aZ, cN, cO, a0, w, a1, x, a2, cP, a3, cQ int32
	var a4, y, a5, cR, a6, cS, a7, z, a8, cT, a9, cU, ba, A, bb, cV int32
	var bc, cW, bd, B, be, cX, bf, cY, bg, C, bh, cZ, bi, c0, bj, D int32
	var bk, c1, bl, c2, bm, E, bn, af, bo, ag, c3, bp, bq, ah, n, o int32
	var c4, c5, c6, c7, br, ai, bs, aj, bt, ak, bu, al, bv, am, bw, an int32
	var bx, ao, by, ap, bz, aq, bA, ar, bB, c8, c9, bC, da, db, bD, F int32
	var bE, as, bF, dc, bG, dd, bH, at, bI, de, bJ, df, bK, au, bL, dg int32
	var bM, dh, bN, av, bO, di, bP, dj, bQ, aw, bR, dk, bS, dl, bT, ax int32
	var bU, dm, bV, dn, bW, ay, bX, do, bY, dp, bZ, d, e, f, g, h int32
	var i, j, k, b0, G, az, aA, aB, b1, dq, b2, b3, H, dr, p, ds int32
	var b4, b5, dt, du, dv, dw, b6, b7, b8, b9, c, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, dx, q, dy, dz, dA, dB, dC, I, cm int32
	var cn, r, co, cp, cq, cr, cs, ct, s, aC, J, cu, cv, cw, t, K int32
	var dD, dE, dF, aD, L, cx, cy, cz, cA, cB int32
	var u, dG, dH, dI, dJ, dK, dL int64
	_, _, _, _ = dr, ds, dv, dF
	aE = 0
	cC = m.G0
	b = cC - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	l = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aE {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	ds = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	b4 = p + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 2 {
		goto I
	}
	b5 = 10
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, p+124398, b)
	a = m.M
d:
	aD = 0
K:
	L = *(*int32)(unsafe.Add(a, uint32(b+112+aD)))
	if L == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	cz = aD + 4
	if cz != 44 {
		aD = cz
		goto K
	}
	cA = m.G1
	Fn2087(m, cA+50083, 503, cA+4378)
	a = m.M
	cB = 0
L:
	m.G0 = b + 160
	return cB
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, K+124398, b+32)
	a = m.M
	goto d
M:
	t = o + 2
	goto a
N:
	t = o + 3
	goto a
b:
	aC = 0
O:
	J = *(*int32)(unsafe.Add(a, uint32(b+112+aC)))
	if J == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	cw = aC + 4
	if cw != 44 {
		aC = cw
		goto O
	}
	cB = s
	goto L
s:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	s = cs
	goto b
g:
	co = m.G1
	Fn2087(m, co+50083, 503, co+4378)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		s = 0
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	cr = 0
	if cq != 0 {
		s = cr
		goto b
	}
	cs = cr
	ct = r
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cb + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cc {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cc + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cf + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cg + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ci + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ck + 1
Z:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	dx = m.G2
	q = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	dz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	I = Fn2213(m, dy, dx+1034, dz, c, dA, dB, dC)
	a = m.M
	if I == cl {
		r = c
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		s = I
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn == 0 {
		cs = I
		ct = c
		goto s
	}
	s = I
	goto b
u:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+152))
	b6 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if b6 != 0 {
		c = b6
		goto t
	}
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		r = b7
		goto g
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	r = b9
	goto g
c:
	b0 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[31])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32])))
	if b1 < 1 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if dq != 76 {
		goto u
	}
	b2 = m.G1
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[32]))) = b3
	H = *(*int32)(unsafe.Add(a, uint32(b2+963700+b3<<2)+1264))
	base.MemoryFill(m, H, int32(0), int32(76))
	dr = m.Env.PyObject_Init(m, H, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, H)
	a = m.M
	c = H
	goto t
h:
	switch l2 + -2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto aa
	default:
		goto F
	}
i:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 == 0 {
		goto ab
	}
	X = l2 << 2
	aQ = l1 + X
	Y = b + 64 + X
	Z = 0
ac:
	aa = Z << 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3+16+aa)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS == 0 {
		goto ad
	}
	aT = aS
	ab = b + 112 + X
	ac = Y + 4
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cF == aR {
		goto af
	}
	aU = 4
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aV != 0 {
		aT = aV
		ab = ab + aU
		ac = ac + aU
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cG = m.G1
	cH = Fn2190(m, aR, b+64, Y, b+156, cG+50163)
	a = m.M
	switch cH + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ag
	}
D:
	aY = Z + 1
	if aY != v {
		Z = aY
		goto ac
	}
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL != 0 {
		goto ai
	}
	cM = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aj
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aj:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 != 0 {
		x = a0
		goto ak
	}
	w = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	x = w
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a2 != 0 {
		y = a2
		goto am
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
an:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	y = a4
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 != 0 {
		z = a5
		goto ao
	}
	cR = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a6 {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a6 + 1
ap:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	z = a7
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a8 != 0 {
		A = a8
		goto aq
	}
	cT = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a9 {
		goto ar
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9 + 1
ar:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	A = ba
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		B = bb
		goto as
	}
	cV = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bc {
		goto at
	}
	cW = m.G18
	*(*int32)(unsafe.Add(a, uint32(cW))) = bc + 1
at:
	bd = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	B = bd
as:
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		C = be
		goto au
	}
	cX = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bf {
		goto av
	}
	cY = m.G18
	*(*int32)(unsafe.Add(a, uint32(cY))) = bf + 1
av:
	bg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	C = bg
au:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bh != 0 {
		D = bh
		goto aw
	}
	cZ = m.G18
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bi {
		goto ax
	}
	c0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(c0))) = bi + 1
ax:
	bj = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	D = bj
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk != 0 {
		E = bk
		goto ay
	}
	c1 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bl {
		goto az
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bl + 1
az:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	E = bm
ay:
	if 1 < l2 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	bn = (2 - l2) & 3
	if bn == 0 {
		ah = l2
		goto aA
	}
	af = b + 112 + l2<<2
	bo = bn
	ag = l2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c3 == 0 {
		t = ag
		goto a
	}
	bp = ag + 1
	bq = bo + -1
	if bq != 0 {
		af = af + 4
		bo = bq
		ag = bp
		goto aB
	}
	ah = bp
aA:
	if uint32(l2+1) < 3 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	n = b + 112 + ah<<2
	o = ah
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		t = o
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if c5 != 0 {
		goto aD
	}
	t = o + 1
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto j
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	goto k
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto l
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	goto m
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	goto q
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	goto r
ab:
	cJ = m.G1
	cK = Fn2192(m, l3, b+64, b+112, l2, v, cJ+50163, 1)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto ah
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cI<<2))) = ae
	goto D
af:
	ad = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto D
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if c6 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if c7 == 0 {
		goto N
	}
	br = o + 4
	if br != 2 {
		n = n + 16
		o = br
		goto aC
	}
	d = x
	e = B
	f = D
	g = C
	h = A
	i = E
	j = y
	k = z
	goto c
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 != 0 {
		goto aS
	}
	c9 = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bC {
		goto aT
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = bC + 1
aT:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD != 0 {
		as = bD
		goto aU
	}
	F = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	as = F
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		at = bF
		goto aW
	}
	dc = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bG {
		goto aX
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bG + 1
aX:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	at = bH
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		au = bI
		goto aY
	}
	de = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bJ {
		goto aZ
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bJ + 1
aZ:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	au = bK
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		av = bL
		goto a0
	}
	dg = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bM {
		goto a1
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bM + 1
a1:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	av = bN
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		aw = bO
		goto a2
	}
	di = m.G18
	bP = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < bP {
		goto a3
	}
	dj = m.G18
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP + 1
a3:
	bQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	aw = bQ
a2:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bR != 0 {
		ax = bR
		goto a4
	}
	dk = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bS {
		goto a5
	}
	dl = m.G18
	*(*int32)(unsafe.Add(a, uint32(dl))) = bS + 1
a5:
	bT = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	ax = bT
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		ay = bU
		goto a6
	}
	dm = m.G18
	bV = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bV {
		goto a7
	}
	dn = m.G18
	*(*int32)(unsafe.Add(a, uint32(dn))) = bV + 1
a7:
	bW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	ay = bW
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX != 0 {
		d = as
		e = aw
		f = ay
		g = ax
		h = av
		i = bX
		j = at
		k = au
		goto c
	}
	do = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bY {
		goto a8
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bY + 1
a8:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	d = as
	e = aw
	f = ay
	g = ax
	h = av
	i = bZ
	j = at
	k = au
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto v
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto w
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto B
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	goto C
G:
	b4 = p + 7192
	goto H
I:
	b5 = 2
	goto J
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, as, cf, K, at, X, au, Y, av, cg, ch, Z, aw, aa, ax int32
	var L, ci, cj, ck, cl, cm, ay, ab, ac, az, cn, aA, aB, ad, s, t int32
	var co, cp, cq, cr, aC, aD, N, ae, af, aE, cs, aF, aG, z, ct, cu int32
	var aH, aI, aJ, aK, aL, c, aM, aN, aO, cv, ag, cw, A, aP, aQ, cx int32
	var cy, cz, aR, j, cA, aS, cB, aT, cC, cD, l, O, aU, cE, cF, ah int32
	var ai, aV, aW, aX, aY, aZ, u, B, a0, cG, g, a1, a2, a3, a4, P int32
	var cH, cI, cJ, cK, a5, a6, a7, a8, a9, cL, aj, cM, C, ba, bb, cN int32
	var cO, cP, bc, r, cQ, cR, cS, bd, cT, be, bf, Q, ak, cU, cV, cW int32
	var bg, bh, cX, cY, h, bi, bj, bk, bl, cZ, c0, c1, bm, bn, al, bo int32
	var bp, bq, br, bs, am, bt, k, c2, bu, c3, bv, c4, c5, n, R, bw int32
	var c6, c7, an, ao, bx, by, bz, bA, v, bB, D, bC, c8, i, bD, bE int32
	var bF, bG, w, f, bH, c9, da, db, bI, dc, dd, de, bJ, df, dg, dh int32
	var E, di, dj, dk, dl, x, F, dm, dn, ap, aq, bK, bL, bM, bN, y int32
	var bO, G, bP, o, bQ, bR, bS, bT, bU, bV, H, bW, bX, bY, bZ, ar int32
	var b0, d, e, b1, p, q, b2, b3, S, b4, b5, T, b6, b7, I, U int32
	var do, dp, dq, V, b8, b9, W, ca, cb, cc, J int32
	var dr, cd int64
	_, _, _ = ck, ct, dq
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	as = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	dr = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27538
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+124398, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	cc = m.G1
	Fn2851(m, cc+102944, 48, cc+2605)
	a = m.M
	J = 0
g:
	m.G0 = b + 80
	return J
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, U+124398, b+32)
	a = m.M
	goto e
P:
	I = s + 2
	goto b
Q:
	I = s + 3
	goto b
h:
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[36])))
	if aE < 1 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if cs != 16 {
		goto r
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[36]))) = aG
	z = *(*int32)(unsafe.Add(a, uint32(aF+969236+aG<<2)+476))
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(z))) = cd
	ct = m.Env.PyObject_Init(m, z, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	c = z
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
T:
	aO = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[38])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if A == 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		j = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	j = A
s:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[39])))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto V
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	l = cC
W:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto X
	}
	if 1073741823 < O {
		goto t
	}
	aU = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G12
	if cE == cF {
		goto Y
	}
	aZ = b + 68
	u = 0
	B = l
	a0 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	g = Fn2843(m, B, aZ, a0)
	a = m.M
	if u == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	P = 49
	if g == 0 {
		d = c
		e = P
		goto a
	}
	cH = m.G18
	if g == cH {
		goto v
	}
	cI = m.G17
	if g == cI {
		goto v
	}
	cJ = m.G5
	if g != cJ {
		goto aa
	}
v:
	cK = m.G18
	a6 = base.B2i32(g == cK)
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a6 == 0 {
		goto ac
	}
	a9 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	cM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, aj, cM)
	a = m.M
	if C == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba + 1
	k = C
x:
	c2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bv == 0 {
		goto ae
	}
	c4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, bu)
	a = m.M
	n = c4
af:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ag
	}
	if 1073741823 < R {
		goto y
	}
	bw = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G12
	if c6 == c7 {
		goto ah
	}
	v = 0
	bB = b + 68
	D = n
	bC = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	i = Fn2843(m, D, bB, bC)
	a = m.M
	if v == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	w = 51
	if i == 0 {
		d = c
		e = w
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto c
	}
	bH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[42])))
	da = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	db = m.Env.PyDict_SetItem(m, f, c9, da)
	a = m.M
	if db < 0 {
		goto c
	}
	bI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[44])))
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[45])))
	de = m.Env.PyDict_SetItem(m, f, dc, dd)
	a = m.M
	if de < 0 {
		goto c
	}
	bJ = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	dg = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
	dh = m.Env.PyDict_SetItem(m, f, df, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
	E = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	x = Fn2848(m, E+808708, 8, di, c, dj, dk, dl)
	a = m.M
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = m.G12
	if dm == dn {
		goto aj
	}
	y = 0
	bO = b + 68
	G = i
	bP = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	o = Fn2843(m, G, bO, bP)
	a = m.M
	if y == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if o == 0 {
		d = c
		e = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= H {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	if H == 1073741823 {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		p = o
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = o
	q = c
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		J = p
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		J = p
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		J = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	J = p
	goto g
D:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto al
	}
	ab = l2
	ac = b + 56 + l2<<2
	az = ay
am:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn == 0 {
		I = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto am
	}
	ad = aA
al:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = ad
	t = b + 56 + ad<<2
an:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if co == 0 {
		I = s
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cp != 0 {
		goto ao
	}
	I = s + 1
	goto b
M:
	cl = m.G1
	cm = Fn2959(m, l3, at, b+64, b+56, l2, K, cl+103879)
	a = m.M
	if cm < 0 {
		goto e
	}
	goto D
p:
	if l2 != 2 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto h
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cg = m.G1
	ch = Fn2959(m, l3, at, b+64, b+56, l2, K, cg+103879)
	a = m.M
	if ch < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto D
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cq == 0 {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cr == 0 {
		goto Q
	}
	aC = s + 4
	if aC != 2 {
		s = aC
		t = t + 16
		goto an
	}
	goto h
a:
	b1 = m.G1
	Fn2851(m, b1+102944, e, b1+2605)
	a = m.M
	p = 0
	q = d
	goto d
r:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aH != 0 {
		c = aH
		goto R
	}
	aI = 48
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		d = aJ
		e = aI
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	d = aL
	e = aI
	goto a
U:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto E
	}
	cx = m.G22
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aQ, cy)
	a = m.M
	if cz != 0 {
		goto at
	}
	d = c
	e = 49
	goto a
E:
	aR = Fn2854(m, ag)
	a = m.M
	if aR != 0 {
		j = aR
		goto s
	}
	d = c
	e = 49
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
V:
	cD = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	l = cD
	goto W
X:
	am = 49
	if 1073741823 < O {
		d = c
		e = am
		goto a
	}
	bt = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		d = c
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = am
	goto a
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aZ = b + 64
	u = ai
	B = ah
	a0 = 2
	goto Z
aw:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		d = c
		e = P
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		d = c
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = P
	goto a
aa:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a5 < 0 {
		goto aw
	}
	a6 = a5
	goto ab
ac:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	cQ = m.G1
	cR = m.G6
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+51173)
	a = m.M
	d = c
	e = 57
	goto a
ad:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto G
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, bb, cO)
	a = m.M
	if cP != 0 {
		goto ay
	}
	d = c
	e = 51
	goto a
G:
	bc = Fn2854(m, aj)
	a = m.M
	if bc != 0 {
		k = bc
		goto x
	}
	d = c
	e = 51
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	be = b + 68
	bf = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[51])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[52])))
	if ak != cU {
		goto aA
	}
	bg = 24
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(Q+bg)))
	if bh == 0 {
		goto H
	}
	cX = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, be, -2147483646, 0)
	a = m.M
	h = cX
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bk = 57
	if h == 0 {
		d = c
		e = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + 1
aD:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto o
	}
	al = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bp = al
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo
aE:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bm == 0 {
		d = c
		e = bk
		goto a
	}
	p = bm
	q = c
	goto d
H:
	cY = m.Env.PyObject_VectorcallDict(m, Q, be, int32(-2147483646), int32(0))
	a = m.M
	h = cY
	goto aC
aA:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cV&8 == 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bg = cW
	goto aB
ae:
	c5 = m.Env.PyObject_GetAttr(m, k, bu)
	a = m.M
	n = c5
	goto af
ag:
	ar = 51
	if 1073741823 < R {
		d = c
		e = ar
		goto a
	}
	b0 = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		d = c
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = ar
	goto a
ah:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aF:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	v = ao
	bB = b + 64
	D = an
	bC = 2
	goto ai
c:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if f == 0 {
		d = c
		e = w
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		d = c
		e = w
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	y = aq
	bO = b + 64
	G = ap
	bP = 2
	goto ak
}
func Fn4361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cu, b, cv, am, an, ay, cw, cx, w, X, cy, cz, cA, Y, az int32
	var q, ao, cB, aA, cC, aB, cD, Z, cE, cF, cG, aC, aD, cH, x, ap int32
	var i, aE, aF, aG, k, cI, aH, aI, y, cJ, aJ, aK, cK, cL, aL, d int32
	var cM, aM, aN, z, aO, aP, aQ, aa, cN, aR, A, cO, ab, aq, aS, aT int32
	var aU, aV, P, G, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, ac int32
	var cP, ar, B, cQ, a6, as, a7, at, a8, cR, C, e, f, cS, a9, cT int32
	var ba, cU, cV, g, cW, cX, cY, cZ, bb, c0, c1, au, av, bc, bd, Q int32
	var R, be, bf, bg, bh, bi, c2, c3, j, bj, bk, c4, bl, c5, bm, c6 int32
	var c7, r, ad, c8, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, c9, bw int32
	var da, bx, db, by, D, E, bz, bA, S, bB, l, H, I, J, dc, bC int32
	var dd, de, df, bD, dg, dh, di, dj, h, bE, bF, bG, bH, dk, dl, dm int32
	var dn, do, aw, bI, bJ, dp, af, F, bK, ag, bL, bM, bN, bO, ah, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4 int32
	var b5, b6, dq, dr, b7, ds, dt, du, dv, K, b8, b9, ca, cb, cc, n int32
	var o, p, aj, cd, ce, s, t, u, v, ak, cf, cg, ch, ci, T, U int32
	var V, cj, ck, cl, cm, L, N, O, cn, co, cp, cq, al, cr, cs, ct int32
	var W int32
	var dw int64
	_, _ = cA, cG
	ax = 0
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cv = m.G1
	dw = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == ax {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 43431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 124857
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Z+124398, b)
	a = m.M
a:
	ct = m.G1
	Fn4106(m, ct+43413, 1545, ct+3479)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x != 0 {
		goto ad
	}
	ap = 0
	s = ap
	t = ap
	u = ap
	v = 1546
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if t == 0 {
		T = s
		U = u
		V = v
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		T = s
		U = u
		V = v
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		T = s
		U = u
		V = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = s
	U = u
	V = v
h:
	cj = m.G1
	Fn4106(m, cj+43413, V, cj+3479)
	a = m.M
	L = T
	N = 0
	O = U
E:
	if O == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		W = N
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		W = N
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		W = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = N
	goto f
ae:
	cH = m.Env.PyObject_GetAttr(m, q, aA)
	a = m.M
	x = cH
	goto D
af:
	if w == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
m:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	cB = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[55])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aB == ao {
		goto ae
	}
	cD = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, q, aA)
	a = m.M
	x = cD
	goto D
B:
	if l2 != 1 {
		goto ac
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	q = Y
	goto m
C:
	cw = m.G1
	cx = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, am, cw+43431)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cx < 0 {
		goto af
	}
	if l2 != 0 {
		q = w
		goto m
	}
	if w != 0 {
		q = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 43431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 124857
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, X+124398, b+32)
	a = m.M
	goto a
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto C
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		L = c
		N = ck
		O = i
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	L = c
	N = cm
	O = i
	goto E
ad:
	i = Fn4116(m, x, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto ai
	}
	Q = 0
	R = 1546
i:
	n = 0
	o = Q
	p = R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	s = n
	t = o
	u = i
	v = p
	goto g
F:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto b
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if K != 0 {
		goto aj
	}
	n = c
	o = 0
	p = 1547
	goto c
ak:
	dq = m.G1
	dr = m.Env.Py_EnterRecursiveCall(m, dq+12755)
	a = m.M
	if dr != 0 {
		goto H
	}
	b7 = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, d, bw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		K = b7
		goto n
	}
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds != 0 {
		goto H
	}
	dt = m.G1
	du = m.G20
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+51292)
	a = m.M
H:
	K = 0
	goto n
d:
	bB = m.G1
	Fn4106(m, bB+43413, S, bB+3479)
	a = m.M
	Fn4107(m, ac, b+68, b+72, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if J == 0 {
		F = l
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bC != 0 {
		goto al
	}
	dd = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	h = dd
I:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if h == 0 {
		F = l
		goto o
	}
	dk = m.G18
	if h == dk {
		goto L
	}
	dl = m.G17
	if h == dl {
		goto L
	}
	dm = m.G5
	if h != dm {
		goto am
	}
L:
	dn = m.G18
	aw = base.B2i32(h == dn)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aw < 0 {
		F = l
		goto o
	}
	if aw != 0 {
		goto ao
	}
	dp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4145(m, dp, l, H, I)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	F = af
o:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	if ag == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ah = 1547
	if e == 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		n = c
		o = F
		p = ah
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = c
	o = F
	p = ah
	goto c
e:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		S = E
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		S = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = E
	goto d
N:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if be != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ap:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if j != 0 {
		goto aq
	}
	S = 1549
	goto d
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto R
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	k = m.Env.PyMemoryView_FromObject(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		T = aG
		U = i
		V = 1547
		goto h
	}
	cI = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[57])))
	y = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if y == 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cJ)+136))
	if aJ != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		d = y
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	d = y
S:
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[58])))
	z = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if z == 0 {
		goto at
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aR = aO
	A = z
aw:
	cO = m.G12
	if aR == cO {
		goto ax
	}
	P = A
	G = 0
	aW = b + 60
	aX = -2147483648
ay:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	c = Fn4115(m, P, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if G == aY {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto T
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if c == a3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto U
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ar = cP
az:
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if B == 0 {
		goto aA
	}
	cQ = m.G5
	if B != cQ {
		goto aB
	}
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto az
	}
	as = 0
	C = as
	e = as
	f = as
aC:
	cS = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[59])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if ba == 0 {
		goto aD
	}
	cU = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	g = cU
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g != 0 {
		goto aF
	}
	S = 1548
	goto d
V:
	Q = 0
	R = 1547
	goto i
as:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, y, k, aH)
	a = m.M
	if aL != 0 {
		d = aL
		goto S
	}
	goto V
ar:
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetObject(m, cL, aI)
	a = m.M
	goto V
s:
	au = 1547
	av = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		Q = av
		R = au
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		Q = av
		R = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = av
	R = au
	goto i
at:
	c0 = m.G4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetObject(m, c1, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto s
au:
	aa = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, z, k, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aR = cN
	A = aa
	goto aw
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto W
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	P = ab
	G = aq
	aW = b + 56
	aX = 1
	goto ay
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
aI:
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
aJ:
	cR = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	e = cR
	f = at
	goto aC
aD:
	cV = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	g = cV
	goto aE
aF:
	cW = m.G18
	if g == cW {
		goto X
	}
	cX = m.G17
	if g == cX {
		goto X
	}
	cY = m.G5
	if g != cY {
		goto aK
	}
X:
	cZ = m.G18
	be = base.B2i32(g == cZ)
	goto N
aK:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bb {
		be = bb
		goto N
	}
	D = g
	E = 1548
	goto e
aL:
	if 1073741823 < ae {
		D = j
		E = ad
		goto e
	}
	by = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		D = j
		E = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = j
	E = ad
	goto e
P:
	if f == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[60])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+64))
	if bx != 0 {
		goto ak
	}
	db = m.Env.PyObject_Call(m, d, bw, int32(0))
	a = m.M
	K = db
	goto n
aq:
	c4 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[55])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bm == 0 {
		goto aM
	}
	c6 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, q, bl)
	a = m.M
	r = c6
aN:
	ad = 1549
	if r == 0 {
		D = j
		E = ad
		goto e
	}
	c8 = Fn4362(m, r, -1, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 < 0 {
		goto aL
	}
	if 1073741823 < ae {
		goto Y
	}
	bn = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto Z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto P
aM:
	c7 = m.Env.PyObject_GetAttr(m, q, bl)
	a = m.M
	r = c7
	goto aN
ao:
	if l == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	if H == bT {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	if I == bW {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = C
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	if ai == b0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 == 0 {
		cc = e
		goto F
	}
	goto b
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+12755)
	a = m.M
	if df != 0 {
		goto aa
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		h = bD
		goto I
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto aa
	}
	dh = m.G1
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+51292)
	a = m.M
aa:
	h = 0
	goto I
am:
	do = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aw = do
	goto an
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto b
	}
	cc = K
	goto F
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aJ, cH, ah, aK, ar, aL, as, aM, cI, cJ, at, aN, au, aO int32
	var ai, cK, cL, cM, cN, cO, aP, av, aw, aQ, cP, aR, aS, ax, u, v int32
	var cQ, cR, cS, cT, aT, cU, aU, c, h, cV, aV, cW, cX, i, aW, cY int32
	var ay, cZ, C, aX, aY, c0, c1, c2, aZ, j, c3, a0, c4, a1, c5, c6 int32
	var s, a2, a3, a4, a5, a6, a7, a8, a9, c7, ba, c8, bb, c9, da, k int32
	var db, bc, dc, bd, dd, de, w, be, bf, df, dg, bg, bh, dh, bi, di int32
	var bj, dj, dk, q, bk, dl, az, dm, D, bl, bm, dn, do, dp, bn, l int32
	var dq, bo, dr, bp, ds, dt, x, bq, br, bs, bt, bu, bv, bw, du, aA int32
	var dv, E, bx, by, dw, dx, dy, bz, n, dz, bA, dA, bB, dB, dC, d int32
	var bC, bD, dD, bE, dE, bF, dF, dG, o, dH, bG, dI, bH, dJ, dK, y int32
	var bI, bJ, dL, dM, aB, aC, bK, bL, bM, bN, z, F, bO, bP, p, bQ int32
	var bR, bS, bT, bU, bV, dN, bW, dO, bX, dP, dQ, e, dR, dS, dT, dU int32
	var bY, bZ, b0, b1, b2, dV, b3, dW, b4, dX, dY, r, dZ, b5, d0, b6 int32
	var d1, d2, t, b7, b8, d3, b9, ca, cb, cc, d4, cd, d5, ce, d6, d7 int32
	var d8, d9, cf, cg, ch, ci, aD, cj, ck, cl, aE, aF, aG, G, H, I int32
	var J, aH, cm, cn, K, L, N, O, aI, P, Q, R, S, T, co, cp int32
	var U, V, W, X, Y, Z, aa, ab, cq, cr, ac, ad, ae, aj, ak, al int32
	var cs, ct, f, g, cu, A, B, cv, cw, am, cx, cy, an, cz, cA, af int32
	var ao, ea, eb, ec, ap, cB, cC, aq, cD, cE, cF, ag int32
	var ed int64
	_, _ = cM, ec
	cG = m.G0
	b = cG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	ed = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
	if l3 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 35852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27538
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, ai+124398, b)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	cF = m.G1
	Fn5297(m, cF+35799, 29, cF+3007)
	a = m.M
	ag = 0
e:
	m.G0 = b + 80
	return ag
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 35852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ao+124398, b+32)
	a = m.M
	goto c
X:
	af = u + 2
	goto b
Y:
	af = u + 3
	goto b
f:
	cU = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[63])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aV == 0 {
		goto Z
	}
	cW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	i = cW
aa:
	if i != 0 {
		goto ab
	}
	f = 0
	g = 31
a:
	cu = m.G1
	Fn5297(m, cu+35799, g, cu+3007)
	a = m.M
	A = 0
	B = f
t:
	if B == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		ag = A
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		ag = A
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		ag = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ag = A
	goto e
u:
	aP = (2 - l2) & 3
	if aP == 0 {
		ax = l2
		goto ac
	}
	av = l2
	aw = b + 72 + l2<<2
	aQ = aP
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cP == 0 {
		af = av
		goto b
	}
	aR = av + 1
	aS = aQ + -1
	if aS != 0 {
		av = aR
		aw = aw + 4
		aQ = aS
		goto ad
	}
	ax = aR
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = ax
	v = b + 72 + ax<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cQ == 0 {
		af = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cR != 0 {
		goto af
	}
	af = u + 1
	goto b
U:
	cN = m.G1
	cO = Fn5338(m, l3, aK, b+56, b+72, l2, ah, cN+35852)
	a = m.M
	if cO < 0 {
		goto c
	}
	goto u
r:
	if l2 != 2 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto f
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	cI = m.G1
	cJ = Fn5338(m, l3, aK, b+56, b+72, l2, ah, cI+35852)
	a = m.M
	if cJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto s
af:
	cS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cT == 0 {
		goto Y
	}
	aT = u + 4
	if aT != 2 {
		u = aT
		v = v + 16
		goto ae
	}
	goto f
Z:
	cX = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	i = cX
	goto aa
ab:
	aW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	ay = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[65])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ay, cZ)
	a = m.M
	if C == 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		j = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	j = C
v:
	c3 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[66])))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a1 == 0 {
		goto al
	}
	c5 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	s = c5
am:
	a2 = 31
	if s == 0 {
		aE = j
		aF = i
		aG = a2
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	a5 = m.Env.PyObject_IsInstance(m, i, s)
	a = m.M
	if a5 != -1 {
		goto an
	}
	G = 0
	H = s
	I = i
	J = a2
x:
	aH = 0
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = G
	L = H
	N = aH
	O = J
l:
	aI = 0
	if K == aI {
		U = L
		V = aI
		W = N
		X = O
		goto m
	}
	P = K
	Q = L
	R = aI
	S = N
	T = O
y:
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	U = Q
	V = R
	W = S
	X = T
m:
	if U == 0 {
		ac = V
		ad = W
		ae = X
		goto n
	}
	Y = U
	Z = V
	aa = W
	ab = X
z:
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ac = Z
	ad = aa
	ae = ab
n:
	if ac == 0 {
		f = ad
		g = ae
		goto a
	}
	aj = ac
	ak = ad
	al = ae
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		f = ak
		g = al
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		f = ak
		g = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	f = ak
	g = al
	goto a
k:
	G = aE
	H = 0
	I = aF
	J = aG
	goto x
A:
	aE = 0
	aF = i
	aG = 31
	goto k
ak:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn5299(m, ay)
	a = m.M
	if aZ == 0 {
		goto A
	}
	j = aZ
	goto v
al:
	c6 = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	s = c6
	goto am
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if a5 == 0 {
		goto o
	}
	c7 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[63])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bb == 0 {
		goto aq
	}
	c9 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, h, ba)
	a = m.M
	k = c9
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 32
	goto a
D:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		A = cj
		B = aD
		goto t
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	A = cl
	B = aD
	goto t
o:
	aD = 0
	goto D
aq:
	da = m.Env.PyObject_GetAttr(m, h, ba)
	a = m.M
	k = da
	goto ar
as:
	db = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[63])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bd == 0 {
		goto at
	}
	dd = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	w = dd
au:
	if w != 0 {
		goto av
	}
	cg = k
	ch = 32
aw:
	ci = 0
	Y = cg
	Z = ci
	aa = ci
	ab = ch
	goto z
at:
	de = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	w = de
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if dg&268435456 == 0 {
		goto o
	}
	dh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[67])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bj == 0 {
		goto ax
	}
	dj = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = dj
ay:
	if q != 0 {
		goto az
	}
	f = 0
	g = 33
	goto a
ax:
	dk = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = dk
	goto ay
az:
	bk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	dm = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, az, dm)
	a = m.M
	if D == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		l = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
	l = D
G:
	dq = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[68])))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bp == 0 {
		goto aB
	}
	ds = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l, bo)
	a = m.M
	x = ds
aC:
	if x != 0 {
		goto aD
	}
	G = 0
	H = l
	I = q
	J = 33
	goto x
H:
	aE = 0
	aF = q
	aG = 33
	goto k
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dn = m.G22
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bm, do)
	a = m.M
	if dp == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn5299(m, az)
	a = m.M
	if bn == 0 {
		goto H
	}
	l = bn
	goto G
aB:
	dt = m.Env.PyObject_GetAttr(m, l, bo)
	a = m.M
	x = dt
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if q != x {
		goto o
	}
	bw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	dv = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aA, dv)
	a = m.M
	if E == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		n = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	n = E
L:
	dz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[70])))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bB == 0 {
		goto aG
	}
	dB = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	d = dB
aH:
	if d != 0 {
		goto aI
	}
	cg = n
	ch = 35
	goto aw
p:
	f = 0
	g = 35
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aJ
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, by, dx)
	a = m.M
	if dy == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bz = Fn5299(m, aA)
	a = m.M
	if bz == 0 {
		goto p
	}
	n = bz
	goto L
aG:
	dC = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	d = dC
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[63])))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bF == 0 {
		goto aK
	}
	dF = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	o = dF
aL:
	if o != 0 {
		goto aM
	}
	aj = d
	ak = 0
	al = 35
	goto ao
aK:
	dG = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	o = dG
	goto aL
aM:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[63])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto aN
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	y = dJ
aO:
	if y != 0 {
		goto aP
	}
	Y = o
	Z = d
	aa = 0
	ab = 35
	goto z
aN:
	dK = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	y = dK
	goto aO
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G12
	if dL == dM {
		goto aQ
	}
	z = 0
	F = d
	bO = b + 60
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	p = Fn5300(m, F, bO, bP)
	a = m.M
	if z == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	if p == 0 {
		goto p
	}
	dN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[71])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bX == 0 {
		goto aS
	}
	dP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	e = dP
aT:
	if e != 0 {
		goto aU
	}
	f = p
	g = 36
	goto a
aQ:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	z = aC
	F = aB
	bO = b + 56
	bP = 2
	goto aR
aS:
	dQ = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	e = dQ
	goto aT
aU:
	dR = m.G18
	if e == dR {
		goto R
	}
	dS = m.G17
	if e == dS {
		goto R
	}
	dT = m.G5
	if e != dT {
		goto aX
	}
R:
	dU = m.G18
	b0 = base.B2i32(e == dU)
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if b0 == 0 {
		goto g
	}
	dV = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[72])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b4 == 0 {
		goto aZ
	}
	dX = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	r = dX
a0:
	if r != 0 {
		goto a1
	}
	f = p
	g = 37
	goto a
aX:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aY
	}
	K = e
	L = bY
	N = p
	O = 36
	goto l
g:
	d4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[71])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ce == 0 {
		goto a2
	}
	d6 = m.G5
	d7 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, d6)
	a = m.M
	cf = d7
a3:
	if 0 <= cf {
		aD = p
		goto D
	}
	f = p
	g = 38
	goto a
aZ:
	dY = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	r = dY
	goto a0
a1:
	dZ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[71])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b6 == 0 {
		goto a4
	}
	d1 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	t = d1
a5:
	b7 = 37
	b8 = 0
	if t != 0 {
		goto a6
	}
	P = r
	Q = b8
	R = 0
	S = p
	T = b7
	goto y
a4:
	d2 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	t = d2
	goto a5
a6:
	d3 = m.Env.PyObject_SetItem(m, r, t, p)
	a = m.M
	if d3 < 0 {
		P = r
		Q = b8
		R = t
		S = p
		T = b7
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
a2:
	d8 = m.G5
	d9 = m.Env.PyObject_SetAttr(m, c, cd, d8)
	a = m.M
	cf = d9
	goto a3
}
func Fn6123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cK, b, cL, am, an, aP, cM, cN, t, ad, cO, cP, cQ, ae, aQ int32
	var O, cR, cS, cT, cU, aR, cV, cW, af, cX, cY, cZ, aS, aT, aU, aV int32
	var aW, j, ag, c0, c1, c2, aX, c3, ao, c4, P, aY, aZ, c5, c6, c7 int32
	var a0, l, c8, c9, ap, aq, a1, a2, a3, a4, a5, Q, A, a6, a7, d int32
	var a8, a9, ba, bb, da, db, bc, dc, dd, de, df, dg, bd, dh, di, be int32
	var bf, dj, bg, bh, bi, bj, ar, n, dk, bk, dl, bl, dm, dn, o, as int32
	var do, bm, dp, bn, dq, dr, p, at, bo, bp, bq, br, bs, bt, bu, au int32
	var bv, bw, bx, by, ds, dt, av, bz, du, aw, ax, bA, bB, dv, dw, dx int32
	var dy, bC, dz, dA, bD, dB, c, bE, dC, ay, dD, R, bF, bG, dE, dF int32
	var dG, dH, dI, bH, e, dJ, dK, dL, dM, bI, bJ, dN, bK, az, dO, bL int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, ah, d0, d1, aA, bM int32
	var d2, d3, q, bN, d4, d5, bO, d6, d7, ai, bP, bQ, r, d8, d9, ea int32
	var k, bR, bS, bT, bU, eb, ec, bV, ed, ee, B, bW, bX, ef, eg, aB int32
	var aC, bY, bZ, b0, b1, b2, C, u, b3, b4, eh, v, b5, S, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ei, ce, aD, cf, ej, cg, ch, ci, ek, aE int32
	var aF, aG, aH, aj, aI, cj, ck, D, E, F, G, H, cl, cm, T, U int32
	var V, W, aJ, aK, aL, aM, aN, I, J, K, L, X, N, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, f, g, h, i, cA, el int32
	var Y, Z, ak, aa, ab, cB, w, x, y, z, cC, cD, cE, cF, cG, cH int32
	var s, al, cI, cJ, ac int32
	var em int64
	_, _ = cQ, cZ
	aO = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	cL = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aO {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 79533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 124857
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, af+124398, b)
	a = m.M
b:
	aW = m.G1
	Fn5680(m, aW+79497, 2793, aW+3791)
	a = m.M
	ac = 0
e:
	m.G0 = b + 96
	return ac
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		ac = s
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		ac = s
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		ac = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ac = s
	goto e
s:
	ag = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[75])))
	c2 = m.Env.PyObject_HasAttrWithError(m, O, c1)
	a = m.M
	switch c2 + 1 {
	case 0:
		f = ag
		g = ag
		h = ag
		i = 2797
		goto a
	case 1:
		goto V
	default:
	}
	aX = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ao, c4)
	a = m.M
	if P == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		l = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	l = P
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c9 = m.G12
	if c8 == c9 {
		goto X
	}
	a5 = b + 84
	Q = l
	A = 0
	a6 = -2147483648
Y:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	d = Fn5667(m, Q, a5, a6)
	a = m.M
	if A == a7 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if d == 0 {
		goto i
	}
	da = m.G5
	if j != da {
		goto Z
	}
	db = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bc {
		goto v
	}
	dc = m.G17
	*(*int32)(unsafe.Add(a, uint32(dc))) = bc + 1
v:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[78])))
	dx = m.Env.PyObject_GetOptionalAttr(m, O, dw, b+80)
	a = m.M
	if dx != 0 {
		goto aa
	}
	dy = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bC {
		goto ab
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC + 1
ab:
	dA = m.G5
	c = dA
ac:
	bE = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dC, ay, dD)
	a = m.M
	if R == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		e = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bF + 1
	e = R
w:
	dJ = m.G18
	if c == dJ {
		goto x
	}
	dK = m.G17
	if c == dK {
		goto x
	}
	dL = m.G5
	if c != dL {
		goto ae
	}
x:
	dM = m.G18
	bK = base.B2i32(c == dM)
af:
	if bK == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G27
	if az != dO {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		q = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
	q = c
y:
	bN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = m.G17
	ai = Fn5891(m, b+80, 3, d6+12, bO<<25>>31+int32(uint32(bO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto ai
	}
	I = c
	J = 0
	K = d7
	L = 2810
	X = e
	N = q
z:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if N == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if J == 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	ct = I
	cu = J
	cv = K
	cw = L
aj:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = d
	g = ct
	h = cv
	i = cw
a:
	cA = m.G1
	Fn5680(m, cA+79497, i, cA+3791)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = f
	Z = g
	ak = el
	aa = h
	ab = ag
B:
	if 1073741823 < ak {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	cB = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = Y
	x = Z
	y = aa
	z = ab
k:
	if w == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if x == 0 {
		s = z
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		s = z
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		s = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = z
	goto c
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU != 0 {
		j = aU
		goto s
	}
	aV = m.G1
	Fn5680(m, aV+79497, 2795, aV+3791)
	a = m.M
	s = 0
	goto c
al:
	if t == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
n:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[74])))
	cT = m.Env.PyObject_GetOptionalAttr(m, O, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ak
	}
	cU = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aR {
		goto am
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aR + 1
am:
	cW = m.G5
	j = cW
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	O = ae
	goto n
r:
	cM = m.G1
	cN = Fn5882(m, l3, l1+l2<<2, b+80, b+64, l2, am, cM+79533)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cN < 0 {
		goto al
	}
	if l2 != 0 {
		O = t
		goto n
	}
	if t != 0 {
		O = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 124857
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, ad+124398, b+32)
	a = m.M
	goto b
T:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
C:
	cz = 0
	f = cx
	g = cz
	h = cz
	i = cy
	goto a
i:
	cx = 0
	cy = 2798
	goto C
o:
	I = aJ
	J = aK
	K = aL
	L = aM
	X = aN
	N = 0
	goto z
f:
	if W == 0 {
		f = d
		g = T
		h = U
		i = V
		goto a
	}
	aJ = T
	aK = 0
	aL = U
	aM = V
	aN = W
	goto o
g:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = D
	U = E
	V = F
	W = G
	goto f
D:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if aI == 0 {
		T = aE
		U = aF
		V = aG
		W = aH
		goto f
	}
	D = aE
	E = aF
	F = aG
	G = aH
	H = aI
	goto g
F:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if bA <= 1073741823 {
		goto ap
	}
	w = aw
	x = 0
	y = ax
	z = j
	goto k
G:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto aq
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	o = dm
ar:
	if o != 0 {
		goto as
	}
	as = 0
	D = as
	E = as
	F = 2802
	G = as
	H = n
	goto g
V:
	bf = 0
	dj = m.G5
	if j != dj {
		aw = bf
		ax = bf
		goto F
	}
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		s = bg
		goto c
	}
	bi = m.G5
	bj = bh + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	ar = 0
	Y = ar
	Z = ar
	ak = bj
	aa = ar
	ab = bi
	goto B
W:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto at
	}
	c5 = m.G22
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, aZ, c6)
	a = m.M
	if c7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a0 = Fn5683(m, ao)
	a = m.M
	if a0 == 0 {
		goto i
	}
	l = a0
	goto t
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	a5 = b + 80
	Q = ap
	A = aq
	a6 = 1
	goto Y
Z:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[82])))
	df = m.Env.PyObject_GetOptionalAttr(m, j, de, b+80)
	a = m.M
	if df != 0 {
		goto aw
	}
	dg = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bd {
		goto ax
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bd + 1
ax:
	di = m.G5
	n = di
	goto G
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be != 0 {
		n = be
		goto G
	}
	cx = d
	cy = 2803
	goto C
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	o = dn
	goto ar
as:
	do = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bn == 0 {
		goto ay
	}
	dq = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, o, bm)
	a = m.M
	p = dq
az:
	if p != 0 {
		goto aA
	}
	at = 0
	aE = at
	aF = at
	aG = 2802
	aH = at
	aj = o
	aI = n
	goto D
ay:
	dr = m.Env.PyObject_GetAttr(m, o, bm)
	a = m.M
	p = dr
	goto az
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bq = 0
	br = 2803
	bs = Fn6078(m, p, j)
	a = m.M
	if !(bq <= bs) {
		D = bq
		E = 0
		F = br
		G = p
		H = n
		goto g
	}
	if bs != 0 {
		goto aB
	}
	au = 0
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ds = m.G17
	dt = m.G18
	if au != 0 {
		goto aD
	}
	av = ds
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aF:
	du = m.G18
	if au == 0 {
		goto v
	}
	aw = d
	ax = du
	goto F
aB:
	bt = 0
	bu = Fn6078(m, p, n)
	a = m.M
	if bt <= bu {
		au = bu
		goto aC
	}
	D = bt
	E = 0
	F = br
	G = p
	H = n
	goto g
aD:
	av = dt
	goto aE
ap:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	Y = aw
	Z = 0
	ak = bB
	aa = ax
	ab = j
	goto B
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dB = m.G17
	if bD != 0 {
		c = bD
		goto ac
	}
	f = d
	g = 0
	h = dB
	i = 2807
	goto a
ad:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.G17
	dH = m.Env.PyErr_GivenExceptionMatches(m, bG, dF)
	a = m.M
	if dH != 0 {
		goto aG
	}
	f = d
	g = c
	h = dG
	i = 2808
	goto a
L:
	dI = m.G17
	bH = Fn5683(m, ay)
	a = m.M
	if bH != 0 {
		e = bH
		goto w
	}
	f = d
	g = c
	h = dI
	i = 2808
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ae:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	dN = m.G17
	if bI <= bJ {
		bK = bJ
		goto af
	}
	aJ = c
	aK = bI
	aL = dN
	aM = 2810
	aN = e
	goto o
d:
	d8 = m.G5
	if r != d8 {
		k = r
		goto aH
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[83])))
	k = ea
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
aI:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bU = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ee = m.G17
	B = Fn5891(m, b+80, 3, ed+107, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if B != 0 {
		goto aJ
	}
	I = c
	J = k
	K = ee
	L = 2809
	X = e
	N = 0
	goto z
ag:
	d1 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[86])))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bM {
		r = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bM + 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86])))
	r = d3
	goto d
ah:
	dP = m.G26
	if az != dP {
		goto aK
	}
	dQ = m.G26
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = dS
N:
	d0 = m.G17
	if ah != 0 {
		q = ah
		goto y
	}
	aJ = c
	aK = 0
	aL = d0
	aM = 2810
	aN = e
	goto o
aK:
	dT = m.G10
	if az == dT {
		dU = m.G10
		dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
		dW = m.T0[dV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ah = dW
		goto N
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[87])))
	dZ = m.Env.PyObject_Format(m, c, dY)
	a = m.M
	ah = dZ
	goto N
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		r = ai
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		r = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = ai
	goto d
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G12
	if ef == eg {
		goto aL
	}
	b2 = b + 72
	C = e
	u = 0
	b3 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	v = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	if v == 0 {
		goto aN
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
aO:
	S = m.Env.PyObject_Vectorcall(m, C, b2, b3, v)
	a = m.M
	if u == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ei = m.G17
	ce = 2808
	if S == 0 {
		f = d
		g = c
		h = ei
		i = ce
		goto a
	}
	aD = 0
	Fn5715(m, S, aD, aD, aD)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	ej = m.G17
	if 1073741823 < cf {
		f = d
		g = c
		h = ej
		i = ce
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	ch = m.G17
	ci = 2808
	if cg == 0 {
		ct = c
		cu = S
		cv = ch
		cw = ci
		goto aj
	}
	f = d
	g = c
	h = ch
	i = ci
	goto a
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bY + 1
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bZ + 1
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	b2 = b + 68
	C = aB
	u = aC
	b3 = 2
	goto aM
aN:
	ek = m.G17
	aE = c
	aF = ek
	aG = 2808
	aH = C
	aj = B
	aI = u
	goto D
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cN, b, cO, aq, ar, aQ, as, cP, cQ, r, T, cR, cS, cT, U int32
	var aR, l, at, V, au, A, cU, av, s, cV, aS, aw, W, cW, cX, cY int32
	var aT, aU, aV, ax, aW, cZ, X, c, d, Y, aX, c0, c1, c2, aY, c3 int32
	var g, c4, aZ, c5, a0, c6, c7, t, c8, c9, B, F, a1, a2, ay, az int32
	var a3, a4, n, u, Z, aa, a5, C, a6, a7, a8, a9, aA, ba, bb, bc int32
	var bd, be, bf, G, bg, ab, bh, bi, bj, bk, bl, bm, v, ac, bn, bo int32
	var bp, bq, br, H, ad, bs, bt, bu, bv, da, ae, w, o, db, bw, dc int32
	var dd, de, df, dg, aB, bx, by, aC, dh, bz, aD, bA, di, dj, aE, bB int32
	var af, bC, dk, dl, dm, bD, dn, e, bE, do, aF, dp, I, bF, bG, dq int32
	var dr, ds, bH, h, dt, bI, du, bJ, dv, dw, D, J, dx, dy, K, L int32
	var bK, bL, aG, aH, bM, bN, p, x, ag, ah, bO, N, bP, bQ, bR, bS int32
	var bT, bU, bV, dz, dA, O, P, bW, bX, aI, aJ, bY, bZ, q, y, ai int32
	var aj, b0, E, b1, b2, b3, b4, b5, b6, aK, b7, b8, b9, ca, aL, Q int32
	var aM, cb, cc, aN, cd, ce, aO, cf, cg, ch, ak, ci, cj, ck, cl, cm int32
	var cn, co, R, cp, i, j, k, z, cq, al, cr, cs, ct, cu, cv, cw int32
	var am, cx, cy, cz, cA, an, cB, cC, ao, cD, cE, cF, cG, cH, cI, cJ int32
	var f, ap, cK, cL, cM, S int32
	var dB int64
	_, _, _, _ = cT, cY, c2, dm
	aP = 0
	cN = m.G0
	b = cN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	cO = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aP {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 73158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 124857
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, W+124398, b+32)
	a = m.M
b:
	cM = m.G1
	Fn6524(m, cM+73104, 515, cM+2958)
	a = m.M
	S = 0
d:
	m.G0 = b + 112
	return S
H:
	Y = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if Y != 0 {
		goto Z
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 39772
	c0 = m.G11
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, aX+62460, b+16)
	a = m.M
	v = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if v == bp {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == H {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(A)+88))
	da = m.G36
	ae = 517
	if bv == bu {
		R = ae
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	o = *(*int32)(unsafe.Add(a, uint32(da)))
	if w == o {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if bw&67108864 == 0 {
		goto aa
	}
	dc = Fn6691(m, w, o)
	a = m.M
	aE = dc
I:
	if aE == 0 {
		R = ae
		goto f
	}
k:
	bB = m.G1
	Fn6524(m, bB+73104, 517, bB+2958)
	a = m.M
	Fn6656(m, A, b+108, b+104, b+100)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if af != 0 {
		goto ab
	}
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 39772
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bC+62460, b)
	a = m.M
	R = 523
f:
	cp = 0
	i = cp
	j = cp
	k = H
	z = R
c:
	cq = *(*int32)(unsafe.Add(a, uint32(A)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = X
	if al == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cJ = m.G1
	Fn6524(m, cJ+73104, z, cJ+2958)
	a = m.M
	f = 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		S = f
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		S = f
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		S = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = f
	goto d
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
ae:
	cZ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	X = s
	c = ax
	d = cZ
	goto H
af:
	if r == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = b + 92
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(A)+92))
	av = cU
ag:
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if s == 0 {
		goto ah
	}
	cV = m.G5
	if s != cV {
		goto ac
	}
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aS != 0 {
		av = aS
		goto ag
	}
	aw = 0
	X = aw
	c = aw
	d = aw
	goto H
F:
	if l2 != 1 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	l = U
	goto u
G:
	as = 0
	cP = m.G1
	cQ = Fn6625(m, l3, l1+l2<<2, b+88, as, b+84, l2, aq, cP+73158, as)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cQ < as {
		goto af
	}
	if l2 != 0 {
		l = r
		goto u
	}
	if r != 0 {
		l = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T + 73158
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T + 124857
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, T+124398, b+64)
	a = m.M
	goto b
X:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto G
J:
	i = e
	j = 0
	k = H
	z = 523
	goto c
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = co
	goto a
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		g = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	g = c3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a0 == 0 {
		goto al
	}
	c6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	t = c6
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if t == 0 {
		v = g
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G12
	if c8 == c9 {
		goto an
	}
	n = 0
	u = g
	Z = au
	aa = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	a5 = 0
	C = Fn6515(m, u, Z, aa, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if n == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	if C == bc {
		v = aA
		goto h
	}
	bd = m.Env.PyObject_Hash(m, C)
	a = m.M
	if bd == -1 {
		v = aA
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto N
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	G = m.Env.PyLong_FromSsize_t(m, bd)
	a = m.M
	if G != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto e
al:
	c7 = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	t = c7
	goto am
an:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ay = 2
	az = b + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = F
	u = B
	Z = az
	aa = ay
	goto v
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	if ab == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = G
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		f = G
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		co = G
		goto K
	}
	f = G
	goto a
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto g
	}
	if -1 < bw {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if df&1073741824 == 0 {
		goto g
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dg&64 == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aB == 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bx < 1 {
		R = ae
		goto f
	}
	by = bx
	aC = aB + 16
as:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dh == o {
		goto k
	}
	bz = by + -1
	if bz == 0 {
		R = ae
		goto f
	}
	by = bz
	aC = aC + 4
	goto as
g:
	dj = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	aE = dj
	goto I
ar:
	aD = w
at:
	if aD == 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bA != o {
		aD = bA
		goto at
	}
	goto k
au:
	di = m.G24
	aE = base.B2i32(o == di)
	goto I
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		e = af
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e = dn
av:
	bE = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93])))
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, do, aF, dp)
	a = m.M
	if I == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		h = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	h = I
O:
	dt = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[91])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bJ == 0 {
		goto ax
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	D = dv
ay:
	J = 523
	if D == 0 {
		i = e
		j = h
		k = H
		z = J
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G12
	if dx == dy {
		goto az
	}
	p = 0
	x = h
	ag = -2147483647
	ah = au
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	bO = 0
	N = Fn6515(m, x, ah, ag, bO)
	a = m.M
	if p == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if N != 0 {
		goto aA
	}
	bV = 0
	i = e
	j = bV
	k = bV
	z = J
	goto c
aw:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aB
	}
	dq = m.G22
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bG, dr)
	a = m.M
	if ds == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bH = Fn6527(m, aF)
	a = m.M
	if bH == 0 {
		goto J
	}
	h = bH
	goto O
ax:
	dw = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	D = dw
	goto ay
az:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
aD:
	aG = 2
	aH = b + 88
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = L
	x = K
	ag = aG
	ah = aH
	goto z
aA:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G12
	if dz == dA {
		goto aE
	}
	q = 0
	y = e
	ai = -2147483647
	aj = au
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	b0 = 0
	E = Fn6515(m, y, aj, ai, b0)
	a = m.M
	if q == b0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	aK = 0
	if E != 0 {
		goto aF
	}
	b7 = 0
	i = b7
	j = aK
	k = b7
	z = J
	goto c
aE:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bW + 1
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
aH:
	aI = 2
	aJ = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = P
	y = O
	ai = aI
	aj = aJ
	goto B
aF:
	b8 = m.Env.PyObject_Hash(m, E)
	a = m.M
	if b8 == -1 {
		i = 0
		j = aK
		k = E
		z = J
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	aL = 0
	Q = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if Q == aL {
		i = aL
		j = aK
		k = aL
		z = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	ch = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = X
	if ak == 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = Q
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = Q
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		f = Q
		goto a
	}
	co = Q
	goto K
}
func Fn7866(m *base.Module) int32 {
	a := m.M
	var aH, b, S, c, w, aI, aJ, aK, aL, aM, T, x, aN, aO, aP, aQ int32
	var aR, U, y, aS, aT, aU, aV, aW, V, z, aX, aY, aZ, a0, a1, W int32
	var A, a2, a3, a4, a5, a6, X, B, a7, a8, a9, ba, bb, Y, C, bc int32
	var bd, be, bf, bg, Z, D, bh, bi, bj, bk, bl, aa, g, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, s, bv, bw, bx, by, bz, bA, ac, t int32
	var bB, bC, bD, bE, bF, bG, ad, k, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var ae, E, bP, bQ, bR, bS, bT, af, l, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, ag, n, b2, b3, ah, b4, N, b5, b6, b7, ai, F, b8, b9, ca int32
	var cb, cc, aj, f, cd, ce, cf, cg, ch, ak, ci, cj, ck, cl, al, h int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, am, i, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, an, G, cE, cF, cG, cH, cI, ao, p, cJ, cK, cL int32
	var cM, cN, cO, cP, ap, q, cQ, cR, cS, cT, cU, cV, cW, aq, H, cX int32
	var cY, cZ, c0, c1, ar, I, c2, c3, c4, c5, c6, as, u, c7, c8, c9 int32
	var da, db, dc, at, J, dd, de, df, dg, dh, au, j, di, dj, dk, dl int32
	var O, dm, dn, do, dp, av, e, dq, dr, ds, dt, du, dv, dw, P, dx int32
	var dy, dz, dA, aw, o, dB, dC, dD, dE, dF, dG, dH, dI, ax, r, dJ int32
	var dK, dL, dM, dN, dO, dP, ay, v, dQ, dR, dS, dT, dU, dV, az, d int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aA, K, d9 int32
	var ea, eb, ec, ed, aB, aC, aD, Q, aE, R, aF, aG, L int32
	var ee, ef int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		L = S
		goto b
	}
	w = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	T = Fn7896(m, b+140, b+144, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99]))) = T
	if T == 0 {
		goto a
	}
	x = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	U = Fn7896(m, b+136, b+144, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))) = U
	if U == 0 {
		goto a
	}
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	V = Fn7896(m, b+132, b+144, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106]))) = V
	if V == 0 {
		goto a
	}
	z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	W = Fn7896(m, b+128, b+144, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109]))) = W
	if W == 0 {
		goto a
	}
	A = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	X = Fn7896(m, b+124, b+144, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112]))) = X
	if X == 0 {
		goto a
	}
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	Y = Fn7896(m, b+120, b+144, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96])))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	Z = Fn7896(m, b+116, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))) = Z
	if Z == 0 {
		goto a
	}
	D = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	aa = Fn7896(m, b+112, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	ab = Fn7896(m, b+108, b+144, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	ac = Fn7896(m, b+104, b+144, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	ad = Fn7896(m, b+100, b+144, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	ae = Fn7896(m, b+96, b+144, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	af = Fn7896(m, b+92, b+144, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	ag = Fn7896(m, b+88, b+144, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	ai = Fn7896(m, b+84, b+144, b6, ah, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	aj = Fn7896(m, b+80, b+144, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	al = Fn7896(m, b+76, b+144, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	am = Fn7896(m, b+72, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	an = Fn7896(m, b+68, b+144, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182]))) = an
	if an == 0 {
		goto a
	}
	G = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	ao = Fn7896(m, b+64, b+144, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186]))) = ao
	if ao == 0 {
		goto a
	}
	p = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	ap = Fn7896(m, b+60, b+144, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191]))) = ap
	if ap == 0 {
		goto a
	}
	q = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	aq = Fn7896(m, b+56, b+144, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	ar = Fn7896(m, b+52, b+144, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[201]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	as = Fn7896(m, b+48, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	at = Fn7896(m, b+44, b+144, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[212])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	au = Fn7896(m, b+40, b+144, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	av = Fn7896(m, b+36, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	aw = Fn7896(m, b+32, b+144, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	ax = Fn7896(m, b+28, b+144, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	ay = Fn7896(m, b+24, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	az = Fn7896(m, b+20, b+144, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	aA = Fn7896(m, b+16, b+144, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246]))) = aA
	if aA == 0 {
		goto a
	}
	K = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[248])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	aB = Fn7896(m, b+12, b+144, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250]))) = aB
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		L = 0
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	Q = 0
	if aD == Q {
		aG = Q
		goto c
	}
	L = Q
b:
	m.G0 = b + 192
	return L
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = aG
	goto b
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		L = S
		goto b
	}
	R = -1
	aF = aE + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		L = R
		goto b
	}
	aG = R
	goto c
}
func Fn8070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, V, cy, W, X, ay, Y, az, Z, aA, aa, aB, cz, cA, aC int32
	var cB, aD, cC, aE, u, cD, ab, cE, ac, cF, J, aF, ad, ae, aG, af int32
	var aH, ag, aI, cG, aJ, cH, aK, v, cI, aL, aM, cJ, cK, cL, o, aN int32
	var cM, cN, cO, cP, ah, cQ, w, aO, aP, cR, cS, cT, aQ, g, aR, cU int32
	var ai, cV, x, aS, aT, cW, cX, cY, aU, i, cZ, c0, aj, ak, aV, aW int32
	var aX, aY, y, aZ, p, a0, c, a1, a2, a3, a4, K, a5, c1, al, c2 int32
	var z, a6, a7, c3, c4, c5, a8, j, c6, c7, am, an, a9, ba, bb, bc int32
	var q, bd, A, be, h, bf, bg, bh, bi, ao, bj, c8, ap, c9, B, bk int32
	var bl, da, db, dc, bm, k, dd, de, aq, ar, bn, bo, bp, bq, br, C int32
	var bs, r, n, bt, bu, bv, bw, bx, df, as, dg, D, by, bz, dh, di int32
	var dj, bA, l, dk, dl, at, au, bB, bC, bD, bE, E, bF, bG, s, F int32
	var bH, bI, bJ, bK, dm, dn, av, aw, bL, bM, bN, bO, G, bP, bQ, t int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, d int32
	var e, f, b6, b7, b8, b9, ca, cb, cc, cd, ce, H, L, cf, cg, N int32
	var ch, ci, O, cj, ck, P, cl, cm, ax, Q, do, dp, dq, R, cn, co int32
	var S, cp, cq, T, cr, cs, U, ct, cu, cv, I int32
	var cw, dr, ds int64
	_, _, _ = cI, cL, dq
	cx = m.G0
	b = cx - 112
	m.G0 = b
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	V = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	dr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto f
	}
	if W == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 85785
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	cI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Z
	}
	aL = v + 6718
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 3 {
		goto ab
	}
	aM = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, v+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cv = m.G1
	Fn7895(m, cv+85739, 340, cv+2740)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 85785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Q+124398, b+32)
	a = m.M
	goto f
b:
	aN = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[254])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[255])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ah, cQ)
	a = m.M
	if w == 0 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		g = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	g = w
z:
	aR = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[254])))
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[231])))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ai, cV)
	a = m.M
	if x == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = m.G12
	if cZ == c0 {
		goto af
	}
	y = i
	aZ = b + 84
	p = 0
	a0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c = Fn7888(m, y, aZ, a0)
	a = m.M
	if p == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	K = 0
	if c == K {
		b4 = K
		goto C
	}
	a5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[254])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[231])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if z == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	j = z
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G12
	if c6 == c7 {
		goto ai
	}
	q = 0
	bd = b + 84
	A = j
	be = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	h = Fn7888(m, A, bd, be)
	a = m.M
	if q == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ao = 0
	if h != 0 {
		goto ak
	}
	d = ao
	e = c
	f = 0
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if e == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	ce = m.G1
	Fn7895(m, ce+85739, 352, ce+2740)
	a = m.M
	H = 0
al:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		I = H
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		I = H
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = H
	goto e
u:
	switch l2 + -3 {
	case 0:
		ad = 0
		goto G
	case 1:
		goto am
	default:
		goto Y
	}
v:
	cz = m.G1
	cA = Fn8023(m, l3, l1+l2<<2, b+80, b+64, l2, W, cz+85785)
	a = m.M
	if cA < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		u = aC
		goto an
	}
	cB = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aD {
		goto ao
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	u = aE
an:
	if 2 < uint32(l2) {
		o = u
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cD != 0 {
		goto ap
	}
	ax = l2
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto y
ap:
	ab = l2 + 1
	if ab == 3 {
		o = u
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+64+ab<<2)))
	if cE == 0 {
		ax = ab
		goto j
	}
	ac = l2 + 2
	if ac == 3 {
		o = u
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+64+ac<<2)))
	if cF == 0 {
		ax = ac
		goto j
	}
	o = u
	goto b
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if ad != 0 {
		o = ad
		goto b
	}
	cG = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aJ {
		goto ax
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aJ + 1
ax:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	o = aK
	goto b
am:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ad = J
	goto G
Z:
	aL = v + 7192
	goto aa
ab:
	aM = 3
	goto ac
ad:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto az
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aP, cS)
	a = m.M
	if cT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aQ = Fn7900(m, ah)
	a = m.M
	if aQ == 0 {
		goto c
	}
	g = aQ
	goto z
C:
	b5 = 0
	d = b4
	e = b5
	f = b5
	goto a
H:
	b4 = 0
	goto C
ae:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aA
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aT, cX)
	a = m.M
	if cY == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aU = Fn7900(m, ai)
	a = m.M
	if aU == 0 {
		goto H
	}
	i = aU
	goto A
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aj
	aZ = b + 80
	p = ak
	a0 = 2
	goto ag
ah:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto J
	}
	c3 = m.G22
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a7, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = K
	e = c
	f = 0
	goto a
J:
	a8 = Fn7900(m, al)
	a = m.M
	if a8 != 0 {
		j = a8
		goto D
	}
	d = K
	e = c
	f = 0
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ai:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	q = an
	bd = b + 80
	A = am
	be = 2
	goto aj
ak:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[254])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[231])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if B == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		k = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bk + 1
	k = B
L:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G12
	if dd == de {
		goto aH
	}
	br = b + 84
	C = k
	bs = -2147483647
	r = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	n = Fn7888(m, C, br, bs)
	a = m.M
	if r == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if n != 0 {
		goto aJ
	}
	d = 0
	e = c
	f = h
	goto a
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aK
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bl, db)
	a = m.M
	if dc == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bm = Fn7900(m, ap)
	a = m.M
	if bm == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	k = bm
	goto L
aH:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	br = b + 80
	C = aq
	bs = 2
	r = ar
	goto aI
aJ:
	bx = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[254])))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[235])))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, as, dg)
	a = m.M
	if D == 0 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		l = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	l = D
O:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G12
	if dk == dl {
		goto aO
	}
	E = l
	bF = -2147483647
	bG = b + 84
	s = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	F = Fn7888(m, E, bG, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if F == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G12
	if dm == dn {
		goto aQ
	}
	G = g
	bP = b + 80 | 4
	bQ = -2147483644
	t = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bR = Fn7888(m, G, bP, bQ)
	a = m.M
	if t == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if bR != 0 {
		H = bR
		goto al
	}
	goto c
aN:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aS
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bz, di)
	a = m.M
	if dj == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bA = Fn7900(m, as)
	a = m.M
	if bA == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	l = bA
	goto O
aO:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bC + 1
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	E = at
	bF = 2
	bG = b + 80
	s = au
	goto aP
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	G = av
	bP = b + 80
	bQ = 5
	t = aw
	goto aR
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cm, b, cn, ad, ae, az, co, cp, v, N, cq, cr, cs, O, aA int32
	var c, ct, aB, aC, aD, P, cu, cv, cw, aE, aF, Q, cx, af, w, cy int32
	var aG, ag, aH, ah, aI, cz, z, l, n, aJ, cA, aK, aL, cB, cC, i int32
	var aM, aN, cD, cE, cF, cG, aO, aP, aQ, aR, ai, aS, aT, cH, cI, cJ int32
	var cK, cL, cM, cN, o, aU, cO, cP, cQ, aV, aW, aj, cR, cS, cT, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, cU, ak, cV, E, a5, a6, cW, cX, cY int32
	var a7, al, a8, x, cZ, a9, c0, ba, c1, c2, k, bb, bc, am, c3, c4 int32
	var R, an, bd, be, bf, bg, bh, F, bi, bj, c5, c6, c7, S, bk, bl int32
	var ao, bm, bn, bo, bp, bq, p, c8, c9, da, db, br, bs, bt, bu, bv int32
	var bw, bx, by, ap, dc, dd, A, aq, de, df, G, bz, bA, H, bB, bC int32
	var bD, bE, T, U, bF, bG, j, q, bH, dg, y, u, dh, bI, di, dj int32
	var dk, dl, dm, ar, bJ, bK, as, dn, bL, at, bM, do, dp, au, V, dq int32
	var av, dr, I, bN, bO, ds, dt, du, bP, h, dv, bQ, dw, bR, aw, dx int32
	var dy, bS, dz, dA, dB, dC, bT, J, bU, bV, B, ax, bW, bX, d, e int32
	var bY, W, bZ, b0, b1, b2, b3, b4, b5, b6, b7, f, g, K, X, b8 int32
	var b9, r, s, C, Y, ca, cb, Z, cc, cd, ce, cf, cg, ch, ci, t int32
	var aa, cj, ck, cl, L int32
	var dD int64
	var dE, dF, dG, ab, dH, dI, dJ, ac, D float64
	_, _, _ = cs, cw, cL
	ay = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	cn = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	if l3 == ay {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 85411
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 124857
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+124398, b+16)
	a = m.M
c:
	cl = m.G1
	Fn7895(m, cl+85360, 382, cl+2740)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		L = t
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		L = t
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		L = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = t
	goto g
W:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	af = cx
X:
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	if w == 0 {
		goto Y
	}
	cy = m.G5
	if w != cy {
		goto Z
	}
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto X
	}
	ag = 0
	z = ag
	l = ag
	n = ag
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if cA&16 == 0 {
		aj = aJ
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
ab:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i != 0 {
		goto ac
	}
	j = 397
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	dg = m.G9
	if bH == q {
		d = q
		e = j
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	if y == u {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bI&67108864 == 0 {
		goto ad
	}
	di = Fn8037(m, y, u)
	a = m.M
	au = di
z:
	if au == 0 {
		d = q
		e = j
		goto a
	}
i:
	V = m.G1
	Fn7895(m, V+85360, j, V+2740)
	a = m.M
	Fn8034(m, Q, b+92, b+88, b+84)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[254])))
	av = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[259])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if I == 0 {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		h = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bN + 1
	h = I
A:
	dv = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[260])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bR == 0 {
		goto af
	}
	aw = 402
	dx = m.G1
	dy = m.Env.Py_EnterRecursiveCall(m, dx+12755)
	a = m.M
	if dy == 0 {
		goto ag
	}
	d = h
	e = aw
a:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	if W == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		f = d
		g = e
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		f = d
		g = e
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		f = d
		g = e
		goto b
	}
	b5 = n
	b6 = d
	b7 = e
ah:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	f = b6
	g = b7
b:
	K = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == K {
		r = K
		s = f
		C = g
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		r = K
		s = f
		C = g
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		r = K
		s = f
		C = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = K
	s = f
	C = g
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ci = m.G1
	Fn7895(m, ci+85360, C, ci+2740)
	a = m.M
	t = 0
	goto d
ai:
	if v == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ct = m.G5
	if c != ct {
		goto W
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto d
v:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	c = O
	goto p
w:
	co = m.G1
	cp = Fn8023(m, l3, l1+l2<<2, b+72, b+68, l2, ad, co+85411)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cp < 0 {
		goto ai
	}
	if l2 != 0 {
		c = v
		goto p
	}
	if v != 0 {
		c = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 85411
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 124857
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, N+124398, b+48)
	a = m.M
	goto c
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto w
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
al:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
am:
	cz = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	l = ah
	n = cz
	goto aa
B:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = U
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
	goto e
q:
	if l == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[254])))
	ak = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[261])))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ak, cV)
	a = m.M
	if E == a3 {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	x = E
ap:
	cZ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[262])))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if ba == 0 {
		goto aq
	}
	c1 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, x, a9)
	a = m.M
	k = c1
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 404
	goto b
x:
	cR = m.G10
	if aj != cR {
		goto at
	}
	dH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = dH
C:
	if base.F64_ne(ac, float64(-1)) != 0 {
		D = ac
		goto q
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		D = float64(-1)
		goto q
	}
	j = 400
	goto e
ac:
	cD = m.G18
	if i == cD {
		goto D
	}
	cE = m.G17
	if i == cE {
		goto D
	}
	cF = m.G5
	if i != cF {
		goto au
	}
D:
	cG = m.G18
	aP = base.B2i32(i == cG)
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == 0 {
		aj = ai
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aS == 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT != 0 {
		goto ax
	}
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = m.G1
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+65605, b)
	a = m.M
	j = 398
	goto e
au:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto av
	}
	T = i
	U = 397
	goto B
ax:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[263])))
	o = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	if o == 0 {
		j = 398
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cO = m.G10
	if aU != cO {
		goto ay
	}
	dE = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ab = dE
F:
	if base.F64_ne(ab, float64(-1)) != 0 {
		goto G
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto G
	}
	T = o
	U = 398
	goto B
ay:
	cP = m.G26
	if aU == cP {
		dF = m.Env.PyLong_AsDouble(m, o)
		a = m.M
		ab = dF
		goto F
	}
	dG = Fn8072(m, o)
	a = m.M
	ab = dG
	goto F
G:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = base.F64_div(ab, float64(100))
	goto q
at:
	cS = m.G26
	if aj == cS {
		dI = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ac = dI
		goto C
	}
	dJ = Fn8072(m, c)
	a = m.M
	ac = dJ
	goto C
an:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto I
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a6, cX)
	a = m.M
	if cY != 0 {
		goto az
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = a7
aA:
	r = a8
	s = 0
	C = 404
	goto f
I:
	al = Fn7900(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al != 0 {
		x = al
		goto ap
	}
	a8 = 0
	goto aA
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aq:
	c2 = m.Env.PyObject_GetAttr(m, x, a9)
	a = m.M
	k = c2
	goto ar
as:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	am = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		r = k
		s = 0
		C = 404
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c4 = m.G12
	if c3 == c4 {
		goto aB
	}
	bh = 0
	F = k
	bi = -2147483646
	bj = b + 76
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = Fn7888(m, F, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bq = 404
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p != 0 {
		goto aD
	}
	f = 0
	g = bq
	goto b
aB:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
aE:
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = be + 1
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bh = R
	F = an
	bi = 3
	bj = b + 72
	goto aC
aD:
	c8 = m.G18
	if p == c8 {
		goto N
	}
	c9 = m.G17
	if p == c9 {
		goto N
	}
	da = m.G5
	if p != da {
		goto aG
	}
N:
	db = m.G18
	bt = base.B2i32(p == db)
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bt == 0 {
		goto aI
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = bw
		goto d
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = by
	goto d
aG:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bs < br {
		f = br
		g = bq
		goto b
	}
	bt = bs
	goto aH
aI:
	if base.F64_ge(D, float64(0)) == 0 {
		goto P
	}
	if base.F64_le(D, float64(1)) == 0 {
		goto P
	}
	ap = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		t = ap
		goto d
	}
	f = 0
	g = 407
	goto b
P:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[259])))
	A = Fn7882(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aq = 409
	if A == 0 {
		f = 0
		g = aq
		goto b
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[265])))
	G = Fn7934(m, A, df)
	a = m.M
	if G == 0 {
		f = 0
		g = aq
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	Fn7933(m, G, H, H, H)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		f = H
		g = aq
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	bD = 409
	bE = 0
	if bC != 0 {
		f = bE
		g = bD
		goto b
	}
	b5 = G
	b6 = bE
	b7 = bD
	goto ah
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto h
	}
	if -1 < bI {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dl&1073741824 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dm&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if ar == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bJ < 1 {
		d = q
		e = j
		goto a
	}
	bK = bJ
	as = ar + 16
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(as)))
	if dn == u {
		goto i
	}
	bL = bK + -1
	if bL == 0 {
		d = q
		e = j
		goto a
	}
	bK = bL
	as = as + 4
	goto aK
h:
	dp = m.Env.PyErr_GivenExceptionMatches(m, y, u)
	a = m.M
	au = dp
	goto z
aJ:
	at = y
aL:
	if at == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bM != u {
		at = bM
		goto aL
	}
	goto i
aM:
	do = m.G24
	au = base.B2i32(u == do)
	goto z
ae:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto R
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bO, dt)
	a = m.M
	if du != 0 {
		goto aN
	}
	d = q
	e = 402
	goto a
R:
	bP = Fn7900(m, av)
	a = m.M
	if bP != 0 {
		h = bP
		goto A
	}
	d = q
	e = 402
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	B = 0
	Fn7933(m, J, B, B, B)
	a = m.M
	ax = 402
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		d = B
		e = ax
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		d = B
		e = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = B
	e = ax
	goto a
af:
	bT = m.Env.PyObject_Call(m, h, bQ, int32(0))
	a = m.M
	if bT != 0 {
		J = bT
		goto S
	}
	d = h
	e = 402
	goto a
ag:
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		J = bS
		goto S
	}
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		d = h
		e = aw
		goto a
	}
	dA = m.G1
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetString(m, dC, dA+51292)
	a = m.M
	d = h
	e = aw
	goto a
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cK, b, h, aJ, am, an, aK, aL, cL, D, ao, aM, ap, aN, E int32
	var cM, aO, aP, cN, cO, cP, aQ, aR, aq, aS, ar, ae, O, x, aT, af int32
	var aU, cQ, aV, aW, P, cR, as, cS, aX, aY, aZ, a0, a1, c, cT, cU int32
	var y, cV, cW, ag, cX, cY, Q, a2, a3, a4, at, cZ, c0, c1, a5, c2 int32
	var c3, d, R, au, a6, a7, a8, a9, c4, av, c5, S, ba, bb, c6, c7 int32
	var c8, bc, s, c9, bd, da, be, db, dc, j, bf, bg, bh, dd, aw, de int32
	var T, bi, bj, df, dg, dh, bk, n, di, dj, ax, ay, bl, bm, bn, bo int32
	var t, o, bp, bq, az, dk, dl, z, br, ah, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, dm, aA, dn, U, bD, bE, do, dp, dq, bF, i int32
	var bG, dr, aB, ds, V, bH, bI, dt, du, dv, bJ, F, dw, dx, aC, aD int32
	var bK, bL, bM, bN, W, bO, G, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, H, A, b0, b1, b2, aE, b3, b4, p, dy, b5, b6, dz, aF int32
	var dA, X, b7, b8, dB, dC, dD, b9, q, ca, dE, aG, dF, Y, cb, cc int32
	var dG, dH, dI, cd, I, dJ, dK, aH, aI, ce, cf, cg, ch, Z, ci, J int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, K, L, N, cs, ct, u, v int32
	var k, ai, aj, l, cu, dL, dM, dN, cv, dO, dP, dQ, aa, dR, dS, dT int32
	var dU, r, ab, ac, cw, cx, e, f, g, cy, w, B, C, cz, cA, cB int32
	var cC, ak, cD, cE, cF, cG, cH, cI, cJ, ad int32
	_, _ = cP, cR
	al = 0
	cK = m.G0
	b = cK - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == al {
		ad = al
		goto d
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if l3 == aJ {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= -1 {
		goto c
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 56308
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto ac
	}
	aO = E + 7192
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto ae
	}
	aP = E + 27538
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, E+124398, b)
	a = m.M
c:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	cJ = m.G1
	Fn8109(m, cJ+56292, 1231, cJ+3259)
	a = m.M
	ad = 0
d:
	m.G0 = b + 48
	return ad
x:
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[266])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[267])))
	if aU < 1 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if cQ != 12 {
		goto y
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[267]))) = aW
	P = *(*int32)(unsafe.Add(a, uint32(aV+1022116+aW<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	cR = m.Env.PyObject_Init(m, P, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	c = P
ag:
	cT = m.G5
	if x == cT {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cU == 0 {
		goto z
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	ag = 1266
	cX = m.G9
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Q = Fn8107(m, cY, b+36, -2147483647, y)
	a = m.M
	if Q == y {
		e = y
		f = c
		g = ag
		goto a
	}
	Fn8169(m, Q)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		e = y
		f = c
		g = ag
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		e = y
		f = c
		g = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = y
	f = c
	g = ag
a:
	cy = m.G1
	Fn8109(m, cy+56292, g, cy+3259)
	a = m.M
	w = e
	B = f
	C = 0
e:
	if w == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		ad = C
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		ad = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ad = C
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	x = O
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ar + 1
	O = ae
	goto f
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= aS {
		O = aq
		goto f
	}
	ar = aS
	ae = aq
	goto k
ai:
	if D == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
u:
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ah
	default:
		goto ab
	}
v:
	aL = 0
	cL = Fn8160(m, l3, l1+l2<<2, b+32, h, b+28, aL, am, 1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cL < aL {
		goto ai
	}
	if D != 0 {
		x = D
		goto x
	}
	ao = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aM < 1073741824 {
		ar = aM
		ae = ao
		goto k
	}
	O = ao
	goto f
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto v
aj:
	ap = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aN < 1073741824 {
		ar = aN
		ae = ap
		goto k
	}
	O = ap
	goto f
ac:
	aO = E + 6718
	goto ad
ae:
	aP = E + 124857
	goto af
y:
	as = 0
	cS = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aX = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, af, as)
	a = m.M
	if aX != 0 {
		c = aX
		goto ag
	}
	aY = 1231
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		e = as
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	e = as
	f = a1
	g = aY
	goto a
z:
	a4 = 1268
	at = 0
	cZ = m.Env.PyDict_Size(m, h)
	a = m.M
	switch cZ + 1 {
	case 0:
		e = at
		f = c
		g = a4
		goto a
	default:
		p = at
	case 2:
		goto al
	}
l:
	dy = m.G5
	if x == dy {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		k = p
		ai = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b5 + 1
	k = p
	ai = x
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = 1278
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	cu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[272])))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[273])))
	dN = m.Env.PyDict_SetItem(m, l, dL, dM)
	a = m.M
	if dN < 0 {
		goto n
	}
	cv = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[274])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[273])))
	dQ = m.Env.PyDict_SetItem(m, l, dO, dP)
	a = m.M
	if dQ < 0 {
		goto n
	}
	aa = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[275])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[268])))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277])))
	r = Fn8108(m, aa+884392, dR, c, dS, dT, dU)
	a = m.M
	if r == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	if ab == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= ac {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	if ac == 1073741823 {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		w = k
		B = c
		C = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = k
	B = c
	C = r
	goto e
b:
	e = u
	f = c
	g = v
	goto a
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		u = L
		v = N
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		u = L
		v = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = L
	v = N
	goto b
al:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[278])))
	a5 = m.Env.PyDict_GetItemWithError(m, h, c1)
	a = m.M
	if a5 != 0 {
		d = a5
		goto an
	}
	c2 = m.G5
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		e = at
		f = c
		g = a4
		goto a
	}
	d = c2
an:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto ao
	}
	au = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if R != 1073741823 {
		goto ap
	}
ao:
	a6 = m.G5
	if d == a6 {
		p = a6
		goto l
	}
B:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[268])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[279])))
	c5 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, c4, av, c5)
	a = m.M
	if S == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		s = S
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	s = S
C:
	c9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[280])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if be == 0 {
		goto ar
	}
	db = m.T0[be].(func(*base.Module, int32, int32) int32)(m, s, bd)
	a = m.M
	j = db
as:
	if j != 0 {
		goto at
	}
	H = 0
	A = s
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	b2 = 1269
	if H == 0 {
		u = d
		v = b2
		goto b
	}
	K = H
	L = d
	N = b2
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 2
	if 1073741821 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = m.G5
	if d != a7 {
		goto B
	}
	p = a7
	goto l
E:
	a8 = m.G5
	if d == a8 {
		p = a8
		goto l
	}
	goto B
p:
	u = d
	v = 1269
	goto b
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bc = Fn8111(m, av)
	a = m.M
	if bc == 0 {
		goto p
	}
	s = bc
	goto C
ar:
	dc = m.Env.PyObject_GetAttr(m, s, bd)
	a = m.M
	j = dc
	goto as
q:
	u = d
	v = 1274
	goto b
F:
	aE = 1274
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		u = d
		v = aE
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		u = d
		v = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = d
	v = aE
	goto b
at:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[268])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[281])))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aw, de)
	a = m.M
	if T == 0 {
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
	n = T
H:
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = m.G12
	if di == dj {
		goto aw
	}
	t = j
	o = 0
	bp = b + 32 | 4
	bq = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	az = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[284])))
	if z == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
az:
	ah = m.Env.PyObject_Vectorcall(m, t, bp, bq, z)
	a = m.M
	if o == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if ah == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	bC = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[268])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[269])))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aA, dn)
	a = m.M
	if U == 0 {
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		i = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bD + 1
	i = U
M:
	bG = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[268])))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[270])))
	ds = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aB, ds)
	a = m.M
	if V == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		F = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	F = V
N:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dx = m.G12
	if dw == dx {
		goto aC
	}
	W = i
	bO = b + 36
	G = 0
	bP = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	bQ = 0
	bR = Fn8107(m, W, bO, bP, bQ)
	a = m.M
	if G == bQ {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if bR == 0 {
		goto q
	}
	k = d
	ai = bR
	goto m
av:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto Q
	}
	df = m.G22
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bj, dg)
	a = m.M
	if dh != 0 {
		goto aE
	}
	K = j
	L = d
	N = 1271
	goto g
Q:
	bk = Fn8111(m, aw)
	a = m.M
	if bk != 0 {
		n = bk
		goto H
	}
	K = j
	L = d
	N = 1271
	goto g
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl + 1
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = ax
	o = ay
	bp = b + 32
	bq = 2
	goto ax
ay:
	if o == 0 {
		H = t
		A = n
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		H = t
		A = n
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		H = t
		A = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = t
	A = n
	goto h
aA:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aH
	}
	do = m.G22
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bE, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bF = Fn8111(m, aA)
	a = m.M
	if bF == 0 {
		goto q
	}
	i = bF
	goto M
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aI
	}
	dt = m.G22
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bI, du)
	a = m.M
	if dv == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bJ = Fn8111(m, aB)
	a = m.M
	if bJ == 0 {
		goto F
	}
	F = bJ
	goto N
aC:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bK + 1
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = aC
	bO = b + 32
	G = aD
	bP = 3
	goto aD
am:
	b6 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[268])))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[269])))
	dA = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aF, dA)
	a = m.M
	if X == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		q = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b7 + 1
	q = X
T:
	ca = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[268])))
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[270])))
	dF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aG, dF)
	a = m.M
	if Y == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		I = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
	I = Y
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dK = m.G12
	if dJ == dK {
		goto aN
	}
	Z = q
	ci = b + 36
	J = 0
	cj = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ck = 0
	cl = Fn8107(m, Z, ci, cj, ck)
	a = m.M
	if J == ck {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if cl != 0 {
		k = p
		ai = cl
		goto m
	}
	e = p
	f = c
	g = 1276
	goto a
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	dB = m.G22
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, b8, dC)
	a = m.M
	if dD != 0 {
		goto aP
	}
	e = p
	f = c
	g = 1276
	goto a
X:
	b9 = Fn8111(m, aF)
	a = m.M
	if b9 != 0 {
		q = b9
		goto T
	}
	e = p
	f = c
	g = 1276
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	K = q
	L = p
	N = 1276
	goto g
aM:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aQ
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, cc, dH)
	a = m.M
	if dI == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cd = Fn8111(m, aG)
	a = m.M
	if cd == 0 {
		goto Y
	}
	I = cd
	goto U
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	Z = aH
	ci = b + 32
	J = aI
	cj = 3
	goto aO
n:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		e = k
		f = c
		g = aj
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = k
	f = c
	g = aj
	goto a
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, b, c9, aC, aD, a3, da, db, y, aj, dc, dd, de, ak, a4 int32
	var d, a5, z, aE, al, df, dg, dh, a6, a7, a8, di, a9, dj, ba, dk int32
	var dl, c, R, dm, bb, dn, do, dp, dq, bc, dr, ds, bd, dt, be, bf int32
	var bg, bh, A, bi, bj, du, dv, aF, aG, bk, bl, dw, am, an, S, aH int32
	var aI, bm, bn, bo, bp, aJ, t, bq, br, bs, bt, u, h, e, i, aK int32
	var dx, v, bu, bv, bw, dy, dz, bx, by, bz, aL, dA, bA, aM, ao, f int32
	var s, B, w, dB, dC, bB, dD, aN, bC, aO, bD, bE, aP, aQ, bF, bG int32
	var dE, dF, dG, bH, bI, T, bJ, bK, bL, bM, dH, aR, dI, U, bN, bO int32
	var dJ, dK, dL, bP, j, dM, bQ, dN, bR, dO, dP, k, ap, bS, dQ, C int32
	var bT, dR, dS, V, bU, bV, bW, bX, bY, bZ, dT, dU, aS, aT, b0, b1 int32
	var b2, b3, J, W, b4, b5, aq, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, dV, cg, ch, dW, dX, x, dY, ci, dZ, cj, d0, d1, q, ck, cl int32
	var d2, cm, d3, cn, d4, d5, D, d6, co, d7, cp, d8, d9, K, ea, eb int32
	var L, X, cq, cr, aU, aV, cs, ct, E, ar, as, at, cu, ec, cv, cw int32
	var cx, cy, cz, cA, cB, Y, Z, aa, ab, ac, ad, cC, cD, cE, N, O int32
	var P, Q, aW, aX, aY, aZ, a0, au, av, aw, ax, ay, az, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, l, r, n, o, p, g, aA, cO, cP, cQ int32
	var cR, cS, a1, cT, cU, cV, F, G, H, I, cW, ae, af, ag, ah, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aB, c5, c6, c7, ai int32
	var ed int64
	_, _, _ = de, dh, dp
	a2 = 0
	c8 = m.G0
	b = c8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	c9 = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == a2 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto c
	}
	if aC == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 55239
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 124857
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+124398, b+16)
	a = m.M
c:
	c7 = m.G1
	Fn8736(m, c7+55199, 2695, c7+3760)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
x:
	if z == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if af == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	if ae == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	if ah == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		ai = ag
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c5 {
		ai = ag
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c6
	if c6 != 0 {
		ai = ag
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ai = ag
	goto e
a:
	cW = m.G1
	Fn8736(m, cW+55199, H, cW+3760)
	a = m.M
	ae = F
	af = G
	ag = a5
	ah = I
	goto x
Y:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	di = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[286])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if ba == a8 {
		goto Z
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	c = dk
aa:
	if c != 0 {
		goto ab
	}
	R = 0
	l = R
	r = R
	n = R
	o = 2697
	p = R
	g = R
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if g == 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	a1 = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		cU = a1
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cU = cT
ac:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = l
	G = n
	H = o
	I = p
	goto a
ad:
	if y == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto Y
	}
	aE = 0
	F = aE
	G = aE
	H = 2696
	I = aE
	goto a
v:
	if l2 != 1 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	d = ak
	goto n
w:
	da = m.G1
	db = Fn8873(m, l3, l1+l2<<2, b+80, b+76, l2, aC, da+55239)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if db < 0 {
		goto ad
	}
	if l2 != 0 {
		d = y
		goto n
	}
	if y != 0 {
		d = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 55239
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 124857
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, aj+124398, b+48)
	a = m.M
	goto c
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto w
Z:
	dl = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	c = dl
	goto aa
ab:
	dm = m.G5
	if c != dm {
		goto ag
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 22916
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bb+124562, b)
	a = m.M
	dq = m.G5
	bn = 0
	bo = 2697
	bp = dq
ah:
	aJ = 0
	Y = aJ
	Z = bn
	aa = aJ
	ab = bo
	ac = aJ
	ad = bp
y:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cC <= 1073741823 {
		goto ai
	}
	l = Y
	r = Z
	n = aa
	o = ab
	p = ac
	g = 0
	goto b
z:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	l = cH
	r = cI
	n = cJ
	o = cK
	p = cL
	g = cM
	goto b
A:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cH = au
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = t
	goto z
o:
	au = aW
	av = aX
	aw = v
	ax = aY
	ay = aZ
	az = a0
	goto A
B:
	aW = h
	aX = 0
	aY = 2698
	aZ = i
	a0 = u
	goto o
d:
	aW = T
	aX = N
	aY = O
	aZ = P
	a0 = Q
	goto o
C:
	N = 0
	O = 2699
	P = f
	Q = u
	goto d
D:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	u = 0
	h = u
	e = u
	i = u
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	dx = Fn8893(m, t, bq, b+108, aK, b+104, br)
	a = m.M
	switch dx + 1 {
	case 0:
		au = h
		av = aK
		aw = e
		ax = 2697
		ay = i
		az = u
		goto A
	case 1:
		goto aj
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = m.G14
	if bw == dy {
		goto ak
	}
	dz = m.G13
	if bw != dz {
		goto al
	}
ak:
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		aM = bx
		ao = bx
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	bz = 0
	aM = bz
	ao = bz
F:
	f = i
	s = h
	B = aM
am:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dC = m.G14
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dB != dC {
		goto ao
	}
	if bB <= B {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dD+B<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bC < 1073741824 {
		bE = bC
		aP = aN
		goto G
	}
	aQ = aN
H:
	T = aQ
	bJ = B + 1
ap:
	if s == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bM = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[287])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[288])))
	dI = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aR, dI)
	a = m.M
	if U == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		j = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	j = U
I:
	dM = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[289])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bR == 0 {
		goto ar
	}
	dO = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	k = dO
as:
	ap = 2699
	if k == 0 {
		N = j
		O = ap
		P = f
		Q = u
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	dQ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[290])))
	if C != 0 {
		goto au
	}
	N = j
	O = ap
	P = f
	Q = k
	goto d
J:
	t = A
	bq = 0
	br = bh
	goto D
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G16
	ds = m.G1
	if bc == dr {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[291])))
	dt = m.G35
	if bc != dt {
		goto aw
	}
av:
	be = m.Env.PyDict_Size(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= 1073741823 {
		goto ax
	}
	S = c
	aH = be
	aI = 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S != 0 {
		t = S
		bq = aH
		br = aI
		goto D
	}
	bm = 0
ay:
	bn = bm
	bo = 2697
	bp = c
	goto ah
aw:
	if bd == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bh = 0
	A = m.Env.PyObject_VectorcallMethod(m, bd, b+80, int32(-2147483647), bh)
	a = m.M
	if A != 0 {
		goto aA
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bm = bi
	goto ay
ax:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + bg
	S = c
	aH = be
	aI = bg
	goto K
g:
	S = am
	aH = an
	aI = 0
	goto K
az:
	dw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = dw
	an = 0
	goto g
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = m.G13
	if bj == du {
		goto J
	}
	dv = m.G14
	if bj == dv {
		goto J
	}
	aF = m.Env.PyObject_GetIter(m, A)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		am = aF
		an = aG
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		am = aF
		an = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	am = aF
	an = aG
	goto g
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[292])))
	x = Fn8723(m, dX)
	a = m.M
	if x != 0 {
		goto aB
	}
	F = h
	G = e
	H = 2702
	I = i
	goto a
aC:
	N = cf
	O = 2700
	P = aq
	Q = 0
	goto d
al:
	aL = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	if aL == 0 {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bA == 0 {
		goto B
	}
	aM = -1
	ao = bA
	goto F
f:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		h = s
		e = v
		i = f
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		h = s
		e = v
		i = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = s
	e = v
	i = f
	goto p
an:
	bF = m.T0[ao].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bF != 0 {
		T = bF
		bJ = B
		goto ap
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto f
	}
	dE = m.G25
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn8760(m, bG, dF)
	a = m.M
	if dG != 0 {
		goto aD
	}
	aW = s
	aX = 0
	aY = 2698
	aZ = f
	a0 = u
	goto o
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE + 1
	aQ = aP
	goto H
ao:
	if bB <= B {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w+B<<2+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		aQ = aO
		goto H
	}
	bE = bD
	aP = aO
	goto G
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aq:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aE
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bO, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bP = Fn8739(m, aR)
	a = m.M
	if bP == 0 {
		goto C
	}
	j = bP
	goto I
ar:
	dP = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	k = dP
	goto as
au:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bT + 1
aF:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[293])))
	V = m.Env.PyObject_VectorcallMethod(m, dS, b+80, int32(-2147483647), C)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if V == 0 {
		N = j
		O = ap
		P = f
		Q = 0
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G12
	if dT == dU {
		goto aG
	}
	J = 0
	W = j
	b4 = -2147483647
	b5 = b + 84
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	aq = Fn8729(m, W, b5, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	if aq != 0 {
		goto aI
	}
	cc = 0
	N = cc
	O = ap
	P = f
	Q = cc
	goto d
aG:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0 + 1
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	J = aT
	W = aS
	b4 = 2
	b5 = b + 80
	goto aH
aI:
	if f == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cf = 0
	dV = m.Env.PyDict_SetItem(m, z, T, aq)
	a = m.M
	if cf <= dV {
		f = aq
		s = T
		B = bJ
		goto am
	}
	goto aC
aB:
	dY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[294])))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cj == 0 {
		goto aL
	}
	d0 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, x, ci)
	a = m.M
	q = d0
aM:
	if q != 0 {
		goto aN
	}
	Y = h
	Z = 0
	aa = e
	ab = 2702
	ac = i
	ad = x
	goto y
aL:
	d1 = m.Env.PyObject_GetAttr(m, x, ci)
	a = m.M
	q = d1
	goto aM
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	d2 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[286])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cn == 0 {
		goto aO
	}
	d4 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	D = d4
aP:
	if D != 0 {
		goto aQ
	}
	l = h
	r = q
	n = e
	o = 2703
	p = i
	g = 0
	goto b
aO:
	d5 = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	D = d5
	goto aP
aQ:
	d6 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[295])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cp == 0 {
		goto aR
	}
	d8 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, d, co)
	a = m.M
	K = d8
aS:
	if K != 0 {
		goto aT
	}
	Y = h
	Z = q
	aa = e
	ab = 2703
	ac = i
	ad = D
	goto y
aR:
	d9 = m.Env.PyObject_GetAttr(m, d, co)
	a = m.M
	K = d9
	goto aS
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G12
	if ea == eb {
		goto aU
	}
	E = q
	ar = 0
	as = -2147483645
	at = b + 80 | 4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	cu = Fn8729(m, E, at, as)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8704(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if cu == 0 {
		goto aV
	}
	ae = h
	af = e
	ag = cu
	ah = i
	goto x
aU:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aX:
	aU = 4
	aV = b + 80
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = X
	ar = L
	as = aU
	at = aV
	goto u
aV:
	cB = 0
	l = h
	r = cB
	n = e
	o = 2702
	p = i
	g = cB
	goto b
ai:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	cE = 0
	if cD != 0 {
		l = Y
		r = Z
		n = aa
		o = ab
		p = ac
		g = cE
		goto b
	}
	cH = Y
	cI = Z
	cJ = aa
	cK = ab
	cL = ac
	cM = cE
	cN = ad
	goto z
}
func Fn9602(m *base.Module) int32 {
	a := m.M
	var bg, b, i, bh, bi, bj, bk, G, h, bl, bm, bn, bo, bp, H, d int32
	var bq, br, bs, bt, bu, bv, bw, bx, I, J, by, K, L, bz, N, p int32
	var bA, bB, O, j, bC, bD, bE, P, q, bF, bG, Q, bH, R, bI, S int32
	var r, bJ, bK, T, s, bL, bM, U, t, bN, bO, V, u, bP, bQ, W int32
	var v, bR, bS, X, w, bT, bU, Y, x, bV, bW, Z, y, bX, bY, aa int32
	var k, bZ, b0, b1, ab, l, b2, b3, b4, ac, ad, b5, ae, n, b6, b7 int32
	var b8, af, ag, b9, ah, ai, ca, aj, ak, al, cb, am, an, o, cc, cd int32
	var ce, ao, z, cf, cg, ap, A, ch, ci, aq, ar, cj, as, at, au, ck int32
	var av, aw, cl, ax, ay, az, aA, cm, aB, B, cn, co, aC, f, cp, cq int32
	var cr, cs, ct, cu, aD, g, cv, cw, cx, cy, cz, cA, aE, aF, cB, aG int32
	var aH, cC, aI, C, cD, cE, aJ, aK, cF, aL, aM, cG, aN, aO, cH, aP int32
	var e, cI, cJ, cK, cL, cM, cN, cO, aQ, D, cP, cQ, aR, E, cR, cS int32
	var aS, c, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aT, aU, dN, aV, aW, dO int32
	var aX, aY, dP, aZ, a0, dQ, a1, a2, dR, a3, a4, dS, a5, dT, a6, dU int32
	var a7, a8, a9, ba, dV, bb, F, dW, dX, bc, bd, be, bf int32
	var dY, dZ, d0, d1, d2, d3, d4 int64
	bg = m.G0
	b = bg - 256
	m.G0 = b
	i = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	I = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[312]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322]))) = Q
	if Q == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	R = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[328]))) = U
	if U == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[331]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[334]))) = W
	if W == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340]))) = Y
	if Y == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343]))) = Z
	if Z == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[345]))) = aa
	if aa == 0 {
		goto a
	}
	k = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	ab = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[348]))) = ab
	if ab == 0 {
		goto a
	}
	l = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	ac = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[352]))) = ae
	if ae == 0 {
		goto a
	}
	n = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	af = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[358]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[359])))
	aj = m.G5
	ak = m.Env.PySlice_New(m, aj, ca, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[360]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[361])))
	am = m.G5
	an = m.Env.PySlice_New(m, cb, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[362]))) = an
	if an == 0 {
		goto a
	}
	o = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[363]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[366]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[369]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[370])))
	as = m.G5
	at = m.Env.PySlice_New(m, as, cj, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[371]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[372]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[373]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(dY, int64(32))
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[375]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[377]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[380]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	aD = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	aE = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[395]))) = aG
	if aG == 0 {
		goto a
	}
	aH = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	aI = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[397]))) = aI
	if aI == 0 {
		goto a
	}
	C = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[400]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[402]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[403]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[405]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	aQ = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408]))) = aQ
	if aQ == 0 {
		goto a
	}
	D = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[409]))) = aR
	if aR == 0 {
		goto a
	}
	E = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	aS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[411]))) = aS
	if aS == 0 {
		goto a
	}
	c = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dM
	aT = m.Env.PyTuple_FromArray(m, b, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[472]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[474]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	aX = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[476]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	aZ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[478]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	a1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[480]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a3 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[481]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[483]))) = a5
	if a5 == 0 {
		goto a
	}
	dT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	a6 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	a7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[485]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[487]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dV
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[489]))) = bb
	if bb == 0 {
		goto a
	}
	F = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	bc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[490]))) = bc
	if bc == 0 {
		goto a
	}
	bd = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	be = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[492]))) = be
	if be != 0 {
		bf = 0
		goto b
	}
a:
	bf = -1
b:
	m.G0 = b + 256
	return bf
}
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cb, b, aD, H, aE, Y, aF, Z, aG, aa, aH, cc, cd, ab, aI int32
	var ac, aJ, ad, aK, I, ce, cf, cg, ch, ci, aL, aM, ae, af, cj, ag int32
	var ah, r, s, ck, cl, cm, cn, aN, n, d, c, y, co, aO, cp, cq int32
	var ai, cr, aP, i, cs, ct, cu, cv, cw, J, aQ, aR, cx, aS, cy, K int32
	var aj, aT, aU, aV, aW, z, aX, ak, al, am, cz, cA, an, aY, cB, ao int32
	var cC, aZ, j, cD, cE, cF, cG, cH, L, a0, a1, cI, cJ, cK, cL, cM int32
	var a2, cN, ap, cO, cP, cQ, a3, cR, cS, cT, cU, a4, cV, cW, cX, cY int32
	var k, cZ, c0, c1, c2, c3, N, a5, a6, aq, ar, o, c4, c5, a7, as int32
	var a8, c6, at, c7, A, a9, c8, ba, c9, da, bb, db, dc, dd, bc, e int32
	var au, de, bd, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, O, g int32
	var av, dq, be, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, P, bf int32
	var bg, l, aw, dC, dD, dE, bh, dF, dG, bi, bj, bk, bl, bm, t, bn int32
	var bo, bp, bq, dH, dI, ax, ay, br, bs, bt, bu, bv, u, bw, h, bx int32
	var dJ, p, by, B, bz, bA, bB, bC, bD, bE, bF, bG, az, bH, bI, bJ int32
	var bK, bL, bM, v, w, C, x, bN, bO, bP, bQ, bR, bS, aA, bT, bU int32
	var bV, f, bW, aB, bX, Q, R, bY, bZ, q, S, b0, b1, T, b2, b3 int32
	var D, U, dK, dL, dM, V, b4, b5, W, b6, b7, X, b8, b9, ca, E int32
	var dN, dO int64
	var dP, dQ, F, G float64
	_, _ = cg, dM
	aC = 0
	cb = m.G0
	b = cb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	if l3 == aC {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto w
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 61820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+124398, b)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ca = m.G1
	Fn9626(m, ca+61805, 2236, ca+2429)
	a = m.M
	E = 0
i:
	m.G0 = b + 112
	return E
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 61820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, U+124398, b+32)
	a = m.M
	goto g
U:
	D = s + 2
	goto f
V:
	D = s + 3
	goto f
W:
	D = l2 + af
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G10
	if y != co {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G10
	if aO != cp {
		goto Y
	}
	dP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(dP, dQ) != 0 {
		goto a
	}
b:
	c8 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ba {
		goto Z
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba + 1
Z:
	da = m.G5
	Q = c
	R = da
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		q = R
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		q = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		E = q
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		E = q
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		E = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = q
	goto i
z:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ah = l2
		goto ab
	}
	ae = b + 56 + l2<<2
	af = 0
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cj == 0 {
		goto W
	}
	ag = af + 1
	if aM^ag != 3 {
		ae = ae + 4
		af = ag
		goto ac
	}
	ah = l2 + ag
ab:
	if uint32(l2) < 3 {
		goto j
	}
	r = b + 56 + ah<<2
	s = ah
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if ck == 0 {
		D = s
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cl != 0 {
		goto ae
	}
	D = s + 1
	goto f
R:
	ch = m.G1
	ci = Fn9730(m, l3, aE, b+80, b+56, l2, H, ch+61820)
	a = m.M
	if ci < 0 {
		goto g
	}
	goto z
w:
	if l2 != 3 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto j
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cc = m.G1
	cd = Fn9730(m, l3, aE, b+80, b+56, l2, H, cc+61820)
	a = m.M
	if cd < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto z
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto y
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cm == 0 {
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cn == 0 {
		goto V
	}
	aN = s + 4
	if aN != 3 {
		r = r + 16
		s = aN
		goto ad
	}
	goto j
c:
	bW = m.G1
	Fn9626(m, bW+61805, f, bW+2429)
	a = m.M
	aB = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == aB {
		q = aB
		goto m
	}
	Q = bX
	R = aB
	goto aa
o:
	f = 2238
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = m.G27
	if au != de {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		g = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bd + 1
	g = n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = m.G27
	if av != dq {
		goto am
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		l = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	l = c
B:
	aw = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = 25
	bk = 31
	bl = 2
	bm = 7
	t = Fn9751(m, b+80, 5, dF+dG+22, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
	a = m.M
	if t != 0 {
		goto an
	}
	v = l
	w = g
	C = e
	x = 0
C:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if w == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aA = 2238
	if x == 0 {
		f = aA
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		f = aA
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		f = aA
		goto c
	}
	bV = x
ao:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto o
ap:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aq
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bb, dc)
	a = m.M
	if dd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bc = Fn9629(m, at)
	a = m.M
	if bc == 0 {
		goto o
	}
	e = bc
	goto p
a:
	a8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[498])))
	at = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[499])))
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c6, at, c7)
	a = m.M
	if A == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		e = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	e = A
	goto p
s:
	if as == 0 {
		goto b
	}
	goto a
E:
	if a7 != 0 {
		goto a
	}
	goto b
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = c4 - c5
	goto s
d:
	if 0 <= o {
		a7 = o
		goto E
	}
	f = 2237
	goto c
t:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	o = ar
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k != 0 {
		goto as
	}
	f = 2237
	goto c
X:
	cx = m.G26
	if y != cx {
		goto at
	}
	if c == d {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G26
	if aS != cy {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aj {
		goto av
	}
	z = int32(uint32(K) >> 3)
aw:
	if z == 0 {
		goto b
	}
	if z == 1 {
		goto ar
	}
	aX = z<<2 + 8
	ak = d + aX
	al = z
	am = c + aX
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = cz - cA
	if uint32(al) < 2 {
		as = an
		goto s
	}
	aY = -4
	if an == 0 {
		ak = ak + aY
		al = al + -1
		am = am + aY
		goto ax
	}
	as = an
	goto s
Y:
	cq = m.G26
	if aO != cq {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ai) {
		goto ay
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(cr*(1-ai&3))) != 0 {
		goto a
	}
	goto b
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	aP = ai & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(aP) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aA:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if i != 0 {
		goto aB
	}
	f = 2237
	goto c
az:
	if aP == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aA
aB:
	cs = m.G18
	if i == cs {
		goto F
	}
	ct = m.G17
	if i == ct {
		goto F
	}
	cu = m.G5
	if i != cu {
		goto aC
	}
F:
	cv = m.G18
	J = base.B2i32(i == cv)
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		o = J
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR == 0 {
		aq = i
		ar = J
		goto t
	}
	o = J
	goto d
aC:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = cw
	goto aD
at:
	cI = m.G27
	if y != cI {
		goto aE
	}
	if c == d {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G27
	if cJ != cK {
		goto e
	}
	cL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cL == 0 {
		goto a
	}
	goto b
au:
	cB = m.G10
	if aS != cB {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aF
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(G, base.F64_convert_i32_s(cC*(1-ao&3))) != 0 {
		goto b
	}
	goto a
av:
	aT = 3
	aU = K & aT
	if aU != aj&aT {
		goto a
	}
	aV = 3
	aW = int32(uint32(K) >> (uint(aV) % 32))
	if base.B2i32(aW-int32(uint32(aj)>>(uint(aV)%32)) != 0)&base.B2i32(aU != 1) != 0 {
		goto a
	}
	z = aW
	goto aw
aF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	aZ = ao & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(aZ) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aH:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if j != 0 {
		goto aI
	}
	f = 2237
	goto c
aG:
	if aZ == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cD = m.G18
	if j == cD {
		goto G
	}
	cE = m.G17
	if j == cE {
		goto G
	}
	cF = m.G5
	if j != cF {
		goto aJ
	}
G:
	cG = m.G18
	L = base.B2i32(j == cG)
aK:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		o = L
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 == 0 {
		aq = j
		ar = L
		goto t
	}
	o = L
	goto d
aJ:
	cH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	L = cH
	goto aK
aE:
	cM = m.G31
	if y != cM {
		goto aL
	}
	if c == d {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G31
	if a2 != cN {
		goto aM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != cO {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cP != cQ {
		goto a
	}
	if ap == 1 {
		goto b
	}
	a3 = 16
	cR = m.Env.Memcmp(m, c+a3, d+a3, ap)
	a = m.M
	if cR != 0 {
		goto a
	}
	goto b
aL:
	cU = m.G32
	if y != cU {
		goto e
	}
	if c == d {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G32
	if a4 != cV {
		goto aN
	}
	cW = Fn9841(m, c, d)
	a = m.M
	if cW != 0 {
		goto a
	}
	goto b
aM:
	cS = m.G32
	if a2 != cS {
		goto e
	}
	cT = Fn9840(m, c, d)
	a = m.M
	if cT != 0 {
		goto a
	}
	goto b
aN:
	cX = m.G31
	if a4 != cX {
		goto e
	}
	cY = Fn9842(m, c, d)
	a = m.M
	a7 = cY
	goto E
as:
	cZ = m.G18
	if k == cZ {
		goto H
	}
	c0 = m.G17
	if k == c0 {
		goto H
	}
	c1 = m.G5
	if k != c1 {
		goto aO
	}
H:
	c2 = m.G18
	N = base.B2i32(k == c2)
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		o = N
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		o = N
		goto d
	}
	aq = k
	ar = N
	goto t
aO:
	c3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = c3
	goto aP
I:
	bg = 0
	v = bg
	w = bf
	C = e
	x = bg
	goto C
al:
	df = m.G26
	if au != df {
		goto aQ
	}
	dg = m.G26
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	O = di
J:
	if O != 0 {
		g = O
		goto A
	}
	bf = 0
	goto I
aQ:
	dj = m.G10
	if au == dj {
		dk = m.G10
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		O = dm
		goto J
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[500])))
	dp = m.Env.PyObject_Format(m, n, do)
	a = m.M
	O = dp
	goto J
am:
	dr = m.G26
	if av != dr {
		goto aR
	}
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = du
K:
	if P != 0 {
		l = P
		goto B
	}
	bf = g
	goto I
aR:
	dv = m.G10
	if av == dv {
		dw = m.G10
		dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
		dy = m.T0[dx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dy
		goto K
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[500])))
	dB = m.Env.PyObject_Format(m, c, dA)
	a = m.M
	P = dB
	goto K
an:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dI = m.G12
	if dH == dI {
		goto aS
	}
	bv = b + 72
	u = e
	bw = -2147483647
	h = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[312])))
	if p == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = by + 1
aV:
	B = m.Env.PyObject_Vectorcall(m, u, bv, bw, p)
	a = m.M
	if h == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	az = 2238
	if B == 0 {
		f = az
		goto c
	}
	bH = 0
	Fn9667(m, B, bH, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		f = az
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ == 0 {
		bV = B
		goto ao
	}
	f = az
	goto c
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bv = b + 68
	u = ax
	bw = 2
	h = ay
	goto aT
aU:
	bK = 0
	if h == bK {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	v = 0
	w = bK
	C = u
	x = t
	goto C
}
func Fn10721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, e, ao, ap, n, aq, ar, cn, ab, ac, as, at, au, co int32
	var cp, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE, S, aF, T, cq int32
	var cr, cs, c, F, U, aG, ct, cu, cv, cw, aH, cx, aI, cy, cz, f int32
	var cA, H, cB, cC, ad, cD, cE, cF, aJ, x, aK, cG, cH, cI, cJ, cK int32
	var ae, aL, aM, aN, cL, I, aO, aP, cM, aQ, cN, cO, cP, C, aR, t int32
	var aS, aT, aU, y, af, cQ, aV, cR, cS, aW, aX, aY, cT, aZ, V, a0 int32
	var a1, a2, a3, a4, a5, cU, a6, cV, a7, cW, cX, z, cY, a8, cZ, a9 int32
	var c0, c1, o, ba, bb, c2, c3, c4, c5, bc, bd, be, bf, bg, bh, bi int32
	var c6, c7, W, bj, bk, bl, bm, c8, c9, da, db, bn, dc, bo, dd, de int32
	var g, ag, ah, u, df, bp, dg, dh, bq, ai, br, di, bs, X, bt, bu int32
	var bv, bw, bx, by, Y, bz, dj, dk, dl, dm, bA, dn, bB, do, dp, h int32
	var dq, J, dr, ds, aj, dt, du, dv, bC, A, dw, dx, dy, dz, dA, ak int32
	var bD, bE, bF, dB, K, bG, bH, dC, bI, dD, dE, dF, D, bJ, p, bK int32
	var bL, v, al, dG, bM, am, dH, dI, bN, dJ, dK, dL, dM, bO, Z, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, dN, dO, dP, i int32
	var j, k, l, b2, b3, q, r, s, b4, b5, L, N, O, P, b6, b7 int32
	var d, b8, an, b9, Q, R, ca, cb, G, cc, cd, ce, cf, cg, aa, dQ int32
	var dR, dS, ch, ci, cj, ck, cl, E int32
	var dT int64
	_, _, _, _, _, _ = cs, cv, cP, dl, dF, dS
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == B {
		E = B
		goto e
	}
	ao = 1
	if ao < l2 {
		goto W
	}
	ap = ao
X:
	n = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if n != 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		E = B
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar == 0 {
		cg = B
		goto q
	}
	E = B
e:
	m.G0 = b + 128
	return E
d:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cl = m.G1
	Fn10566(m, cl+10149, 312, cl+2275)
	a = m.M
	E = B
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa + 10209
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 124857
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+124398, b+96)
	a = m.M
	goto d
q:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = cg
	goto e
Y:
	cn = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dT
	if l3 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	if l2 == 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
Z:
	at = 1
	if l2 < at {
		goto ab
	}
	au = at
ac:
	co = m.G1
	cp = Fn10684(m, l3, l1+l2<<2, b+120, e, b+116, au, ab, co+10209, 1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp < 0 {
		goto ad
	}
	if 0 < l2 {
		c = w
		goto n
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto ae
	}
	aw = l2
	ax = av
af:
	if w == 0 {
		goto t
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto af
	}
	aA = ay
ae:
	if uint32(l2+6) < 7 {
		c = w
		goto n
	}
	aB = aA + -1
ag:
	if w == 0 {
		goto t
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto ag
	}
	c = w
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if U != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 56629
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aG+62460, b+32)
	a = m.M
	d = 314
a:
	b8 = m.G1
	Fn10566(m, b8+10149, d, b8+2275)
	a = m.M
	an = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b9 == an {
		G = an
		goto o
	}
	Q = b9
	R = an
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		G = R
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
o:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		E = G
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		E = G
		goto e
	}
	cg = G
	goto q
W:
	ap = l2
	goto X
u:
	if l2 < 1 {
		goto ai
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	c = S
	goto n
ab:
	au = l2
	goto ac
ad:
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 10209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 124857
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+124398, b)
	a = m.M
	goto d
ah:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[503])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto ak
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, U, aH)
	a = m.M
	f = cy
al:
	if f != 0 {
		goto am
	}
	d = 314
	goto a
ak:
	cz = m.Env.PyObject_GetAttr(m, U, aH)
	a = m.M
	f = cz
	goto al
am:
	cA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[504])))
	cB = m.G5
	if H != cB {
		goto an
	}
	cC = m.G5
	if f != cC {
		goto g
	}
	I = 1
h:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if I == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		goto ao
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 10383
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aQ+62460, b+80)
	a = m.M
ap:
	d = 315
	goto a
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		d = P
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = P
	goto a
j:
	if L == 0 {
		d = N
		goto a
	}
	O = L
	P = N
	goto p
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		L = r
		N = s
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		L = r
		N = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = r
	N = s
	goto j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if j == 0 {
		L = k
		N = l
		goto j
	}
	q = j
	r = k
	s = l
	goto c
aq:
	cL = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(cL != 0)
	goto h
g:
	aJ = 314
	x = m.Env.PyObject_RichCompare(m, f, H, int32(2))
	a = m.M
	if x != 0 {
		goto ar
	}
	aK = 0
	i = f
	j = aK
	k = aK
	l = aJ
	goto b
an:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = m.G10
	if ad == cD {
		goto g
	}
	cE = m.G26
	if ad != cE {
		goto as
	}
	if f != H {
		goto g
	}
	I = 1
	goto h
as:
	cF = m.G27
	if ad != cF {
		goto g
	}
	if f != H {
		goto aq
	}
	I = 1
	goto h
ar:
	cG = m.G18
	if x == cG {
		goto z
	}
	cH = m.G17
	if x == cH {
		goto z
	}
	cI = m.G5
	if x != cI {
		goto at
	}
z:
	cJ = m.G18
	ae = base.B2i32(x == cJ)
au:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aN = 0
	if aN <= ae {
		I = ae
		goto h
	}
	i = f
	j = 0
	k = aN
	l = aJ
	goto b
at:
	cK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ae = cK
	goto au
B:
	i = y
	j = t
	k = 0
	l = 315
	goto b
C:
	dN = m.G1
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+51292)
	a = m.M
	i = bY
	j = bZ
	k = b0
	l = b1
	goto b
i:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[505])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a7 == 0 {
		goto av
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	z = cW
aw:
	if z != 0 {
		goto ax
	}
	d = 317
	goto a
ao:
	C = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if C == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	t = m.Env.PyNumber_Add(m, C, n)
	a = m.M
	if t == 0 {
		aS = 0
		i = C
		j = aS
		k = aS
		l = 315
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	y = m.Env.PyDict_Copy(m, e)
	a = m.M
	if y == 0 {
		q = t
		r = 0
		s = 315
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aV == 0 {
		goto az
	}
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12755)
	a = m.M
	if cS != 0 {
		goto B
	}
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, af, t, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		V = aW
		goto E
	}
	aX = 0
	aY = 315
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		i = y
		j = t
		k = aX
		l = aY
		goto b
	}
	bY = y
	bZ = t
	b0 = aX
	b1 = aY
	goto C
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
az:
	aZ = m.Env.PyObject_Call(m, af, t, y)
	a = m.M
	if aZ == 0 {
		goto B
	}
	V = aZ
	goto E
av:
	cX = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	z = cX
	goto aw
ax:
	cY = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[506])))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a9 == 0 {
		goto aA
	}
	c0 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, z, a8)
	a = m.M
	o = c0
aB:
	if o != 0 {
		goto aC
	}
	O = z
	P = 317
	goto p
aA:
	c1 = m.Env.PyObject_GetAttr(m, z, a8)
	a = m.M
	o = c1
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c2 = m.G18
	if o == c2 {
		goto I
	}
	c3 = m.G17
	if o == c3 {
		goto I
	}
	c4 = m.G5
	if o != c4 {
		goto aD
	}
I:
	c5 = m.G18
	be = base.B2i32(o == c5)
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if be == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	W = m.Env.PyObject_VectorcallMethod(m, c7, b+120, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if W != 0 {
		goto aG
	}
	d = 318
	goto a
aD:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bc <= bd {
		be = bd
		goto aE
	}
	i = o
	j = 0
	k = bc
	l = 317
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Y != 0 {
		goto aH
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 56629
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bz+62460, b+48)
	a = m.M
	d = 322
	goto a
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[508])))
	da = m.Env.PyObject_HasAttrWithError(m, c, c9)
	a = m.M
	switch da + 1 {
	case 0:
		d = 319
		goto a
	case 1:
		goto f
	default:
	}
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[508])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto aI
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = dd
aJ:
	if g != 0 {
		goto aK
	}
	d = 320
	goto a
aI:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = de
	goto aJ
aK:
	ag = 0
	ah = 320
	u = m.Env.PyDict_Copy(m, e)
	a = m.M
	if u == 0 {
		i = g
		j = ag
		k = 0
		l = ah
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(df)+64))
	if bp == 0 {
		goto aL
	}
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+12755)
	a = m.M
	if dh != 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, g, n, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		X = bq
		goto M
	}
	ai = 0
	br = 320
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == ai {
		bY = g
		bZ = ai
		b0 = u
		b1 = br
		goto C
	}
	i = g
	j = ai
	k = u
	l = br
	goto b
M:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
aL:
	bs = m.Env.PyObject_Call(m, g, n, u)
	a = m.M
	if bs == 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	X = bs
	goto M
aH:
	dm = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[503])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bB == 0 {
		goto aM
	}
	do = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, Y, bA)
	a = m.M
	h = do
aN:
	if h != 0 {
		goto aO
	}
	d = 322
	goto a
aM:
	dp = m.Env.PyObject_GetAttr(m, Y, bA)
	a = m.M
	h = dp
	goto aN
aO:
	dq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[509])))
	dr = m.G5
	if J != dr {
		goto aP
	}
	ds = m.G5
	if h != ds {
		goto k
	}
	K = 1
l:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if K == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dC != 0 {
		goto aQ
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI + 10383
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+62460, b+64)
	a = m.M
	d = 323
	goto a
aR:
	dB = m.Env.PyUnicode_Equal(m, h, J)
	a = m.M
	K = base.B2i32(dB != 0)
	goto l
k:
	bC = 322
	A = m.Env.PyObject_RichCompare(m, h, J, int32(2))
	a = m.M
	if A != 0 {
		goto aS
	}
	q = h
	r = 0
	s = bC
	goto c
aP:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G10
	if aj == dt {
		goto k
	}
	du = m.G26
	if aj != du {
		goto aT
	}
	if h != J {
		goto k
	}
	K = 1
	goto l
aT:
	dv = m.G27
	if aj != dv {
		goto k
	}
	if h != J {
		goto aR
	}
	K = 1
	goto l
aS:
	dw = m.G18
	if A == dw {
		goto Q
	}
	dx = m.G17
	if A == dx {
		goto Q
	}
	dy = m.G5
	if A != dy {
		goto aU
	}
Q:
	dz = m.G18
	ak = base.B2i32(A == dz)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	bF = 0
	if ak < bF {
		q = h
		r = bF
		s = bC
		goto c
	}
	K = ak
	goto l
aU:
	dA = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	ak = dA
	goto aV
m:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Q = c
		R = bV
		goto v
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Q = c
	R = bX
	goto v
aQ:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		d = 323
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	p = m.Env.PyNumber_Add(m, D, n)
	a = m.M
	if p == 0 {
		q = D
		r = 0
		s = 323
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	v = m.Env.PyDict_Copy(m, e)
	a = m.M
	if v == 0 {
		O = p
		P = 323
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if bM == 0 {
		goto aX
	}
	am = 323
	dH = m.G1
	dI = m.Env.Py_EnterRecursiveCall(m, dH+12755)
	a = m.M
	if dI != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, al, p, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		Z = bN
		goto T
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	dK = m.G1
	dL = m.G20
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+51292)
	a = m.M
	q = v
	r = p
	s = am
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto m
aX:
	bO = m.Env.PyObject_Call(m, al, p, v)
	a = m.M
	if bO != 0 {
		Z = bO
		goto T
	}
	q = v
	r = p
	s = 323
	goto c
}
