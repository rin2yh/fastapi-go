//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p92"
	"unsafe"
)

func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	ei = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 42832
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 27635
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aj+124861, b+48)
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
	Fn249(m, cR+42825, 375, cR+3523)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 42832
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 27635
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, au+124861, b+80)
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
	F = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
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
	Fn249(m, cC+42825, i, cC+3523)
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
	c0 = Fn346(m, l3, aX, b+112, b+104, l2, ai, cZ+42832)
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
	cV = Fn346(m, l3, aX, b+112, b+104, l2, ai, cU+42832)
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
	ea = Fn256(m)
	a = m.M
	if ea != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	eb = m.G1
	ec = m.G9
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+53039, b+32)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[3])))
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
	N = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[4])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[5])))
	r = Fn252(m, d3)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	b8 = Fn253(m, O, b6, b7)
	a = m.M
	Fn233(m, aS)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[7])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[8])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[9])))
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
	L = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[10])))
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
	aU = dy + 27635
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
	du = m.Env.PyErr_Format(m, dt, dr+124945, b)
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
	bw = 27635
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv + bw
	dv = m.G9
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bv+53039, b+16)
	a = m.M
aV:
	P = bu
	Q = c
	R = e
	S = 0
	T = 381
	goto t
aW:
	bw = 125320
	goto aX
aQ:
	dA = m.G1
	D = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D == 0 {
		aq = 0
		aU = dA + 125320
		aV = 1
		goto s
	}
	dB = m.G1
	K = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if K == 0 {
		aq = D
		aU = dB + 27635
		aV = 2
		goto s
	}
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dD = Fn257(m, dC, 3)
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
	ap = Fn379(m, E, aT, 0)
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
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, cG, b, aJ, ar, as, aK, at, aL, au, aM, cH, cI, aN, cJ, aO int32
	var cK, aP, X, cL, av, cM, Y, aQ, aw, ax, aR, ay, aS, cN, aT, cO int32
	var aU, C, cP, aV, aW, cQ, cR, cS, D, z, w, E, e, Z, aa, g int32
	var f, A, t, aX, aY, cT, cU, c, aZ, a0, a1, a2, a3, cV, cW, cX int32
	var cY, a4, a5, a6, a7, a8, a9, ba, cZ, c0, d, bb, bc, bd, be, az int32
	var ab, B, aA, h, bf, bg, bh, c1, bi, c2, c3, c4, c5, F, aB, bj int32
	var bk, c6, bl, c7, c8, c9, da, db, bm, dc, bn, dd, G, de, bo, ac int32
	var bp, bq, br, aC, df, aD, H, bs, I, bt, bu, dg, dh, bv, bw, bx int32
	var di, dj, dk, dl, by, dm, dn, do, dp, dq, bz, bA, bB, bC, bD, bE int32
	var s, bF, bG, bH, dr, ds, dt, du, dv, dw, dx, p, bI, bJ, bK, bL int32
	var bM, dy, dz, bN, bO, bP, ad, dA, bQ, q, aE, ae, u, r, dB, dC int32
	var bR, dD, aF, bS, aG, bT, bU, aH, aI, bV, bW, dE, dF, dG, bX, bY int32
	var af, x, bZ, b0, b1, b2, dH, dI, J, dJ, dK, ag, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ah, ai, cb, cc, y, K, v, L, N, O, P, cd int32
	var ce, cf, cg, i, j, k, l, n, o, ch, Q, R, S, T, U, V int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aj, cs, ct, ak, cu, cv int32
	var al, cw, cx, cy, am, dL, dM, dN, an, cz, cA, ao, cB, cC, ap, cD int32
	var cE, cF, W int32
	var dO, dP int64
	_, _, _, _, _ = cP, cS, dq, dv, dN
	aq = 0
	cG = m.G0
	b = cG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aJ = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	if l3 == aq {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto h
	}
	if ar == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 45454
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aV = C + 6745
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto ag
	}
	aW = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+124861, b)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	cF = m.G1
	Fn435(m, cF+45434, 258, cF+2336)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 45454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am + 27635
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, am+124861, b+64)
	a = m.M
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = 0
	e = E
	Z = E
	aa = E
	g = E
	f = E
k:
	A = aa
	t = Z
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	c = m.Env.PyObject_VectorcallMethod(m, cU, b+112, int32(-2147483647), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if c != 0 {
		goto ak
	}
	i = t
	j = A
	k = g
	l = e
	n = f
	o = 266
a:
	ch = m.G1
	Fn435(m, ch+45434, o, ch+2336)
	a = m.M
	Q = 0
	R = i
	S = j
	T = k
	U = l
	V = n
al:
	if R == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if V == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		W = Q
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		W = Q
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		W = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = Q
	goto e
B:
	switch l2 + -2 {
	case 0:
		aw = aq
		goto H
	case 1:
		goto am
	default:
		goto ad
	}
C:
	cH = m.G1
	cI = Fn540(m, l3, l1+l2<<2, b+112, b+96, l2, ar, cH+45454)
	a = m.M
	if cI < 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		X = aN
		goto an
	}
	cJ = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aO {
		goto ao
	}
	cK = m.G18
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO + 1
ao:
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	X = aP
an:
	if 1 < uint32(l2) {
		D = X
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cy = l2
		goto F
	}
	av = l2 + 1
	if av == 2 {
		D = X
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+av<<2)))
	if cM == 0 {
		cy = av
		goto F
	}
	D = X
	goto b
D:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto C
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto D
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	goto E
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	if aw != 0 {
		D = aw
		goto b
	}
	cN = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aT {
		goto au
	}
	cO = m.G18
	*(*int32)(unsafe.Add(a, uint32(cO))) = aT + 1
au:
	aU = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	D = aU
	goto b
am:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aw = Y
	goto H
ae:
	aV = C + 7219
	goto af
ag:
	aW = 2
	goto ah
c:
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto I
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if v == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	i = K
	j = c
	k = L
	l = N
	n = O
	o = P
	goto a
J:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = ai
	goto a
K:
	ah = s
	ai = 274
	goto J
aw:
	y = b9
	K = d
	v = 0
	L = ca
	N = s
	O = p
	P = 275
	goto c
ax:
	bE = 0
	s = Fn556(m, d, bE, bE)
	a = m.M
	if s != 0 {
		goto ay
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 274
	goto a
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
az:
	if A == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cV = m.G18
	if c == cV {
		goto L
	}
	cW = m.G17
	if c == cW {
		goto L
	}
	cX = m.G5
	if c != cX {
		goto aA
	}
L:
	cY = m.G18
	a6 = base.B2i32(c == cY)
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto M
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if a6 == 0 {
		goto aC
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aD:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, c0, b+112, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d != 0 {
		goto aE
	}
	i = t
	j = c
	k = g
	l = e
	n = f
	o = 267
	goto a
aA:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto aB
	}
	y = c
	K = t
	v = a4
	L = g
	N = e
	O = f
	P = 266
	goto c
O:
	if bD == 0 {
		A = c
		t = d
		goto ai
	}
	goto ax
aC:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		bC = bz
		goto aF
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	bC = bB
aF:
	Q = bC
	R = t
	S = c
	T = g
	U = e
	V = f
	goto al
aE:
	if t == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.Env.PyObject_Size(m, d)
	a = m.M
	if az == -1 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = 268
		goto a
	}
	if az < 1 {
		goto v
	}
	ab = 0
aG:
	B = Fn556(m, d, ab, 1)
	a = m.M
	if B != 0 {
		goto aH
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 269
	goto a
P:
	dm = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = m.G1
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+47906, b+48)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 270
	goto a
v:
	di = m.G18
	if d == di {
		goto Q
	}
	dj = m.G17
	if d == dj {
		goto Q
	}
	dk = m.G5
	if d != dk {
		goto aI
	}
Q:
	dl = m.G18
	bD = base.B2i32(d == dl)
	goto O
aH:
	aA = 0
	h = Fn556(m, B, aA, aA)
	a = m.M
	if h == 0 {
		y = B
		K = d
		v = aA
		L = g
		N = e
		O = f
		P = 269
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto R
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bh = 1
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[15])))
	if h == bi {
		ac = bh
		goto w
	}
	c2 = m.G5
	if h == c2 {
		goto S
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G27
	if c3 != c4 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = F & 32
	bj = int32(uint32(F)>>2) & 7
	if bj == 1 {
		goto aK
	}
	if bj != 2 {
		goto aL
	}
	if aB == 0 {
		goto aM
	}
	if F&64 != 0 {
		goto aN
	}
	bk = 28
aO:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h+bk))))
	G = c6
f:
	if G == 35 {
		ac = bh
		goto w
	}
S:
	ac = 0
w:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if ac == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if aC == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if df == 0 {
		goto P
	}
	aD = 270
	H = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	if H == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	bs = m.G5
	I = m.Env.PySlice_New(m, H, bs, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if I == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, d, I, 0)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if 0 <= dh {
		goto v
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = aD
	goto a
aJ:
	de = m.Env.PyObject_RichCompare(m, h, bi, int32(2))
	a = m.M
	bo = Fn538(m, de)
	a = m.M
	if 0 <= bo {
		ac = bo
		goto w
	}
	ah = h
	ai = 269
	goto J
aL:
	if aB == 0 {
		goto aQ
	}
	if F&64 != 0 {
		goto aR
	}
	bm = 28
aS:
	bn = h + bm
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	G = dd
	goto f
aM:
	da = *(*int32)(unsafe.Add(a, uint32(h)+28))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	G = db
	goto f
aK:
	if aB == 0 {
		goto aU
	}
	if F&64 != 0 {
		goto aV
	}
	bl = 28
aW:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	G = c7
	goto f
aN:
	bk = 20
	goto aO
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	G = c9
	goto f
aV:
	bl = 20
	goto aW
aQ:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bn = dc
	goto aT
aR:
	bm = 20
	goto aS
aP:
	bx = ab + 1
	if az != bx {
		ab = bx
		goto aG
	}
	goto v
aI:
	by = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= by {
		bD = by
		goto O
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 272
	goto a
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if bG == 0 {
		goto aX
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH != 0 {
		goto aY
	}
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = m.G1
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+65850, b+32)
	a = m.M
	goto K
aY:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	p = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, dx)
	a = m.M
	if p == 0 {
		goto K
	}
	if e == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = m.G14
	if bM == dy {
		goto aZ
	}
	dz = m.G13
	if bM != dz {
		goto a0
	}
aZ:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		q = p
		aE = bN
		ae = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
	bP = 0
	q = p
	aE = bP
	ae = bP
W:
	u = aE
	r = g
z:
	if ae != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = m.G14
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dB != dC {
		goto a2
	}
	if bR <= u {
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dD+u<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bS < 1073741824 {
		bU = bS
		aH = aF
		goto X
	}
	aI = aF
Y:
	af = u + 1
	x = aI
a3:
	if r == 0 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b1 + 1
a4:
	b2 = 276
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[17])))
	J = m.Env.PyNumber_Add(m, dI, x)
	a = m.M
	if J != 0 {
		goto a5
	}
	y = q
	K = d
	v = w
	L = x
	N = s
	O = p
	P = b2
	goto c
Z:
	goto aw
a0:
	ad = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if ad == 0 {
		i = d
		j = c
		k = g
		l = s
		n = p
		o = 275
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bQ == 0 {
		b9 = ad
		ca = g
		goto Z
	}
	q = ad
	aE = -1
	ae = bQ
	goto W
g:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = s
	Z = d
	aa = c
	g = r
	f = p
	goto k
a1:
	bV = m.T0[ae].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV != 0 {
		af = u
		x = bV
		goto a3
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto g
	}
	dE = m.G25
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn473(m, bW, dF)
	a = m.M
	if dG == 0 {
		b9 = q
		ca = r
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
	aI = aH
	goto Y
a2:
	if bR <= u {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+16+u<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		aI = aG
		goto Y
	}
	bU = bT
	aH = aG
	goto X
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	ag = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483644), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if ag == 0 {
		y = q
		K = d
		v = 0
		L = x
		N = s
		O = p
		P = b2
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		u = af
		r = x
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8
	if b8 != 0 {
		u = af
		r = x
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = af
	r = x
	goto z
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	br = y + 6745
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
	dd = m.Env.PyErr_Format(m, dc, y+124861, b)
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
	Fn1387(m, cG+42888, 433, cG+4222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27635
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, S+124861, b+32)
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
	Fn1387(m, cl+42888, c, cl+4222)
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
	by = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[22])))
	if bw == 0 {
		goto ac
	}
	dn = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[23])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[23])))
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
	cN = Fn1434(m, aO, b+64, af, b+124, cM+43091)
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
	cQ = Fn1435(m, l3, b+64, b+96, l2, D, cP+43091, 1)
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
	br = y + 7219
	goto V
W:
	bs = 2
	goto X
E:
	bu = Fn1389(m, ax)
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
	k = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[25])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[26])))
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
	bB = Fn1389(m, aA)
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
	bE = Fn1389(m, aB)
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
	l = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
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
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dw = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 43528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125320
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Z+124861, b)
	a = m.M
a:
	ct = m.G1
	Fn4121(m, ct+43510, 1545, ct+3506)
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
	Fn4121(m, cj+43510, V, cj+3506)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[28])))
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
	cx = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, am, cw+43528)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 43528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125320
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, X+124861, b+32)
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
	i = Fn4131(m, x, -1, 1)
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
	dr = m.Env.Py_EnterRecursiveCall(m, dq+12782)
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
	m.Env.PyErr_SetString(m, dv, dt+51519)
	a = m.M
H:
	K = 0
	goto n
d:
	bB = m.G1
	Fn4121(m, bB+43510, S, bB+3506)
	a = m.M
	Fn4122(m, ac, b+68, b+72, b+76)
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
	Fn4160(m, dp, l, H, I)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[29])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[30])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[31])))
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
	c = Fn4130(m, P, aW, aX)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[32])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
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
	c8 = Fn4378(m, r, -1, j)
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
	df = m.Env.Py_EnterRecursiveCall(m, de+12782)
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
	m.Env.PyErr_SetString(m, dj, dh+51519)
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
func Fn6144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	em = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 79778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 125320
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, af+124861, b)
	a = m.M
b:
	aW = m.G1
	Fn5700(m, aW+79742, 2793, aW+3818)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[37])))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38])))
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
	d = Fn5687(m, Q, a5, a6)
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[39])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = m.G17
	ai = Fn5912(m, b+80, 3, d6+12, bO<<25>>31+int32(uint32(bO)>>2)&7)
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
	Fn5700(m, cA+79742, i, cA+3818)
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
	Fn5700(m, aV+79742, 2795, aV+3818)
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[35])))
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
	cN = Fn5903(m, l3, l1+l2<<2, b+80, b+64, l2, am, cM+79778)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 125320
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, ad+124861, b+32)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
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
	a0 = Fn5703(m, ao)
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[43])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[43])))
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
	bs = Fn6099(m, p, j)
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
	bu = Fn6099(m, p, n)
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
	bH = Fn5703(m, ay)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[44])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ee = m.G17
	B = Fn5912(m, b+80, 3, ed+107, bV<<25>>31+int32(uint32(bV)>>2)&7)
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
	aA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bM {
		r = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bM + 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[47])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[48])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	v = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[50])))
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
	Fn5735(m, S, aD, aD, aD)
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
func Fn7892(m *base.Module) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	T = Fn7922(m, b+140, b+144, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = T
	if T == 0 {
		goto a
	}
	x = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	U = Fn7922(m, b+136, b+144, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))) = U
	if U == 0 {
		goto a
	}
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	V = Fn7922(m, b+132, b+144, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = V
	if V == 0 {
		goto a
	}
	z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	W = Fn7922(m, b+128, b+144, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66]))) = W
	if W == 0 {
		goto a
	}
	A = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	X = Fn7922(m, b+124, b+144, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69]))) = X
	if X == 0 {
		goto a
	}
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	Y = Fn7922(m, b+120, b+144, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	Z = Fn7922(m, b+116, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74]))) = Z
	if Z == 0 {
		goto a
	}
	D = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	aa = Fn7922(m, b+112, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	ab = Fn7922(m, b+108, b+144, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	ac = Fn7922(m, b+104, b+144, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	ad = Fn7922(m, b+100, b+144, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	ae = Fn7922(m, b+96, b+144, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	af = Fn7922(m, b+92, b+144, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	ag = Fn7922(m, b+88, b+144, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	ai = Fn7922(m, b+84, b+144, b6, ah, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	aj = Fn7922(m, b+80, b+144, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	al = Fn7922(m, b+76, b+144, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	am = Fn7922(m, b+72, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	an = Fn7922(m, b+68, b+144, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139]))) = an
	if an == 0 {
		goto a
	}
	G = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[141])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	ao = Fn7922(m, b+64, b+144, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143]))) = ao
	if ao == 0 {
		goto a
	}
	p = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	ap = Fn7922(m, b+60, b+144, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148]))) = ap
	if ap == 0 {
		goto a
	}
	q = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	aq = Fn7922(m, b+56, b+144, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	ar = Fn7922(m, b+52, b+144, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	as = Fn7922(m, b+48, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	at = Fn7922(m, b+44, b+144, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	au = Fn7922(m, b+40, b+144, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	av = Fn7922(m, b+36, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	aw = Fn7922(m, b+32, b+144, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	ax = Fn7922(m, b+28, b+144, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	ay = Fn7922(m, b+24, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	az = Fn7922(m, b+20, b+144, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	aA = Fn7922(m, b+16, b+144, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203]))) = aA
	if aA == 0 {
		goto a
	}
	K = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[205])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206])))
	aB = Fn7922(m, b+12, b+144, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207]))) = aB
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
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	dr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86054
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	cI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Z
	}
	aL = v + 6745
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
	cL = m.Env.PyErr_Format(m, cK, v+124861, b)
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
	Fn7921(m, cv+86008, 340, cv+2740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 86054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Q+124861, b+32)
	a = m.M
	goto f
b:
	aN = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[211])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[212])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[211])))
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[188])))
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
	c = Fn7914(m, y, aZ, a0)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[211])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[188])))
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
	h = Fn7914(m, A, bd, be)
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
	Fn7921(m, ce+86008, 352, ce+2740)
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
	cA = Fn8050(m, l3, l1+l2<<2, b+80, b+64, l2, W, cz+86054)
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
	aL = v + 7219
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
	aQ = Fn7926(m, ah)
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
	aU = Fn7926(m, ai)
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
	a8 = Fn7926(m, al)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[211])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188])))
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
	n = Fn7914(m, C, br, bs)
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
	bm = Fn7926(m, ap)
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
	df = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[211])))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[192])))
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
	F = Fn7914(m, E, bG, bF)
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
	bR = Fn7914(m, G, bP, bQ)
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
	bA = Fn7926(m, as)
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
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 85656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 125320
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+124861, b+16)
	a = m.M
