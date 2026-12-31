//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p100"
	"unsafe"
)

func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cs, b, ct, ad, ae, az, af, cu, cv, l, F, cw, cx, cy, G int32
	var aA, f, aB, aC, cz, ag, cA, s, aD, H, cB, cC, cD, aE, aF, aG int32
	var cE, cF, cG, aH, i, cH, cI, ah, ai, aI, aJ, aK, aL, aM, t, q int32
	var aN, aO, c, aP, aQ, aR, aS, aT, cJ, aj, cK, u, aU, aV, cL, cM int32
	var cN, aW, j, cO, cP, ak, al, aX, aY, aZ, a0, a1, v, r, a2, d int32
	var a3, a4, a5, a6, a7, cQ, cR, a8, a9, I, ba, cS, bb, am, bc, bd int32
	var w, cT, cU, cV, cW, be, bf, bg, cX, cY, cZ, J, bh, an, bi, bj int32
	var ao, bk, x, y, bl, bm, h, bn, bo, c0, ap, n, z, c1, c2, bp int32
	var bq, br, bs, bt, e, g, bu, bv, bw, bx, by, bz, c3, c4, c5, c6 int32
	var c7, c8, c9, A, da, db, K, bA, bB, bC, bD, bE, bF, dc, bG, dd int32
	var bH, de, df, k, bI, bJ, bK, dg, dh, di, dj, dk, dl, dm, o, bL int32
	var bM, dn, bN, do, bO, dp, dq, bP, bQ, bR, bS, L, bT, bU, bV, B int32
	var aq, ar, as, bW, bX, bY, bZ, b0, b1, dr, b2, b3, ds, dt, du, b4 int32
	var b5, b6, b7, at, au, av, N, aw, ax, b8, b9, O, P, Q, R, S int32
	var ca, cb, T, U, p, V, cc, cd, ce, cf, W, X, Y, cg, Z, aa int32
	var ch, C, ci, cj, ck, cl, cm, D, ab, cn, co, ac, cp, cq, cr, E int32
	var dv int64
	_, _, _, _, _, _, _ = cy, cD, cW, cZ, c7, dk, du
	ay = 0
	cs = m.G0
	b = cs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ct = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	if l3 == ay {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 69488
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 107423
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, H+106803, b+80)
	a = m.M
a:
	cr = m.G1
	Fn780(m, cr+69461, 1791, cr+2244)
	a = m.M
	E = 0
b:
	m.G0 = b + 144
	return E
r:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		E = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		E = D
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		E = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto b
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if C == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = ch
	ab = ci
	goto r
c:
	ch = 0
	C = Z
	ci = aa
	goto t
d:
	cg = m.G1
	Fn780(m, cg+69461, W, cg+2244)
	a = m.M
	Z = X
	aa = Y
	goto c
h:
	W = 1800
	X = 0
	Y = f
	goto d
W:
	cf = m.G1
	Fn780(m, cf+69461, 1800, cf+2244)
	a = m.M
	Z = 0
	aa = f
	goto c
e:
	if p == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ce = m.G1
	Fn780(m, ce+69461, V, ce+2244)
	a = m.M
	Z = T
	aa = U
	goto c
v:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = P
	U = Q
	p = R
	V = S
	goto e
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if at == 0 {
		T = au
		U = av
		p = aw
		V = ax
		goto e
	}
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	goto v
y:
	at = b5
	au = 0
	av = f
	N = n
	aw = b6
	ax = b7
	goto w
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	dr = Fn1035(m)
	a = m.M
	if dr != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b2 = m.G1
	if n != 0 {
		goto Y
	}
	b3 = 29060
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2 + b3
	ds = m.G34
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, b2+55889, b+64)
	a = m.M
X:
	if n == 0 {
		goto W
	}
	b4 = 0
	b5 = b4
	b6 = b4
	b7 = 1800
	goto y
j:
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bY = m.G1
	Fn780(m, bY+69461, as, bY+2244)
	a = m.M
	Z = aq
	aa = ar
	goto c
C:
	B = k
	aq = e
	ar = g
	as = 1802
	goto j
k:
	bV = m.G1
	Fn780(m, bV+69461, 1799, bV+2244)
	a = m.M
	D = 0
	ab = f
	goto r
l:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G32
	if cH == cI {
		goto aa
	}
	aM = b + 140
	t = i
	q = 0
	aN = -2147483648
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	c = Fn772(m, t, aM, aN)
	a = m.M
	if q == aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c == 0 {
		goto k
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, aj, cK)
	a = m.M
	if u == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		j = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
	j = u
E:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G32
	if cO == cP {
		goto ad
	}
	a1 = b + 140
	v = j
	r = 0
	a2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	d = Fn772(m, v, a1, a2)
	a = m.M
	if r == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if d == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G13
	if a7 == cQ {
		goto af
	}
	cR = m.G11
	if a7 != cR {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != 2 {
		w = a8
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		bb = a9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cS
ah:
	am = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc <= 1073741823 {
		bj = I
		ao = am
		bk = bc
		goto H
	}
	x = I
	y = am
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		e = x
		g = y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		br = d
		bs = x
		bt = y
		goto J
	}
	e = x
	g = y
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto ak
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+71830, b)
	a = m.M
al:
	O = c
	P = e
	Q = g
	R = 0
	S = 1801
	goto v
am:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto an
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aG, cF)
	a = m.M
	if cG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aH = Fn783(m, ag)
	a = m.M
	if aH == 0 {
		goto k
	}
	i = aH
	goto l
ao:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
ap:
	aC = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if s == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	i = s
	goto l
p:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	f = G
	goto o
q:
	af = 0
	cu = m.G1
	cv = Fn927(m, l3, l1+l2<<2, b+136, af, b+132, l2, ad, cu+69488, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cv < af {
		goto ao
	}
	if l2 != 0 {
		f = l
		goto o
	}
	if l != 0 {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F + 69488
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F + 107423
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+106803, b+112)
	a = m.M
	goto a
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	goto q
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto L
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	aM = b + 136
	t = ah
	q = ai
	aN = 1
	goto ab
ac:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto au
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cN == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aW = Fn783(m, aj)
	a = m.M
	if aW == 0 {
		goto h
	}
	j = aW
	goto E
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	a1 = b + 136
	v = ak
	r = al
	a2 = 2
	goto ae
J:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bs
	g = bt
	goto f
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	n = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto ay
	}
	bZ = 0
	goto z
O:
	B = d
	aq = 0
	ar = f
	as = 1800
	goto j
ag:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ax
	}
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 1
	x = bj
	y = ao
	goto I
az:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= bi {
		x = J
		y = an
		goto I
	}
	bj = J
	ao = an
	bk = bi
	goto H
G:
	if w < 3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cT = m.G1
	cU = m.G34
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+106887, b+32)
	a = m.M
	goto O
af:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd == 2 {
		goto az
	}
	w = bd
	goto G
aB:
	be = 0
	if w < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 29060
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + bg
	cX = m.G34
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, bf+55889, b+48)
	a = m.M
aC:
	B = d
	aq = be
	ar = f
	as = 1800
	goto j
aD:
	bg = 107423
	goto aE
ay:
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		bZ = 1
		goto z
	}
	c1 = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c2 = Fn1038(m, c1, 2)
	a = m.M
	if !(0 <= c2) {
		b5 = z
		b6 = h
		b7 = 1800
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		e = n
		g = z
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		e = n
		g = z
		goto f
	}
	br = h
	bs = n
	bt = z
	goto J
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	K = m.Env.PyObject_VectorcallMethod(m, db, b+136, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if K != 0 {
		goto aG
	}
	W = 1801
	X = e
	Y = g
	goto d
ak:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	A = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	if A != 0 {
		goto aF
	}
	goto al
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[6])))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bH == 0 {
		goto aH
	}
	de = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	k = de
aI:
	if k != 0 {
		goto aJ
	}
	W = 1802
	X = e
	Y = g
	goto d
aH:
	df = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	k = df
	goto aI
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bJ == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK != 0 {
		goto aL
	}
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = m.G1
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+71830, b+16)
	a = m.M
	goto C
aL:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[5])))
	o = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, dm)
	a = m.M
	if o == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[6])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bO == 0 {
		goto aM
	}
	dp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dp
aN:
	bQ = 0
	if bQ <= bP {
		goto aO
	}
	at = 0
	au = e
	av = g
	N = o
	aw = bQ
	ax = 1802
	goto w
aM:
	dq = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dq
	goto aN
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		W = 1803
		X = e
		Y = g
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	ch = L
	C = e
	ci = g
	goto t
Y:
	b3 = 107423
	goto Z
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cA, b, cB, ap, aq, aL, cC, cD, q, T, cE, cF, cG, U, aM int32
	var c, aN, cH, aO, cI, aP, cJ, V, cK, cL, cM, aQ, aR, cN, r, aS int32
	var W, aT, ar, aU, aV, X, I, cO, aW, aX, aY, aZ, Y, cP, a0, a1 int32
	var cQ, as, a2, at, cR, i, Z, au, aa, s, ab, a3, a4, cS, ac, a5 int32
	var ad, ae, af, cT, a6, cU, a7, cV, a8, cW, av, aw, ax, ay, a9, cX int32
	var ba, bb, cY, bc, h, cZ, bd, c0, be, c1, c2, t, bf, bg, bh, bi int32
	var az, bj, bk, aA, bl, bm, bn, bo, c3, u, c4, c5, c6, j, bp, bq int32
	var br, bs, c7, c8, bt, c9, da, bu, bv, bw, bx, by, db, bz, dc, bA int32
	var dd, de, f, bB, df, dg, bC, bD, bE, bF, bG, ag, dh, bH, di, aB int32
	var ah, ai, aj, bI, ak, d, J, k, g, dj, dk, bJ, dl, aC, bK, aD int32
	var bL, bM, aE, aF, bN, bO, dm, dn, do, bP, bQ, bR, bS, dp, dq, A int32
	var bT, bU, dr, bV, bW, bX, aG, bY, bZ, B, b0, b1, ds, dt, b2, b3 int32
	var b4, e, al, b5, b6, aH, du, b7, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, am, l, b8, dG, dH, b9, dI, ca, p, cb, cc, dJ, cd int32
	var dK, dL, dM, aI, ce, cf, aJ, cg, ch, v, w, x, y, ci, cj, K int32
	var L, N, O, ck, cl, cm, cn, co, cp, C, D, E, F, G, H, cq int32
	var cr, n, o, cs, z, P, Q, an, ct, cu, cv, cw, ao, cx, cy, cz int32
	var R, S int32
	var dN int64
	_, _, _ = cG, cM, cQ
	aK = 0
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cB = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	if l3 == aK {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 107423
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+106803, b)
	a = m.M
b:
	cz = m.G1
	Fn5307(m, cz+89646, 204, cz+1509)
	a = m.M
	R = b
	S = 0
c:
	m.G0 = R + 112
	return S
r:
	aS = 0
	if r == aS {
		goto s
	}
	W = 205
	aT = 0
	ar = m.Env.PyObject_Size(m, r)
	a = m.M
	if ar != -1 {
		goto P
	}
	v = r
	w = 0
	x = aT
	y = W
d:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		C = w
		D = x
		E = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj == 0 {
		cm = v
		cn = w
		co = x
		cp = y
		goto t
	}
	C = w
	D = x
	E = y
e:
	if D == 0 {
		n = C
		o = E
		goto a
	}
	F = C
	G = D
	H = E
h:
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		n = F
		o = H
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		n = F
		o = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = H
a:
	cs = m.G1
	Fn5307(m, cs+89646, o, cs+1509)
	a = m.M
	z = b
	P = n
	Q = aS
Q:
	an = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if an == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	if P == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ao == 0 {
		R = z
		S = Q
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cx {
		R = z
		S = Q
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy
	if cy != 0 {
		R = z
		S = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	R = z
	S = Q
	goto c
R:
	cN = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	r = cN
	goto r
S:
	if q == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cH = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[8])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aP == aN {
		goto R
	}
	cJ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	r = cJ
	goto r
p:
	if l2 != 1 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = U
	goto k
q:
	cC = m.G1
	cD = Fn5347(m, l3, l1+l2<<2, b+80, b+56, l2, ap, cC+89969)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cD < 0 {
		goto S
	}
	if l2 != 0 {
		c = q
		goto k
	}
	if q != 0 {
		c = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 107423
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+106803, b+32)
	a = m.M
	goto b
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	goto q
s:
	n = 0
	o = 205
	goto a
t:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	C = cn
	D = co
	E = cp
	goto e
l:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		C = L
		D = N
		E = O
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		C = L
		D = N
		E = O
		goto e
	}
	cm = K
	cn = L
	co = N
	cp = O
	goto t
P:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	X = ar
	I = b + 95
V:
	cO = m.G1
	aW = 100
	aX = base.I32_div_s(X, aW)
	aY = X - aX*aW
	aZ = aY >> 31
	Y = aY ^ aZ - aZ
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO+345728+Y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(I+-3))) = uint16(cP)
	a0 = I + -2
	if 198 < uint32(X+99) {
		X = aX
		I = a0
		goto V
	}
	a1 = I + -3
	cQ = base.B2i32(uint32(Y) < 10)
	if uint32(Y) < 10 {
		goto W
	}
	as = a1
X:
	a2 = b + 94 - as
	if -1 < ar {
		i = a2
		Z = as
		goto Y
	}
	if uint32(Y) < 10 {
		goto Z
	}
	at = I + -4
aa:
	cR = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cR)
	i = a2 + 1
	Z = at
Y:
	if i == 1 {
		goto ab
	}
	au = 0
	if au < i {
		goto ac
	}
	aa = au
ad:
	s = m.Env.PyUnicode_New(m, aa, int32(127))
	a = m.M
	if s != 0 {
		goto ae
	}
	n = au
	o = 205
	goto a
W:
	as = a0
	goto X
Z:
	at = a1
	goto aa
f:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[8])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto af
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	t = c1
ag:
	if t != 0 {
		goto ah
	}
	v = h
	w = 0
	x = aT
	y = W
	goto d
ab:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bc = m.Env.PyUnicode_FromOrdinal(m, cY)
	a = m.M
	if bc == 0 {
		goto s
	}
	h = bc
	goto f
ae:
	ab = aa - i
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a3&32 == 0 {
		goto ai
	}
	if a3&64 != 0 {
		goto aj
	}
	a4 = 28
ak:
	ac = s + a4
al:
	if ab < 1 {
		goto v
	}
	if ab == 0 {
		goto v
	}
	base.MemoryFill(m, ac, int32(32), ab)
v:
	if i < 1 {
		h = s
		goto f
	}
	a5 = i & 3
	if uint32(i) < 4 {
		aw = 0
		goto am
	}
	ad = 0
an:
	ae = ac + ab + ad
	af = Z + ad
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cT)
	a6 = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af+a6))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a6))) = uint8(cU)
	a7 = 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(af+a7))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(cV)
	a8 = 3
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(af+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a8))) = uint8(cW)
	av = ad + 4
	if i&2147483644 != av {
		ad = av
		goto an
	}
	if a5 == 0 {
		h = s
		goto f
	}
	aw = av
am:
	ax = ac + (aw + aa - i)
	ay = Z + aw
	a9 = a5
ao:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cX)
	ba = 1
	bb = a9 + -1
	if bb != 0 {
		ax = ax + ba
		ay = ay + ba
		a9 = bb
		goto ao
	}
	h = s
	goto f
ac:
	aa = i
	goto ad
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ac = cS
	goto al
aj:
	a4 = 20
	goto ak
af:
	c2 = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	t = c2
	goto ag
ah:
	bf = m.Env.PyObject_Size(m, t)
	a = m.M
	if bf == -1 {
		v = h
		w = 0
		x = t
		y = W
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if bf == 1 {
		goto ap
	}
	bi = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[9])))
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bj {
		u = az
		goto x
	}
	bm = bj
	bn = az
	bo = bi + 953360
aq:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	u = c3
x:
	c4 = m.G5
	if u != c4 {
		j = u
		goto ar
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[10])))
	j = c6
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
as:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = Fn5356(m, b+80, 4, c9+da+19, bt<<25>>31+int32(uint32(bt)>>2)&7)
	a = m.M
	if bu != 0 {
		goto at
	}
	v = h
	w = 0
	x = j
	y = W
	goto d
ap:
	bk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[13])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		u = aA
		goto x
	}
	bm = bl
	bn = aA
	bo = bk + 952912
	goto aq
at:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	db = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[8])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bA == 0 {
		goto au
	}
	dd = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	f = dd
av:
	if f != 0 {
		goto aw
	}
	n = 0
	o = 206
	goto a
au:
	de = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	f = de
	goto av
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = m.G11
	if bB == df {
		goto ax
	}
	dg = m.G13
	if bB != dg {
		goto ay
	}
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC <= 1073741823 {
		goto az
	}
	ak = 0
	d = f
	J = 0
m:
	k = ak
	g = 0
n:
	if J != 0 {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj != dk {
		goto aB
	}
	if bJ <= k {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dl+k<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bK < 1073741824 {
		bM = bK
		aE = aC
		goto B
	}
	aF = aC
C:
	e = aF
	al = k + 1
aC:
	if g == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = m.G33
	if aH != du {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b7 + 1
	l = e
D:
	b8 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	b9 = 3
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	p = Fn5356(m, b+68, b9, dI+b9, ca<<25>>31+int32(uint32(ca)>>2)&7)
	a = m.M
	if p != 0 {
		goto aE
	}
	K = l
	L = e
	N = d
	O = 207
	goto l
E:
	if 1073741823 < aB {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	bI = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = ah
	d = ai
	J = aj
	goto m
ay:
	bF = 0
	bG = 206
	ag = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ag != 0 {
		goto aF
	}
	K = f
	L = bF
	N = 0
	O = bG
	goto l
az:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	bE = 0
	aB = bD
	ah = bE
	ai = f
	aj = bE
	goto E
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+112))
	if bH == 0 {
		K = f
		L = bF
		N = ag
		O = bG
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = di
	ah = -1
	ai = ag
	aj = bH
	goto E
g:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aG:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dq, b+60, int32(-2147483647), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if A != 0 {
		goto aH
	}
	n = g
	o = 208
	goto a
aA:
	bN = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bN != 0 {
		e = bN
		al = k
		goto aC
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto g
	}
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = Fn5359(m, bO, dn)
	a = m.M
	if do != 0 {
		goto aI
	}
	F = g
	G = d
	H = 206
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
	aF = aE
	goto C
aB:
	if bJ <= k {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bL {
		aF = aD
		goto C
	}
	bM = bL
	aE = aD
	goto B
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = m.Env.PyNumber_InPlaceAdd(m, dr, A)
	a = m.M
	if bV == 0 {
		F = g
		G = A
		H = 208
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	b2 = m.Env.PyObject_VectorcallMethod(m, dt, b+60, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if b2 != 0 {
		z = b
		P = g
		Q = b2
		goto Q
	}
	n = g
	o = 209
	goto a
aD:
	dv = m.G27
	if aH != dv {
		goto aK
	}
	dw = m.G27
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	am = dy
K:
	if am != 0 {
		l = am
		goto D
	}
	F = e
	G = d
	H = 207
	goto h
aK:
	dz = m.G25
	if aH == dz {
		dA = m.G25
		dB = *(*int32)(unsafe.Add(a, uint32(dA)+44))
		dC = m.T0[dB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		am = dC
		goto K
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[18])))
	dF = m.Env.PyObject_Format(m, e, dE)
	a = m.M
	am = dF
	goto K
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == dJ {
		goto aL
	}
	dK = m.G5
	if cd != dK {
		goto aM
	}
aL:
	dL = m.Env.PyNumber_InPlaceAdd(m, cd, p)
	a = m.M
	aI = dL
aN:
	if aI != 0 {
		goto aO
	}
	v = p
	w = e
	x = d
	y = 207
	goto d
aM:
	dM = Fn5357(m, b+108, p)
	a = m.M
	aI = dM
	goto aN
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cg {
		k = al
		g = e
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ch
	if ch != 0 {
		k = al
		g = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	k = al
	g = e
	goto n
}
func Fn5492(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[19])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[20]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[21]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[22]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88571, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 18815
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58132
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79590, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[23]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107423, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107423, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347120+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347168+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+954148+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[26])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[27])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[28])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[29])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[30])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[31])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[32])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[33])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[34])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[35])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[37])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[19])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[20])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[39])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[20])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[19])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[19]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[19])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+101461)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+18815)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+18815, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[28])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[28])))
	v = Fn5493(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[20])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1347, bA+18810, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+18810)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[38])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[38]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1347, bI+18810, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[39])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[40])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[38]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[39])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[39]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5497(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[41])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[41]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[42]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[43]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88571, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 46346
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58132
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79590, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[45]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107423, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107423, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347296+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347344+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+954260+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[49])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[50])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[52])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[53])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[54])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[56])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[57])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[59])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[41])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[42])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[60])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[61])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[42])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[41]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[41])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+104245)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+46346)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+46346, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[42])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[50])))
	v = Fn5498(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[55])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+2504, bA+46341, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+46341)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[60])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[60]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[61]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+2504, bI+46341, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[61])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[62])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[62]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[61])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[61]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5502(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88571, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 13516
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58132
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79590, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[67]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107423, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[68]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107423, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[69]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347472+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347520+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+954372+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[70])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[71])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[72])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[74])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[75])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[76])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[77])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[78])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[79])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[80])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[81])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[75])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[63])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[64])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[82])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[83])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[63])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+100721)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+13516)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[63])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+13516, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[72])))
	v = Fn5503(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[64])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[77])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1112, bA+13511, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+13511)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[82])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[82]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[83]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1112, bI+13511, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[84])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[84]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[82]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[83])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[83])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[83]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5507(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[85])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[86]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[88]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88571, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 7709
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58132
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79590, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[89]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107423, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[90]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107423, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[91]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347664+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347712+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+954484+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[93])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[95])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[96])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[97])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[98])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[99])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[101])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[102])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[103])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[85])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[86])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[104])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[86])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[85])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[85]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[85])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+100306)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+7709)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[85])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+7709, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[94])))
	v = Fn5508(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[86])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+969, bA+7704, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+7704)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[104])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+969, bI+7704, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[105])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[106])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[105])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[105])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[105]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn6082(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, e, cd, aC, ce, cf, cg, aD, aE, I, J, aF, aG, aH, aI, aJ int32
	var aK, Y, ch, ci, cj, ck, Z, aL, aa, aM, cl, aN, ab, cm, ac, cn int32
	var aO, ad, aP, aQ, ae, aR, aS, af, K, ag, ah, aT, co, aU, aV, L int32
	var cp, N, cq, aW, g, h, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ai, c3, c4, c5 int32
	var c6, aj, c7, c8, aX, c9, da, aY, db, dc, n, aZ, dd, a0, x, de int32
	var df, dg, a1, a2, a3, a4, a5, dh, di, o, a6, dj, a7, y, dk, dl int32
	var dm, a8, a9, ba, bb, z, bc, bd, dn, do, dp, be, bf, p, bg, bh int32
	var A, q, r, bi, bj, O, bk, bl, bm, c, b, dq, dr, ds, dt, du int32
	var D, E, dv, P, bn, dw, Q, ak, F, al, am, an, dx, dy, dz, dA int32
	var dB, bo, bp, ao, bq, dC, R, br, j, ap, s, bs, i, bt, bu, aq int32
	var bv, bw, bx, by, bz, bA, dD, dE, bB, bC, bD, B, d, C, S, bE int32
	var bF, bG, bH, bI, bJ, dF, t, T, bK, bL, dG, k, bM, dH, U, ar int32
	var G, as, at, au, dI, bN, bO, H, av, dJ, aw, bP, bQ, bR, u, dK int32
	var dL, bS, ax, ay, dM, l, V, az, W, bT, bU, aA, v, bV, bW, bX int32
	var bY, bZ, dN, dO, b0, dP, b1, b2, f, dQ, dR, b3, w, dS, b4, b5 int32
	var b6, b7, b8, dT, X, dU, b9, ca, dV, dW, cb, aB int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = cl, dE, dS
	cc = m.G0
	e = cc - 240
	m.G0 = e
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[107])))
	if aC == 0 {
		goto B
	}
	if aC != l0 {
		goto C
	}
	aB = 0
n:
	m.G0 = e + 240
	return aB
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
D:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[107]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[108]))) = I
	J = 0
	if I == J {
		p = J
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
E:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[109]))) = aH
	if aH == 0 {
		p = J
		goto e
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110]))) = aJ
	if aJ == 0 {
		p = J
		goto e
	}
	aK = 0
	Y = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	cj = m.Env.PyObject_SetAttrString(m, ch, Y+88571, ci)
	a = m.M
	if cj < aK {
		p = aK
		goto e
	}
	ck = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(e+aL))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 15758
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58132
	aM = e + 32
	cl = m.Env.PyOS_snprintf(m, aM, int32(200), aa+79590, e)
	a = m.M
	aN = 1
	ab = 0
	cm = m.Env.PyErr_WarnEx(m, ab, aM, aN)
	a = m.M
	if cm < ab {
		c = ab
		b = aN
		goto a
	}
F:
	ac = 0
	cn = m.G1
	aO = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[111]))) = aO
	if aO == ac {
		p = ac
		goto e
	}
	ad = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+107423, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[112]))) = aQ
	if aQ == ad {
		p = ad
		goto e
	}
	ae = 0
	aR = m.G1
	aS = m.Env.PyUnicode_FromStringAndSize(m, aR+107423, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[113]))) = aS
	if aS == ae {
		c = ae
		b = 1
		goto a
	}
	af = 0
	K = af
	ag = af
	ah = af
G:
	aT = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aT+377760+K))))
	aU = co & 31
	aV = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aT+377808+ag, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	if L == aV {
		N = L
		goto o
	}
	if uint32(ah) < 2 {
		N = L
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = cp
o:
	if N == 0 {
		goto H
	}
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+960996+K+24))) = N
	aW = ah + 1
	if aW != 12 {
		K = K + 4
		ag = ag + aU
		ah = aW
		goto G
	}
	g = 0
	h = 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[114])))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = g
		b = h
		goto a
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[115])))
	cw = m.Env.PyObject_Hash(m, cv)
	a = m.M
	if cw == -1 {
		c = g
		b = h
		goto a
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[116])))
	cz = m.Env.PyObject_Hash(m, cy)
	a = m.M
	if cz == -1 {
		c = g
		b = h
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[117])))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		c = g
		b = h
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[118])))
	cF = m.Env.PyObject_Hash(m, cE)
	a = m.M
	if cF == -1 {
		c = g
		b = h
		goto a
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[119])))
	cI = m.Env.PyObject_Hash(m, cH)
	a = m.M
	if cI == -1 {
		c = g
		b = h
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[120])))
	cL = m.Env.PyObject_Hash(m, cK)
	a = m.M
	if cL == -1 {
		c = g
		b = h
		goto a
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[121])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[122])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[123])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[124])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[126])))
	if c2 == 0 {
		goto I
	}
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[107])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[118])))
	c6 = m.Env.PyObject_SetAttr(m, c3, c4, c5)
	a = m.M
	if c6 < 0 {
		goto f
	}
I:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyDict_GetItemString(m, aj, c7+15758)
	a = m.M
	if c8 != 0 {
		goto J
	}
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	da = m.Env.PyDict_SetItemString(m, aj, aX+15758, c9)
	a = m.M
	if da < 0 {
		goto f
	}
J:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[125])))
	n = Fn6083(m, dc, e+32)
	a = m.M
	if n == 0 {
		goto f
	}
	aZ = 1
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[116])))
	x = Fn6084(m, n, a0)
	a = m.M
	if x == 0 {
		bg = n
		bh = aZ
		goto p
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[108])))
	dg = m.Env.PyDict_SetItem(m, df, a0, x)
	a = m.M
	if dg < 0 {
		A = n
		q = aZ
		r = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[125])))
	o = Fn6083(m, di, e+32)
	a = m.M
	if o != 0 {
		goto K
	}
	c = 1
	b = 2
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[107])))
	if dr == 0 {
		goto L
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[108])))
	if c^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[127])))
	if E == 0 {
		goto h
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[128])))
	if P < 1 {
		goto s
	}
	bn = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(E+bn<<3)+4))
	if dw < b {
		goto h
	}
	if P == 1 {
		goto s
	}
	Q = 0
	ak = bn
M:
	F = int32(uint32(ak-Q)>>1) + Q
	al = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+4))
	if b < al {
		am = Q
		an = F
		goto N
	}
	if b <= al {
		ao = F
		goto O
	}
	am = F + 1
	an = ak
N:
	if am < an {
		Q = am
		ak = an
		goto M
	}
	bo = F
	bp = al
P:
	ao = bo + base.B2i32(bp < b)
O:
	if P <= ao {
		goto h
	}
	bq = E + ao<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if dC != b {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = br + 1
	f = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[108])))
	b3 = 0
	w = m.Env.PyFrame_New(m, D, f, dR, b3)
	a = m.M
	if w == b3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = b
	dS = m.Env.PyTraceBack_Here(m, w)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if w == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto c
	}
	b8 = w
R:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[107]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[107])))
	if dW != 0 {
		goto S
	}
	cb = -1
T:
	aB = cb
	goto n
C:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+100887)
	a = m.M
	aB = -1
	goto n