c:
	cl = m.G1
	Fn7921(m, cl+85605, 382, cl+2740)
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
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[215])))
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
	di = Fn8064(m, y, u)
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
	Fn7921(m, V+85605, j, V+2740)
	a = m.M
	Fn8061(m, Q, b+92, b+88, b+84)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[211])))
	av = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[216])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[217])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bR == 0 {
		goto af
	}
	aw = 402
	dx = m.G1
	dy = m.Env.Py_EnterRecursiveCall(m, dx+12782)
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
	Fn7921(m, ci+85605, C, ci+2740)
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
	cp = Fn8050(m, l3, l1+l2<<2, b+72, b+68, l2, ad, co+85656)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 85656
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 125320
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, N+124861, b+48)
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
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[211])))
	ak = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[218])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[219])))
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
	cL = m.Env.PyErr_Format(m, cK, cI+65850, b)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[220])))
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
	dG = Fn8099(m, o)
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
	dJ = Fn8099(m, c)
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
	al = Fn7926(m, ak)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = Fn7914(m, F, bj, bi)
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[216])))
	A = Fn7908(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aq = 409
	if A == 0 {
		f = 0
		g = aq
		goto b
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[222])))
	G = Fn7960(m, A, df)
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
	Fn7959(m, G, H, H, H)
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
	bP = Fn7926(m, av)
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
	Fn7959(m, J, B, B, B)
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
	m.Env.PyErr_SetString(m, dC, dA+51519)
	a = m.M
	d = h
	e = aw
	goto a
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 56535
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto ac
	}
	aO = E + 7219
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto ae
	}
	aP = E + 27635
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, E+124861, b)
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
	Fn8136(m, cJ+56519, 1231, cJ+3286)
	a = m.M
	ad = 0
d:
	m.G0 = b + 48
	return ad
x:
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[223])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[224])))
	if aU < 1 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if cQ != 12 {
		goto y
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[224]))) = aW
	P = *(*int32)(unsafe.Add(a, uint32(aV+1026756+aW<<2)+908))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	ag = 1266
	cX = m.G9
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Q = Fn8134(m, cY, b+36, -2147483647, y)
	a = m.M
	if Q == y {
		e = y
		f = c
		g = ag
		goto a
	}
	Fn8196(m, Q)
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
	Fn8136(m, cy+56519, g, cy+3286)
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
	cL = Fn8187(m, l3, l1+l2<<2, b+32, h, b+28, aL, am, 1)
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
	aO = E + 6745
	goto ad
ae:
	aP = E + 125320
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
	dL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[229])))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[230])))
	dN = m.Env.PyDict_SetItem(m, l, dL, dM)
	a = m.M
	if dN < 0 {
		goto n
	}
	cv = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[231])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[230])))
	dQ = m.Env.PyDict_SetItem(m, l, dO, dP)
	a = m.M
	if dQ < 0 {
		goto n
	}
	aa = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[233])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[225])))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[234])))
	r = Fn8135(m, aa+887816, dR, c, dS, dT, dU)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[235])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[225])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[236])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[237])))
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
	bc = Fn8138(m, av)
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
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[225])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[238])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[241])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[225])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[226])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[225])))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[227])))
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
	bR = Fn8134(m, W, bO, bP, bQ)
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
	bk = Fn8138(m, aw)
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
	bF = Fn8138(m, aA)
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
	bJ = Fn8138(m, aB)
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
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[225])))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[226])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[225])))
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[227])))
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
	cl = Fn8134(m, Z, ci, cj, ck)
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
	b9 = Fn8138(m, aF)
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
	cd = Fn8138(m, aG)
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
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c9, b, da, ax, ay, a3, az, db, dc, A, ae, dd, de, df, af int32
	var a4, k, a5, dg, aA, dh, I, a6, di, ag, dj, dk, dl, a7, a8, a9 int32
	var ba, dm, dn, do, aB, dp, aC, J, bb, bc, bd, aD, be, dq, aE, dr int32
	var K, bf, bg, ds, dt, du, bh, l, dv, bi, dw, bj, dx, dy, h, aF int32
	var bk, bl, bm, dz, aG, dA, L, bn, bo, dB, dC, dD, bp, D, dE, dF int32
	var aH, aI, bq, br, bs, bt, N, E, bu, bv, bw, i, bx, by, bz, bA int32
	var bB, bC, bD, dG, aJ, dH, O, bE, bF, dI, dJ, dK, bG, n, dL, bH int32
	var dM, bI, dN, dO, e, bJ, aK, bK, bL, bM, dP, dQ, bN, bO, bP, ah int32
	var dR, bQ, dS, aL, ai, aj, ak, bR, c, al, P, o, p, dT, dU, bS int32
	var dV, aM, bT, aN, bU, bV, aO, aP, bW, bX, dW, dX, dY, bY, bZ, b0 int32
	var j, am, b1, b2, dZ, d0, d1, b3, d2, d3, B, b4, d4, b5, b6, b7 int32
	var b8, b9, d5, aQ, d6, Q, ca, cb, d7, d8, d9, cc, q, ea, eb, aR int32
	var aS, cd, ce, cf, cg, ch, F, R, ci, cj, ck, cl, cm, cn, co, cp int32
	var f, ec, r, cq, G, aT, d, cr, cs, ed, ee, ct, ef, eg, eh, ei int32
	var cu, cv, ej, ek, el, cw, em, en, g, cx, aU, cy, cz, eo, ep, H int32
	var cA, aV, cB, cC, cD, eq, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, u, v, w, x, s, y, cQ, cR, an, ao, ap, aq, ar, cS int32
	var cT, S, T, U, V, W, X, Y, Z, cU, cV, aa, ab, as, cW, cX int32
	var cY, aW, er, cZ, aX, c0, c1, aY, c2, aZ, a0, a1, at, au, av, c3 int32
	var c4, C, c5, z, t, aw, c6, c7, c8, ac, ad int32
	var es int64
	_, _, _ = df, dl, ei
	a2 = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	da = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	if l3 == a2 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + 1176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 125320
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ag+124861, b+16)
	a = m.M
c:
	c8 = m.G1
	Fn8325(m, c8+1150, 993, c8+2515)
	a = m.M
	ac = 0
	ad = b
e:
	m.G0 = ad + 80
	return ac
d:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aw == 0 {
		ac = z
		ad = t
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c6 {
		ac = z
		ad = t
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7
	if c7 != 0 {
		ac = z
		ad = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = z
	ad = t
	goto e
a:
	c5 = m.G1
	Fn8325(m, c5+1150, C, c5+2515)
	a = m.M
	z = 0
	t = b
	goto d
v:
	C = 998
	goto a
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		z = at
		t = av
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		z = at
		t = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = at
	t = av
	goto d
x:
	if a0 == 0 {
		z = aZ
		t = a1
		goto d
	}
	at = aZ
	au = a0
	av = a1
	goto w
y:
	if 1073741823 < aX {
		goto z
	}
	c2 = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	aZ = cZ
	a0 = c0
	a1 = c1
	goto x
A:
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	cZ = 0
	aX = er
	c0 = cX
	c1 = cY
	aY = aW
	goto y
f:
	cW = m.G1
	Fn8325(m, cW+1150, as, cW+2515)
	a = m.M
	if ab == 0 {
		goto ai
	}
	cX = aa
	cY = b
	aW = ab
	goto A
i:
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aa = X
	ab = Y
	as = Z
	goto f
g:
	if S == 0 {
		aa = T
		ab = U
		as = V
		goto f
	}
	W = S
	X = T
	Y = U
	Z = V
	goto i
B:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = an
	T = ao
	U = aq
	V = ar
	goto g
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if w == 0 {
		S = u
		T = v
		U = x
		V = y
		goto g
	}
	an = u
	ao = v
	ap = w
	aq = x
	ar = y
	goto B
D:
	u = cL
	v = cM
	w = 0
	x = cN
	s = cO
	y = cP
	goto b
E:
	ec = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[243])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
aj:
	G = cp
	aT = 16
ak:
	d = *(*int32)(unsafe.Add(a, uint32(r+aT)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
al:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G27
	if cs == ed {
		goto F
	}
	ee = m.G5
	if d == ee {
		goto F
	}
	ct = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 28075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ct+27530, b)
	a = m.M
	u = 0
	v = G
	w = d
	x = f
	s = r
	y = 1006
	goto b
j:
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[244])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[245])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if Q == 0 {
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		q = Q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca + 1
	q = Q
G:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G12
	if ea == eb {
		goto an
	}
	ch = b + 76
	F = 0
	R = q
	ci = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cj = 0
	ck = Fn8310(m, R, ch, ci, cj)
	a = m.M
	if F == cj {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if ck != 0 {
		cp = 0
		f = ck
		goto E
	}
	C = 1004
	goto a
l:
	be = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[244])))
	aE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[246])))
	dr = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aE, dr)
	a = m.M
	if K == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		l = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	l = K
I:
	dv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[247])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bj == 0 {
		goto aq
	}
	dx = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dx
ar:
	if h != 0 {
		goto as
	}
	aF = 0
	an = aF
	ao = aF
	ap = l
	aq = aF
	ar = 1000
	goto B
J:
	bb = k + 4
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 1073741823 < aC {
		goto K
	}
	bd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if bc == J {
		aD = bb
		goto l
	}
	goto j
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto au
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, ba, dn)
	a = m.M
	if do == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aB = Fn8328(m, aA)
	a = m.M
	if aB == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dp
	J = aB
	goto J
av:
	a9 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	aC = a9
	J = I
	goto J
aw:
	if A == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
m:
	a5 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[244])))
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[246])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if I == 0 {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 < 1073741824 {
		goto av
	}
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if di != I {
		goto j
	}
	aD = k + 4
	goto l
t:
	if l2 != 1 {
		goto ah
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	k = af
	goto m
u:
	az = 0
	db = m.G1
	dc = Fn8451(m, l3, l1+l2<<2, b+72, az, b+68, l2, ax, db+1176, az)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc < az {
		goto aw
	}
	if l2 != 0 {
		k = A
		goto m
	}
	if A != 0 {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 1176
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 125320
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ae+124861, b+48)
	a = m.M
	goto c
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto u
K:
	if bc != J {
		goto j
	}
	aD = bb
	goto l
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bg, dt)
	a = m.M
	if du != 0 {
		goto az
	}
	C = 1000
	goto a
L:
	bh = Fn8328(m, aE)
	a = m.M
	if bh != 0 {
		l = bh
		goto I
	}
	C = 1000
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	dy = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dy
	goto ar
as:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bm = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[244])))
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[246])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if L == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		D = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bn + 1
	D = L
N:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G12
	if dE == dF {
		goto aB
	}
	N = h
	E = 0
	bu = b + 76
	bv = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bw = 0
	i = Fn8310(m, N, bu, bv, bw)
	a = m.M
	if E == bw {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if i != 0 {
		goto aD
	}
	C = 1000
	goto a
Q:
	b8 = 0
	W = h
	X = b8
	Y = b8
	Z = 1000
	goto i
aA:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	dB = m.G22
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bo, dC)
	a = m.M
	if dD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bp = Fn8328(m, aG)
	a = m.M
	if bp == 0 {
		goto Q
	}
	D = bp
	goto N
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	N = aH
	E = aI
	bu = b + 72
	bv = 2
	goto aC
aD:
	bD = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[244])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[246])))
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aJ, dH)
	a = m.M
	if O == 0 {
		goto aH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		n = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bE + 1
	n = O
S:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[248])))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bI == 0 {
		goto aI
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, n, bH)
	a = m.M
	e = dN
aJ:
	bJ = 1001
	if e != 0 {
		goto aK
	}
	aK = 0
	u = aK
	v = aK
	w = aK
	x = i
	s = n
	y = bJ
	goto b
T:
	b7 = m.G1
	Fn8325(m, b7+1150, 1001, b7+2515)
	a = m.M
	cX = 0
	cY = b
	aW = i
	goto A
aH:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aL
	}
	dI = m.G22
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bF, dJ)
	a = m.M
	if dK == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bG = Fn8328(m, aJ)
	a = m.M
	if bG == 0 {
		goto T
	}
	n = bG
	goto S
aI:
	dO = m.Env.PyObject_GetAttr(m, n, bH)
	a = m.M
	e = dO
	goto aJ
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = m.G14
	if bM == dP {
		goto aM
	}
	dQ = m.G13
	if bM != dQ {
		goto aN
	}
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN <= 1073741823 {
		goto aO
	}
	c = e
	al = 0
	P = 0
o:
	o = 0
	p = al
p:
	if P != 0 {
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G14
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dT != dU {
		goto aQ
	}
	if bS <= p {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dV+p<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bT < 1073741824 {
		bV = bT
		aO = aM
		goto V
	}
	aP = aM
W:
	j = aP
	am = p + 1
aR:
	if o == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+87)))
	if d0&16 == 0 {
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b3 == 0 {
		goto X
	}
	d2 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, j)
	a = m.M
	B = d2
aS:
	b4 = 0
	if B != 0 {
		goto aT
	}
	u = 0
	v = j
	w = b4
	x = i
	s = c
	y = 1002
	goto b
Y:
	if 1073741823 < aL {
		c = ai
		al = aj
		P = ak
		goto o
	}
	bR = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		c = ai
		al = aj
		P = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ai
	al = aj
	P = ak
	goto o
aN:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto aU
	}
	W = e
	X = 0
	Y = i
	Z = 1001
	goto i
aO:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 0
	aL = bO
	ai = e
	aj = bP
	ak = bP
	goto Y
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	if bQ == 0 {
		cL = e
		cM = 0
		cN = i
		cO = ah
		cP = 1001
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = dS
	ai = ah
	aj = -1
	ak = bQ
	goto Y
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cp = o
	f = i
	goto E
aP:
	bW = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bW != 0 {
		j = bW
		am = p
		goto aR
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	dW = m.G25
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = Fn8348(m, bX, dX)
	a = m.M
	if dY != 0 {
		goto aV
	}
	bY = 0
	u = bY
	v = o
	w = bY
	x = i
	s = c
	y = bJ
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
	aP = aO
	goto W
aQ:
	if bS <= p {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16+p<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		aP = aN
		goto W
	}
	bV = bU
	aO = aN
	goto V
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
X:
	d3 = m.Env.PyObject_GetAttr(m, k, j)
	a = m.M
	B = d3
	goto aS
aT:
	d4 = m.Env.PyObject_SetAttr(m, i, j, B)
	a = m.M
	if d4 == -1 {
		u = B
		v = j
		w = b4
		x = i
		s = c
		y = 1002
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		o = j
		p = am
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		o = j
		p = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = j
	p = am
	goto p
am:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aa
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cb, d8)
	a = m.M
	if d9 != 0 {
		goto aW
	}
	C = 1004
	goto a
aa:
	cc = Fn8328(m, aQ)
	a = m.M
	if cc != 0 {
		q = cc
		goto G
	}
	C = 1004
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
an:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cd + 1
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto ab
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	ch = b + 72
	F = aS
	R = aR
	ci = 2
	goto ao
ac:
	cL = aU
	cM = d
	cN = f
	cO = r
	cP = cx
	goto D
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ <= 1073741823 {
		goto a0
	}
	at = f
	au = d
	av = b
	goto w
F:
	if G == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+87)))
	if ek&16 == 0 {
		goto ae
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto ae
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	g = em
a1:
	cx = 1008
	aU = 0
	if g == aU {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cy + 1
a2:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, ep, b+72, int32(-2147483647), cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto s
	}
	aV = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		cC = aV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB
a3:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if H == 0 {
		goto ac
	}
	eq = m.Env.PyObject_SetAttr(m, f, d, H)
	a = m.M
	if eq != -1 {
		goto a4
	}
	u = aU
	v = d
	w = H
	x = f
	s = r
	y = cx
	goto b
ae:
	en = m.Env.PyObject_GetAttr(m, f, d)
	a = m.M
	g = en
	goto a1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cG = aT + 4
	if cG != 28 {
		G = d
		aT = cG
		goto ak
	}
	goto aZ
a0:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	cZ = f
	aX = cK
	c0 = d
	c1 = b
	aY = f
	goto y
ai:
	aZ = 0
	a0 = aa
	a1 = b
	goto x
}
func Fn9021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aT, cR, ag, aU, as, aV, at, aW, cS, cT, au, aX, av, aY int32
	var ah, cU, cV, cW, cX, cY, aZ, aw, ax, a0, cZ, a1, a2, ay, F, G int32
	var c0, c1, c2, c3, a3, c4, a4, z, v, c5, a5, c6, c7, o, az, c8 int32
	var L, c9, da, aA, db, dc, dd, a6, w, de, df, dg, dh, di, aB, a7 int32
	var a8, a9, dj, N, ba, bb, aC, aD, c, bc, bd, dk, dl, be, bf, bg int32
	var ai, dm, bh, d, aE, aj, bi, p, q, A, dn, do, bj, dp, aF, bk int32
	var aG, bl, bm, aH, aI, bn, bo, dq, dr, ds, bp, bq, x, dt, br, du int32
	var dv, dw, bs, aJ, r, bt, dx, bu, dy, aK, bv, bw, bx, dz, dA, dB int32
	var by, bz, bA, dC, aL, ak, bB, y, bC, dD, dE, dF, bD, bE, e, bF int32
	var bG, bH, bI, bJ, dG, dH, s, bK, bL, al, bM, bN, bO, dI, dJ, O int32
	var bP, dK, bQ, bR, f, bS, am, bT, dL, bU, bV, P, dM, dN, bW, bX int32
	var bY, bZ, B, b0, dO, Q, dP, dQ, dR, dS, dT, t, b1, b2, dU, dV int32
	var b3, dW, dX, dY, R, b4, b5, b6, b7, dZ, d0, aM, b8, u, b9, ca int32
	var d1, d2, d3, d4, cb, cc, cd, ce, cf, aN, d5, d6, S, cg, ch, T int32
	var U, V, ci, d7, d8, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aO int32
	var n, g, h, i, j, k, l, ct, cu, cv, cw, cx, cy, W, X, Y int32
	var Z, aa, ab, ac, ad, cz, aP, aQ, aR, aS, H, I, J, K, cA, cB int32
	var C, D, E, cC, cD, cE, cF, an, cG, cH, ao, cI, cJ, ae, ap, d9 int32
	var ea, eb, aq, cK, cL, ar, cM, cN, cO, af int32
	var ec, cP int64
	_, _, _, _ = cW, dM, d0, eb
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	ec = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto A
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 27252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, ah+124861, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cO = m.G1
	Fn8765(m, cO+27212, 1431, cO+3787)
	a = m.M
	af = 0
f:
	m.G0 = b + 80
	return af
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 27252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27635
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ap+124861, b+32)
	a = m.M
	goto d
ab:
	ae = F + 2
	goto b
ac:
	ae = F + 3
	goto b
g:
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[251])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a5 == 0 {
		goto ad
	}
	c6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, v, a4)
	a = m.M
	o = c6
ae:
	if o != 0 {
		goto af
	}
	az = 0
	aa = az
	ab = az
	ac = 1442
	ad = az
h:
	cz = m.G1
	Fn8765(m, cz+27212, ac, cz+3787)
	a = m.M
	aP = aa
	aQ = ab
	aR = 0
	aS = ad
ag:
	if aS == 0 {
		C = aP
		D = aQ
		E = aR
		goto m
	}
	H = aP
	I = aQ
	J = aR
	K = aS
n:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		C = H
		D = I
		E = J
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		C = H
		D = I
		E = J
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = H
	D = I
	E = J
m:
	if D == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		af = E
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		af = E
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		af = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	af = E
	goto f
B:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ah
	}
	aw = l2
	ax = b + 72 + l2<<2
	a0 = aZ
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cZ == 0 {
		ae = aw
		goto b
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ai
	}
	ay = a1
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c0 == 0 {
		ae = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c1 != 0 {
		goto ak
	}
	ae = F + 1
	goto b
Y:
	cX = m.G1
	cY = Fn8903(m, l3, aU, b+56, b+72, l2, ag, cX+27252)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto B
z:
	if l2 != 2 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cS = m.G1
	cT = Fn8903(m, l3, aU, b+56, b+72, l2, ag, cS+27252)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c2 == 0 {
		goto ab
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c3 == 0 {
		goto ac
	}
	a3 = F + 4
	if a3 != 2 {
		F = a3
		G = G + 16
		goto aj
	}
	goto g
ad:
	c7 = m.Env.PyObject_GetAttr(m, v, a4)
	a = m.M
	o = c7
	goto ae
af:
	c8 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[252])))
	c9 = m.G5
	if L != c9 {
		goto ap
	}
	da = m.G5
	if o != da {
		goto i
	}
	N = 1
j:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if N != 0 {
		goto aq
	}
	aC = 0
	T = aC
	U = aC
	V = aC
r:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ci + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cj = m.Env.PyObject_VectorcallMethod(m, d8, b+56, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if cj == 0 {
		goto as
	}
	aP = T
	aQ = U
	aR = cj
	aS = V
	goto ag
c:
	aa = W
	ab = X
	ac = Y
	ad = Z
	goto h
a:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if g == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if l == 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = h
	X = i
	Y = j
	Z = k
	goto c
F:
	aO = 0
	n = cp
	g = aO
	h = aO
	i = cq
	j = cr
	k = cs
	l = aO
	goto a
G:
	cp = cm
	cq = 0
	cr = cn
	cs = co
	goto F
at:
	dj = m.Env.PyUnicode_Equal(m, o, L)
	a = m.M
	N = base.B2i32(dj != 0)
	goto j
i:
	a6 = 1442
	w = m.Env.PyObject_RichCompare(m, o, L, int32(2))
	a = m.M
	if w != 0 {
		goto au
	}
	cm = o
	cn = a6
	co = 0
	goto G
ap:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	db = m.G10
	if aA == db {
		goto i
	}
	dc = m.G26
	if aA != dc {
		goto av
	}
	if o != L {
		goto i
	}
	N = 1
	goto j
av:
	dd = m.G27
	if aA != dd {
		goto i
	}
	if o != L {
		goto at
	}
	N = 1
	goto j
au:
	de = m.G18
	if w == de {
		goto H
	}
	df = m.G17
	if w == df {
		goto H
	}
	dg = m.G5
	if w != dg {
		goto aw
	}
H:
	dh = m.G18
	aB = base.B2i32(w == dh)
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	a9 = 0
	if a9 <= aB {
		N = aB
		goto j
	}
	cp = o
	cq = a9
	cr = a6
	cs = 0
	goto F
aw:
	di = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = di
	goto ax
aq:
	aD = 0
	c = m.Env.PyList_New(m, aD)
	a = m.M
	if c == 0 {
		bc = 0
		aa = bc
		ab = aD
		ac = 1443
		ad = bc
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dk = m.G14
	if bd == dk {
		goto ay
	}
	dl = m.G13
	if bd != dl {
		goto az
	}
ay:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		d = z
		aE = be
		aj = be
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	bg = 0
	d = z
	aE = bg
	aj = bg
J:
	bi = 0
	p = bi
	q = bi
	A = aE
aA:
	if aj != 0 {
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G14
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != do {
		goto aC
	}
	if bj <= A {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dp+A<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bk < 1073741824 {
		bm = bk
		aH = aF
		goto K
	}
	aI = aF
L:
	e = aI
	bF = A + 1
aD:
	if q == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
aE:
	bJ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, dH, b+56, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	al = 0
	if s != 0 {
		goto aF
	}
	n = d
	g = 0
	h = p
	i = e
	j = 1445
	k = c
	l = al
	goto a
az:
	ai = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if ai == 0 {
		aa = 0
		ab = aD
		ac = 1444
		ad = c
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bh != 0 {
		d = ai
		aE = -1
		aj = bh
		goto J
	}
	cm = ai
	cn = 1444
	co = c
	goto G
u:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		T = S
		U = e
		V = c
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		T = S
		U = e
		V = c
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = S
	U = e
	V = c
	goto r
aG:
	n = d
	g = aN
	h = f
	i = e
	j = 1460
	k = c
	l = 0
	goto a
aH:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dA = m.G14
	if dz != dA {
		goto N
	}
	dB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, r)
	a = m.M
	if dB == 0 {
		goto N
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if by <= 1073741823 {
		goto aI
	}
	y = r
v:
	bC = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[254])))
	dF = m.Env.PyDict_SetItem(m, x, dE, y)
	a = m.M
	if bC <= dF {
		goto aJ
	}
	n = x
	g = y
	h = p
	i = q
	j = aK
	k = c
	l = bC
	goto a
O:
	n = bv
	g = bw
	h = p
	i = q
	j = bx
	k = c
	l = 0
	goto a
k:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto aK
	}
	aa = p
	ab = q
	ac = 1463
	ad = c
	goto h
aB:
	bn = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		e = bn
		bF = A
		goto aD
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto k
	}
	dq = m.G25
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn8789(m, bo, dr)
	a = m.M
	if ds != 0 {
		goto aL
	}
	bv = d
	bw = 0
	bx = 1444
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
	aI = aH
	goto L
aC:
	if bj <= A {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bl {
		aI = aG
		goto L
	}
	bm = bl
	aH = aG
	goto K
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aK:
	dt = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < br {
		goto aM
	}
	du = m.G16
	*(*int32)(unsafe.Add(a, uint32(du))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[256])))
	bs = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	aJ = 0
	r = m.Env.PyObject_VectorcallMethod(m, dw, b+56, int32(-2147483646), aJ)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto Q
	}
	dx = m.G16
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = bu
	if bu != 0 {
		goto Q
	}
	dy = m.G16
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
Q:
	aK = 1463
	if r != 0 {
		goto aH
	}
	bv = x
	bw = aJ
	bx = aK
	goto O
R:
	if 1073741823 < aL {
		y = ak
		goto v
	}
	bB = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		y = ak
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = ak
	goto v
N:
	bA = m.Env.PySequence_List(m, r)
	a = m.M
	if bA != 0 {
		goto aN
	}
	n = x
	g = aJ
	h = p
	i = q
	j = aK
	k = c
	l = r
	goto a
aI:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	aL = bz
	ak = r
	goto R
aN:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = dC
	ak = bA
	goto R
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(bD <= 1073741823) {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	H = p
	I = q
	J = x
	K = c
	goto n
aF:
	if p == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bO = m.G5
	if s == bO {
		S = bO
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&2 == 0 {
		goto aO
	}
	f = s
x:
	bS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[257])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[258])))
	if bT < 1 {
		goto S
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if dL != 16 {
		goto S
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[258]))) = bV
	P = *(*int32)(unsafe.Add(a, uint32(bU+1033124+bV<<2)+uint32(_consts[259])))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(P))) = cP
	dM = m.Env.PyObject_Init(m, P, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	B = P
aP:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 + 1
aQ:
	dO = m.G2
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[262])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[264])))
	t = Fn8906(m, dP, dO+4789, dQ, B, dR, dS, dT)
	a = m.M
	if t == 0 {
		R = B
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(dV)
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if dU == b3 {
		goto aR
	}
	dW = m.G1
	dX = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+54900)
	a = m.M
	n = d
	g = t
	h = f
	i = e
	j = 1451
	k = c
	l = al
	goto a
aO:
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O == 0 {
		n = d
		g = 0
		h = s
		i = e
		j = 1450
		k = c
		l = al
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + 1
aS:
	dK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		f = O
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		f = O
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	goto x
aR:
	dZ = m.G5
	d0 = Fn8783(m, t, dZ, b+56)
	a = m.M
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(aM)
	b8 = 1451
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == aM {
		n = d
		g = t
		h = f
		i = e
		j = b8
		k = c
		l = aM
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	d1 = m.G18
	if u == d1 {
		goto V
	}
	d2 = m.G17
	if u == d2 {
		goto V
	}
	d3 = m.G5
	if u != d3 {
		goto aT
	}
V:
	d4 = m.G18
	cd = base.B2i32(u == d4)
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cd == 0 {
		S = f
		goto u
	}
	aN = 0
	d5 = m.Env.PyObject_Size(m, e)
	a = m.M
	switch d5 + 1 {
	case 0:
		n = d
		g = aN
		h = f
		i = e
		j = 1453
		k = c
		l = aN
		goto a
	default:
		S = f
		goto u
	case 2:
		goto aV
	}
y:
	b4 = 1451
	b5 = m.G1
	Fn8765(m, b5+33578, b4, b5+3787)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	n = d
	g = 0
	h = f
	i = e
	j = b4
	k = c
	l = al
	goto a
S:
	dN = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bW = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bW != 0 {
		B = bW
		goto aP
	}
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		R = bX
		goto y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	R = bZ
	goto y
aT:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cb <= cc {
		cd = cc
		goto aU
	}
	n = d
	g = cb
	h = f
	i = e
	j = b8
	k = c
	l = u
	goto a
aV:
	d6 = m.Env.PyList_Extend(m, c, f)
	a = m.M
	if d6 != -1 {
		p = f
		q = e
		A = bF
		goto aA
	}
	goto aG
as:
	W = T
	X = U
	Y = 1465
	Z = V
	goto c
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aY, cS, aj, aZ, aA, a0, aB, a1, cT, cU, aC, a2, aD, a3 int32
	var ak, cV, cW, cX, cY, cZ, a4, aE, aF, a5, c0, a6, a7, aG, u, v int32
	var c1, c2, c3, c4, a8, j, c, a9, d, ba, c5, c6, bb, c7, c8, c9 int32
	var g, aH, aI, bc, bd, da, db, be, bf, bg, al, dc, bh, dd, aJ, am int32
	var an, ao, bi, ap, e, E, n, h, de, df, bj, dg, aK, bk, aL, bl int32
	var aM, bm, aN, bn, bo, dh, di, dj, bp, bq, br, bs, dk, bt, dl, bu int32
	var dm, dn, i, bv, F, do, G, dp, dq, aO, dr, ds, dt, o, du, dv int32
	var dw, dx, dy, aP, bw, bx, by, bz, dz, H, bA, bB, bC, bD, bE, bF int32
	var I, bG, dA, dB, J, bH, bI, bJ, bK, aQ, dC, dD, w, bL, bM, bN int32
	var bO, dE, bP, bQ, bR, bS, dF, dG, bT, bU, bV, f, aq, bW, bX, bY int32
	var dH, dI, k, bZ, b0, b1, ar, dJ, dK, dL, dM, b2, b3, b4, b5, b6 int32
	var b7, dN, dO, b8, dP, dQ, dR, x, as, b9, dS, dT, p, ca, dU, dV int32
	var aR, cb, cc, cd, ce, l, cf, cg, ch, ci, cj, dW, aS, dX, dY, ck int32
	var cl, cm, aT, aU, aV, cn, co, cp, cq, K, L, N, O, P, Q, aW int32
	var cr, cs, y, z, A, B, C, aX, R, q, S, T, U, D, V, W int32
	var ct, cu, cv, cw, X, Y, Z, aa, ab, ac, cx, cy, r, s, at, au int32
	var t, cz, cA, cB, cC, cD, cE, ad, ae, cF, af, ag, cG, cH, av, cI int32
	var cJ, aw, cK, cL, ah, ax, dZ, d0, d1, ay, cM, cN, az, cO, cP, cQ int32
	var ai int32
	var d2 int64
	_, _ = cX, d1
	cR = m.G0
	b = cR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	d2 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto z
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 77763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 27635
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ak+124861, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	cQ = m.G1
	Fn8765(m, cQ+77723, 1948, cQ+3787)
	a = m.M
	ai = 0
e:
	m.G0 = b + 80
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 77763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27635
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ax+124861, b+32)
	a = m.M
	goto c
ad:
	ah = u + 2
	goto a
ae:
	ah = u + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9 = 0
	d = m.Env.PyList_New(m, a9)
	a = m.M
	if d != 0 {
		goto af
	}
	ad = 0
	ae = 1957
g:
	cF = m.G1
	Fn8765(m, cF+77723, ae, cF+3787)
	a = m.M
	af = a9
	ag = ad
ag:
	if ag == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		ai = af
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		ai = af
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		ai = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = af
	goto e
B:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ah
	}
	aE = l2
	aF = b + 56 + l2<<2
	a5 = a4
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c0 == 0 {
		ah = aE
		goto a
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ai
	}
	aG = a6