f:
	bm = 1
	c = bm
	b = bm
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	O = 1
	if r == 0 {
		c = O
		b = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		c = O
		b = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		c = O
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = O
	b = q
	goto a
p:
	A = bg
	q = bh
	r = 0
	goto g
e:
	c = p
	b = 1
	goto a
H:
	p = 0
	goto e
K:
	a6 = 2
	dj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[117])))
	y = Fn6084(m, o, a7)
	a = m.M
	if y == 0 {
		bg = o
		bh = a6
		goto p
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	dm = m.Env.PyDict_SetItem(m, dl, a7, y)
	a = m.M
	if dm < 0 {
		A = o
		q = a6
		r = y
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto f
	}
	bc = 0
	bd = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[108])))
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[122])))
	dp = m.Env.PyDict_SetItem(m, dn, do, z)
	a = m.M
	if !(bc <= dp) {
		A = z
		q = 1
		r = bc
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ap
	if j == ap {
		goto U
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + 1
V:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
x:
	bu = m.G1
	aq = m.Env.PyCode_NewEmpty(m, bu+1155, bu+15753, b)
	a = m.M
	if aq != 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA == 0 {
		b8 = i
		goto R
	}
	goto c
s:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = 0
	bp = dB
	goto P
L:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+15753)
	a = m.M
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = j
	if S == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	dF = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[127])))
	if t != 0 {
		goto X
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127]))) = T
	*(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[128]))) = 274877906945
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	f = d
	goto b
U:
	bB = 0
	bC = m.G1
	bD = m.Env.PyCode_NewEmpty(m, bC+1155, bC+15753, b)
	a = m.M
	if bD == bB {
		goto c
	}
	B = bB
	d = bD
	C = ap
	goto i
W:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == i {
		B = i
		d = aq
		C = s
		goto i
	}
	dE = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	B = i
	d = aq
	C = s
	goto i
X:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[128])))
	if k < 1 {
		goto A
	}
	bM = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(t+bM<<3)+4))
	if dH < b {
		u = k
		goto m
	}
	if k == 1 {
		goto A
	}
	U = 0
	ar = bM
Y:
	G = int32(uint32(ar-U)>>1) + U
	as = *(*int32)(unsafe.Add(a, uint32(t+G<<3)+4))
	if b < as {
		at = U
		au = G
		goto Z
	}
	if b <= as {
		H = G
		goto aa
	}
	at = G + 1
	au = ar
Z:
	if at < au {
		U = at
		ar = au
		goto Y
	}
	bN = G
	bO = as
ab:
	H = bN + base.B2i32(bO < b)
aa:
	if k <= H {
		u = H
		goto m
	}
	av = t + H<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dJ != b {
		u = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		f = d
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	if bR != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = d
	goto b
m:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[129])))
	if k != dL {
		l = k
		V = t
		goto ad
	}
	bS = k + 64
	ax = m.Env.PyMem_Realloc(m, t, bS<<3)
	a = m.M
	if ax == 0 {
		f = d
		goto b
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[129]))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[127]))) = ax
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	l = dM
	V = ax
ad:
	if l <= u {
		b0 = l
		goto ae
	}
	az = (l - u) & 3
	if az == 0 {
		aA = l
		goto af
	}
	W = l<<3 + V + -8
	bT = az
ag:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	bU = bT + -1
	if bU != 0 {
		W = W + -8
		bT = bU
		goto ag
	}
	aA = l - az
af:
	if 4294967292 < uint32(u-l) {
		goto ah
	}
	v = aA<<3 + V + -32
	bV = aA
ai:
	bW = v + 24
	dY = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = dY
	bX = v + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(bX)))
	bY = v + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = d0
	*(*int64)(unsafe.Add(a, uint32(bW))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = d1
	bZ = bV + -4
	if u < bZ {
		v = v + -32
		bV = bZ
		goto ai
	}
ah:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[128])))
	b0 = dO
ae:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[128]))) = b0 + 1
	b1 = V + u<<3
	*(*int32)(unsafe.Add(a, uint32(b1))) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	f = d
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = 0
	bO = dI
	goto ab
S:
	cb = 0
	goto T
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, av, cj, L, aw, aa, ax, ab, ay, ac, ck, cl, ad, az, ae int32
	var aA, N, cm, cn, co, af, cp, cq, aB, ag, ah, aC, cr, aD, aE, ai int32
	var w, x, cs, ct, cu, cv, aF, aG, cw, cx, aj, cy, A, aH, aI, cz int32
	var cA, cB, aJ, k, cC, cD, ak, al, aK, aL, aM, aN, B, aO, y, aP int32
	var aQ, h, aR, aS, aT, aU, aV, aW, cE, am, cF, C, aX, aY, cG, cH int32
	var cI, aZ, z, a0, cJ, cK, c, a1, a2, a3, a4, a5, a6, cL, cM, cN int32
	var cO, cP, cQ, an, a7, cR, ao, cS, D, a8, a9, cT, cU, cV, ba, l int32
	var cW, bb, cX, bc, cY, cZ, d, bd, be, bf, bg, c0, ap, c1, E, bh int32
	var bi, c2, c3, c4, bj, n, c5, bk, c6, bl, c7, c8, o, u, bm, bn int32
	var c9, bo, da, bp, db, dc, e, bq, br, bs, bt, dd, de, i, bu, bv int32
	var df, dg, bw, bx, by, dh, O, aq, bz, g, di, bA, dj, dk, ar, bB int32
	var dl, dm, dn, do, as, bC, F, bD, bE, bF, bG, dp, dq, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, P, p, q, f int32
	var j, r, s, bW, at, bX, bY, bZ, b0, b1, Q, R, S, T, b2, b3 int32
	var G, v, U, b4, b5, b6, au, H, I, b7, b8, t, V, b9, ca, W int32
	var cb, cc, J, X, dr, ds, dt, Y, cd, ce, Z, cf, cg, ch, K int32
	var du int64
	_, _ = co, dt
	ci = m.G0
	b = ci - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	du = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto r
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 56794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 29060
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, N+106803, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	ch = m.G1
	Fn6255(m, ch+56757, 2308, ch+2714)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 56794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29060
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, X+106803, b+32)
	a = m.M
	goto c
Y:
	J = w + 2
	goto b
Z:
	J = w + 3
	goto b
f:
	aG = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aj, cy)
	a = m.M
	if A == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		k = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	k = A
t:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G32
	if cC == cD {
		goto ab
	}
	B = k
	aO = b + 68
	y = 0
	aP = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aQ = 0
	h = Fn6235(m, B, aO, aP, aQ)
	a = m.M
	if y == aQ {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
ad:
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[132])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cE, am, cF)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		z = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	z = C
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	a0 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		goto g
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[137])))
	if cM == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+87)))
	if cO&16 != 0 {
		goto z
	}
	cP = m.G12
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = 0
	Fn6291(m, cQ, an, an, an)
	a = m.M
	bO = 2310
af:
	bP = m.G1
	Fn6255(m, bP+56757, bO, bP+2714)
	a = m.M
	H = 0
	I = c
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		t = H
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		t = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = H
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = t
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		K = t
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		K = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = t
	goto e
B:
	aB = (2 - l2) & 3
	if aB == 0 {
		ai = l2
		goto ag
	}
	ag = l2
	ah = b + 56 + l2<<2
	aC = aB
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cr == 0 {
		J = ag
		goto b
	}
	aD = ag + 1
	aE = aC + -1
	if aE != 0 {
		ag = aD
		ah = ah + 4
		aC = aE
		goto ah
	}
	ai = aD
ag:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = ai
	x = b + 56 + ai<<2
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if cs == 0 {
		J = w
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ct != 0 {
		goto aj
	}
	J = w + 1
	goto b
V:
	af = 0
	cp = m.G1
	cq = Fn6687(m, l3, aw, b+64, af, b+56, l2, L, cp+56794, af)
	a = m.M
	if cq < af {
		goto c
	}
	goto B
r:
	if l2 != 2 {
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	ck = m.G1
	cl = Fn6687(m, l3, aw, b+64, ac, b+56, l2, L, ck+56794, ac)
	a = m.M
	if cl < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto s
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cu == 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cv == 0 {
		goto Z
	}
	aF = w + 4
	if aF != 2 {
		w = aF
		x = x + 16
		goto ai
	}
	goto f
i:
	if v == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	b6 = m.G1
	Fn6255(m, b6+56757, U, b6+2714)
	a = m.M
	au = 0
	if G == au {
		t = au
		goto h
	}
	H = au
	I = G
	goto A
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		G = R
		v = S
		U = T
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		G = R
		v = S
		U = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
	v = S
	U = T
	goto i
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto n
	}
	at = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bY = at
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX
ao:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if p == 0 {
		G = q
		v = r
		U = s
		goto i
	}
	Q = p
	R = q
	S = r
	T = s
	goto C
D:
	P = 0
	p = P
	q = P
	f = h
	j = P
	r = P
	s = 2309
	goto a
E:
	bV = 0
	p = bV
	q = c
	f = d
	j = bT
	r = bV
	s = bU
	goto a
F:
	bT = 0
	bU = 2311
	goto E
G:
	bS = 0
	p = bR
	q = c
	f = d
	j = bS
	r = bS
	s = u
	goto a
g:
	bQ = m.G1
	Fn6255(m, bQ+56757, 2309, bQ+2714)
	a = m.M
	t = 0
	goto h
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aI, cA)
	a = m.M
	if cB == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn6258(m, aj)
	a = m.M
	if aJ == 0 {
		goto g
	}
	k = aJ
	goto t
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	B = ak
	aO = b + 64
	y = al
	aP = 2
	goto ac
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aY, cH)
	a = m.M
	if cI == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn6258(m, am)
	a = m.M
	if aZ == 0 {
		goto D
	}
	z = aZ
	goto v
z:
	a7 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[132])))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ao, cS)
	a = m.M
	if D == 0 {
		goto at
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		l = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
	l = D
I:
	cW = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[139])))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bc == 0 {
		goto au
	}
	cY = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	d = cY
av:
	if d != 0 {
		goto aw
	}
	Q = l
	R = c
	S = 0
	T = 2311
	goto C
p:
	bO = 2311
	goto af
at:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a9, cU)
	a = m.M
	if cV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn6258(m, ao)
	a = m.M
	if ba == 0 {
		goto p
	}
	l = ba
	goto I
au:
	cZ = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	d = cZ
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[132])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[138])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		n = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	n = E
K:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[139])))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, n, bk)
	a = m.M
	o = c7
aB:
	u = 2311
	if o == 0 {
		bR = n
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	c9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[140])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bp == 0 {
		goto aC
	}
	db = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, o, bo)
	a = m.M
	e = db
aD:
	if e == 0 {
		bT = o
		bU = u
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aE:
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if i == 0 {
		bR = e
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G13
	if df != dg {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw <= 1073741823 {
		goto aG
	}
	g = i
q:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bA == 0 {
		goto aH
	}
	dj = m.G1
	dk = m.Env.Py_EnterRecursiveCall(m, dj+14034)
	a = m.M
	if dk == 0 {
		goto aI
	}
	p = e
	q = c
	f = d
	j = 0
	r = g
	s = u
	goto a
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aJ
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn6258(m, ap)
	a = m.M
	if bj == 0 {
		goto F
	}
	n = bj
	goto K
aA:
	c8 = m.Env.PyObject_GetAttr(m, n, bk)
	a = m.M
	o = c8
	goto aB
aC:
	dc = m.Env.PyObject_GetAttr(m, o, bo)
	a = m.M
	e = dc
	goto aD
O:
	if 1073741823 < aq {
		g = O
		goto q
	}
	bz = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		g = O
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = O
	goto q
aF:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by != 0 {
		goto aK
	}
	p = e
	q = c
	f = d
	j = i
	r = 0
	s = u
	goto a
aG:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	O = i
	aq = bx
	goto O
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	O = by
	aq = dh
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if bH != 0 {
		H = bH
		I = c
		goto A
	}
	goto p
aH:
	as = 0
	bC = m.Env.PyObject_Call(m, e, g, as)
	a = m.M
	if bC == as {
		p = e
		q = c
		f = d
		j = as
		r = g
		s = u
		goto a
	}
	F = bC
	goto P
aI:
	ar = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, e, g, ar)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		F = bB
		goto P
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl != 0 {
		p = e
		q = c
		f = d
		j = ar
		r = g
		s = u
		goto a
	}
	dm = m.G1
	dn = m.G24
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	m.Env.PyErr_SetString(m, do, dm+53319)
	a = m.M
	p = e
	q = c
	f = d
	j = ar
	r = g
	s = u
	goto a
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aM, b, P, D, E, Q, F, R, G, S, H, aN, aO, T, aP int32
	var U, aQ, V, r, aR, I, aS, s, W, J, K, X, L, Y, aT, Z int32
	var aU, aa, l, aV, ab, ac, aW, aX, aY, g, ad, t, N, O, ae, aZ int32
	var af, ag, i, a0, a1, ah, ai, aj, ak, al, c, am, an, ao, u, d int32
	var ap, a2, a3, a4, aq, a5, a6, a7, n, ar, a8, a9, ba, bb, e, o int32
	var p, as, at, j, k, au, f, h, av, aw, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, y, bc, bd, be, z, aE, aF, A, aG, aH, B, aI int32
	var aJ, aK, q int32
	var bf, bg, aL int64
	_, _, _, _ = aV, aY, a0, be
	C = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62068
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ab = l + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto y
	}
	ac = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aK = m.G1
	Fn6255(m, aK+61997, 3692, aK+2714)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+106803, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[147]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+961620+ag<<2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(i))) = aL
	a0 = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
D:
	u = 3695
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = c
		k = u
		goto a
	}
	ap = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[149])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[151])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	e = Fn6233(m, n+820128, ar, a8, c, a9, ba, bb)
	a = m.M
	if e == ar {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
e:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		q = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = f
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto E
	default:
		goto v
	}
n:
	H = 0
	aN = m.G1
	aO = Fn6687(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62068, H)
	a = m.M
	if aO < H {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		r = T
		goto F
	}
	aP = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
G:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	r = V
F:
	if 1 < uint32(l2) {
		g = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aD = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		g = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if aS == 0 {
		aD = I
		goto q
	}
	g = r
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	aT = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
M:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto b
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	J = s
	goto t
w:
	ab = l + 8377
	goto x
y:
	ac = 2
	goto z
a:
	au = m.G1
	Fn6255(m, au+61997, k, au+2714)
	a = m.M
	f = 0
	h = j
	goto e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ah = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto A
	}
	ai = 3692
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		k = ai
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	k = ai
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		j = c
		k = u
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		j = c
		k = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	k = u
	goto a
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, am, bY, T, an, bZ, b0, d, u, ao, ap, b1, b2, b3, b4 int32
	var b5, aq, ar, U, b6, b7, b8, b9, V, as, ca, W, cb, v, at, au int32
	var cc, cd, ce, X, g, cf, cg, C, D, av, aw, ax, ay, w, r, az int32
	var aA, aB, ch, h, aC, aD, aE, aF, aG, aH, aI, aJ, aK, ci, i, aL int32
	var aM, j, cj, aN, aO, aP, c, ck, aQ, aR, k, aS, aT, aU, E, cl int32
	var aV, l, cm, F, Y, aW, aX, aY, aZ, s, x, a0, a1, Z, y, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, z, cn, aa, n, co, bb, ab, bc int32
	var ac, bd, cp, G, o, p, cq, cr, cs, ct, cu, cv, ad, H, cw, ae int32
	var q, cx, be, cy, bf, cz, cA, bg, cB, cC, cD, cE, af, I, bh, bi int32
	var bj, J, ag, bk, bl, bm, bn, bo, bp, cF, bq, cG, br, cH, cI, cJ int32
	var bs, cK, cL, cM, cN, t, bt, bu, bv, bw, cO, cP, bx, by, cQ, cR int32
	var K, cS, cT, cU, L, cV, bz, ah, ai, aj, A, e, bA, bB, bC, bD int32
	var cW, cX, cY, cZ, c0, ak, bE, bF, c1, al, bG, bH, bI, N, bJ, bK int32
	var O, bL, bM, P, bN, bO, bP, f, Q, bQ, bR, R, bS, bT, S, bU int32
	var bV, bW, B int32
	var c2 int64
	_, _, _ = b5, b9, cU
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	an = 0
	bZ = m.G1
	b0 = Fn7780(m, l3, l1+l2<<2, b+72, b+64, an, T, bZ+9263)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b0 < an {
		goto O
	}
	if d != 0 {
		goto P
	}
	ao = b + 72
Q:
	ap = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 9263
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, ap+96915, b+48)
	a = m.M
O:
	if d == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bW = m.G1
	Fn7703(m, bW+9240, 247, bW+2629)
	a = m.M
	B = 0
d:
	m.G0 = b + 96
	return B
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = f
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		B = f
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		B = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = f
	goto d
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bP = m.G1
	Fn7703(m, bP+9240, 250, bP+2629)
	a = m.M
	f = 0
	goto c
e:
	Fn7687(m, L)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7687(m, cV)
	a = m.M
	bz = m.G1
	Fn7703(m, bz+9240, 251, bz+2629)
	a = m.M
	Fn7795(m, z, b+84, b+92, b+88)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto k
	}
	e = Fn7736(m, c, A, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto k
	}
	cW = m.G26
	if e == cW {
		goto v
	}
	cX = m.G14
	if e == cX {
		goto v
	}
	cY = m.G5
	if e != cY {
		goto R
	}
v:
	cZ = m.G26
	ak = base.B2i32(e == cZ)
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if ak < 0 {
		goto k
	}
	if ak != 0 {
		goto T
	}
	c1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7725(m, c1, ah, ai, aj)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
k:
	Fn7798(m, z, o, G, p)
	a = m.M
	goto a
x:
	L = q
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 9263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29060
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, K+106803, b+16)
	a = m.M
	goto b
U:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	as = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[158])))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ca, W, cb)
	a = m.M
	if v == V {
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	g = v
X:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto Y
	}
	w = g
	r = 0
	az = b + 76
	aA = -2147483648
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aB = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[160])))
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
aa:
	aD = m.Env.PyObject_Vectorcall(m, w, az, aA, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	if aD == aK {
		goto a
	}
	ci = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[161])))
	j = m.Env.X_PyType_Lookup(m, aL, aM)
	a = m.M
	if j == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if aN != 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
A:
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[162])))
	k = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if k == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+136))
	if aT != 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aV = aS
	l = k
ag:
	cm = m.G32
	if aV == cm {
		goto ah
	}
	s = 0
	x = l
	a0 = b + 76
	a1 = -2147483648
ai:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	y = Fn7697(m, x, a0, a1, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	if s == Z {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if y == a6 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aa = cn
aj:
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto ak
	}
	co = m.G5
	if n != co {
		goto al
	}
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bb != 0 {
		aa = bb
		goto aj
	}
	ab = 0
	G = ab
	o = ab
	p = ab
am:
	cq = m.G5
	if u != cq {
		goto an
	}
	cr = m.G1
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+67586)
	a = m.M
	L = 0
	goto e
r:
	if l2 != 0 {
		goto s
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 9263
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, U+96915, b)
	a = m.M
	goto b
P:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u != 0 {
		goto U
	}
	ao = b + 72 | 4
	goto Q
V:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, au, cd)
	a = m.M
	if ce != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto a
E:
	X = Fn7705(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		goto a
	}
	g = X
	goto X
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Y:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	w = D
	r = C
	az = b + 72
	aA = 1
	goto Z
ab:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, aM)
	a = m.M
	goto a
ac:
	aP = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, j, i, aL)
	a = m.M
	if aP == 0 {
		goto a
	}
	c = aP
	goto A
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ad:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto n
ae:
	E = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, k, i, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aV = cl
	l = E
	goto ag
ah:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	s = Y
	x = F
	a0 = b + 72
	a1 = 1
	goto ai
al:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd + 1
au:
	cp = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	o = ac
	p = cp
	goto am
an:
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = m.G9
	if cu != cv {
		goto av
	}
	ad = m.Env.PyDict_Copy(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		q = ad
		goto H
	}
	L = 0
	goto e
H:
	cx = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[164])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bf == 0 {
		goto aw
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+14034)
	a = m.M
	if cA != 0 {
		goto I
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		I = bg
		goto J
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto I
	}
	cC = m.G1
	cD = m.G24
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+53319)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cw = m.G9
	ae = Fn7697(m, cw, b+76, -2147483647, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae == H {
		L = H
		goto e
	}
	q = ae
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(z)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = G
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	if J == ag {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	cF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[165])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if br != 0 {
		goto ax
	}
	cH = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	t = cH
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if t == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		f = I
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		f = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = I
	goto c
aw:
	af = m.Env.PyObject_Call(m, d, be, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		goto x
	}
	I = af
	goto J
ax:
	cI = m.G1
	cJ = m.Env.Py_EnterRecursiveCall(m, cI+14034)
	a = m.M
	if cJ != 0 {
		goto N
	}
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bs != 0 {
		t = bs
		goto L
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK != 0 {
		goto N
	}
	cL = m.G1
	cM = m.G24
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetString(m, cN, cL+53319)
	a = m.M
N:
	t = 0
	goto L
T:
	Fn7687(m, ah)
	a = m.M
	Fn7687(m, ai)
	a = m.M
	Fn7687(m, aj)
	a = m.M
	Fn7798(m, z, o, G, p)
	a = m.M
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		f = bG
		goto c
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	f = bI
	goto c
R:
	c0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ak = c0
	goto S
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, az, cv, S, aA, ae, aB, af, aC, cw, cx, ag, aD, ah, aE int32
	var T, cy, cz, cA, cB, cC, aF, ai, aj, aG, cD, aH, aI, ak, z, A int32
	var cE, cF, cG, cH, aJ, aK, h, c, cI, al, cJ, H, aL, aM, cK, cL int32
	var cM, aN, o, cN, aO, cO, aP, cP, cQ, w, aQ, aR, aS, aT, aU, aV int32
	var cR, cS, am, an, aW, aX, aY, aZ, a0, B, I, a1, a2, a3, a4, a5 int32
	var a6, a7, cT, cU, cV, cW, a8, cX, a9, cY, cZ, x, c0, ba, U, c1 int32
	var c2, c3, bb, e, bc, bd, c4, be, bf, V, c5, c6, c7, bg, i, c8 int32
	var bh, ao, c9, bi, da, db, s, ap, bj, bk, bl, bm, dc, W, dd, de int32
	var df, bn, t, bo, bp, aq, dg, dh, di, bq, br, dj, dk, dl, ar, as int32
	var at, au, bs, J, bt, bu, bv, bw, bx, by, dm, dn, K, bz, bA, bB int32
	var bC, bD, bE, bF, do, bG, dp, bH, dq, dr, d, bI, bJ, ds, dt, j int32
	var bK, bL, C, bM, bN, bO, du, dv, bP, bQ, bR, dw, av, X, bS, f int32
	var dx, bT, dy, dz, aw, bU, dA, dB, dC, dD, ax, bV, Y, bW, bX, bY int32
	var bZ, u, p, q, r, b0, b1, ay, b2, b3, b4, b5, y, D, E, F int32
	var G, b6, b7, L, N, O, P, b8, b9, ca, cb, cc, cd, k, l, n int32
	var ce, cf, cg, ch, ci, cj, g, ck, v, Z, cl, cm, aa, cn, co, Q int32
	var ab, dE, dF, dG, ac, cp, cq, ad, cr, cs, ct, R int32
	var dH int64
	_, _ = cA, dG
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	dH = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto p
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto q
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29060
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+106803, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ct = m.G1
	Fn8606(m, ct+14394, 335, ct+1614)
	a = m.M
	R = 0
g:
	m.G0 = b + 112
	return R
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 14413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29060
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ab+106803, b+32)
	a = m.M
	goto e
T:
	Q = z + 2
	goto d
U:
	Q = z + 3
	goto d
h:
	aK = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[168])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cI, al, cJ)
	a = m.M
	if H == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aL {
		o = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
	o = H
r:
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[170])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aP == 0 {
		goto W
	}
	cP = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	w = cP
X:
	if w != 0 {
		goto Y
	}
	bj = o
	bk = 0
	bl = 342
Z:
	bm = 0
	y = bj
	D = bm
	E = bm
	F = bk
	G = bl
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if F == 0 {
		k = D
		l = E
		n = G
		goto b
	}
	L = D
	N = E
	O = F
	P = G
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		k = L
		l = N
		n = P
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		k = L
		l = N
		n = P
		goto b
	}
	ca = L
	cb = N
	cc = O
	cd = P
aa:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	k = ca
	l = cb
	n = cd
b:
	if l == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		g = n
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		g = n
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		g = n
		goto a
	}
	ci = k
	cj = n
ab:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	g = cj
a:
	ck = m.G1
	Fn8606(m, ck+14394, g, ck+1614)
	a = m.M
	v = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		R = v
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		R = v
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		R = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	R = v
	goto g
u:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 64 + l2<<2
	aG = aF
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cD == 0 {
		Q = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ak
	A = b + 64 + ak<<2
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if cE == 0 {
		Q = z
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cF != 0 {
		goto af
	}
	Q = z + 1
	goto d
Q:
	cB = m.G1
	cC = Fn8707(m, l3, aA, b+80, b+64, l2, S, cB+14413)
	a = m.M
	if cC < 0 {
		goto e
	}
	goto u
p:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cw = m.G1
	cx = Fn8707(m, l3, aA, b+80, b+64, l2, S, cw+14413)
	a = m.M
	if cx < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto q
af:
	cG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cG == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cH == 0 {
		goto U
	}
	aJ = z + 4
	if aJ != 2 {
		z = aJ
		A = A + 16
		goto ae
	}
	goto h
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto v
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aM, cL)
	a = m.M
	if cM != 0 {
		goto ak
	}
	g = 342
	goto a
v:
	aN = Fn8602(m, al)
	a = m.M
	if aN != 0 {
		o = aN
		goto r
	}
	g = 342
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
W:
	cQ = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	w = cQ
	goto X
w:
	b5 = 0
	y = x
	D = b5
	E = ba
	F = b5
	G = 346
	goto i
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	ay = 0
	if q == ay {
		k = ay
		l = p
		n = r
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		k = ay
		l = p
		n = r
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = 0
	if b3 != 0 {
		k = b4
		l = p
		n = r
		goto b
	}
	ca = b4
	cb = p
	cc = q
	cd = r
	goto aa
al:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G13
	if du != dv {
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP <= 1073741823 {
		goto an
	}
	f = j
n:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bT == 0 {
		goto ao
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+14034)
	a = m.M
	if dz == 0 {
		goto ap
	}
	u = d
	p = 0
	q = f
	r = C
	goto c
y:
	bO = 0
	u = bM
	p = bO
	q = bO
	r = bN
	goto c
z:
	do = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[171])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bH == 0 {
		goto aq
	}
	dq = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	d = dq
ar:
	if d != 0 {
		goto as
	}
	g = 347
	goto a
at:
	dc = m.G1
	W = m.Env.PyObject_Str(m, s)
	a = m.M
	if W != 0 {
		goto au
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aS = m.Env.PyObject_IsInstance(m, h, w)
	a = m.M
	if aS == -1 {
		bM = w
		bN = 342
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aS == 0 {
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G32
	if cR == cS {
		goto ax
	}
	a0 = b + 84
	B = 0
	I = c
	a1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	a2 = Fn8592(m, I, a0, a1)
	a = m.M
	if B == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if a2 != 0 {
		v = a2
		goto j
	}
	g = 343
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G25
	if a7 == cT {
		goto z
	}
	cU = m.G25
	cV = m.Env.PyType_IsSubtype(m, a7, cU)
	a = m.M
	if cV != 0 {
		goto z
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[172])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto az
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = cY
aA:
	if x != 0 {
		goto aB
	}
	g = 346
	goto a
ax:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a0 = b + 80
	B = an
	I = am
	a1 = 2
	goto ay
az:
	cZ = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = cZ
	goto aA
aB:
	c0 = m.G1
	ba = 0
	U = m.Env.PyObject_Str(m, x)
	a = m.M
	if U == ba {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[173])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c3 = m.G33
	if c2 == c3 {
		e = U
		goto aE
	}
	bb = Fn8743(m, U, c1)
	a = m.M
	if bb == 0 {
		goto w
	}
	e = bb
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c4 = m.G1
	be = 0
	bf = 346
	V = m.Env.PyObject_Repr(m, h)
	a = m.M
	if V == 0 {
		L = be
		N = 0
		O = e
		P = bf
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[173])))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c7 = m.G33
	if c6 == c7 {
		i = V
		goto F
	}
	bg = Fn8743(m, V, c5)
	a = m.M
	if bg != 0 {
		i = bg
		goto F
	}
	L = be
	N = 0
	O = e
	P = bf
	goto t
F:
	c8 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[172])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bi == 0 {
		goto aF
	}
	da = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ao, bh)
	a = m.M
	s = da
aG:
	ap = 346
	if s != 0 {
		goto at
	}
	bj = i
	bk = e
	bl = ap
	goto Z
aF:
	db = m.Env.PyObject_GetAttr(m, ao, bh)
	a = m.M
	s = db
	goto aG
au:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[173])))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = m.G33
	if de == df {
		t = W
		goto G
	}
	bn = Fn8743(m, W, dd)
	a = m.M
	if bn != 0 {
		t = bn
		goto G
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
G:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	aq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = 25
	as = 31
	at = 2
	au = 7
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = Fn8744(m, b+80, 6, dj+dk+dl+40, br<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(br)>>(uint(at)%32))&au|(bq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bq)>>(uint(at)%32))&au)|(bs<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bs)>>(uint(at)%32))&au))
	a = m.M
	if J == 0 {
		y = i
		D = t
		E = 0
		F = e
		G = 345
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	K = Fn8592(m, dn, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	bB = 345
	if K == 0 {
		g = bB
		goto a
	}
	bC = 0
	Fn8638(m, K, bC, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		g = bB
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	bF = 345
	if bE != 0 {
		g = bF
		goto a
	}
	ci = K
	cj = bF
	goto ab
aq:
	dr = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	d = dr
	goto ar
as:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
aH:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	j = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = 347
	if j != 0 {
		goto al
	}
	bM = d
	bN = C
	goto y
N:
	if 1073741823 < av {
		f = X
		goto n
	}
	bS = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		f = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = X
	goto n
am:
	bR = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if bR != 0 {
		goto aI
	}
	u = d
	p = j
	q = 0
	r = C
	goto c
an:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	av = bQ
	X = j
	goto N
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	av = dw
	X = bR
	goto N
O:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		v = Y
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		v = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = Y
	goto j
ao:
	ax = 0
	bV = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if bV == ax {
		u = d
		p = ax
		q = f
		r = C
		goto c
	}
	Y = bV
	goto O
ap:
	aw = 0
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, d, f, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		Y = bU
		goto O
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		u = d
		p = aw
		q = f
		r = C
		goto c
	}
	dB = m.G1
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+53319)
	a = m.M
	u = d
	p = aw
	q = f
	r = C
	goto c
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b2, b, L, N, O, an, P, ao, Q, ap, R, aq, S, ar, b3 int32
	var b4, b5, b6, as, b7, b8, b9, T, ca, U, cb, V, cc, W, at, au int32
	var X, av, Y, aw, Z, ax, aa, ay, cd, az, ce, cf, o, cg, aA, aB int32
	var ch, ci, cj, ck, aC, aD, d, cl, cm, cn, aE, aF, co, aG, cp, ab int32
	var cq, p, aH, aI, cr, cs, ct, aJ, cu, ac, cv, q, aK, aL, cw, cx int32
	var cy, aM, h, cz, cA, ad, ae, aN, aO, aP, aQ, aR, k, r, aS, f int32
	var aT, aU, aV, aW, cB, cC, cD, cE, aX, aY, aZ, a0, af, a1, cF, e int32
	var a2, cG, ag, cH, s, a3, a4, cI, cJ, cK, a5, i, cL, cM, ah, ai int32
	var a6, a7, a8, a9, l, t, ba, bb, u, bc, bd, be, bf, cN, cO, aj int32
	var ak, bg, bh, bi, bj, v, n, bk, bl, g, bm, bn, bo, bp, bq, br int32
	var cP, cQ, cR, cS, bs, x, y, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, al, bD, cT, bE, c, bF, j, z, bG, bH, A, bI, bJ, B, bK int32
	var bL, C, bM, bN, D, bO, bP, E, F, cU, cV, cW, G, bQ, bR, H int32
	var bS, bT, I, bU, bV, J, bW, bX, K, bY, bZ, b0, w int32
	var b1, cX, cY, cZ int64
	_, _, _ = cg, cj, cW
	am = 0
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	L = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == am {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98606
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	cg = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aA = o + 7696
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto Z
	}
	aB = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, o+106803, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	b0 = m.G1
	Fn9226(m, b0+98601, 141, b0+3054)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 98606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, F+106803, b+32)
	a = m.M
	goto f