ah:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 56 + aG<<2
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c1 == 0 {
		ah = u
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if c2 != 0 {
		goto ak
	}
	ah = u + 1
	goto a
aa:
	cY = m.G1
	cZ = Fn8903(m, l3, aZ, b+64, b+56, l2, aj, cY+77763)
	a = m.M
	if cZ < 0 {
		goto c
	}
	goto B
z:
	if l2 != 2 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto f
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cT = m.G1
	cU = Fn8903(m, l3, aZ, b+64, b+56, l2, aj, cT+77763)
	a = m.M
	if cU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto A
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if c3 == 0 {
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if c4 == 0 {
		goto ae
	}
	a8 = u + 4
	if a8 != 2 {
		u = a8
		v = v + 16
		goto aj
	}
	goto f
af:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G16
	c6 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[267])))
	if ba == c5 {
		goto ap
	}
	c7 = m.G35
	if ba != c7 {
		goto aq
	}
ap:
	c8 = Fn8924(m, j, bb)
	a = m.M
	g = c8
ar:
	aH = 1959
	aI = 0
	if g != 0 {
		goto as
	}
	bc = 0
	y = bc
	z = aI
	A = bc
	B = d
	C = aH
b:
	aX = 0
	R = aX
	q = y
	S = aX
	T = z
	U = A
	D = B
	V = C
	W = aX
o:
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto C
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if q == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		r = R
		s = S
		at = T
		au = V
		t = W
		goto q
	}
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
D:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	r = X
	s = Y
	at = Z
	au = ab
	t = ac
q:
	if t == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ad = at
	ae = au
	goto g
aq:
	c9 = m.Env.PyObject_GetItem(m, j, bb)
	a = m.M
	g = c9
	goto ar
as:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G14
	if bd == da {
		goto at
	}
	db = m.G13
	if bd != db {
		goto au
	}
at:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be <= 1073741823 {
		goto av
	}
	ap = 0
	e = g
	E = 0
u:
	n = ap
	h = 0
v:
	if E != 0 {
		goto aw
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = m.G14
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de != df {
		goto ax
	}
	if bj <= n {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(dg+n<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bk < 1073741824 {
		aM = aK
		bm = bk
		goto E
	}
	aN = aK
F:
	f = aN
	aq = n + 1
ay:
	if h == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b1 = 1960
	ar = 0
	if k == ar {
		cm = b1
		goto H
	}
	dJ = m.G18
	if k == dJ {
		goto I
	}
	dK = m.G17
	if k == dK {
		goto I
	}
	dL = m.G5
	if k != dL {
		goto aA
	}
I:
	dM = m.G18
	b4 = base.B2i32(k == dM)
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if b4 == 0 {
		n = aq
		h = f
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G16
	dO = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[269])))
	if b7 == dN {
		goto aC
	}
	dP = m.G35
	if b7 != dP {
		goto aD
	}
aC:
	dQ = Fn8924(m, f, b8)
	a = m.M
	x = dQ
aE:
	as = 1958
	if x == 0 {
		cm = as
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aF:
	dS = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dT = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[270])))
	if p == 0 {
		cn = ar
		co = x
		cp = c
		cq = as
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ca + 1
aG:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[271])))
	aR = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), p)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if aR == 0 {
		aT = ar
		aU = x
		aV = as
		goto x
	}
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto aH
	}
	cf = x
	cg = as
	ch = aR
aI:
	ci = 0
	K = f
	L = ci
	N = cf
	O = ci
	P = cg
	Q = ch
N:
	aW = 0
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	R = L
	q = N
	S = O
	T = aW
	U = e
	D = d
	V = P
	W = Q
	goto o
O:
	if 1073741823 < aJ {
		ap = am
		e = an
		E = ao
		goto u
	}
	bi = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		ap = am
		e = an
		E = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	e = an
	E = ao
	goto u
au:
	al = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if al != 0 {
		goto aJ
	}
	y = g
	z = aI
	A = 0
	B = d
	C = aH
	goto b
av:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	bg = 0
	aJ = bf
	am = bg
	an = g
	ao = bg
	goto O
aJ:
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bh == 0 {
		y = g
		z = aI
		A = al
		B = d
		C = aH
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = dd
	am = -1
	an = al
	ao = bh
	goto O
K:
	K = f
	L = cn
	N = co
	O = cp
	P = cq
	Q = 0
	goto N
x:
	cn = aT
	co = aU
	cp = 0
	cq = aV
	goto K
H:
	aT = ar
	aU = 0
	aV = cm
	goto x
P:
	aT = l
	aU = 0
	aV = 1957
	goto x
aK:
	do = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[272])))
	dp = m.G5
	if G != dp {
		goto aL
	}
	dq = m.G5
	if i != dq {
		goto i
	}
	H = 1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
aN:
	bE = 0
	bF = 1963
	I = m.Env.PyList_New(m, bE)
	a = m.M
	if I != 0 {
		goto aO
	}
	X = bE
	Y = 0
	Z = d
	aa = c
	ab = bF
	ac = j
	goto D
aP:
	bv = 1959
	F = 0
	if h != 0 {
		K = h
		L = F
		N = F
		O = F
		P = bv
		Q = F
		goto N
	}
	y = F
	z = 0
	A = e
	B = d
	C = bv
	goto b
h:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	dk = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[273])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bu == 0 {
		goto aQ
	}
	dm = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	i = dm
aR:
	if i != 0 {
		goto aK
	}
	ad = d
	ae = 1962
	goto g
aw:
	bn = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bn != 0 {
		f = bn
		aq = n
		goto ay
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto h
	}
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn8789(m, bo, di)
	a = m.M
	if dj == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
	aN = aM
	goto F
ax:
	if bj <= n {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		aN = aL
		goto F
	}
	aM = aL
	bm = bl
	goto E
aQ:
	dn = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	i = dn
	goto aR
aS:
	dz = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(dz != 0)
	goto j
i:
	o = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if o != 0 {
		goto aT
	}
	bz = 0
aU:
	y = bz
	z = d
	A = 0
	B = i
	C = 1962
	goto b
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G10
	if aO == dr {
		goto i
	}
	ds = m.G26
	if aO != ds {
		goto aV
	}
	if i != G {
		goto i
	}
	H = 1
	goto j
aV:
	dt = m.G27
	if aO != dt {
		goto i
	}
	if i != G {
		goto aS
	}
	H = 1
	goto j
aT:
	du = m.G18
	if o == du {
		goto S
	}
	dv = m.G17
	if o == dv {
		goto S
	}
	dw = m.G5
	if o != dw {
		goto aW
	}
S:
	dx = m.G18
	aP = base.B2i32(o == dx)
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	by = 0
	if by <= aP {
		H = aP
		goto j
	}
	bz = by
	goto aU
aW:
	dy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = dy
	goto aX
k:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if bT == 0 {
		goto aZ
	}
	af = bT
	ag = d
	goto ag
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bG = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	J = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if J == 0 {
		aQ = 0
		X = aQ
		Y = aQ
		Z = d
		aa = c
		ab = bF
		ac = aQ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if w == 0 {
		ad = d
		ae = 1963
		goto g
	}
	dE = m.Env.PyList_Extend(m, d, w)
	a = m.M
	if dE == -1 {
		bP = 0
		y = bP
		z = d
		A = bP
		B = w
		C = 1963
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto k
aZ:
	ad = d
	ae = 1964
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = f
	dW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dW <= aS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS + 1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dX+aS<<2))) = l
	n = aq
	h = f
	goto v
aA:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b3 < b2 {
		cf = k
		cg = b1
		ch = b2
		goto aI
	}
	b4 = b3
	goto aB
aD:
	dR = m.Env.PyObject_GetItem(m, f, b8)
	a = m.M
	x = dR
	goto aE