b:
	ck = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ck == d {
		goto z
	}
	cl = m.G14
	if d == cl {
		goto z
	}
	cm = m.G5
	if d != cm {
		goto ab
	}
z:
	cn = m.G26
	aF = base.B2i32(d == cn)
ac:
	co = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[181])))
	if aF == 0 {
		goto ad
	}
	cp = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[183])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ab, cq)
	a = m.M
	if p == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		e = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	e = p
A:
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[181])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[184])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if s == 0 {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		i = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a3 + 1
	i = s
B:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ag
	}
	l = 0
	t = i
	ba = b + 68
	bb = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	u = Fn9219(m, t, ba, bb)
	a = m.M
	if l == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if u == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G32
	if cN == cO {
		goto ai
	}
	v = e
	n = 0
	bk = b + 68
	bl = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn9219(m, v, bk, bl)
	a = m.M
	if n == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if g != 0 {
		goto ak
	}
	c = 143
a:
	bF = m.G1
	Fn9226(m, bF+98601, c, bF+3054)
	a = m.M
	j = 0
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		w = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		w = j
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
t:
	switch l2 + -4 {
	case 0:
		au = 1
		goto F
	case 1:
		goto al
	default:
		goto W
	}
u:
	b3 = m.G1
	b4 = Fn9377(m, l3, l1+l2<<2, b+64, b+96, l2, N, b3+98606)
	a = m.M
	if b4 < 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b5 != 0 {
		goto am
	}
	b6 = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < as {
		goto an
	}
	b7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b7))) = as + 1
an:
	b8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
am:
	if 3 < uint32(l2) {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b9 != 0 {
		goto ao
	}
	E = l2
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto x
V:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto y
ao:
	T = l2 + 1
	if T == 4 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if ca == 0 {
		E = T
		goto e
	}
	U = l2 + 2
	if U == 4 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if cb == 0 {
		E = U
		goto e
	}
	V = l2 + 3
	if V == 4 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if cc == 0 {
		E = V
		goto e
	}
	goto b
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if au == 0 {
		goto b
	}
	cd = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < az {
		goto ay
	}
	ce = m.G14
	*(*int32)(unsafe.Add(a, uint32(ce))) = az + 1
ay:
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	goto b
al:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	au = 0
	goto F
X:
	aA = o + 8377
	goto Y
Z:
	aB = 4
	goto aa
ab:
	aE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto ac
	}
	c = 142
	goto a
G:
	bE = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bE != 0 {
		j = bE
		goto n
	}
	c = 150
	goto a
H:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bA == 0 {
		goto G
	}
	al = m.Env.PyList_New(m, int32(1))
	a = m.M
	if al != 0 {
		goto aA
	}
	c = 144
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c = bz
	goto a
l:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv <= 1073741823 {
		goto aB
	}
	c = 143
	goto a
K:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		c = y
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu == 0 {
		by = x
		bz = y
		goto J
	}
	c = y
	goto a
ad:
	cu = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[182])))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cv)
	a = m.M
	if q == 0 {
		goto aC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		h = q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	h = q
L:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = m.G32
	if cz == cA {
		goto aD
	}
	aR = b + 68
	k = 0
	r = h
	aS = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn9219(m, r, aR, aS)
	a = m.M
	if k == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto M
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if f != 0 {
		goto aF
	}
	c = 148
	goto a
ae:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto N
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aI, cs)
	a = m.M
	if ct != 0 {
		goto aG
	}
	c = 143
	goto a
N:
	aJ = Fn9233(m, ab)
	a = m.M
	if aJ != 0 {
		e = aJ
		goto A
	}
	c = 143
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aC:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto O
	}
	cw = m.G20
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy != 0 {
		goto aH
	}
	c = 148
	goto a
O:
	aM = Fn9233(m, ac)
	a = m.M
	if aM != 0 {
		h = aM
		goto L
	}
	c = 148
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto P
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	aR = b + 64
	k = ae
	r = ad
	aS = 3
	goto aE
aF:
	cB = m.G26
	if f == cB {
		goto Q
	}
	cC = m.G14
	if f == cC {
		goto Q
	}
	cD = m.G5
	if f != cD {
		goto aK
	}
Q:
	cE = m.G26
	aY = base.B2i32(f == cE)
aL:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aY == 0 {
		goto G
	}
	af = m.Env.PyList_New(m, int32(1))
	a = m.M
	if af != 0 {
		goto aM
	}
	c = 149
	goto a
aK:
	aX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto aL
	}
	x = f
	y = 148
	goto K
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d
	j = af
	goto n
af:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aO
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a4, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a5 = Fn9233(m, ag)
	a = m.M
	if a5 == 0 {
		goto l
	}
	i = a5
	goto B
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aP:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aQ:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto S
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	l = ai
	t = ah
	ba = b + 64
	bb = 3
	goto ah
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg + 1
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	v = aj
	n = ak
	bk = b + 64
	bl = 3
	goto aj
ak:
	cP = m.G26
	if g == cP {
		goto U
	}
	cQ = m.G14
	if g == cQ {
		goto U
	}
	cR = m.G5
	if g != cR {
		goto aT
	}
U:
	cS = m.G26
	bA = base.B2i32(g == cS)
	goto H
aT:
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bs {
		bA = bs
		goto H
	}
	x = g
	y = 143
	goto K
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	bx = 143
	if bw != 0 {
		c = bx
		goto a
	}
	by = e
	bz = bx
	goto J
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = d
	j = al
	goto n
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, av, b4, O, aw, Z, ax, aa, ay, b5, b6, ab, az, ac, aA int32
	var P, b7, b8, b9, ca, cb, aB, ad, ae, aC, cc, aD, aE, af, v, w int32
	var cd, ce, cf, cg, aF, ch, d, i, ci, cj, ck, aG, aH, aI, cl, aJ int32
	var cm, aK, cn, co, ag, aL, cp, cq, aM, cr, aN, cs, ct, cu, cv, c int32
	var n, cw, aO, cx, aP, cy, cz, j, ah, cA, cB, cC, cD, aQ, aR, aS int32
	var aT, cE, z, cF, cG, ai, cH, cI, cJ, cK, o, cL, cM, cN, cO, cP int32
	var aj, aU, aV, aW, aX, cQ, ak, cR, A, aY, aZ, cS, cT, cU, a0, s int32
	var a1, a2, a3, cV, Q, cW, a4, cX, cY, al, cZ, a5, c0, c1, k, B int32
	var c2, c3, c4, c5, a6, a7, a8, a9, ba, c6, am, c7, C, bb, bc, c8 int32
	var c9, da, bd, l, db, be, dc, bf, dd, de, p, R, bg, df, dg, an int32
	var ao, bh, bi, bj, bk, x, bl, D, bm, y, bn, bo, bp, bq, ap, br int32
	var bs, dh, di, dj, bt, dk, bu, dl, dm, aq, bv, bw, dn, bx, do, by int32
	var dp, dq, ar, t, E, F, bz, bA, bB, bC, dr, bD, ds, bE, dt, du int32
	var as, h, bF, dv, dw, G, H, bG, bH, at, au, bI, bJ, u, q, S int32
	var T, bK, bL, bM, bN, bO, e, f, g, bP, I, J, K, bQ, bR, bS int32
	var bT, r, U, bU, bV, V, bW, bX, L, W, dx, dy, dz, X, bY, bZ int32
	var Y, b0, b1, b2, N int32
	var dA int64
	_, _ = b9, dz
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	if l3 == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto t
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 37821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29060
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+106803, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	b2 = m.G1
	Fn9226(m, b2+37803, 385, b2+3054)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 37821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 29060
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+106803, b+32)
	a = m.M
	goto d
U:
	L = v + 2
	goto c
V:
	L = v + 3
	goto c
g:
	ch = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == i {
		goto u
	}
	ci = m.G14
	if i == ci {
		goto u
	}
	cj = m.G5
	if i != cj {
		goto W
	}
u:
	ck = m.G26
	aI = base.B2i32(i == ck)
X:
	if aI != 0 {
		goto Y
	}
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[187])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto Z
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	ag = cn
aa:
	if ag != 0 {
		r = ag
		goto h
	}
	aL = 0
	e = aL
	f = aL
	g = 390
a:
	bP = m.G1
	Fn9226(m, bP+37803, g, bP+3054)
	a = m.M
	I = 0
	J = e
	K = f
ab:
	if J == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if K == 0 {
		r = I
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		r = I
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		r = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	r = I
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		N = r
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		N = r
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		N = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	N = r
	goto f
v:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ac
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cc == 0 {
		L = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ad
	}
	af = aD
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = af
	w = b + 56 + af<<2
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd == 0 {
		L = v
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ce != 0 {
		goto af
	}
	L = v + 1
	goto c
R:
	ca = m.G1
	cb = Fn9377(m, l3, aw, b+64, b+56, l2, O, ca+37821)
	a = m.M
	if cb < 0 {
		goto d
	}
	goto v
s:
	if l2 != 2 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b5 = m.G1
	b6 = Fn9377(m, l3, aw, b+64, b+56, l2, O, b5+37821)
	a = m.M
	if b6 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto t
af:
	cf = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cf == 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cg == 0 {
		goto V
	}
	aF = v + 4
	if aF != 2 {
		v = aF
		w = w + 16
		goto ae
	}
	goto g
W:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aG <= aH {
		aI = aH
		goto X
	}
	e = 0
	f = aG
	g = 389
	goto a
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = m.G11
	if cp != cq {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM <= cr>>1 {
		goto al
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aN<<2)))
	c = ct
w:
	n = 0
	if c != 0 {
		goto am
	}
	e = 0
	f = n
	g = 391
	goto a
Z:
	co = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	ag = co
	goto aa
ak:
	cv = Fn9439(m, i)
	a = m.M
	c = cv
	goto w
al:
	cu = Fn9438(m, i)
	a = m.M
	c = cu
	goto w
am:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[188])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto an
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	j = cy
ao:
	ah = 392
	if j == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cA = m.G26
	if j == cA {
		goto x
	}
	cB = m.G14
	if j == cB {
		goto x
	}
	cC = m.G5
	if j != cC {
		goto ap
	}
x:
	cD = m.G26
	aR = base.B2i32(j == cD)
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aR == 0 {
		goto z
	}
	cE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[189])))
	cF = m.G5
	if z != cF {
		goto ar
	}
	cG = m.G5
	if c != cG {
		goto i
	}
n:
	dr = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[190])))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bE == 0 {
		goto as
	}
	dt = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	as = dt
at:
	if as != 0 {
		h = as
		goto j
	}
	e = c
	f = n
	g = 393
	goto a
an:
	cz = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	j = cz
	goto ao
j:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bF + 1
au:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = m.G32
	if dv == dw {
		goto av
	}
	u = h
	q = 0
	S = b + 68
	T = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bK = Fn9219(m, u, S, T)
	a = m.M
	if q == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bK == 0 {
		goto aw
	}
	I = bK
	J = c
	K = h
	goto ab
B:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	e = c
	f = n
	g = bC
	goto a
q:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		e = c
		f = n
		g = F
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		e = c
		f = n
		g = F
		goto a
	}
	bB = E
	bC = F
	goto B
ap:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aq
	}
	E = j
	F = 392
	goto q
b:
	e = c
	f = 0
	g = t
	goto a