a1:
	dY = m.Env.PyList_Append(m, d, l)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if dY == 0 {
		n = aq
		h = f
		goto v
	}
	goto P
	goto P
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ed = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[277])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 55466
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 125320
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+124861, b+16)
	a = m.M
c:
	c7 = m.G1
	Fn8765(m, c7+55426, 2695, c7+3787)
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
	Fn8765(m, cW+55426, H, cW+3787)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[278])))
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
	db = Fn8903(m, l3, l1+l2<<2, b+80, b+76, l2, aC, da+55466)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 55466
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 125320
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, aj+124861, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 23007
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bb+125025, b)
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
	dx = Fn8923(m, t, bq, b+108, aK, b+104, br)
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
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[279])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[280])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[281])))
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
	C = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[282])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[283])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[284])))
	x = Fn8752(m, dX)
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
	dG = Fn8789(m, bG, dF)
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
	bP = Fn8768(m, aR)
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[285])))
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
	aq = Fn8758(m, W, b5, b4)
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
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[286])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[278])))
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
	co = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[287])))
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
	cu = Fn8758(m, E, at, as)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8733(m, ec)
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
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cr, b, cs, al, am, aI, ct, cu, u, U, cv, cw, cx, V, aJ int32
	var J, aK, aL, cy, an, cz, K, aM, W, cA, cB, cC, aN, aO, aP, cD int32
	var cE, cF, aQ, ao, aR, aS, v, L, q, c, aT, cG, aU, cH, aV, cI int32
	var cJ, j, aW, cK, cL, aX, aY, X, cM, aZ, e, ap, a0, a1, k, cN int32
	var cO, a2, C, cP, aq, a3, ar, a4, as, a5, cQ, at, Y, au, a6, cR int32
	var cS, cT, a7, a8, a9, ba, o, bb, bc, cU, bd, cV, cW, av, be, cX int32
	var cY, cZ, c0, aw, bf, d, bg, bh, bi, bj, bk, p, bl, c1, bm, c2 int32
	var c3, c4, c5, bn, c6, c7, bo, c8, c9, bp, bq, br, ax, r, bs, bt int32
	var da, db, ay, bu, bv, dc, D, az, aA, aB, bw, E, bx, aC, l, n int32
	var dd, Z, by, bz, bA, F, bB, bC, bD, de, aa, df, N, bE, bF, dg int32
	var dh, di, dj, dk, dl, bG, dm, bH, bI, bJ, bK, bL, bM, w, bN, bO int32
	var bP, bQ, bR, dn, ab, do, O, bS, bT, dp, dq, dr, ds, dt, du, bU int32
	var dv, bV, dw, dx, dy, dz, x, bW, bX, bY, bZ, dA, ac, P, Q, b0 int32
	var b1, b2, b3, b4, b5, G, H, y, b6, b7, dB, b8, dC, b9, dD, dE int32
	var s, dF, aD, dG, aE, ca, cb, ad, R, aF, cc, cd, f, g, h, i int32
	var ae, ce, cf, af, ag, ah, ai, cg, ch, I, t, S, aj, ci, cj, ck int32
	var cl, cm, aG, z, A, cn, co, B, ak, cp, cq, T int32
	var dH int64
	_, _, _, _, _, _ = cx, cC, c4, dl, du, dz
	aH = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	cs = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	if l3 == aH {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 17576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 125320
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, W+124861, b+32)
	a = m.M
b:
	aS = m.G1
	Fn10060(m, aS+17547, 355, aS+1596)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		T = B
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		T = B
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq
	if cq != 0 {
		T = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = B
	goto g
d:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		B = A
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		B = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = A
	goto h
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	cm = m.G1
	Fn10060(m, cm+17547, S, cm+1596)
	a = m.M
	aG = 0
	if I == aG {
		B = aG
		goto h
	}
	z = I
	A = aG
	goto d
A:
	L = 0
	q = 356
	c = m.Env.PyList_New(m, L)
	a = m.M
	if c != 0 {
		goto V
	}
	aT = 0
	f = aT
	g = L
	h = aT
	i = q
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if f == 0 {
		I = g
		t = h
		S = i
		goto e
	}
	af = f
	ag = g
	ah = h
	ai = i
W:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		I = ag
		t = ah
		S = ai
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		I = ag
		t = ah
		S = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	I = ag
	t = ah
	S = ai
	goto e
X:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	cD = m.G22
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aP, cE)
	a = m.M
	if cF != 0 {
		goto Y
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = aQ
Z:
	I = 0
	t = aR
	S = 356
	goto e
aa:
	if u == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
n:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[289])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[290])))
	cz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cy, an, cz)
	a = m.M
	if K == aK {
		goto X
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	v = K
	goto A
y:
	if l2 != 1 {
		goto U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	J = V
	goto n
z:
	ct = m.G1
	cu = Fn10181(m, l3, l1+l2<<2, b+88, b+96, l2, al, ct+17576)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cu < 0 {
		goto aa
	}
	if l2 != 0 {
		J = u
		goto n
	}
	if u != 0 {
		J = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 17576
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 125320
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, U+124861, b+64)
	a = m.M
	goto b
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto z
B:
	ao = Fn10063(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao != 0 {
		v = ao
		goto A
	}
	aR = 0
	goto Z
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
V:
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[291])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aV == 0 {
		goto ae
	}
	cI = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, J, aU)
	a = m.M
	j = cI
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j != 0 {
		goto ag
	}
	f = c
	g = L
	h = 0
	i = q
	goto a
ae:
	cJ = m.Env.PyObject_GetAttr(m, J, aU)
	a = m.M
	j = cJ
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G14
	if aW == cK {
		goto ah
	}
	cL = m.G13
	if aW != cL {
		goto ai
	}
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	e = j
	ap = aY
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	k = 0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ap != 0 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G14
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cN != cO {
		goto an
	}
	if a2 <= C {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(cP+C<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a3 < 1073741824 {
		as = aq
		a5 = a3
		goto D
	}
	at = C
	Y = aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 1
	y = Y
ao:
	if k == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	dB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[292])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if b9 == 0 {
		goto ap
	}
	dD = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, y, b8)
	a = m.M
	s = dD
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		R = y
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aD<<2))) = s
	ad = 0
p:
	if ad == 0 {
		k = y
		goto al
	}
	R = y
F:
	aF = 0
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = c
	g = aF
	h = e
	i = q
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	X = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if X == 0 {
		f = c
		g = L
		h = 0
		i = q
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+112))
	if aZ == 0 {
		f = c
		g = L
		h = X
		i = q
		goto a
	}
	e = X
	ap = aZ
	goto ak
c:
	f = G
	g = 0
	h = H
	i = q
	goto a
as:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bd == 0 {
		goto at
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+12782)
	a = m.M
	if cW == 0 {
		goto au
	}
	G = 0
	H = o
	goto c
av:
	if k != 0 {
		R = k
		goto F
	}
	G = c
	H = e
	goto c
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if k == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	o = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if o != 0 {
		goto as
	}
	G = c
	H = 0
	goto c
am:
	au = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		y = au
		goto ao
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto i
	}
	cR = m.G25
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn10084(m, a6, cS)
	a = m.M
	if cT == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(as))) = a5 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	at = cQ
	Y = as
	goto E
an:
	if a2 <= C {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a4 {
		at = C
		Y = ar
		goto E
	}
	as = ar
	a5 = a4
	goto D
I:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto aw
	}
	f = bi
	g = d
	h = 0
	i = 357
	goto a
at:
	aw = 0
	bf = m.Env.PyObject_Call(m, v, o, aw)
	a = m.M
	if bf == aw {
		G = aw
		H = o
		goto c
	}
	d = bf
	goto I
au:
	av = 0
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, v, o, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		d = be
		goto I
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		G = av
		H = o
		goto c
	}
	cY = m.G1
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+51519)
	a = m.M
	G = av
	H = o
	goto c
aw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	c1 = m.G5
	if d == c1 {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20102
		c2 = m.G4
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
		c4 = m.Env.PyErr_Format(m, c3, bm+125025, b)
		a = m.M
		c5 = m.G5
		f = p
		g = c5
		h = bl
		i = 359
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G16
	c7 = m.G1
	if bn == c6 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[293])))
	c8 = m.G35
	if bn != c8 {
		goto ay
	}
ax:
	c9 = m.Env.PyDict_Size(m, d)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		br = 1
		goto az
	}
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + bq
	br = bq
az:
	bw = br
	E = d
	bx = c9
aA:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	l = aC
	n = aC
L:
	dd = Fn10213(m, E, bx, b+100, b+108, b+104, bw)
	a = m.M
	switch dd + 1 {
	case 0:
		P = l
		Q = n
		b0 = 359
		goto aB
	case 1:
		goto aC
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bD = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[289])))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[294])))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, de, aa, df)
	a = m.M
	if N == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		w = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	w = N
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	bN = 360
	bO = m.Env.PyObject_HasAttrWithError(m, F, w)
	a = m.M
	if bO == -1 {
		ac = bN
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bO != 0 {
		goto aE
	}
	bR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[289])))
	ab = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[295])))
	do = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ab, do)
	a = m.M
	if O == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		x = O
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	x = O
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	bW = m.Env.PyObject_HasAttrWithError(m, F, x)
	a = m.M
	if bW == -1 {
		ac = bN
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bW == bZ {
		l = Z
		n = F
		goto L
	}
aE:
	dA = m.Env.PyDict_SetItem(m, p, Z, F)
	a = m.M
	if dA == 0 {
		l = Z
		n = F
		goto L
	}
	ac = 358
t:
	P = Z
	Q = F
	b0 = ac
aB:
	if P == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	f = p
	g = d
	h = E
	i = b0
	goto a
Q:
	af = p
	ag = d
	ah = b5
	ai = 359
	goto W
ay:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ax = 0
	r = m.Env.PyObject_VectorcallMethod(m, bo, b+88, int32(-2147483647), ax)
	a = m.M
	if r != 0 {
		goto aH
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	b5 = bs
	goto Q
w:
	bw = aA
	E = aB
	bx = 0
	goto aA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	az = 0
	if D == az {
		b5 = az
		goto Q
	}
	aA = az
	aB = D
	goto w
aG:
	dc = m.Env.PyObject_GetIter(m, d)
	a = m.M
	D = dc
	goto j
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = m.G13
	if bt == da {
		aA = ax
		aB = r
		goto w
	}
	db = m.G14
	if bt == db {
		aA = ax
		aB = r
		goto w
	}
	ay = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		D = ay
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		D = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = ay
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ac = 360
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	dw = m.G1
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, dw+71504, b+16)
	a = m.M
	goto f
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if l == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if n == 0 {
		z = d
		A = p
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		z = d
		A = p
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		z = d
		A = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = d
	A = p
	goto d
aD:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aI
	}
	dg = m.G22
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bF, dh)
	a = m.M
	if di == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[296])))
	dl = m.Env.PyObject_GetOptionalAttr(m, dk, aa, b+88)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		w = bG
		goto M
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		bV = aa
		goto R
	}
	goto f