z:
	aX = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if A == 0 {
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		s = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	s = A
C:
	a1 = m.Env.PySequence_Contains(m, s, c)
	a = m.M
	if 0 <= a1 {
		goto ay
	}
	E = s
	F = 394
	goto q
D:
	if aW != 0 {
		goto n
	}
	goto z
i:
	o = m.Env.PyObject_RichCompare(m, c, z, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cL = m.G26
	if o == cL {
		goto E
	}
	cM = m.G14
	if o == cM {
		goto E
	}
	cN = m.G5
	if o != cN {
		goto az
	}
E:
	cO = m.G26
	aj = base.B2i32(o == cO)
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if aj < 0 {
		t = ah
		goto b
	}
	aW = aj
	goto D
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G25
	if ai == cH {
		goto i
	}
	cI = m.G27
	if ai != cI {
		goto aB
	}
	if c == z {
		goto n
	}
	goto i
aB:
	cJ = m.G33
	if ai != cJ {
		goto i
	}
	if c == z {
		goto n
	}
	cK = m.Env.PyUnicode_Equal(m, c, z)
	a = m.M
	aW = base.B2i32(cK != 0)
	goto D
az:
	cP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aj = cP
	goto aA
ax:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aZ, cT)
	a = m.M
	if cU != 0 {
		goto aC
	}
	e = c
	f = n
	g = 394
	goto a
G:
	a0 = Fn9233(m, ak)
	a = m.M
	if a0 != 0 {
		s = a0
		goto C
	}
	e = c
	f = n
	g = 394
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a1 != 1 {
		goto aD
	}
	cW = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[192])))
	if Q == 0 {
		goto aE
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	al = cX
aF:
	if al != 0 {
		h = al
		goto j
	}
	e = c
	f = 0
	g = 395
	goto a
aD:
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[193])))
	if Q == 0 {
		goto aG
	}
	c0 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = c0
aH:
	B = 396
	if k == 0 {
		t = B
		goto b
	}
	c2 = m.G26
	if k == c2 {
		goto I
	}
	c3 = m.G14
	if k == c3 {
		goto I
	}
	c4 = m.G5
	if k != c4 {
		goto aI
	}
I:
	c5 = m.G26
	a7 = base.B2i32(k == c5)
aJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if a7 != 0 {
		goto K
	}
	ba = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[181])))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[194])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c6, am, c7)
	a = m.M
	if C == 0 {
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		l = C
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	l = C
L:
	db = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[195])))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bf == 0 {
		goto aL
	}
	dd = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	p = dd
aM:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto aN
	}
	if 1073741823 < R {
		goto M
	}
	bg = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = m.G32
	if df == dg {
		goto aO
	}
	x = 0
	bl = b + 68
	D = p
	bm = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn9219(m, D, bl, bm)
	a = m.M
	if x == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	ap = 0
	if y == ap {
		e = c
		f = ap
		g = B
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dh = m.G5
	if y == dh {
		goto P
	}
K:
	dn = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[196])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if by == 0 {
		goto aQ
	}
	dp = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	ar = dp
aR:
	if ar != 0 {
		h = ar
		goto j
	}
	t = 399
	goto b
aE:
	cY = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	al = cY
	goto aF
aG:
	c1 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = c1
	goto aH
aI:
	a6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aJ
	}
	E = k
	F = 396
	goto q
aK:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aS
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bc, c9)
	a = m.M
	if da == 0 {
		t = B
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bd = Fn9233(m, am)
	a = m.M
	if bd == 0 {
		t = B
		goto b
	}
	l = bd
	goto L
aL:
	de = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	p = de
	goto aM
aN:
	if 1073741823 < R {
		t = B
		goto b
	}
	bv = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	bw = 396
	if bv == 0 {
		bB = l
		bC = bw
		goto B
	}
	t = bw
	goto b
aO:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh + 1
aT:
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	x = ao
	bl = b + 64
	D = an
	bm = 2
	goto aP
P:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[197])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bu == 0 {
		goto aV
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	aq = dl
aW:
	if aq != 0 {
		h = aq
		goto j
	}
	e = c
	f = ap
	g = 397
	goto a
O:
	di = m.G5
	if y != di {
		goto K
	}
	goto P
aV:
	dm = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	aq = dm
	goto aW
aQ:
	dq = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	ar = dq
	goto aR
as:
	du = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	as = du
	goto at
av:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
aY:
	at = 3
	au = b + 64
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = G
	q = H
	S = au
	T = at
	goto o
aw:
	e = c
	f = h
	g = 400
	goto a
}
func Fn10466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, G, an, T, ao, U, ap, b4, b5, V, aq, W, ar int32
	var H, b6, b7, b8, b9, ca, as, X, Y, at, cb, au, av, Z, w, x int32
	var cc, cd, ce, cf, aw, k, l, ax, cg, ch, ay, ci, cj, ck, n, az int32
	var cl, cm, aA, cn, co, cp, i, aB, cq, cr, aC, cs, ct, cu, c, aD int32
	var cv, aa, cw, z, aE, aF, cx, cy, cz, aG, aH, o, cA, cB, ab, ac int32
	var aI, aJ, aK, aL, A, aM, y, aN, f, aO, aP, aQ, aR, cC, cD, cE int32
	var cF, aS, aT, aU, aV, cG, cH, h, cI, ad, I, cJ, cK, cL, aW, g int32
	var cM, J, cN, cO, cP, aX, j, cQ, K, cR, cS, cT, aY, p, aZ, cU int32
	var a0, a1, a2, cV, cW, cX, ae, af, ag, ah, a3, B, a4, a5, a6, a7 int32
	var a8, a9, cY, cZ, ai, aj, ba, bb, bc, bd, ak, be, bf, C, D, bg int32
	var bh, bi, bj, L, bk, bl, bm, c0, bn, c1, bo, c2, c3, bp, c4, bq int32
	var c5, br, c6, c7, bs, c8, bt, c9, bu, da, db, bv, bw, bx, by, bz int32
	var bA, bB, d, e, bC, al, bD, r, s, t, N, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, u, v, bN, bO, bP, bQ, bR, bS, q, O, bT, bU int32
	var P, bV, bW, E, Q, dc, dd, de, R, bX, bY, S, bZ, b0, b1, F int32
	var df int64
	_, _ = b8, de
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	df = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 95568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29060
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+106803, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	b1 = m.G1
	Fn10331(m, b1+95517, 375, b1+2132)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 95568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29060
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Q+106803, b+32)
	a = m.M
	goto c
P:
	E = w + 2
	goto b
Q:
	E = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = m.G9
	ch = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[200])))
	if ax == cg {
		goto R
	}
	ci = m.G10
	if ax != ci {
		goto S
	}
R:
	cj = Fn10467(m, l, ay)
	a = m.M
	n = cj
T:
	if n == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = m.G9
	cm = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[201])))
	if az == cl {
		goto V
	}
	cn = m.G10
	if az != cn {
		goto W
	}
V:
	co = Fn10467(m, l, aA)
	a = m.M
	i = co
X:
	if i != 0 {
		goto Y
	}
	d = 0
	e = 377
a:
	bC = m.G1
	Fn10331(m, bC+95517, e, bC+2132)
	a = m.M
	u = d
	v = 0
j:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if i == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if u == 0 {
		q = v
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		q = v
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		q = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = q
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		F = q
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		F = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto e
v:
	as = (2 - l2) & 3
	if as == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 64 + l2<<2
	at = as
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cb == 0 {
		E = X
		goto b
	}
	au = X + 1
	av = at + -1
	if av != 0 {
		X = au
		Y = Y + 4
		at = av
		goto aa
	}
	Z = au
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = Z
	x = b + 64 + Z<<2
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if cc == 0 {
		E = w
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cd != 0 {
		goto ac
	}
	E = w + 1
	goto b
M:
	b9 = m.G1
	ca = Fn10423(m, l3, an, b+80, b+64, l2, G, b9+95568)
	a = m.M
	if ca < 0 {
		goto c
	}
	goto v
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	b4 = m.G1
	b5 = Fn10423(m, l3, an, b+80, b+64, l2, G, b4+95568)
	a = m.M
	if b5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto t
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ce == 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cf == 0 {
		goto Q
	}
	aw = w + 4
	if aw != 2 {
		w = aw
		x = x + 16
		goto ab
	}
	goto f
S:
	ck = m.Env.PyObject_GetItem(m, l, ay)
	a = m.M
	n = ck
	goto T
w:
	u = c
	v = 0
	goto j
h:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if r == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bM = m.G1
	Fn10331(m, bM+95517, N, bM+2132)
	a = m.M
	goto w
p:
	bD = 0
	r = al
	s = bD
	t = bD
	N = ad
	goto h
y:
	al = 0
	goto p
q:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = m.G32
	if cA == cB {
		goto ah
	}
	A = o
	aM = b + 80 | 4
	y = 0
	aN = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn10323(m, A, aM, aN)
	a = m.M
	if y == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if f != 0 {
		goto aj
	}
	d = c
	e = 379
	goto a
U:
	aH = m.G1
	Fn10331(m, aH+95517, 376, aH+2132)
	a = m.M
	q = 0
	goto g
W:
	cp = m.Env.PyObject_GetItem(m, l, aA)
	a = m.M
	i = cp
	goto X
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = m.G9
	cr = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[202])))
	if aB == cq {
		goto ak
	}
	cs = m.G10
	if aB != cs {
		goto al
	}
ak:
	ct = Fn10467(m, l, aC)
	a = m.M
	c = ct
am:
	if c != 0 {
		goto an
	}
	d = 0
	e = 378
	goto a
al:
	cu = m.Env.PyObject_GetItem(m, l, aC)
	a = m.M
	c = cu
	goto am
an:
	aD = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[203])))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cv, aa, cw)
	a = m.M
	if z == 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		o = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	o = z
	goto q
ao:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto A
	}
	cx = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aF, cy)
	a = m.M
	if cz != 0 {
		goto ap
	}
	d = c
	e = 379
	goto a
A:
	aG = Fn10324(m, aa)
	a = m.M
	if aG != 0 {
		o = aG
		goto q
	}
	d = c
	e = 379
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	A = ab
	aM = b + 80
	y = ac
	aN = 4
	goto ai
aj:
	cC = m.G26
	if f == cC {
		goto C
	}
	cD = m.G14
	if f == cD {
		goto C
	}
	cE = m.G5
	if f != cE {
		goto as
	}
C:
	cF = m.G26
	aT = base.B2i32(f == cF)
at:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aT == 0 {
		goto au
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[205])))
	h = Fn10321(m, cH)
	a = m.M
	if h != 0 {
		goto av
	}
	d = c
	e = 380
	goto a
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bB = m.G1
	Fn10331(m, bB+95517, 379, bB+2132)
	a = m.M
	goto w
as:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS < 0 {
		goto aw
	}
	aT = aS
	goto at
au:
	c0 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[206])))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bo == 0 {
		goto ax
	}
	c2 = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, k, bn, n)
	a = m.M
	bp = c2
ay:
	if 0 <= bp {
		goto az
	}
	d = c
	e = 382
	goto a
av:
	cI = m.G1
	ad = 381
	I = m.Env.PyObject_Repr(m, n)
	a = m.M
	if I == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[207])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cL = m.G33
	if cK == cL {
		g = I
		goto aA
	}
	aW = Fn10441(m, I, cJ)
	a = m.M
	if aW == 0 {
		goto y
	}
	g = aW
aA:
	cM = m.G1
	J = m.Env.PyObject_Repr(m, i)
	a = m.M
	if J == 0 {
		al = g
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[207])))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = m.G33
	if cO == cP {
		j = J
		goto aB
	}
	aX = Fn10441(m, J, cN)
	a = m.M
	if aX == 0 {
		al = g
		goto p
	}
	j = aX
aB:
	cQ = m.G1
	K = m.Env.PyObject_Repr(m, c)
	a = m.M
	if K == 0 {
		r = g
		s = j
		t = 0
		N = ad
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[207])))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cT = m.G33
	if cS == cT {
		p = K
		goto F
	}
	aY = Fn10441(m, K, cR)
	a = m.M
	if aY != 0 {
		p = aY
		goto F
	}
	r = g
	s = j
	t = 0
	N = ad
	goto h
F:
	aZ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	B = Fn10442(m, b+80, 6, cV+cW+cX+48, a2<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a2)>>(uint(ag)%32))&ah|(a1<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a1)>>(uint(ag)%32))&ah)|(a3<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a3)>>(uint(ag)%32))&ah))
	a = m.M
	if B == 0 {
		r = g
		s = j
		t = p
		N = 380
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = m.G32
	if cY == cZ {
		goto aC
	}
	ak = 0
	be = b + 76
	bf = -2147483647
	C = h
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	D = Fn10323(m, C, be, bf)
	a = m.M
	Fn10305(m, ak)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	L = 380
	if D == 0 {
		d = c
		e = L
		goto a
	}
	bk = 0
	Fn10362(m, D, bk, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		d = c
		e = L
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		d = c
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = c
	e = L
	goto a
aC:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	ak = aj
	be = b + 72
	bf = 2
	C = ai
	goto aD
ax:
	c3 = m.Env.PyObject_SetAttr(m, k, bn, n)
	a = m.M
	bp = c3
	goto ay
az:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[210])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto aG
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, k, bq, i)
	a = m.M
	bs = c6
aH:
	if 0 <= bs {
		goto aI
	}
	d = c
	e = 383
	goto a
aG:
	c7 = m.Env.PyObject_SetAttr(m, k, bq, i)
	a = m.M
	bs = c7
	goto aH
aI:
	c8 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[211])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bu == 0 {
		goto aJ
	}
	da = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, k, bt, c)
	a = m.M
	bv = da
aK:
	if 0 <= bv {
		goto aL
	}
	d = c
	e = 384
	goto a
aJ:
	db = m.Env.PyObject_SetAttr(m, k, bt, c)
	a = m.M
	bv = db
	goto aK
aL:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		u = c
		v = bw
		goto j
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	u = c
	v = by
	goto j
}
func Fn11017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aF, ci, O, aG, af, aH, ag, aI, ah, cj, ck, ai, aJ, aj int32
	var aK, P, cl, cm, cn, ak, co, cp, aL, al, am, aM, cq, aN, aO, an int32
	var y, z, cr, cs, ct, cu, aP, c, j, ao, cv, cw, cx, cy, aQ, aR int32
	var ap, cz, cA, cB, cC, B, aq, aS, aT, aU, C, cD, ar, p, cE, aV int32
	var as, aW, at, aX, cF, au, f, g, D, aY, av, cG, aZ, aw, cH, a0 int32
	var q, a1, cI, cJ, A, a2, a3, a4, a5, cK, cL, r, a6, a7, a8, a9 int32
	var e, Q, ba, bb, bc, E, bd, be, bf, R, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, cM, cN, cO, cP, cQ, bs, bt, bu, bv, bw int32
	var cR, S, s, k, cS, bx, cT, cU, cV, cW, cX, ax, by, ay, bz, cY int32
	var bA, az, bB, cZ, c0, aA, T, c1, aB, c2, F, bC, bD, c3, c4, c5 int32
	var bE, h, c6, c7, G, H, bF, bG, aC, aD, bH, bI, l, t, U, V int32
	var bJ, I, bK, bL, bM, bN, W, bO, c8, bP, bQ, d, bR, X, bS, bT int32
	var bU, bV, bW, bX, n, Y, bY, bZ, b0, b1, i, Z, b2, b3, J, aa int32
	var b4, b5, b6, aE, b7, u, v, w, b8, b9, x, o, ab, ca, cb, K int32
	var ac, c9, da, db, ad, cc, cd, ae, ce, cf, cg, L, N int32
	var dc int64
	_, _, _ = cn, cQ, db
	ch = m.G0
	b = ch - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	if l3 == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto x
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 69956
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 29060
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, P+106803, b+16)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cg = m.G1
	Fn10762(m, cg+69924, 451, cg+3421)
	a = m.M
	L = 0
	N = b
h:
	m.G0 = N + 112
	return L
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 69956
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 29060
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ac+106803, b+48)
	a = m.M
	goto f
T:
	K = y + 2
	goto c
U:
	K = y + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	cv = m.G26
	if j == cv {
		goto z
	}
	cw = m.G14
	if j == cw {
		goto z
	}
	cx = m.G5
	if j != cx {
		goto V
	}
z:
	cy = m.G26
	aR = base.B2i32(j == cy)
W:
	if aR != 0 {
		goto X
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	B = Fn10754(m, cC, b+76, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if B != 0 {
		goto Y
	}
	J = 463
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	b6 = m.G1
	Fn10762(m, b6+69924, J, b6+3421)
	a = m.M
	aE = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == aE {
		x = aE
		o = b
		goto p
	}
	u = aE
	v = b
	w = b7
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		x = u
		o = v
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		x = u
		o = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = u
	o = v
p:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+92))
	if ab == 0 {
		L = x
		N = o
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		L = x
		N = o
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		L = x
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	L = x
	N = o
	goto h
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		an = l2
		goto Z
	}
	al = l2
	am = b + 88 + l2<<2
	aM = aL
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if cq == 0 {
		K = al
		goto c
	}
	aN = al + 1
	aO = aM + -1
	if aO != 0 {
		al = aN
		am = am + 4
		aM = aO
		goto aa
	}
	an = aN
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = an
	z = b + 88 + an<<2
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		K = y
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cs != 0 {
		goto ac
	}
	K = y + 1
	goto c
Q:
	ak = 0
	co = m.G1
	cp = Fn10951(m, l3, aG, b+72, ak, b+88, l2, O, co+69956, ak)
	a = m.M
	if cp < ak {
		goto f
	}
	goto A
x:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = 0
	cj = m.G1
	ck = Fn10951(m, l3, aG, b+72, ah, b+88, l2, O, cj+69956, ah)
	a = m.M
	if ck < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	goto y
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct == 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cu == 0 {
		goto U
	}
	aP = y + 4
	if aP != 2 {
		y = aP
		z = z + 16
		goto ab
	}
	goto i
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		J = i
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		J = i
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		J = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = i
	goto j
B:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	i = b1
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		i = n
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		i = n
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		i = n
		goto b
	}
	b0 = Y
	b1 = n
	goto B
V:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto W
	}
	n = 462
	goto d
X:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ar = cD
ah:
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	if p == 0 {
		goto ai
	}
	cE = m.G5
	if p != cE {
		goto aj
	}
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aV != 0 {
		ar = aV
		goto ah
	}
	as = 0
	au = as
	f = as
	g = as
ak:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		av = D
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	if D == 1073741823 {
		goto am
	}
	aY = D + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	av = aY
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cG = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[215])))
	if aZ != 0 {
		q = aZ
		goto C
	}
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bq = aw
ao:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
e:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+88))
	cR = m.G15
	S = 465
	if bw == bv {
		d = S
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cR)))
	if s == k {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cS)+84))
	if bx&67108864 == 0 {
		goto ap
	}
	cT = Fn10999(m, s, k)
	a = m.M
	aA = cT
E:
	if aA == 0 {
		d = S
		goto a
	}
q:
	T = m.G1
	Fn10762(m, T+69924, 465, T+3421)
	a = m.M
	Fn10964(m, C, b+108, b+100, b+104)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[216])))
	aB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[217])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aB, c2)
	a = m.M
	if F == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		h = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bC + 1
	h = F
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ar
	}
	l = 0
	t = h
	U = -2147483647
	V = b + 76
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bJ = 0
	I = Fn10754(m, t, V, U, bJ)
	a = m.M
	if l == bJ {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	W = 467
	if I == 0 {
		d = W
		goto a
	}
	bO = 0
	c8 = m.G5
	Fn10796(m, I, bO, bO, c8)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		d = W
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = W
a:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	if X == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		n = d
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		n = d
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		n = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = d
	goto d
Y:
	aq = 0
	Fn10796(m, B, aq, aq, aq)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		i = 463
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	aU = 463
	if aT == 0 {
		b0 = B
		b1 = aU
		goto B
	}
	i = aU
	goto b
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aW + 1
as:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
at:
	cF = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	au = p
	f = at
	g = cF
	goto ak
H:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
au:
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+38511, b)
	a = m.M
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp
	goto ao
an:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto l
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
av:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[218])))
	A = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483647), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if A == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, cL, b+72, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if r == 0 {
		goto aw
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto ax
	}
	if 1073741823 < Q {
		goto M
	}
	ba = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	if bc == 0 {
		goto au
	}
	E = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E != 0 {
		goto ay
	}
	Fn10998(m)
	a = m.M
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[215])))
	if a0 == 0 {
		goto l
	}
	q = a0
	goto C
aw:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto e
ax:
	if 1073741823 < Q {
		goto N
	}
	bm = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto e
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(C)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = au
	if R == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		u = E
		v = b
		w = c
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		u = E
		v = b
		w = c
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		u = E
		v = b
		w = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = E
	v = b
	w = c
	goto k
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto m
	}
	if -1 < bx {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cW&1073741824 == 0 {
		goto m
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cX&64 == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ax == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if by < 1 {
		d = S
		goto a
	}
	ay = ax + 16
	bz = by
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cY == k {
		goto q
	}
	bA = bz + -1
	if bA == 0 {
		d = S
		goto a
	}
	ay = ay + 4
	bz = bA
	goto aA
m:
	c0 = m.Env.PyErr_GivenExceptionMatches(m, s, k)
	a = m.M
	aA = c0
	goto E
az:
	az = s
aB:
	if az == 0 {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bB != k {
		az = bB
		goto aB
	}
	goto q
aC:
	cZ = m.G23
	aA = base.B2i32(k == cZ)
	goto E
aq:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bD, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = 467
	goto a
P:
	bE = Fn10769(m, aB)
	a = m.M
	if bE != 0 {
		h = bE
		goto F
	}
	d = 467
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
ar:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
aF:
	aC = 2
	aD = b + 72
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = H
	t = G
	U = aC
	V = aD
	goto r
}
func Fn11092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b9, b, ca, af, ag, as, ah, cb, cc, r, N, cd, ce, cf, O int32
	var at, h, au, cg, ai, ch, B, av, P, ci, cj, ck, aw, ax, ay, cl int32
	var cm, cn, az, l, co, aA, cp, aB, cq, cr, d, aC, aD, aE, aF, cs int32
	var aG, ct, aH, cu, cv, i, aI, aJ, cw, cx, aK, aL, aM, cy, aj, Q int32
	var aN, s, cz, cA, e, aO, aP, aQ, aR, aS, aT, aU, cB, ak, cC, C int32
	var aV, aW, cD, cE, cF, aX, aY, j, aZ, cG, al, cH, D, a0, a1, cI int32
	var cJ, cK, a2, n, cL, a3, cM, a4, cN, cO, v, a5, a6, cP, cQ, am int32
	var an, a7, a8, a9, ba, w, E, bb, bc, bd, o, be, bf, bg, bh, bi int32
	var bj, bk, cR, cS, bl, F, bm, bn, R, S, T, G, U, bo, bp, V int32
	var W, X, Y, bq, br, cT, cU, ao, ap, bs, bt, bu, bv, bw, x, H int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, cV, cW, cX, cY, bF, bG, t int32
	var bH, u, cZ, c0, c1, bI, bJ, bK, Z, aq, c2, c3, c4, bL, bM, c5 int32
	var c6, p, bN, bO, c7, bP, c8, bQ, c9, da, k, bR, bS, I, y, z int32
	var A, aa, ab, ac, bT, bU, J, ad, bV, bW, K, bX, bY, bZ, b0, b1 int32
	var b2, b3, f, g, b4, b5, q, ae, b6, b7, b8, L int32
	var db int64
	_, _ = cf, ck
	ar = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	ca = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	if l3 == ar {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 70178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 107423
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, P+106803, b)
	a = m.M
b:
	b8 = m.G1
	Fn10762(m, b8+70093, 1037, b8+3421)
	a = m.M
	L = 0
e:
	m.G0 = b + 80
	return L
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		L = q
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		L = q
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		q = f
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = f
	goto c
s:
	b3 = m.G1
	Fn10762(m, b3+70093, b2, b3+3421)
	a = m.M
	f = 0
	g = e
	goto a
f:
	b2 = 1045
	goto s
t:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if K == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	b1 = m.G1
	Fn10762(m, b1+70093, 1045, b1+3421)
	a = m.M
	f = 0
	g = e
	goto a
v:
	K = 0
	goto t
g:
	bV = m.G1
	Fn10762(m, bV+70093, ad, bV+3421)
	a = m.M
	bW = 0
	if J != 0 {
		f = bW
		g = J
		goto a
	}
	q = bW
	goto c
w:
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		J = ab
		ad = ac
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU
	if bU != 0 {
		J = ab
		ad = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	J = ab
	ad = ac
	goto g
d:
	if y == 0 {
		J = z
		ad = A
		goto g
	}
	aa = y
	ab = z
	ac = A
	goto w
U:
	cT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = m.G32
	if cT == cU {
		goto V
	}
	bw = b + 68
	x = 0
	H = o
	bx = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	by = 0
	c = Fn10754(m, H, bw, bx, by)
	a = m.M
	if x == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c == 0 {
		goto f
	}
	cV = m.G26
	if c == cV {
		goto z
	}
	cW = m.G14
	if c == cW {
		goto z
	}
	cX = m.G5
	if c != cX {
		goto X
	}
z:
	cY = m.G26
	bG = base.B2i32(c == cY)
Y:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG != 0 {
		goto Z
	}
	if 1073741823 < t {
		goto A
	}
	bH = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto aa
	}
	cZ = m.G1
	c0 = m.G6
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+53166)
	a = m.M
ab:
	b2 = 1046
	goto s
B:
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		y = V
		z = X
		A = Y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = br
	if br != 0 {
		y = V
		z = X
		A = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = V
	z = X
	A = Y
	goto d
j:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if S == 0 {
		y = R
		z = T
		A = U
		goto d
	}
	V = R
	W = S
	X = T
	Y = U
	goto B
k:
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[216])))
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[225])))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, al, cH)
	a = m.M
	if D == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
D:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[226])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ad
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	v = cN
ae:
	if v == 0 {
		K = n
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cQ = m.G32
	if cP == cQ {
		goto af
	}
	w = 0
	E = j
	bb = b + 68
	bc = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bd = 0
	o = Fn10754(m, E, bb, bc, bd)
	a = m.M
	if w == bd {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if o == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bl = 0
	F = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if F != 0 {
		goto U
	}
	R = bl
	S = 0
	T = e
	G = o
	U = 1045
	goto j
m:
	aY = m.G1
	Fn10762(m, aY+70093, 1043, aY+3421)
	a = m.M
	q = 0
	goto c
n:
	co = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[222])))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aB == 0 {
		goto ai
	}
	cq = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l, aA)
	a = m.M
	d = cq
aj:
	if d != 0 {
		goto ak
	}
	aC = 0
	V = aC
	W = l
	X = aC
	Y = 1043
	goto B
al:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto am
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, ay, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	az = Fn10769(m, ai)
	a = m.M
	if az == 0 {
		goto m
	}
	l = az
	goto n
an:
	if r == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	au = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[216])))
	ai = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[221])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if B == 0 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	l = B
	goto n
q:
	if l2 != 1 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	h = O
	goto o
r:
	ah = 0
	cb = m.G1
	cc = Fn10951(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cb+70178, ah)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cc < ah {
		goto an
	}
	if l2 != 0 {
		h = r
		goto o
	}
	if r != 0 {
		h = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 70178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 107423
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, N+106803, b+32)
	a = m.M
	goto b
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto r
ai:
	cr = m.Env.PyObject_GetAttr(m, l, aA)
	a = m.M
	d = cr
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
aq:
	cs = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[223])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aH == 0 {
		goto ar
	}
	cu = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	i = cu
as:
	aI = 0
	aJ = 1043
	if i != 0 {
		goto at
	}
	R = d
	S = 0
	T = aI
	G = d
	U = aJ
	goto j
ar:
	cv = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	i = cv
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cx = m.G33
	if cw != cx {
		goto au
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK <= 1073741823 {
		goto av
	}
	s = i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto K
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto L
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if e == 0 {
		goto m
	}
	aU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[216])))
	ak = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[228])))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ak, cC)
	a = m.M
	if C == 0 {
		goto aw
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		j = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aV + 1
	j = C
	goto k
M:
	if 1073741823 < aj {
		s = Q
		goto p
	}
	aN = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		s = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = Q
	goto p
au:
	aM = m.Env.PyObject_Str(m, i)
	a = m.M
	if aM != 0 {
		goto ax
	}
	R = d
	S = i
	T = aI
	G = d
	U = aJ
	goto j
av:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aj = aL
	Q = i
	goto M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cy
	Q = aM
	goto M
aw:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ay
	}
	cD = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aW, cE)
	a = m.M
	if cF == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aX = Fn10769(m, ak)
	a = m.M
	if aX != 0 {
		j = aX
		goto k
	}
	goto f
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto az
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a2 = Fn10769(m, al)
	a = m.M
	if a2 == 0 {
		goto v
	}
	n = a2
	goto D
ad:
	cO = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	v = cO
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	w = an
	E = am
	bb = b + 64
	bc = 2
	goto ag
V:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bw = b + 64
	x = ap
	H = ao
	bx = 2
	goto W
X:
	bF = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto Y
	}
	y = c
	z = e
	A = 1045
	goto d
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = b + 68
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[229])))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[230])))
	if aq != c2 {
		goto aF
	}
	bL = 24
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(Z+bL)))
	if bM == 0 {
		goto P
	}
	c5 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bJ, -2147483646, 0)
	a = m.M
	p = c5
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if p == 0 {
		goto ab
	}
	c7 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[231])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bQ == 0 {
		goto aI
	}
	c9 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, p, bP)
	a = m.M
	k = c9
aJ:
	if k != 0 {
		goto aK
	}
	aa = p
	ab = e
	ac = 1046
	goto w
Z:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = c
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = e
	goto a
P:
	c6 = m.Env.PyObject_VectorcallDict(m, Z, bJ, int32(-2147483646), int32(0))
	a = m.M
	p = c6
	goto aH