aF:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aJ
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bT, dq)
	a = m.M
	if dr == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[296])))
	du = m.Env.PyObject_GetOptionalAttr(m, dt, ab, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		x = bU
		goto O
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto f
	}
	bV = ab
	goto R
ap:
	dE = m.Env.PyObject_GetAttr(m, y, b8)
	a = m.M
	s = dE
	goto aq
ar:
	aE = m.Env.PyList_Append(m, c, s)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		ad = aE
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		ad = aE
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = aE
	goto p
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, W, cz, J, ay, X, az, Y, aA, Z, aB, aa, aC, cA, cB int32
	var ab, aD, ac, aE, ad, aF, ae, aG, K, cC, cD, cE, cF, cG, aH, aI int32
	var af, aJ, ag, cH, aK, aL, ah, o, p, cI, cJ, cK, cL, aM, aN, aO int32
	var cM, cN, cO, cP, cQ, ai, cR, v, aP, aQ, cS, cT, cU, aR, g, aS int32
	var cV, aj, cW, w, aT, aU, cX, cY, cZ, aV, i, c0, c1, ak, al, aW int32
	var aX, aY, aZ, x, q, a0, a1, c, a2, a3, a4, a5, L, a6, c2, am int32
	var c3, y, a7, a8, c4, c5, c6, a9, j, c7, c8, an, ao, ba, bb, bc int32
	var bd, r, be, z, bf, h, bg, bh, bi, bj, ap, bk, c9, aq, da, A int32
	var bl, bm, db, dc, dd, bn, k, de, df, ar, as, bo, bp, bq, br, bs int32
	var B, s, bt, n, bu, bv, bw, bx, by, dg, at, dh, C, bz, bA, di int32
	var dj, dk, bB, l, dl, dm, au, av, bC, bD, bE, bF, D, t, bG, bH int32
	var E, bI, bJ, bK, bL, dn, do, aw, ax, bM, bN, bO, bP, F, bQ, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var d, e, f, b7, b8, b9, ca, cb, cc, cd, ce, cf, G, N, cg, ch int32
	var O, ci, cj, P, ck, cl, Q, cm, cn, H, R, dp, dq, dr, S, co int32
	var cp, T, cq, cr, U, cs, ct, V, cu, cv, cw, I int32
	var cx, ds, dt int64
	_, _ = cE, dr
	cy = m.G0
	b = cy - 112
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	ds = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 86054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, K+124861, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cw = m.G1
	Fn10282(m, cw+86036, 280, cw+2765)
	a = m.M
	I = 0
f:
	m.G0 = b + 112
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 86054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27635
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, R+124861, b+32)
	a = m.M
	goto d
Z:
	H = p + 2
	goto c
aa:
	H = p + 3
	goto c
g:
	aO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[300])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[301])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if v == 0 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	g = v
y:
	aS = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[300])))
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[302])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aj, cW)
	a = m.M
	if w == 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		i = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	i = w
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G12
	if c0 == c1 {
		goto ad
	}
	x = i
	q = 0
	a0 = b + 84
	a1 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	c = Fn10275(m, x, a0, a1)
	a = m.M
	if q == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	L = 0
	if c == L {
		b5 = L
		goto B
	}
	a6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[300])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[302])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if y == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		j = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	j = y
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G12
	if c7 == c8 {
		goto ag
	}
	r = 0
	be = b + 84
	z = j
	bf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = Fn10275(m, z, be, bf)
	a = m.M
	if r == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	ap = 0
	if h != 0 {
		goto ai
	}
	d = ap
	e = 0
	f = c
a:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if f == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	cf = m.G1
	Fn10282(m, cf+86036, 281, cf+2765)
	a = m.M
	G = 0
aj:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = G
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		I = G
		goto f
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cn
	if cn != 0 {
		I = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto f
F:
	aH = 0
	aI = (aH - l2) & 3
	if aI == aH {
		ah = l2
		goto ak
	}
	af = b + 64 + l2<<2
	aJ = aI
	ag = l2
al:
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if cH == 0 {
		H = ag
		goto c
	}
	aK = ag + 1
	aL = aJ + -1
	if aL != 0 {
		af = af + 4
		aJ = aL
		ag = aK
		goto al
	}
	ah = aK
ak:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 64 + ah<<2
	p = ah
am:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI == 0 {
		H = p
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cJ != 0 {
		goto an
	}
	H = p + 1
	goto c
W:
	cF = m.G1
	cG = Fn10416(m, l3, ay, b+80, b+64, l2, J, cF+86054)
	a = m.M
	if cG < 0 {
		goto d
	}
	goto F
u:
	if l2 != 4 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cA = m.G1
	cB = Fn10416(m, l3, ay, b+80, b+64, l2, J, cA+86054)
	a = m.M
	if cB < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto F
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto w
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto x
an:
	cK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cK == 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cL == 0 {
		goto aa
	}
	aM = 4
	aN = p + aM
	if aN != aM {
		o = o + 16
		p = aN
		goto am
	}
	goto g
ab:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aw
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aQ, cT)
	a = m.M
	if cU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aR = Fn10285(m, ai)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto y
B:
	b6 = 0
	d = b5
	e = b6
	f = b6
	goto a
G:
	b5 = 0
	goto B
ac:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ax
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aU, cY)
	a = m.M
	if cZ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aV = Fn10285(m, aj)
	a = m.M
	if aV == 0 {
		goto G
	}
	i = aV
	goto z
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
az:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	x = ak
	q = al
	a0 = b + 80
	a1 = 2
	goto ae
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto I
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a8, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	d = L
	e = 0
	f = c
	goto a
I:
	a9 = Fn10285(m, am)
	a = m.M
	if a9 != 0 {
		j = a9
		goto C
	}
	d = L
	e = 0
	f = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ag:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	r = ao
	be = b + 80
	z = an
	bf = 2
	goto ah
ai:
	bk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[300])))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[302])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aq, da)
	a = m.M
	if A == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		k = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	k = A
K:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G12
	if de == df {
		goto aE
	}
	bs = b + 84
	B = k
	s = 0
	bt = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	n = Fn10275(m, B, bs, bt)
	a = m.M
	if s == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if n != 0 {
		goto aG
	}
	d = 0
	e = h
	f = c
	goto a
aD:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bm, dc)
	a = m.M
	if dd == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn10285(m, aq)
	a = m.M
	if bn == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	k = bn
	goto K
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bs = b + 80
	B = ar
	s = as
	bt = 2
	goto aF
aG:
	by = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[300])))
	at = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[303])))
	dh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dg, at, dh)
	a = m.M
	if C == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		l = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	l = C
N:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dm = m.G12
	if dl == dm {
		goto aL
	}
	D = l
	t = 0
	bG = b + 84
	bH = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	E = Fn10275(m, D, bG, bH)
	a = m.M
	if t == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if E == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G12
	if dn == do {
		goto aN
	}
	F = g
	bQ = b + 80 | 4
	u = 0
	bR = -2147483644
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	bS = Fn10275(m, F, bQ, bR)
	a = m.M
	if u == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if bS != 0 {
		G = bS
		goto aj
	}
	goto b
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aP
	}
	di = m.G22
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bA, dj)
	a = m.M
	if dk == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bB = Fn10285(m, at)
	a = m.M
	if bB == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	l = bB
	goto N
aL:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	D = au
	t = av
	bG = b + 80
	bH = 2
	goto aM
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	F = aw
	bQ = b + 80
	u = ax
	bR = 5
	goto aO
}
func Fn10757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn10601(m, cl+10176, 312, cl+2275)
	a = m.M
	E = B
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa + 10236
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 125320
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+124861, b+96)
	a = m.M
	goto d
q:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = cg
	goto e
Y:
	cn = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[304])))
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
	cp = Fn10720(m, l3, l1+l2<<2, b+120, e, b+116, au, ab, co+10236, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 56856
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aG+62705, b+32)
	a = m.M
	d = 314
a:
	b8 = m.G1
	Fn10601(m, b8+10176, d, b8+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 10236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 125320
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+124861, b)
	a = m.M
	goto d
ah:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[305])))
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
	H = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[306])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 10410
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aQ+62705, b+80)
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
	m.Env.PyErr_SetString(m, dP, dN+51519)
	a = m.M
	i = bY
	j = bZ
	k = b0
	l = b1
	goto b
i:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[307])))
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
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12782)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[308])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[309])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 56856
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bz+62705, b+48)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[310])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[310])))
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
	dh = m.Env.Py_EnterRecursiveCall(m, dg+12782)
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
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[305])))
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
	J = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[311])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI + 10410
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+62705, b+64)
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
	dI = m.Env.Py_EnterRecursiveCall(m, dH+12782)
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
	m.Env.PyErr_SetString(m, dM, dK+51519)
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