aF:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if c3&8 == 0 {
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bL = c4
	goto aG
aI:
	da = m.Env.PyObject_GetAttr(m, p, bP)
	a = m.M
	k = da
	goto aJ
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(I <= 1073741823) {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	if I == 1073741823 {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		f = k
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = k
	g = e
	goto a
}
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, b, K, aq, cb, cc, cd, ar, as, A, at, aa, au, B, ce, ab int32
	var cf, C, av, aw, cg, ch, ci, ax, ac, k, L, ay, cj, ck, cl, cm int32
	var az, cn, aA, co, cp, u, ad, cq, cr, N, O, aB, aC, aD, aE, D int32
	var aF, v, aG, e, aH, aI, aJ, aK, aL, aM, aN, cs, aO, aP, l, ct int32
	var aQ, aR, aS, c, cu, aT, aU, n, aV, aW, aX, P, cv, aY, o, cw int32
	var Q, ae, aZ, a0, a1, a2, E, w, a3, a4, a5, f, a6, a7, a8, a9 int32
	var ba, bb, bc, R, cx, af, p, cy, bd, ag, be, ah, bf, cz, q, r int32
	var s, cA, bg, cB, cC, cD, d, ai, cE, bh, cF, cG, aj, cH, cI, cJ int32
	var cK, bi, S, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, cL, bu int32
	var cM, bv, cN, cO, cP, bw, cQ, cR, cS, cT, x, bx, by, bz, bA, cU int32
	var cV, bB, bC, cW, cX, y, bD, ak, al, am, F, g, bE, bF, bG, bH int32
	var cY, cZ, c0, c1, c2, an, bI, bJ, c3, ao, bK, T, bL, c4, c5, c6 int32
	var bM, c7, h, c8, c9, U, V, bN, bO, bP, bQ, G, bR, z, bS, ap int32
	var bT, bU, bV, bW, i, j, W, bX, bY, H, I, X, bZ, b0, Y, b1 int32
	var b2, b3, J, Z, b4, b5, b6, b7, b8, b9, t int32
	_, _, _ = cl, cD, c6
	ca = m.G0
	b = ca - 64
	m.G0 = b
	if l2 == 0 {
		goto r
	}
	K = 0
	aq = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aq < K {
		t = K
		goto b
	}
	if aq == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&4 != 0 {
		goto M
	}
	cd = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if cd == 0 {
		t = K
		goto b
	}
M:
	ar = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if ar == 0 {
		t = K
		goto b
	}
	A = ar
N:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
O:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	au = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[232])))
	ab = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[233])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ab, cf)
	a = m.M
	if C == aa {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	k = C
R:
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 0 {
		goto S
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 59568
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ay+67870, b)
	a = m.M
T:
	i = 0
	j = 93
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		H = i
		I = j
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		H = i
		I = j
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		H = i
		I = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	H = i
	I = j
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	b3 = m.G1
	Fn11295(m, b3+41631, I, b3+896)
	a = m.M
	J = H
	Z = 0
U:
	if J == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		t = Z
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = Z
b:
	m.G0 = b + 64
	return t
r:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as != 0 {
		A = as
		goto N
	}
	t = 0
	goto b
S:
	cm = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[234])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aA == 0 {
		goto V
	}
	co = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, L, az)
	a = m.M
	u = co
W:
	ad = 93
	if u == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G32
	if cq == cr {
		goto X
	}
	D = k
	aF = b + 44
	v = 0
	aG = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	e = Fn11292(m, D, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if v == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if e == aN {
		goto a
	}
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[235])))
	l = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if l == 0 {
		goto Z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+136))
	if aQ != 0 {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		c = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
	c = l
v:
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[236])))
	n = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if n == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aY = aV
	o = n
ae:
	cw = m.G32
	if aY == cw {
		goto af
	}
	E = o
	w = 0
	a3 = b + 44
	a4 = -2147483648
ag:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	f = Fn11292(m, E, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if w == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	if f == ba {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(R)+92))
	af = cx
ah:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
		goto ai
	}
	cy = m.G5
	if p != cy {
		goto aj
	}
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bd != 0 {
		af = bd
		goto ah
	}
	ag = 0
	q = ag
	r = ag
	s = ag
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cA != 0 {
		goto al
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 79840
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bg+67870, b+32)
	a = m.M
	y = 0
d:
	Fn11279(m, y)
	a = m.M
	bD = m.G1
	Fn11295(m, bD+41631, 94, bD+896)
	a = m.M
	Fn11367(m, R, b+60, b+56, b+52)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	F = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	g = Fn11360(m, c, F, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if g == 0 {
		goto m
	}
	cY = m.G26
	if g == cY {
		goto A
	}
	cZ = m.G14
	if g == cZ {
		goto A
	}
	c0 = m.G5
	if g != c0 {
		goto am
	}
A:
	c1 = m.G26
	an = base.B2i32(g == c1)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if an < 0 {
		goto m
	}
	if an != 0 {
		goto ao
	}
	c3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11368(m, c3, ak, al, am)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
m:
	Fn11369(m, R, r, q, s)
	a = m.M
	i = f
	j = ad
	goto c
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto C
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci != 0 {
		goto ap
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	i = ax
	j = 93
	goto c
C:
	ac = Fn11304(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	if ac == 0 {
		goto T
	}
	k = ac
	goto R
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
V:
	cp = m.Env.PyObject_GetAttr(m, L, az)
	a = m.M
	u = cp
	goto W
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if T != 0 {
		goto aq
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL + 8271
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, bL+67870, b+16)
	a = m.M
	i = f
	j = 95
	goto c
a:
	i = 0
	j = ad
	goto c
X:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aB + 1
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	D = O
	aF = b + 40
	v = N
	aG = 2
	goto Y
Z:
	cW = m.G4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetObject(m, cX, aP)
	a = m.M
	goto a
aa:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, e, aO)
	a = m.M
	if aS == 0 {
		goto a
	}
	c = aS
	goto v
l:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ab:
	cU = m.G4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetObject(m, cV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto l
ac:
	P = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, n, e, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if P == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aY = cv
	o = P
	goto ae
af:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	E = Q
	w = ae
	a3 = b + 40
	a4 = 1
	goto ag
aj:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = be + 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
aw:
	cz = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	r = ah
	s = cz
	goto ak
al:
	d = m.Env.PyDict_Copy(m, A)
	a = m.M
	if d == 0 {
		y = 0
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if bh == 0 {
		goto ax
	}
	cF = m.G1
	cG = m.Env.Py_EnterRecursiveCall(m, cF+14034)
	a = m.M
	if cG != 0 {
		y = d
		goto d
	}
	aj = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	S = aj
az:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if r == bn {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[237])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bv != 0 {
		goto aA
	}
	cN = m.Env.PyObject_Call(m, c, bu, int32(0))
	a = m.M
	x = cN
H:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if x == 0 {
		i = f
		j = ad
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
ax:
	bi = m.Env.PyObject_Call(m, ai, l1, d)
	a = m.M
	if bi == 0 {
		y = d
		goto d
	}
	S = bi
	goto az
ay:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH != 0 {
		y = d
		goto d
	}
	cI = m.G1
	cJ = m.G24
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+53319)
	a = m.M
	y = d
	goto d
aA:
	cO = m.G1
	cP = m.Env.Py_EnterRecursiveCall(m, cO+14034)
	a = m.M
	if cP != 0 {
		goto J
	}
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		x = bw
		goto H
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ != 0 {
		goto J
	}
	cR = m.G1
	cS = m.G24
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetString(m, cT, cR+53319)
	a = m.M
J:
	x = 0
	goto H
ao:
	Fn11279(m, ak)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	Fn11279(m, al)
	a = m.M
	Fn11279(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	Fn11369(m, R, r, q, s)
	a = m.M
	goto f
am:
	c2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c2
	goto an
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		h = T
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h = c7
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = m.G32
	if c8 == c9 {
		goto aC
	}
	G = h
	bR = -2147483647
	z = 0
	bS = b + 44
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	ap = Fn11292(m, G, bS, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if z == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if ap != 0 {
		goto aE
	}
	H = f
	I = 95
	goto e
aC:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	G = V
	bR = 2
	z = U
	bS = b + 40
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	J = f
	Z = ap
	goto U
}
func Fn12347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b8, b, h, o, b9, P, Q, aq, ca, cb, ar, cc, as, cd, at int32
	var R, au, ce, av, cf, aw, S, ax, cg, ay, ch, az, T, aA, ci, aB int32
	var cj, aC, U, aD, ck, aE, cl, aF, V, aG, cm, aH, cn, aI, W, aJ int32
	var co, aK, cp, aL, X, cq, t, cr, cs, ct, u, aM, aN, Y, aO, cu int32
	var l, cv, aP, aQ, cw, aR, cx, cy, aS, Z, cz, cA, aT, v, cB, cC int32
	var cD, cE, cF, aa, cG, cH, aU, cI, cJ, ab, cK, cL, aV, cM, cN, ac int32
	var cO, cP, j, ad, ae, af, ag, ah, ai, aj, aW, n, cQ, ak, cR, p int32
	var aX, aY, cS, cT, cU, aZ, d, a0, al, cV, cW, i, a1, a2, k, c int32
	var a3, cX, cY, cZ, a4, c0, c1, c2, a5, c3, c4, c5, a6, c6, c7, c8 int32
	var a7, c9, da, db, a8, dc, dd, de, a9, df, dg, dh, am, di, dj, dk int32
	var dl, dm, dn, ba, bb, do, dp, an, ao, bc, bd, be, bf, q, bg, bh int32
	var ap, bi, bj, bk, bl, bm, bn, bo, bp, e, f, g, bq, br, bs, bt int32
	var bu, bv, bw, bx, r, by, w, x, bz, bA, y, bB, bC, z, bD, bE int32
	var A, bF, bG, B, bH, bI, C, bJ, bK, D, bL, bM, E, bN, bO, bP int32
	var bQ, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ, b0 int32
	var K, b1, b2, L, b3, b4, b5, b6, b7, s int32
	var N, dq, dr, ds, dt int64
	_, _ = ct, cD
	O = 0
	b8 = m.G0
	b = b8 - 144
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == O {
		s = O
		goto b
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	dq = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 79232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, v+106803, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	b7 = m.G1
	Fn12287(m, b7+79198, 277, b7+3254)
	a = m.M
	s = O
b:
	m.G0 = b + 144
	return s
m:
	aW = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[243])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[244])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if p == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		d = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
	d = p
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), al)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i != 0 {
		goto P
	}
	bp = 306
Q:
	e = al
	f = bp
	g = 0
a:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if i == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		r = f
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		r = f
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
d:
	by = m.G1
	Fn12287(m, by+79198, r, by+3254)
	a = m.M
	w = 0
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bP {
		s = w
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		s = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = w
	goto b
E:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	if 1073741823 < aa {
		goto S
	}
	cH = m.G5
	aU = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	ab = aU
T:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	if 1073741823 < ab {
		goto U
	}
	cL = m.G5
	aV = ab + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV
	ac = aV
V:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	if 1073741823 < ac {
		goto W
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ac + 1
W:
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	ad = j
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
	goto m
F:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aa = cF
	goto E
y:
	if l2 != 1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	cu = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	if l < 1073741824 {
		goto Y
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
Z:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Z = cw
aa:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if 1073741823 < Z {
		goto F
	}
	cA = m.G5
	aT = Z + 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aT
	aa = aT
	goto E
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
z:
	ca = m.G1
	cb = Fn12327(m, l3, l1+l2<<2, b+64, h, b+112, l2, P, ca+79232, 1)
	a = m.M
	if cb < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		R = ar
		goto ab
	}
	cc = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < as {
		goto ac
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	R = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au != 0 {
		S = au
		goto ad
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto ae
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	S = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		T = ax
		goto af
	}
	cg = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ag
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	T = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA != 0 {
		U = aA
		goto ah
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto ai
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	U = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aD != 0 {
		V = aD
		goto aj
	}
	ck = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aE {
		goto ak
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	V = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG != 0 {
		W = aG
		goto al
	}
	cm = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aH {
		goto am
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	W = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ != 0 {
		X = aJ
		goto an
	}
	co = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aK {
		goto ao
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	X = aL
an:
	if l2 != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cq != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 79232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+106803, b+32)
	a = m.M
	goto e
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto z
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if l < 1073741822 {
		goto ar
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	goto F
Y:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	if l != 1073741823 {
		goto aq
	}
	goto Z
ar:
	cy = m.G5
	aS = l + 3
	*(*int32)(unsafe.Add(a, uint32(cy))) = aS
	Z = aS
	goto aa
S:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = cJ
	goto T
U:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ac = cN
	goto V
x:
	r = 306
	goto d
N:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aY, cT)
	a = m.M
	if cU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn12289(m, ak)
	a = m.M
	if aZ == 0 {
		goto x
	}
	d = aZ
	goto B
P:
	k = 307
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bp = k
		goto Q
	}
	a3 = 0
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[246])))
	cZ = m.Env.PyDict_SetItem(m, c, cY, ae)
	a = m.M
	if !(a3 <= cZ) {
		e = a3
		f = k
		g = c
		goto a
	}
	a4 = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[247])))
	c2 = m.Env.PyDict_SetItem(m, c, c1, af)
	a = m.M
	if !(a4 <= c2) {
		e = a4
		f = k
		g = c
		goto a
	}
	a5 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[248])))
	c5 = m.Env.PyDict_SetItem(m, c, c4, ag)
	a = m.M
	if !(a5 <= c5) {
		e = a5
		f = k
		g = c
		goto a
	}
	a6 = 0
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[249])))
	c8 = m.Env.PyDict_SetItem(m, c, c7, ah)
	a = m.M
	if !(a6 <= c8) {
		e = a6
		f = k
		g = c
		goto a
	}
	a7 = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[250])))
	db = m.Env.PyDict_SetItem(m, c, da, ai)
	a = m.M
	if !(a7 <= db) {
		e = a7
		f = k
		g = c
		goto a
	}
	a8 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[251])))
	de = m.Env.PyDict_SetItem(m, c, dd, aj)
	a = m.M
	if !(a8 <= de) {
		e = a8
		f = k
		g = c
		goto a
	}
	a9 = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[252])))
	dh = m.Env.PyDict_SetItem(m, c, dg, ad)
	a = m.M
	if !(a9 <= dh) {
		e = a9
		f = k
		g = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	di = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dj = m.G10
	if am == dj {
		goto G
	}
	if di&536870912 != 0 {
		goto G
	}
	dk = m.G10
	dl = m.Env.PyType_IsSubtype(m, am, dk)
	a = m.M
	if dl == 0 {
		goto at
	}
G:
	dm = Fn12328(m, c, h)
	a = m.M
	ba = dm
au:
	bb = 0
	if bb <= ba {
		goto av
	}
	e = c
	f = 310
	g = bb
	goto a
at:
	dn = Fn12329(m, c, h)
	a = m.M
	ba = dn
	goto au
av:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = m.G32
	if do == dp {
		goto aw
	}
	q = d
	bg = b + 68
	bh = -2147483647
	ap = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bi = Fn12286(m, q, bg, bh, c)
	a = m.M
	Fn12275(m, ap)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bi != 0 {
		w = bi
		goto R
	}
	goto x
aw:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	q = an
	bg = b + 64
	bh = 2
	ap = ao
	goto ax
}
