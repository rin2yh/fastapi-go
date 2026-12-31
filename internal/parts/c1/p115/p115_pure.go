//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p114"
	"unsafe"
)

func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, f, bl, T, p, U, g, bm, G, V, bn, bo, v, r, W, bp int32
	var bq, br, H, X, bs, bt, Y, Z, aa, ab, y, ac, bu, ad, d, I int32
	var ae, b, q, bv, bw, af, bx, J, ag, K, ah, ai, L, N, aj, ak int32
	var by, bz, bA, al, am, an, ao, ap, z, A, aq, ar, as, B, at, au int32
	var av, bB, bC, s, O, aw, ax, ay, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var az, aA, bL, t, n, aB, aC, bM, bN, aD, bO, bP, bQ, aE, C, D int32
	var bR, bS, bT, c, bU, o, bV, bW, aF, bX, aG, bY, aH, aI, aJ, bZ int32
	var aK, aL, b0, b1, aM, b2, aN, aO, b3, aP, aQ, b4, aR, b5, aS, b6 int32
	var aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, w, aU, ch, P, E int32
	var Q, aV, e, ci, cj, ck, cl, aW, aX, aY, aZ, a0, F, cm, R, a1 int32
	var cn, co, a2, a3, a4, a5, h, i, j, k, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, u, S, cp, bg, x, bh int32
	var cq, cr, bi, bj int64
	var cs float64
	_, _, _ = br, bQ, cf
	bk = m.G0
	f = bk - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bh = 0
		goto C
	}
	T = 636
	if l2 == 0 {
		u = T
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	g = m.Env.PyList_New(m, U)
	a = m.M
	if g == U {
		u = T
		goto b
	}
	bm = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		v = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	v = bo
D:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if r != 0 {
		goto E
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 99019
	bp = m.G43
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, W+10711, f)
	a = m.M
	H = 0
	h = 636
	i = H
	j = H
	k = v
	l = H
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if l == 0 {
		u = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		u = h
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = h
b:
	S = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == S {
		x = S
		goto d
	}
	bg = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, bg+37302, u, bg+2009)
	a = m.M
	x = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	bh = x
C:
	m.G0 = f + 48
	return bh
E:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = m.G11
	if X == bs {
		goto F
	}
	bt = m.G13
	if X != bt {
		goto G
	}
F:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		Z = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	Z = 0
H:
	d = r
	I = Z
	ae = 0
I:
	b = v
	q = ae
l:
	if I != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if af <= q {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag < 1073741824 {
		ai = ag
		L = J
		goto q
	}
	N = J
r:
	ap = N
	z = q + 1
L:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	if A == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
M:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	if B == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G27
	bC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	if av != bB {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O&1 == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	n = s
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != 0 {
		goto P
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD + 58598
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aD+68169, f+16)
	a = m.M
	aE = 0
	h = 637
	i = aE
	j = d
	k = n
	l = aE
	goto a
u:
	h = a3
	i = a4
	j = a5
	k = a2
	l = 0
	goto a
G:
	aa = 636
	ab = 0
	y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if y == 0 {
		ac = 0
		h = aa
		i = ab
		j = ac
		k = v
		l = ac
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ad == 0 {
		a2 = v
		a3 = aa
		a4 = ab
		a5 = y
		goto u
	}
	d = y
	I = ad
	ae = -1
	goto I
v:
	a2 = b
	a3 = 636
	a4 = 0
	a5 = d
	goto u
w:
	h = 636
	i = 0
	j = d
	k = n
	l = C
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		x = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = g
	goto d
J:
	aj = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aj != 0 {
		ap = aj
		z = q
		goto L
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn276(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	N = L
	goto r
K:
	if af <= q {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		N = K
		goto r
	}
	ai = ah
	L = K
	goto q
c:
	if t == 0 {
		goto v
	}
	n = t
	goto s
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		goto R
	}
	aA = az
S:
	bL = m.Env.PyLong_FromLong(m, aA+1)
	a = m.M
	t = bL
	goto c
N:
	bI = m.G25
	if av != bI {
		goto T
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(cs, float64(1)))
	a = m.M
	t = bJ
	goto c
O:
	ax = O & 2
	ay = int32(uint32(O) >> 3)
	if ay == 1 {
		goto Q
	}
	if ay != 2 {
		goto U
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bi = cq<<30 | cr
	if ax != 0 {
		goto V
	}
	bj = bi
W:
	bD = m.Env.PyLong_FromLongLong(m, bj+1)
	a = m.M
	t = bD
	goto c
U:
	bE = m.G27
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	t = bH
	goto c
V:
	bj = 0 - bi
	goto W
T:
	bK = m.Env.PyNumber_Add(m, b, s)
	a = m.M
	t = bK
	goto c
R:
	aA = 0 - az
	goto S
P:
	C = 0
	D = 637
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = m.Env.PyNumber_Lshift(m, bS, bT)
	a = m.M
	if c == 0 {
		h = D
		i = 0
		j = d
		k = n
		l = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	o = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = m.G27
	if bV != bW {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G27
	if aF != bX {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(aG) {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = bY * (1 - aG&3)
	if aH != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aa:
	aU = o
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aU
	Q = ch
ac:
	if 1073741823 < Q {
		e = E
		goto f
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = E
f:
	ci = m.G26
	if e == ci {
		goto y
	}
	cj = m.G14
	if e == cj {
		goto y
	}
	ck = m.G5
	if e != ck {
		goto ad
	}
y:
	cl = m.G26
	aY = base.B2i32(e == cl)
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aY == 0 {
		b = n
		q = z
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm <= R {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cn+R<<2))) = F
	b = n
	q = z
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	E = c
	Q = P
	goto ac
g:
	if w == 0 {
		h = D
		i = c
		j = d
		k = n
		l = C
		goto a
	}
	aU = w
	goto ab
X:
	cg = m.Env.PyNumber_And(m, o, c)
	a = m.M
	w = cg
	goto g
o:
	aP = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aQ == 0 {
		goto h
	}
	b4 = m.G39
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	if b4 != aR {
		w = aR
		goto g
	}
	b5 = m.G39
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aS {
		goto h
	}
	b6 = m.G39
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT
	if aT != 0 {
		goto h
	}
	b7 = m.G39
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 38
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b9
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 44
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+107609, f+32)
	a = m.M
	h = D
	i = c
	j = d
	k = n
	l = C
	goto a
B:
	b2 = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aO == 0 {
		goto o
	}
	b3 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	w = b3
	goto g
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b1&1 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ah
	}
	e = c
	goto f
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = bZ * (1 - aJ&3)
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto aj
	}
	e = c
	goto f
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, aK&aH)
	a = m.M
	w = b0
	goto g
aj:
	P = aL + 1
	goto A
ah:
	P = aM + 1
	goto A
ad:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ae
	}
	h = D
	i = aW
	j = d
	k = n
	l = e
	goto a
af:
	co = m.Env.PyList_Append(m, g, F)
	a = m.M
	if co == 0 {
		b = n
		q = z
		goto l
	}
	goto w
	goto w
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ae, bh, z, af, R, ag, S, ah, bi, bj, T, ai, U, aj int32
	var A, bk, bl, bm, bn, bo, ak, V, W, al, bp, am, an, X, k, l int32
	var bq, br, bs, bt, ao, bu, ap, i, Y, bv, aq, bw, bx, e, ar, by int32
	var bz, as, at, au, av, aw, B, bA, ax, bB, Z, C, D, E, ay, F int32
	var c, q, g, h, bC, bD, az, bE, aa, aA, ab, aB, ac, aC, ad, aD int32
	var aE, bF, bG, bH, aF, aG, aH, d, r, aI, aJ, bI, aK, bJ, aL, bK int32
	var bL, j, aM, aN, aO, bM, aP, bN, aQ, bO, bP, f, bQ, bR, aR, G int32
	var aS, bS, bT, bU, bV, aT, H, aU, aV, aW, aX, aY, aZ, I, s, J int32
	var K, a0, a1, n, o, p, a2, a3, t, u, a4, v, w, a5, a6, L int32
	var a7, a8, N, a9, ba, x, O, bW, bX, bY, P, bb, bc, Q, bd, be int32
	var bf, y int32
	var bZ int64
	_, _ = bm, bY
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bZ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 96788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29282
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+107209, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bf = m.G1
	Fn1193(m, bf+96759, 539, bf+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 96788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29282
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, O+107209, b+32)
	a = m.M
	goto b
F:
	x = k + 2
	goto a
G:
	x = k + 3
	goto a
e:
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aq == 0 {
		goto H
	}
	bw = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Y, ap)
	a = m.M
	e = bw
I:
	if e != 0 {
		goto J
	}
	t = 0
	u = 541
f:
	a4 = m.G1
	Fn1193(m, a4+96759, u, a4+2429)
	a = m.M
	v = t
	w = 0
K:
	if v == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		y = w
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		y = w
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = w
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 72 + l2<<2
	al = ak
M:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == 0 {
		x = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto M
	}
	X = am
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = X
	l = b + 72 + X<<2
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq == 0 {
		x = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if br != 0 {
		goto O
	}
	x = k + 1
	goto a
C:
	bn = m.G1
	bo = Fn1234(m, l3, af, b+56, b+72, l2, z, bn+96788)
	a = m.M
	if bo < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bi = m.G1
	bj = Fn1234(m, l3, af, b+56, b+72, l2, z, bi+96788)
	a = m.M
	if bj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto s
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bt == 0 {
		goto G
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto N
	}
	goto e
H:
	bx = m.Env.PyObject_GetAttr(m, Y, ap)
	a = m.M
	e = bx
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G11
	if ar == by {
		goto T
	}
	bz = m.G13
	if ar != bz {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	F = 0
	c = e
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto X
	}
	if az <= h {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		ac = aa
		aC = aA
		goto u
	}
	ad = aa
v:
	d = ad
	r = h + 1
Y:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bI = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aL == 0 {
		goto Z
	}
	bK = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	n = d
	o = 542
	p = c
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		t = n
		u = o
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		t = n
		u = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = n
	u = o
	goto f
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if K == 0 {
		t = I
		u = J
		goto f
	}
	n = I
	o = J
	p = K
	goto o
x:
	if 1073741823 < Z {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	c = D
	q = E
	goto m
U:
	av = 0
	aw = 541
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B != 0 {
		goto ac
	}
	I = av
	s = e
	J = aw
	K = 0
	goto p
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	Z = at
	C = au
	D = e
	E = au
	goto x
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		I = av
		s = e
		J = aw
		K = B
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bB
	C = -1
	D = B
	E = ax
	goto x
y:
	I = d
	s = aY
	J = aZ
	K = c
	goto p
ad:
	aY = f
	aZ = 543
	goto y
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
ae:
	v = g
	w = i
	goto K
W:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		d = aD
		r = h
		goto Y
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn1272(m, aE, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	n = g
	o = 541
	p = c
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto v
X:
	if az <= h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto v
	}
	ac = ab
	aC = aB
	goto u
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
Z:
	bL = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bL
	goto aa
ab:
	aM = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= aM) {
		aY = j
		aZ = 542
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aM != 0 {
		g = d
		h = r
		goto g
	}
	bM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aQ == 0 {
		goto ag
	}
	bO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bO
ah:
	if f != 0 {
		goto ai
	}
	n = d
	o = 543
	p = c
	goto o
ag:
	bP = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bP
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if bQ != bR {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR <= G {
		goto B
	}
	if G <= aR>>1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS+G<<2))) = d
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		g = d
		h = r
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		g = d
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = d
	h = r
	goto g
q:
	goto ad
aj:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto i
B:
	bT = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto q
	goto q
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, W, a6, w, X, D, Y, E, Z, a7, a8, F, aa, G, ab int32
	var x, a9, ba, bb, bc, bd, ac, H, I, ad, be, ae, af, J, o, p int32
	var bf, bg, bh, bi, ag, bj, ah, r, f, bk, ai, bl, bm, c, aj, ak int32
	var bn, bo, bp, bq, al, am, an, i, ao, br, K, ap, bs, bt, d, aq int32
	var bu, L, bv, s, ar, as, bw, bx, by, at, g, bz, bA, N, O, au int32
	var av, aw, ax, t, ay, q, az, h, aA, aB, aC, aD, aE, bB, bC, aF int32
	var e, aG, aH, bD, aI, bE, bF, aJ, bG, bH, aK, aL, aM, aN, aO, P int32
	var Q, R, S, T, U, V, aP, j, k, l, n, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, z, aY, aZ, u, A, bI, bJ, bK, B, a0, a1, C int32
	var a2, a3, a4, v int32
	var bL int64
	_, _ = bb, bK
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 73656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+107209, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a4 = m.G1
	Fn1541(m, a4+73603, 318, a4+1088)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 73656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29282
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+107209, b+32)
	a = m.M
	goto c
E:
	u = o + 2
	goto a
F:
	u = o + 3
	goto a
f:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto G
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bl
H:
	aj = 329
	if c != 0 {
		goto I
	}
	ak = 0
	P = ak
	Q = ak
	R = aj
q:
	S = 0
	T = P
	U = Q
	V = R
r:
	aP = m.G1
	Fn1541(m, aP+73603, V, aP+1088)
	a = m.M
	j = S
	k = T
	l = U
	n = 0
h:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		v = n
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		v = n
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = n
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	ad = ac
K:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be == 0 {
		u = H
		goto a
	}
	ae = H + 1
	af = ad + -1
	if af != 0 {
		H = ae
		I = I + 4
		ad = af
		goto K
	}
	J = ae
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = J
	p = b + 56 + J<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == 0 {
		u = o
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bg != 0 {
		goto M
	}
	u = o + 1
	goto a
B:
	bc = m.G1
	bd = Fn1588(m, l3, X, b+64, b+56, l2, w, bc+73656)
	a = m.M
	if bd < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a7 = m.G1
	a8 = Fn1588(m, l3, X, b+64, b+56, l2, w, a7+73656)
	a = m.M
	if a8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto p
M:
	bh = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bi == 0 {
		goto F
	}
	ag = o + 4
	if ag != 2 {
		o = ag
		p = p + 16
		goto L
	}
	goto f
G:
	bm = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bm
	goto H
I:
	bn = m.G26
	if c == bn {
		goto t
	}
	bo = m.G14
	if c == bo {
		goto t
	}
	bp = m.G5
	if c != bp {
		goto R
	}
t:
	bq = m.G26
	an = base.B2i32(c == bq)
S:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 0 {
		goto T
	}
	if 1073741823 < i {
		goto u
	}
	ao = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[9])))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[9])))
	d = bt
b:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	g = s
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G32
	if bz == bA {
		goto V
	}
	t = g
	ay = b + 68
	q = 0
	az = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = Fn1568(m, t, ay, az)
	a = m.M
	if q == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if h == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aF = 0
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e != 0 {
		goto Y
	}
	S = aF
	T = d
	U = h
	V = 332
	goto r
n:
	P = d
	Q = 0
	R = 330
	goto q
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	P = 0
	Q = al
	R = aj
	goto q
R:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		goto Z
	}
	an = am
	goto S
T:
	if 1073741823 < i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto aa
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	at = Fn1543(m, L)
	a = m.M
	if at == 0 {
		goto n
	}
	g = at
	goto v
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = N
	ay = b + 64
	q = O
	az = 3
	goto W
Y:
	bD = m.G5
	if e != bD {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = m.G5
	if aI <= 1073741823 {
		goto ae
	}
	j = bE
	k = d
	l = h
	n = r
	goto h
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aK == 0 {
		goto ag
	}
	j = e
	k = d
	l = h
	n = aK
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	bF = m.G5
	j = bF
	k = d
	l = h
	n = r
	goto h
ag:
	S = e
	T = d
	U = h
	V = 335
	goto r
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a8, b, a9, D, E, L, ba, bb, g, x, bc, bd, be, y, N int32
	var c, O, bf, F, bg, p, P, z, bh, bi, bj, Q, R, S, bk, bl int32
	var bm, T, U, e, bn, bo, A, h, V, W, X, Y, Z, bp, aa, G int32
	var ab, bq, ac, i, q, r, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var br, am, bs, an, bt, bu, ao, ap, aq, ar, bv, H, bw, s, as, at int32
	var bx, by, bz, au, av, aw, B, ax, ay, az, f, bA, bB, I, J, aA int32
	var aB, aC, aD, t, aE, n, aF, aG, k, aH, aI, aJ, aK, bC, aL, bD int32
	var aM, bE, bF, aN, aO, aP, l, bG, aQ, bH, aR, bI, bJ, aS, aT, aU int32
	var bK, aV, bL, aW, bM, bN, bO, bP, aX, aY, aZ, a0, u, v, a1, a2 int32
	var a3, a4, d, a5, o, C, a6, a7, w int32
	var bQ int64
	_, _ = be, bj
	K = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a9 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == K {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107829
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, z+107209, b)
	a = m.M
b:
	U = m.G1
	Fn1914(m, U+87025, 54, U+2217)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		w = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		w = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = o
	goto c
a:
	a5 = m.G1
	Fn1914(m, a5+87025, d, a5+2217)
	a = m.M
	o = 0
	goto d
e:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn != bo {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
D:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Z = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	if aa == 0 {
		goto E
	}
	i = aa
	q = A
	r = h
	ad = b + 56
	ae = 1
F:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
G:
	j = m.Env.PyObject_Vectorcall(m, q, ad, ae, i)
	a = m.M
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto H
	}
	d = 57
	goto a
I:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	bk = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, S, bl)
	a = m.M
	if bm != 0 {
		goto J
	}
	d = 57
	goto a
K:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	O = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, F, bg)
	a = m.M
	if p == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		e = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	e = p
	goto e
k:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto g
l:
	ba = m.G1
	bb = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, D, ba+87686)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < 0 {
		goto K
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107829
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+107209, b+32)
	a = m.M
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
p:
	T = Fn1917(m, F)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 57
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a3
	goto a
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		d = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		d = u
		goto a
	}
	a3 = u
	a4 = v
	goto q
i:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto N
	}
	t = f
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn1906(m, t, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	d = 59
	goto a
s:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax <= 1073741823 {
		goto Q
	}
	d = 57
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	B = A
	goto s
B:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	ab = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
	if ac == G {
		B = e
		goto s
	}
	i = ac
	q = e
	r = G
	ad = b + 60
	ae = -2147483648
	goto F
H:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[19])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if an == 0 {
		goto R
	}
	bt = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bt
S:
	if 0 <= ao {
		goto T
	}
	u = 57
	v = j
	goto h
R:
	bu = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bu
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ar = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[15])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bv, H, bw)
	a = m.M
	if s == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	f = s
	goto i
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, at, by)
	a = m.M
	if bz != 0 {
		goto V
	}
	d = 59
	goto a
v:
	au = Fn1917(m, H)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	d = 59
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	az = 57
	if ay != 0 {
		d = az
		goto a
	}
	a3 = az
	a4 = B
	goto q
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	t = I
	aE = b + 56
	n = J
	aF = 1
	goto O
P:
	bC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aM == 0 {
		goto Y
	}
	bE = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, k)
	a = m.M
	aN = bE
Z:
	if 0 <= aN {
		goto aa
	}
	u = 59
	v = k
	goto h
Y:
	bF = m.Env.PyObject_SetAttr(m, c, aL, k)
	a = m.M
	aN = bF
	goto Z
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 61
		goto a
	}
	bG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[22])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if aR == 0 {
		goto ab
	}
	bI = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = bI
ac:
	if 0 <= aS {
		goto ad
	}
	u = 61
	v = l
	goto h
ab:
	bJ = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = bJ
	goto ac
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bK = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[23])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aW == 0 {
		goto ae
	}
	bM = m.G14
	bN = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, bM)
	a = m.M
	aX = bN
af:
	if 0 <= aX {
		goto ag
	}
	d = 63
	goto a
ae:
	bO = m.G14
	bP = m.Env.PyObject_SetAttr(m, c, aV, bO)
	a = m.M
	aX = bP
	goto af
ag:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = a0
	goto d
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, R, a7, D, E, S, F, T, G, a8, a9, U, ba, V, bb int32
	var W, H, bc, v, bd, be, bf, w, X, Y, x, Z, I, J, aa, bg int32
	var ab, bh, ac, j, d, bi, bj, ad, h, ae, K, bk, bl, bm, af, k int32
	var ag, ah, o, bn, ai, aj, ak, bo, bp, bq, y, al, am, an, ao, L int32
	var br, bs, bt, z, ap, aq, ar, as, c, at, au, bu, N, bv, s, av int32
	var aw, bw, bx, by, ax, ay, e, bz, az, bA, aA, bB, bC, g, A, aB int32
	var bD, bE, O, P, aC, aD, aE, aF, t, p, aG, aH, f, aI, aJ, aK int32
	var aL, aM, aN, aO, bF, bG, aP, aQ, Q, aR, aS, aT, q, r, aU, aV int32
	var aW, aX, l, n, aY, aZ, a0, a1, i, B, a2, a3, C, a4, a5, u int32
	var bH int64
	_, _, _ = bf, bn, bq
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69738
	bn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ai = o + 7868
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto E
	}
	aj = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto G
	}
	ak = o + 29282
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, o+107209, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	an = m.G1
	Fn2591(m, an+69716, 850, an+2886)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		u = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
e:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if n == 0 {
		i = l
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		i = l
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = l
	goto b
r:
	l = 0
	n = aX
	goto e
I:
	if 1073741823 < A {
		goto s
	}
	aV = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aW = m.G1
	Fn2591(m, aW+69716, 864, aW+2886)
	a = m.M
	aX = c
	goto r
a:
	aU = m.G1
	Fn2591(m, aU+69716, q, aU+2886)
	a = m.M
	aX = r
	goto r
j:
	bz = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[34])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aA == 0 {
		goto J
	}
	bB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	g = bB
K:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto I
	}
	if 1073741823 < A {
		goto t
	}
	aB = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G32
	if bD == bE {
		goto L
	}
	t = g
	p = 0
	aG = -2147483647
	aH = ad
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn2583(m, t, aH, aG)
	a = m.M
	if p == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aM = 864
	if f == 0 {
		q = aM
		r = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
N:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), aO)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto l
	}
	Q = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		aS = Q
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
O:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aP != 0 {
		l = aP
		n = c
		goto e
	}
	q = aM
	r = c
	goto a
P:
	ay = m.G1
	Fn2591(m, ay+69716, 858, ay+2886)
	a = m.M
	i = 0
	goto b
Q:
	if k == h {
		goto R
	}
	c = k
m:
	if c != h {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		l = j
		n = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	l = j
	n = c
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	ad = b + 68
	h = Fn2583(m, bj, ad, -2147483648)
	a = m.M
	if h == 0 {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	K = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	af = 0
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483644), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if k != 0 {
		goto Q
	}
	q = 859
	r = af
	goto a
n:
	switch l2 + -1 {
	case 0:
		I = 0
		goto w
	case 1:
		goto U
	default:
		goto B
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
o:
	G = 0
	a8 = m.G1
	a9 = Fn2694(m, l3, l1+l2<<2, b+64, G, b+56, l2, D, a8+69738, G)
	a = m.M
	if a9 < G {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U != 0 {
		H = U
		goto V
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto W
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
W:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	H = W
V:
	if l2 != 0 {
		j = H
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 69738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107829
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+107209, b+32)
	a = m.M
	goto g
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I != 0 {
		j = I
		goto f
	}
	bg = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ab {
		goto aa
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab + 1
aa:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	j = ac
	goto f
U:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	I = x
	goto w
C:
	ai = o + 8549
	goto D
E:
	aj = 1
	goto F
G:
	ak = o + 107829
	goto H
R:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	L = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if z == 0 {
		q = 861
		r = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		c = z
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = z
	goto m
S:
	au = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[33])))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, N, bv)
	a = m.M
	if s == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		e = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	e = s
	goto j
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto y
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aw, bx)
	a = m.M
	if by != 0 {
		goto ae
	}
	q = 864
	r = c
	goto a
y:
	ax = Fn2594(m, N)
	a = m.M
	if ax != 0 {
		e = ax
		goto j
	}
	q = 864
	r = c
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	bC = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	g = bC
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = O
	p = P
	aG = 2
	aH = b + 64
	goto M
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a6, b, aa, s, ab, F, ac, G, ad, H, ae, I, a7, a8, J int32
	var af, K, ag, L, ah, t, a9, ba, bb, N, bc, bd, ai, aj, O, P int32
	var be, Q, R, j, k, bf, bg, bh, bi, ak, c, al, bj, l, bk, bl int32
	var bm, am, an, ao, bn, S, bo, o, ap, aq, bp, bq, br, ar, d, bs int32
	var as, bt, at, bu, bv, e, u, au, bw, bx, T, U, av, aw, ax, ay int32
	var az, p, n, aA, h, aB, aC, aD, aE, V, by, bz, v, w, aF, aG int32
	var aH, aI, bA, bB, aJ, aK, aL, aM, aN, aO, aP, f, g, aQ, aR, W int32
	var bC, x, X, Y, aS, i, y, aT, aU, z, aV, aW, A, aX, aY, q int32
	var B, bD, bE, bF, C, aZ, a0, D, a1, a2, E, a3, a4, a5, r int32
	var bG, bH int64
	_, _ = bb, bF
	Z = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == Z {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+107209, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a5 = m.G1
	Fn2925(m, a5+64490, 157, a5+873)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 64605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+107209, b+32)
	a = m.M
	goto c
E:
	q = k + 2
	goto b
F:
	q = k + 3
	goto b
G:
	q = l2 + P
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[38])))
	bm = m.Env.PyObject_HasAttrWithError(m, c, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		f = 166
		g = c
		goto a
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	i = c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		r = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		r = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be == 0 {
		goto G
	}
	Q = P + 1
	if aj^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + R<<2
	k = R
M:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		q = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto N
	}
	q = k + 1
	goto b
B:
	N = 0
	bc = m.G1
	bd = Fn3010(m, l3, ab, b+64, N, b+80, l2, s, bc+64605, N)
	a = m.M
	if bd < N {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a7 = m.G1
	a8 = Fn3010(m, l3, ab, b+64, I, b+80, l2, s, a7+64605, I)
	a = m.M
	if a8 < I {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
N:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto F
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto M
	}
	goto f
r:
	if 1073741823 < X {
		i = x
		goto i
	}
	aS = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		i = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = x
	goto i
s:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	x = aR
	X = bC
	Y = W
	goto r
a:
	aQ = m.G1
	Fn2925(m, aQ+64490, f, aQ+873)
	a = m.M
	aR = 0
	W = g
	goto s
I:
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, S, bo)
	a = m.M
	if o == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	d = o
t:
	bs = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[41])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if at == 0 {
		goto V
	}
	bu = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bu
W:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto X
	}
	if 1073741823 < u {
		goto u
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G32
	if bw == bx {
		goto Y
	}
	az = b + 68
	p = e
	n = 0
	aA = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn2918(m, p, az, aA)
	a = m.M
	if n == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	V = 169
	if h == 0 {
		f = V
		g = c
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	v = m.Env.PyUnicode_Join(m, bz, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto aa
	}
	if 1073741823 < w {
		goto w
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aJ == 0 {
		goto ac
	}
	aR = aJ
	W = v
	goto s
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	x = c
	X = an
	Y = c
	goto r
m:
	f = 169
	g = c
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ad
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ar = Fn2928(m, S)
	a = m.M
	if ar == 0 {
		goto m
	}
	d = ar
	goto t
V:
	bv = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bv
	goto W
z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto m
X:
	aN = 169
	if 1073741823 < u {
		f = aN
		g = c
		goto a
	}
	aO = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		f = aN
		g = c
		goto a
	}
	aP = d
	goto z
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
af:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	az = b + 64
	p = T
	n = U
	aA = 2
	goto Z
aa:
	if 1073741823 < w {
		f = V
		g = c
		goto a
	}
	aM = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM == 0 {
		aP = h
		goto z
	}
	f = V
	g = c
	goto a
ac:
	f = 170
	g = v
	goto a
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bm, bn, ac, G, bo, bp, bq, br, H, ad, bs, bt, ae, bu, I int32
	var af, bv, bw, n, o, ag, bx, by, ah, ai, aj, ak, v, bz, al, am int32
	var an, bA, bB, ao, ap, bC, bD, r, s, d, f, h, c, bE, bF, aq int32
	var bG, J, ar, K, as, L, at, N, au, av, bH, bI, bJ, aw, ax, ay int32
	var az, bK, w, O, aA, bL, aB, bM, P, aC, bN, bO, aD, x, aE, aF int32
	var y, aG, z, aH, aI, aJ, Q, aK, aL, aM, bP, bQ, p, R, aN, aO int32
	var aP, bR, bS, bT, bU, bV, bW, bX, bY, aQ, aR, bZ, q, g, aS, aT int32
	var b0, aU, b1, b2, b3, S, A, T, aV, b4, aW, B, aX, aY, b5, e int32
	var aZ, b6, b7, b8, b9, t, U, a0, a1, ca, a2, cb, cc, cd, ce, cf int32
	var a3, cg, a4, ch, u, a5, ci, a6, a7, a8, a9, C, V, ba, cj, bb int32
	var W, bc, ck, bd, D, be, bf, bg, X, Y, Z, aa, ab, bh, i, j int32
	var k, l, E, cl, bi, F, bj int32
	var cm, cn, bk, bl int64
	var co float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bm {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		bj = 0
	}
D:
	return bj
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	bj = F
	goto D
a:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, l)
	a = m.M
	Fn3045(m, k)
	a = m.M
	E = 0
	Fn3045(m, E)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cl == E {
		F = E
		goto d
	}
	bi = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, bi+20096, j, bi+1860)
	a = m.M
	F = E
	goto d
h:
	bh = 0
	i = bh
	j = aa
	k = ab
	l = bh
	goto a
i:
	i = X
	j = Y
	k = 0
	l = Z
	goto a
o:
	X = c
	Y = 110
	Z = d
	goto i
p:
	i = g
	j = bg
	k = 0
	l = d
	goto a
e:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto E
	}
	bg = 117
	goto p
q:
	aa = 119
	ab = 0
	goto h
r:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		F = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	F = a9
	goto d
b:
	h = r
	c = s
F:
	if f != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto H
	}
	if aq <= h {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bG+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar < 1073741824 {
		L = J
		at = ar
		goto s
	}
	N = J
t:
	y = h + 1
	aG = N
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	if z == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G27
	bQ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[44])))
	if aM != bP {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		g = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 1
	g = p
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b0 == 0 {
		goto M
	}
	aU = 112
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[45])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.Env.PyNumber_Add(m, b2, b3)
	a = m.M
	if S == 0 {
		bg = aU
		goto p
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto N
	}
	i = g
	j = aU
	k = S
	l = d
	goto a
O:
	X = ap
	Y = 117
	Z = ao
	goto i
C:
	if l2 == 0 {
		goto q
	}
	goto r
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = bD
	s = ap
	d = ao
	f = bC
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto P
	}
	X = an
	Y = 112
	Z = am
	goto i
z:
	bn = m.G5
	if l2 == bn {
		goto Q
	}
	ac = 107
	G = 0
	if l2 == G {
		aa = ac
		ab = G
		goto h
	}
	bo = m.G1
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+38944)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[46])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46])))
	n = bw
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = m.G11
	if ag == bx {
		goto T
	}
	by = m.G13
	if ag != by {
		goto U
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 1073741823 {
		goto V
	}
	r = 0
	s = n
	d = o
	f = 0
	goto b
U:
	aj = 110
	ak = 0
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto W
	}
	i = n
	j = aj
	k = ak
	l = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = 0
	r = ai
	s = n
	d = o
	f = ai
	goto b
W:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if al == 0 {
		i = n
		j = aj
		k = ak
		l = v
		goto a
	}
	r = -1
	s = n
	d = v
	f = al
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = bA
	s = an
	d = am
	f = bB
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bK == 0 {
		goto r
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bL
X:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	bM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[45])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[45])))
	aD = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return w
G:
	au = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		y = h
		aG = au
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn3083(m, av, bI)
	a = m.M
	if bJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	N = L
	goto t
H:
	if aq <= h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		N = K
		goto t
	}
	L = K
	at = as
	goto s
c:
	if q == 0 {
		goto o
	}
	g = q
	goto v
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aa
	}
	aR = aQ
ab:
	bZ = m.Env.PyLong_FromLong(m, aR+1)
	a = m.M
	q = bZ
	goto c
K:
	bW = m.G25
	if aM != bW {
		goto ac
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	q = bX
	goto c
L:
	aO = R & 2
	aP = int32(uint32(R) >> 3)
	if aP == 1 {
		goto Z
	}
	if aP != 2 {
		goto ad
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bk = cm<<30 | cn
	if aO != 0 {
		goto ae
	}
	bl = bk
af:
	bR = m.Env.PyLong_FromLongLong(m, bl+1)
	a = m.M
	q = bR
	goto c
ad:
	bS = m.G27
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	q = bV
	goto c
ae:
	bl = 0 - bk
	goto af
ac:
	bY = m.Env.PyNumber_Add(m, c, p)
	a = m.M
	q = bY
	goto c
aa:
	aR = 0 - aQ
	goto ab
M:
	b5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	if e == aZ {
		goto l
	}
	b6 = m.G5
	if e == b6 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G33
	if b7 != b8 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = t & 32
	a0 = int32(uint32(t)>>2) & 7
	if a0 == 1 {
		goto ah
	}
	if a0 != 2 {
		goto ai
	}
	if U == 0 {
		goto aj
	}
	if t&64 != 0 {
		goto ak
	}
	a1 = 28
al:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e+a1))))
	u = ca
g:
	if u == 92 {
		goto l
	}
	goto e
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		aW = T
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = b4
am:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	h = y
	c = g
	goto F
ag:
	a5 = 0
	ci = m.Env.PyObject_RichCompare(m, e, aZ, int32(2))
	a = m.M
	a6 = Fn3167(m, ci)
	a = m.M
	if a5 <= a6 {
		goto an
	}
	i = g
	j = 114
	k = a5
	l = d
	goto a
ai:
	if U == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	a3 = 28
aq:
	a4 = e + a3
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(a4)))
	u = ch
	goto g
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	u = cf
	goto g
ah:
	if U == 0 {
		goto as
	}
	if t&64 != 0 {
		goto at
	}
	a2 = 28
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	u = cb
	goto g
ak:
	a1 = 20
	goto al
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	u = cd
	goto g
at:
	a2 = 20
	goto au
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = cg
	goto ar
ap:
	a3 = 20
	goto aq
an:
	if a6 == 0 {
		goto e
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		bb = V
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = cj
av:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bb
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = ck
aw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return C
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Z, bm, x, aa, H, ab, I, ac, bn, bo, J, ad, K, ae int32
	var y, bp, bq, br, bs, bt, af, L, N, ag, bu, ah, ai, O, j, k int32
	var bv, bw, bx, by, aj, r, s, ak, bz, bA, al, am, z, bB, an, ao int32
	var c, P, e, d, bC, bD, ap, bE, Q, aq, R, ar, as, S, T, at int32
	var au, bF, bG, bH, av, aw, ax, ay, A, g, az, aA, aB, bI, U, bJ int32
	var t, aC, aD, bK, bL, bM, aE, f, bN, bO, V, W, aF, aG, aH, aI int32
	var l, h, aJ, aK, bP, i, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, X, n, Y, o, u, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, p, q, ba, bb, C, bc, bd, D, be, bf, v int32
	var E, bQ, bR, bS, F, bg, bh, G, bi, bj, bk, w int32
	var bT int64
	_, _ = br, bS
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bT = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 28131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+107209, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bk = m.G1
	Fn3552(m, bk+28112, 541, bk+3459)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 28131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29282
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+107209, b+32)
	a = m.M
	goto b
G:
	v = j + 2
	goto a
H:
	v = j + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = m.G11
	if ak == bz {
		goto I
	}
	bA = m.G13
	if ak != bA {
		goto J
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		am = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	am = 0
K:
	ao = 0
	c = s
	P = am
L:
	e = ao
	d = 0
h:
	if P != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto N
	}
	if ap <= e {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq < 1073741824 {
		as = aq
		S = Q
		goto q
	}
	T = Q
r:
	A = e + 1
	g = T
O:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, U, bJ)
	a = m.M
	if t == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	f = t
s:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto Q
	}
	l = f
	h = 0
	aJ = -2147483647
	aK = b + 68
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
	if i == 0 {
		aT = l
		aU = h
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	B = m.Env.PyObject_Vectorcall(m, l, aK, aJ, i)
	a = m.M
	if h == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if B != 0 {
		goto U
	}
	aS = 0
	aT = aS
	aU = aS
S:
	X = 545
	n = aT
	Y = g
	o = aU
	u = c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	a7 = X
	a8 = Y
V:
	a9 = m.G1
	Fn3552(m, a9+28112, a7, a9+3459)
	a = m.M
	p = a8
	q = 0
x:
	if p == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = q
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		w = q
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto d
y:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto W
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
X:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu == 0 {
		v = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto X
	}
	O = ah
W:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = O
	k = b + 56 + O<<2
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		v = j
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto Z
	}
	v = j + 1
	goto a
D:
	bs = m.G1
	bt = Fn3650(m, l3, aa, b+64, b+56, l2, x, bs+28131)
	a = m.M
	if bt < 0 {
		goto b
	}
	goto y
o:
	if l2 != 2 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bn = m.G1
	bo = Fn3650(m, l3, aa, b+64, b+56, l2, x, bn+28131)
	a = m.M
	if bo < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto H
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto Y
	}
	goto e
z:
	a0 = 0
	X = aX
	n = a0
	Y = aY
	o = a0
	u = aZ
	goto v
J:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if z == 0 {
		a7 = 544
		a8 = 0
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if an != 0 {
		ao = -1
		c = z
		P = an
		goto L
	}
	aX = 544
	aY = 0
	aZ = z
	goto z
ae:
	aX = 545
	aY = g
	aZ = c
	goto z
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		p = d
		q = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	p = d
	q = r
	goto x
M:
	at = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if at != 0 {
		A = e
		g = at
		goto O
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto f
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3576(m, au, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	av = 0
	X = 544
	n = av
	Y = d
	o = av
	u = c
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	T = S
	goto r
N:
	if ap <= e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		T = R
		goto r
	}
	as = ar
	S = R
	goto q
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	goto ae
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aD, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn3555(m, U)
	a = m.M
	if aE == 0 {
		goto B
	}
	f = aE
	goto s
Q:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = V
	h = W
	aJ = 2
	aK = b + 64
	goto R
U:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		e = A
		d = g
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		e = A
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	d = g
	goto h
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, bb, b, n, bc, bd, U, be, bf, bg, bh, V, E, bi, W, bj int32
	var bk, f, r, bl, X, bm, Y, bn, bo, h, w, Z, bp, aa, bq, ab int32
	var br, bs, ac, bt, bu, bv, bw, ad, ae, g, af, ag, ah, ai, bx, by int32
	var aj, ak, F, al, am, an, bz, x, ao, bA, bB, bC, bD, ap, bE, aq int32
	var bF, bG, o, bH, ar, as, at, au, av, bI, G, bJ, s, aw, ax, bK int32
	var bL, bM, ay, az, d, bN, y, aA, bO, bP, bQ, bR, aB, bS, aC, bT int32
	var bU, e, H, I, bV, aD, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, z, aE, aF, b7, b8, p, J, aG, aH, aI, b9, ca, K, L, aJ int32
	var aK, aL, aM, aN, aO, i, q, cb, cc, t, aP, cd, aQ, aR, aS, aT int32
	var aU, aV, N, aW, aX, aY, aZ, a0, O, P, A, Q, a1, a2, j, k int32
	var l, a3, a4, u, v, B, C, a5, a6, c, D, a7, a8, R, ce, a9 int32
	var S, ba int32
	_, _ = bC, bQ
	T = 0
	bb = m.G0
	b = bb - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = T
		goto x
	}
	bd = m.G5
	if l2 == bd {
		goto y
	}
	U = 1198
	if l2 == 0 {
		c = U
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68759)
	a = m.M
	c = U
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	R = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ce == R {
		S = R
		goto i
	}
	a9 = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, a9+53283, c, a9+1634)
	a = m.M
	S = R
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	ba = S
x:
	m.G0 = b + 48
	return ba
y:
	bh = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[52])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if W == 0 {
		goto z
	}
	bj = m.T0[W].(func(*base.Module, int32, int32) int32)(m, E, V)
	a = m.M
	f = bj
A:
	r = 1199
	if f == 0 {
		c = r
		goto a
	}
	bl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[53])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if Y == 0 {
		goto B
	}
	bn = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	h = bn
C:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto D
	}
	if 1073741823 < w {
		goto j
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[54])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ab == 0 {
		goto E
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14230)
	a = m.M
	if bs != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, h, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		g = ac
		goto k
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto e
	}
	bu = m.G1
	bv = m.G24
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+53462)
	a = m.M
e:
	B = h
	C = 1199
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = C
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
z:
	bk = m.Env.PyObject_GetAttr(m, E, V)
	a = m.M
	f = bk
	goto A
B:
	bo = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	h = bo
	goto C
c:
	if u != 0 {
		B = u
		C = v
		goto F
	}
	c = v
	goto a
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		u = j
		v = k
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		u = j
		v = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = j
	v = k
	goto c
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if Q == 0 {
		u = O
		v = P
		goto c
	}
	j = O
	k = P
	l = Q
	goto b
f:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if y != 0 {
		goto G
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 59867
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+68169, b+16)
	a = m.M
	j = 0
	k = 1202
	l = d
	goto b
D:
	if 1073741823 < w {
		c = r
		goto a
	}
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
H:
	ai = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aj = m.Env.PyObject_VectorcallMethod(m, by, b+32, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto g
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		am = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto g
	}
	am = al
I:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if aj == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if x != 0 {
		goto J
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 59867
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, ao+68169, b)
	a = m.M
	c = 1200
	goto a
E:
	ad = 0
	ae = m.Env.PyObject_Call(m, h, aa, ad)
	a = m.M
	if ae == ad {
		goto e
	}
	g = ae
	goto k
J:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[57])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto K
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, x, ap)
	a = m.M
	o = bF
L:
	if o != 0 {
		goto M
	}
	c = 1200
	goto a
K:
	bG = m.Env.PyObject_GetAttr(m, x, ap)
	a = m.M
	o = bG
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ar = Fn3997(m, bH, o)
	a = m.M
	if ar == 0 {
		as = 0
		O = as
		P = 1200
		A = o
		Q = as
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	G = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, G, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	d = s
	goto f
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto p
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto O
	}
	c = 1201
	goto a
p:
	ay = Fn3814(m, G)
	a = m.M
	if ay != 0 {
		d = ay
		goto f
	}
	c = 1201
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	bR = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aC == 0 {
		goto P
	}
	bT = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, y, aB)
	a = m.M
	e = bT
Q:
	H = 1202
	if e != 0 {
		goto R
	}
	j = 0
	k = H
	l = d
	goto b
P:
	bU = m.Env.PyObject_GetAttr(m, y, aB)
	a = m.M
	e = bU
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G33
	if I != bV {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
U:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	p = Fn3998(m, b+44, b8)
	a = m.M
	if p != 0 {
		goto V
	}
	j = 0
	k = H
	l = d
	goto b
S:
	bW = m.G27
	if I != bW {
		goto W
	}
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = bZ
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		j = e
		k = H
		l = d
		goto b
	}
	goto U
W:
	b0 = m.G25
	if I == b0 {
		b1 = m.G25
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b3
		goto r
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	z = b6
	goto r
V:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G32
	if b9 == ca {
		goto X
	}
	aN = b + 36
	aO = -2147483648
	i = aI
	q = d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = t
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = cd
aa:
	aR = m.Env.PyObject_Vectorcall(m, q, aN, aO, aQ)
	a = m.M
	if i == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if aR != 0 {
		S = aR
		goto i
	}
	c = 1201
	goto a
X:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = b + 32
	aO = 1
	i = L
	q = K
	goto Y
Z:
	a0 = 1201
	if i == 0 {
		j = p
		k = a0
		l = q
		goto b
	}
	O = p
	P = a0
	A = i
	Q = q
	goto l
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, S, a7, N, x, a8, a9, c, f, T, U, ba, bb, bc, bd int32
	var be, V, W, O, bf, bg, bh, bi, d, bj, X, bk, Y, bl, bm, l int32
	var bn, bo, bp, Z, aa, ab, ac, bq, br, bs, bt, ad, ae, y, bu, bv int32
	var bw, af, ag, bx, ah, by, ai, bz, bA, h, bB, aj, bC, ak, bD, bE int32
	var q, al, am, e, bF, bG, bH, bI, bJ, an, bK, ao, bL, bM, i, bN int32
	var ap, bO, aq, bP, bQ, g, ar, as, bR, bS, bT, bU, at, au, av, aw int32
	var bV, ax, bW, ay, bX, bY, j, bZ, az, b0, aA, b1, b2, n, aB, aC int32
	var aD, b3, b4, b5, aE, aF, aG, aH, z, aI, aJ, aK, A, B, C, r int32
	var D, aL, aM, E, F, G, H, aN, aO, s, t, I, aP, aQ, u, v int32
	var aR, P, aS, b6, Q, aT, aU, R, aV, o, p, aW, aX, aY, k, J int32
	var aZ, a0, K, a1, a2, L, a3, a4, a5, w int32
	var b7 int64
	_, _, _ = be, bi, bw
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b7 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	x = 0
	a8 = m.G1
	a9 = Fn6687(m, l3, l1+l2<<2, b+56, x, b+72, x, N, a8+23460, x)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 < x {
		goto D
	}
	if c != 0 {
		goto E
	}
	T = b + 56
F:
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 23460
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, U+97321, b+48)
	a = m.M
D:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a5 = m.G1
	Fn6255(m, a5+23444, 417, a5+2714)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		w = k
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		w = k
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		w = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = k
	goto d
G:
	aY = m.G1
	Fn6255(m, aY+23444, 421, aY+2714)
	a = m.M
	k = 0
	goto b
j:
	if o == 0 {
		k = p
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		k = p
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto b
n:
	if 1073741823 < R {
		goto o
	}
	aV = R + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	o = aU
	p = aT
	goto j
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	aT = 0
	aU = aS
	R = b6
	goto n
c:
	aR = m.G1
	Fn6255(m, aR+23444, v, aR+2714)
	a = m.M
	P = d
	aS = u
	goto p
q:
	u = aQ
	v = 426
	goto c
e:
	aP = m.G1
	Fn6255(m, aP+23444, I, aP+2714)
	a = m.M
	if s == 0 {
		goto H
	}
	P = s
	aS = t
	goto p
r:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		s = E
		t = F
		I = H
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		s = E
		t = F
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = E
	t = F
	I = H
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if C == 0 {
		s = A
		t = B
		I = D
		goto e
	}
	E = A
	F = B
	G = C
	H = D
	goto r
t:
	if af == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	e = c
f:
	bF = m.G5
	if e == bF {
		goto u
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	bI = m.Env.PyDict_SetItem(m, d, bH, e)
	a = m.M
	if 0 <= bI {
		goto u
	}
	u = e
	v = 429
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 23460
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 29282
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+107209, b+16)
	a = m.M
	goto a
J:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto G
	}
	bj = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if Y == 0 {
		goto K
	}
	bl = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	l = bl
L:
	if l != 0 {
		goto M
	}
	Z = 0
N:
	aa = 0
	A = aa
	B = aa
	C = Z
	r = d
	D = 421
	goto k
l:
	if l2 != 0 {
		goto m
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 23460
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, O+97321, b)
	a = m.M
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f != 0 {
		goto J
	}
	T = b + 56 | 4
	goto F
K:
	bm = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	l = bm
	goto L
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bq = m.G26
	if c == bq {
		goto w
	}
	br = m.G14
	if c == br {
		goto w
	}
	bs = m.G5
	if c != bs {
		goto P
	}
w:
	bt = m.G26
	af = base.B2i32(c == bt)
	goto t
M:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	bp = m.Env.PyDict_SetItem(m, d, bo, l)
	a = m.M
	if 0 <= bp {
		goto O
	}
	Z = l
	goto N
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad <= ae {
		af = ae
		goto t
	}
	aQ = ad
	goto q
I:
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	h = bz
R:
	if h != 0 {
		goto S
	}
	aQ = 0
	goto q
Q:
	bA = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	h = bA
	goto R
S:
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto T
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bD
U:
	if q != 0 {
		goto V
	}
	E = d
	F = 0
	G = h
	H = 426
	goto r
T:
	bE = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bE
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		e = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = q
	goto f
u:
	bJ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[69])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ao == 0 {
		goto W
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bL
X:
	if i != 0 {
		goto Y
	}
	u = e
	v = 430
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bM
	goto X
Y:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[66])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto Z
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	g = bP
aa:
	if g != 0 {
		goto ab
	}
	A = d
	B = e
	C = 0
	r = i
	D = 430
	goto k
Z:
	bQ = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	g = bQ
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bR = m.G26
	if g == bR {
		goto y
	}
	bS = m.G14
	if g == bS {
		goto y
	}
	bT = m.G5
	if g != bT {
		goto ac
	}
y:
	bU = m.G26
	au = base.B2i32(g == bU)
ad:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if au == 0 {
		goto g
	}
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[69])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto ae
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	j = bX
af:
	if j != 0 {
		goto ag
	}
	u = e
	v = 431
	goto c
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	u = e
	v = aI
	goto c
ac:
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= at {
		au = at
		goto ad
	}
	z = g
	aI = 430
	goto A
g:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG <= 1073741823 {
		goto ah
	}
	o = e
	p = d
	goto j
ae:
	bY = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	j = bY
	goto af
ag:
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[66])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aA == 0 {
		goto ai
	}
	b1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	n = b1
aj:
	if n != 0 {
		goto ak
	}
	z = j
	aI = 431
	goto A
ai:
	b2 = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	n = b2
	goto aj
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aD = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[66])))
	b5 = m.Env.PyDict_SetItem(m, d, b4, n)
	a = m.M
	if !(aD <= b5) {
		A = d
		B = e
		C = aD
		r = n
		D = 431
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
ah:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = d
	aT = d
	aU = e
	R = aH
	goto n
H:
	o = t
	p = 0
	goto j
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, bP, w, b, bQ, bR, as, bS, bT, bU, x, at, bV, bW, au, av int32
	var A, bX, aw, ax, ay, B, az, bY, bZ, b0, b1, aA, C, b2, b3, Y int32
	var Z, aa, ab, aB, aC, c, aD, y, aE, aF, d, j, ac, D, t, b4 int32
	var b5, aG, b6, ad, aH, ae, aI, aJ, af, ag, aK, E, aL, F, aM, aN int32
	var aO, b7, ah, b8, z, aP, aQ, b9, ca, cb, aR, aS, cc, cd, ce, aT int32
	var n, cf, aU, aV, aW, u, aX, ai, cg, ch, e, aY, aZ, aj, a0, ci int32
	var cj, a1, a2, a3, G, ck, a4, cl, a5, ak, a6, a7, a8, H, k, l int32
	var cm, cn, a9, co, al, ba, am, bb, an, bc, ao, bd, be, cp, cq, cr int32
	var I, o, J, bf, bg, K, ap, bh, cs, bi, ct, bj, cu, cv, L, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, N, bv, bw, O, bx, by int32
	var cw, bz, aq, cx, bA, cy, cz, P, bB, Q, ar, bC, cA, bD, R, bE int32
	var bF, bG, f, g, h, i, S, T, U, V, bH, bI, p, q, r, bJ int32
	var bK, bL, bM, s, cB, bN, bO, W, X int32
	v = 0
	bP = m.G0
	w = bP - 16
	m.G0 = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		X = v
	}
g:
	m.G0 = w + 16
	return X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	X = W
	goto g
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cB != 0 {
		goto H
	}
	W = 0
	goto c
d:
	if r == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if q == 0 {
		s = p
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		s = p
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		s = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = p
	goto b
o:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		p = S
		q = T
		r = V
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		p = S
		q = T
		r = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto d
a:
	if h == 0 {
		p = f
		q = g
		r = i
		goto d
	}
	S = f
	T = g
	U = h
	V = i
	goto o
p:
	bG = 0
	f = 2219
	g = bG
	h = c
	i = bG
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if O == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	cw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bA == 0 {
		goto I
	}
	cy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aq, bz)
	a = m.M
	P = cy
J:
	bB = 2221
	if P != 0 {
		goto K
	}
	f = bB
	g = N
	h = c
	i = 0
	goto a
r:
	f = 2223
	g = br
	h = bs
	i = 0
	goto a
s:
	d = aB
	j = aC
	ac = aD
	D = aE
	t = aF
t:
	switch ac {
	case 0:
		goto L
	default:
	}
	if D != 0 {
		goto M
	}
	H = d
	k = j
	l = t
N:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cn = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm != cn {
		goto O
	}
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba < 1073741824 {
		an = al
		bc = ba
		goto u
	}
	ao = al
v:
	bt = H
	bu = ao
	N = k
	bv = 0
	bw = l + 1
	goto q
j:
	aB = Y
	aC = Z
	c = aa
	aD = 0
	y = ab
	aE = v
	aF = v
	goto s
P:
	aB = b1
	aC = az
	c = ay
	aD = 1
	y = b0
	aE = bY
	aF = bZ
	goto s
Q:
	f = 2221
	g = az
	h = ay
	i = B
	goto a
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		br = C
		bs = aA
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b3
	Z = C
	aa = aA
	ab = b2
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	if l2 == B {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto P
E:
	bR = m.G5
	if l2 == bR {
		goto R
	}
	as = 2215
	if l2 == 0 {
		s = as
		goto b
	}
	bS = m.G1
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+38944)
	a = m.M
	s = as
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G11
	if at == bV {
		goto S
	}
	bW = m.G13
	if at != bW {
		goto T
	}
S:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		av = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	av = 0
U:
	Y = 0
	Z = v
	aa = x
	ab = av
	goto j
T:
	A = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if A == 0 {
		s = 2218
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if aw != 0 {
		Y = -1
		Z = v
		aa = A
		ab = aw
		goto j
	}
	ax = 0
	S = 2218
	T = ax
	U = A
	V = ax
	goto o
k:
	d = I
	j = o
	ac = 0
	t = J
	goto t
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		W = bo
		goto c
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	W = bq
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
W:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	br = 0
	bs = c
	goto r
e:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
M:
	bd = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bd != 0 {
		bt = d
		bu = bd
		N = j
		bv = D
		bw = t
		goto q
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		I = d
		o = j
		J = t
		goto e
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn6292(m, be, cq)
	a = m.M
	if cr != 0 {
		goto Y
	}
	f = 2220
	g = j
	h = c
	i = 0
	goto a
L:
	if y != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 != b5 {
		goto aa
	}
	if aG <= d {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b6+d<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH < 1073741824 {
		aJ = aH
		af = ad
		goto x
	}
	ag = ad
y:
	E = d + 1
	aL = ag
ab:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ah, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		n = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	n = z
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyObject_IsInstance(m, cf, n)
	a = m.M
	if aU != -1 {
		goto ad
	}
	f = 2219
	g = 0
	h = c
	i = n
	goto a
ac:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ae
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aS, cd)
	a = m.M
	if ce == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aT = Fn6258(m, ah)
	a = m.M
	if aT == 0 {
		goto p
	}
	n = aT
	goto z
af:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn6292(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto V
	}
	aR = 0
	f = 2218
	g = aR
	h = c
	i = aR
	goto a
Z:
	aK = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto af
	}
	E = d
	aL = aK
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
	ag = af
	goto y
aa:
	if aG <= d {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		ag = ae
		goto y
	}
	aJ = aI
	af = ae
	goto x
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if aU == 0 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
ag:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	e = m.Env.PyObject_VectorcallMethod(m, ch, w+8, int32(-2147483647), ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aj = 2220
	if e == 0 {
		f = aj
		g = 0
		h = c
		i = ai
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G11
	if a0 == ci {
		goto ah
	}
	cj = m.G13
	if a0 != cj {
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto aj
	}
	H = E
	k = e
	l = 0
	goto N
C:
	if 1073741823 < ak {
		goto D
	}
	a8 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	d = E
	j = a5
	ac = 1
	D = a6
	t = a7
	goto t
ai:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ak
	}
	f = aj
	g = 0
	h = c
	i = e
	goto a
aj:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = 0
	a5 = e
	ak = a2
	a6 = a3
	a7 = a3
	goto C
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	if a4 == 0 {
		f = aj
		g = G
		h = c
		i = e
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = G
	ak = cl
	a6 = a4
	a7 = -1
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
	ao = an
	goto v
O:
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+l<<2+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		ao = am
		goto v
	}
	an = am
	bc = bb
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	o = j
	J = t
	goto e
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		bi = ap
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = cs
al:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	ct = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bj {
		goto am
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = bj + 1
am:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = K
	goto g
I:
	cz = m.Env.PyObject_GetAttr(m, aq, bz)
	a = m.M
	P = cz
	goto J
K:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		f = bB
		g = N
		h = c
		i = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = P
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		bD = ar
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = cA
an:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	X = Q
	goto g
H:
	bN = 0
	Fn6696(m, bN)
	a = m.M
	bO = m.G1
	Fn6255(m, bO+6388, s, bO+2714)
	a = m.M
	W = bN
	goto c
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, B, a5, C, D, T, E, U, F, V, G, W, H, a6, a7 int32
	var X, a8, Y, a9, Z, i, ba, I, bb, J, bc, q, aa, K, L, ab int32
	var N, ac, r, ad, bd, ae, be, af, j, bf, ag, ah, bg, bh, bi, k int32
	var bj, d, l, n, o, f, bk, bl, bm, ai, aj, ak, s, O, bn, bo int32
	var bp, al, am, bq, br, c, an, ao, h, P, ap, Q, bs, g, aq, bt int32
	var bu, t, ar, as, at, au, av, aw, ax, ay, az, aA, bv, bw, u, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, e, aL, p, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, S, v, bx, by, bz, w, aU, aV, x, aW, aX int32
	var y, aY, aZ, z, a0, a1, a2, A int32
	var a3, bA, bB int64
	_, _, _ = bf, bi, bz
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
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
		goto q
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 62164
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29282
	bf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto E
	}
	ag = j + 7868
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 3 {
		goto G
	}
	ah = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+107209, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a2 = m.G1
	Fn6255(m, a2+62138, 3080, a2+2714)
	a = m.M
	A = 0
h:
	m.G0 = b + 112
	return A
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 62164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, v+107209, b+32)
	a = m.M
	goto d
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto I
	}
	bk = m.G1
	bl = m.G6
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+53309)
	a = m.M
	e = 3086
a:
	aL = m.G1
	Fn6255(m, aL+62138, e, aL+2714)
	a = m.M
	p = 0
s:
	if d == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		A = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		A = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = p
	goto h
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = bj
	l = k
	goto r
m:
	switch l2 + -3 {
	case 0:
		K = 0
		goto t
	case 1:
		goto J
	default:
		goto D
	}
n:
	H = 0
	a6 = m.G1
	a7 = Fn6687(m, l3, l1+l2<<2, b+64, H, b+96, l2, C, a6+62164, H)
	a = m.M
	if a7 < H {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		i = X
		goto K
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto L
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
L:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	i = Z
K:
	if 2 < uint32(l2) {
		k = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto M
	}
	S = l2
	goto i
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto q
M:
	I = l2 + 1
	if I == 3 {
		k = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bb == 0 {
		S = I
		goto i
	}
	J = l2 + 2
	if J == 3 {
		k = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		S = J
		goto i
	}
	k = i
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if K != 0 {
		d = r
		l = K
		goto r
	}
	bd = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ae {
		goto U
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ae + 1
U:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	k = af
	goto b
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	K = q
	goto t
E:
	ag = j + 8549
	goto F
G:
	ah = 3
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = b + 68
	ak = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[77])))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
	if O != bn {
		goto X
	}
	al = 24
Y:
	am = *(*int32)(unsafe.Add(a, uint32(s+al)))
	if am == 0 {
		goto u
	}
	bq = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aj, -2147483646, 0)
	a = m.M
	c = bq
Z:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	h = 3086
	if c == 0 {
		e = h
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto aa
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	Q = ap
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	if g == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ac:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[80])))
	t = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if t == 0 {
		e = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ad:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if u != 0 {
		goto ae
	}
	e = 3087
	goto a
u:
	br = m.Env.PyObject_VectorcallDict(m, s, aj, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto Z
X:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bo&8 == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+28))
	al = bp
	goto Y
ab:
	if 1073741823 < Q {
		e = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aJ = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = h
		goto a
	}
	aJ = aI
af:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = h
	goto a
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		p = aF
		goto s
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	p = aH
	goto s
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, G, H, U, a5, a6, n, A, a7, a8, a9, B, V int32
	var b, ba, W, X, Y, C, bb, bc, bd, Z, aa, ab, be, p, bf, I int32
	var bg, bh, bi, bj, ac, f, bk, bl, bm, bn, bo, J, ad, ae, af, ag int32
	var bp, q, bq, K, br, bs, bt, bu, ah, g, bv, bw, bx, by, bz, L int32
	var ai, aj, ak, al, bA, r, bB, N, bC, bD, bE, bF, am, h, bG, bH int32
	var bI, bJ, bK, O, an, ao, ap, aq, bL, s, bM, P, bN, bO, bP, bQ int32
	var ar, i, bR, bS, bT, bU, bV, Q, as, at, au, av, aw, ax, bW, bX int32
	var ay, az, bY, bZ, aA, aB, aC, b0, b1, aD, b2, d, aE, aF, D, b3 int32
	var b4, aG, aH, aI, b5, b6, aJ, aK, aL, b7, b8, aM, aN, b9, ca, aO int32
	var R, aP, aQ, cb, cc, t, aR, aS, aT, aU, aV, aW, E, j, k, l int32
	var o, u, v, w, aX, S, x, y, aY, aZ, e, F, a0, a1, a2, z int32
	var cd int64
	_, _ = a9, bd
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 74143
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 107829
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, C+107209, c)
	a = m.M
d:
	a2 = m.G1
	Fn8042(m, a2+74129, 26, a2+1882)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if F == 0 {
		z = e
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		z = e
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		z = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = e
	goto f
H:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
I:
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	bf = m.G5
	if p == bf {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G25
	if I == bg {
		goto i
	}
	bh = m.G27
	if I != bh {
		goto J
	}
	if b == p {
		goto a
	}
i:
	ac = 30
	f = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	if f == 0 {
		E = ac
		goto g
	}
	bk = m.G26
	if f == bk {
		goto r
	}
	bl = m.G14
	if f == bl {
		goto r
	}
	bm = m.G5
	if f != bm {
		goto K
	}
r:
	bn = m.G26
	J = base.B2i32(f == bn)
L:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if J < af {
		j = af
		k = b
		l = ac
		goto c
	}
	ag = J
M:
	if ag != 0 {
		goto a
	}
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[84])))
	bq = m.G5
	if q == bq {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = m.G25
	if K == br {
		goto h
	}
	bs = m.G27
	if K != bs {
		goto N
	}
	if b != q {
		goto h
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		e = aU
		goto b
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aW
	goto b
O:
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
k:
	ba = m.G5
	if b != ba {
		goto H
	}
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		e = W
		goto b
	}
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	e = Y
	goto b
p:
	if l2 != 1 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	b = B
	goto k
q:
	a5 = m.G1
	a6 = Fn8089(m, l3, l1+l2<<2, c+64, c+76, l2, G, a5+74143)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a6 < 0 {
		goto O
	}
	if l2 != 0 {
		b = n
		goto k
	}
	if n != 0 {
		b = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 74143
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 107829
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+107209, c+32)
	a = m.M
	goto d
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	goto q
l:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		e = y
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto b
e:
	Fn8030(m, v)
	a = m.M
	Fn8030(m, u)
	a = m.M
	aX = m.G1
	Fn8042(m, aX+74129, w, aX+1882)
	a = m.M
	S = 0
	if o == S {
		e = S
		goto b
	}
	x = o
	y = S
	goto l
c:
	o = 0
	u = j
	v = k
	w = l
	goto e
g:
	j = 0
	k = b
	l = E
	goto c
J:
	bi = m.G33
	if I != bi {
		goto i
	}
	if b == p {
		goto a
	}
	bj = m.Env.PyUnicode_Equal(m, b, p)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto M
K:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bo
	goto L
t:
	if al != 0 {
		goto a
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[85])))
	bB = m.G5
	if r == bB {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = m.G25
	if N == bC {
		goto m
	}
	bD = m.G27
	if N != bD {
		goto R
	}
	if b == r {
		goto a
	}
m:
	am = 30
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h == 0 {
		E = am
		goto g
	}
	bG = m.G26
	if h == bG {
		goto u
	}
	bH = m.G14
	if h == bH {
		goto u
	}
	bI = m.G5
	if h != bI {
		goto S
	}
u:
	bJ = m.G26
	O = base.B2i32(h == bJ)
T:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ap = 0
	if O < ap {
		j = ap
		k = b
		l = am
		goto c
	}
	aq = O
U:
	if aq != 0 {
		goto a
	}
	bL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[86])))
	bM = m.G5
	if s == bM {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G25
	if P == bN {
		goto n
	}
	bO = m.G27
	if P != bO {
		goto V
	}
	if b == s {
		goto a
	}
n:
	ar = 30
	i = m.Env.PyObject_RichCompare(m, b, s, int32(2))
	a = m.M
	if i == 0 {
		E = ar
		goto g
	}
	bR = m.G26
	if i == bR {
		goto w
	}
	bS = m.G14
	if i == bS {
		goto w
	}
	bT = m.G5
	if i != bT {
		goto W
	}
w:
	bU = m.G26
	Q = base.B2i32(i == bU)
X:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	au = 0
	if Q < au {
		j = au
		k = b
		l = ar
		goto c
	}
	av = Q
Y:
	if av != 0 {
		goto a
	}
	aw = 0
	ax = 30
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[87])))
	ay = Fn8090(m, b, bX)
	a = m.M
	if ay < aw {
		j = aw
		k = b
		l = ax
		goto c
	}
	if ay != 0 {
		goto a
	}
	az = 0
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[88])))
	aA = Fn8090(m, b, bZ)
	a = m.M
	if aA < az {
		j = az
		k = b
		l = ax
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if aA != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = m.G27
	if b0 != b1 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	d = b
z:
	if d != 0 {
		goto ab
	}
	aE = 0
	j = aE
	k = aE
	l = 39
	goto c
h:
	ah = 30
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g == 0 {
		E = ah
		goto g
	}
	bv = m.G26
	if g == bv {
		goto A
	}
	bw = m.G14
	if g == bw {
		goto A
	}
	bx = m.G5
	if g != bx {
		goto ac
	}
A:
	by = m.G26
	L = base.B2i32(g == by)
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ak = 0
	if L < ak {
		j = ak
		k = b
		l = ah
		goto c
	}
	al = L
	goto t
N:
	bt = m.G33
	if K != bt {
		goto h
	}
	if b == q {
		goto a
	}
	bu = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	al = base.B2i32(bu != 0)
	goto t
ac:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bz
	goto ad
R:
	bE = m.G33
	if N != bE {
		goto m
	}
	if b == r {
		goto a
	}
	bF = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	aq = base.B2i32(bF != 0)
	goto U
S:
	bK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	O = bK
	goto T
V:
	bP = m.G33
	if P != bP {
		goto n
	}
	if b == s {
		goto a
	}
	bQ = m.Env.PyUnicode_Equal(m, b, s)
	a = m.M
	av = base.B2i32(bQ != 0)
	goto Y
W:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Q = bV
	goto X
Z:
	b2 = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = b2
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
	d = b
	goto z
ab:
	aF = 0
	D = 40
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[89])))
	aG = Fn8091(m, d, b4)
	a = m.M
	if !(aF <= aG) {
		o = d
		u = aF
		v = 0
		w = D
		goto e
	}
	if aG != 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ae:
	aI = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[90])))
	aJ = Fn8092(m, d, b6, 204)
	a = m.M
	if aI <= aJ {
		goto af
	}
	o = d
	u = d
	v = aI
	w = D
	goto e
D:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		x = d
		y = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	x = d
	y = t
	goto l
C:
	cc = m.G14
	t = cc
	goto D
af:
	aK = 1
	if aJ != 0 {
		R = aK
		goto o
	}
	aL = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[91])))
	aM = Fn8092(m, d, b8, 205)
	a = m.M
	if aL <= aM {
		goto ag
	}
	o = d
	u = d
	v = aL
	w = D
	goto e
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cb = m.G26
	if R == 0 {
		t = cb
		goto D
	}
	goto C
ag:
	if aM != 0 {
		R = aK
		goto o
	}
	aN = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[92])))
	aO = Fn8092(m, d, ca, 304)
	a = m.M
	if !(aN <= aO) {
		o = d
		u = d
		v = aN
		w = D
		goto e
	}
	R = base.B2i32(aO != 0)
	goto o
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a9, b, A, B, C, U, ba, bb, V, bc, W, bd, X, D, Y int32
	var be, Z, bf, aa, E, ab, bg, ac, bh, ad, F, ae, bi, af, bj, ag int32
	var G, bk, k, bl, bm, bn, l, ah, ai, H, aj, bo, n, bp, ak, bq int32
	var br, bs, o, bt, al, bu, I, am, J, K, L, N, an, bv, bw, O int32
	var bx, i, ao, p, by, bz, bA, q, ap, aq, r, ar, as, s, at, au int32
	var t, av, aw, ax, ay, bB, bC, bD, az, e, bE, bF, P, Q, aA, aB int32
	var aC, aD, d, f, aE, aF, bG, h, aG, c, aH, aI, aJ, aK, aL, aM int32
	var bH, bI, bJ, aN, aO, aP, R, S, u, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, v, aY, aZ, w, a0, a1, x, a2, a3, y, a4, a5, z, a6 int32
	var a7, j int32
	var a8, bK, bL, bM int64
	_, _ = bn, bA
	T = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	A = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == T {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107829
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, p+107209, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn9258(m, ax+80864, 16, ax+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		j = g
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = g
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = g
	goto d
a:
	aX = m.G1
	Fn9258(m, aX+80864, 43, aX+3054)
	a = m.M
	g = 0
	goto b
n:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G32
	if bE == bF {
		goto D
	}
	d = 0
	f = e
	aE = b + 96 | 4
	aF = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bG = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[98])))
	if h == 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
G:
	c = m.Env.PyObject_Vectorcall(m, f, aE, aF, h)
	a = m.M
	if d == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G11
	if bH != bI {
		goto v
	}
	bJ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if bJ == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto H
	}
	g = c
	goto b
I:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto J
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ay, bC)
	a = m.M
	if bD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	az = Fn9265(m, O)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
	goto n
p:
	an = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bw, O, bx)
	a = m.M
	if i == 0 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	e = i
	goto n
r:
	if l2 != 1 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bo = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n < 1073741824 {
		goto L
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
w:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = m.G14
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o < 1073741824 {
		goto M
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
x:
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	am = m.G5
	J = I
	K = am
	L = am
	N = I
	goto p
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
s:
	ba = m.G1
	bb = Fn9409(m, l3, l1+l2<<2, b+96, b+64, l2, B, ba+80879)
	a = m.M
	if bb < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		D = V
		goto N
	}
	bc = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
O:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	D = X
N:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		E = Y
		goto P
	}
	be = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
Q:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	E = aa
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		F = ab
		goto R
	}
	bg = m.G14
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ac {
		goto S
	}
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac + 1
S:
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	F = ad
R:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		G = ae
		goto T
	}
	bi = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < af {
		goto U
	}
	bj = m.G14
	*(*int32)(unsafe.Add(a, uint32(bj))) = af + 1
U:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	G = ag
T:
	if l2 != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+107209, b+32)
	a = m.M
	goto e
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto s
L:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if n == 1073741823 {
		goto w
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = n + 2
	goto w
M:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(al))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if o == 1073741823 {
		goto x
	}
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(bu))) = o + 2
	goto x
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	d = Q
	f = P
	aE = b + 96
	aF = 2
	goto E
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
F:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto a
	}
	aW = f
	goto z
Y:
	if 1073741823 < R {
		goto a
	}
	aR = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = c
		goto z
	}
	goto a
A:
	if 1073741823 < S {
		g = u
		goto b
	}
	aQ = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto b
v:
	aP = m.Env.PySequence_List(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP == 0 {
		goto Y
	}
	S = R
	u = aP
	goto A
H:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	S = aO
	u = c
	goto A
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, X, I, J, Y, K, Z, L, aa, bb, bc, ab, bd, ac int32
	var be, ad, t, bf, N, bg, u, ae, O, P, af, Q, ag, bh, ah, bi int32
	var ai, l, bj, aj, ak, bk, bl, bm, c, bn, bo, d, bp, bq, br, al int32
	var am, bs, v, bt, w, bu, bv, x, y, an, ao, bw, bx, R, h, ap int32
	var by, S, bz, n, aq, ar, bA, bB, bC, as, e, bD, at, bE, au, bF int32
	var bG, g, av, bH, aw, bI, ax, bJ, bK, i, bL, bM, T, U, ay, az int32
	var aA, aB, o, aC, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, z, k, V, aP, aQ, aR, aS, aT, W, q, r, aU, aV, f int32
	var A, aW, aX, B, aY, aZ, C, a0, a1, a2, D, bN, bO, bP, E, a3 int32
	var a4, F, a5, a6, G, a7, a8, a9, s int32
	var bQ, bR int64
	_, _, _ = bj, bm, bP
	H = 0
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == H {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70929
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aj = l + 7868
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto H
	}
	ak = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+107209, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	a9 = m.G1
	Fn9258(m, a9+70911, 381, a9+3054)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29282
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+107209, b+32)
	a = m.M
	goto e
a:
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bn {
		goto s
	}
	bp = m.G14
	if c == bp {
		goto s
	}
	bq = m.G5
	if c != bq {
		goto J
	}
s:
	br = m.G26
	am = base.B2i32(c == br)
K:
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	if w == 0 {
		goto M
	}
	bu = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	x = bu
N:
	if x == 0 {
		goto h
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto O
	}
	an = 0
	p = x
	z = an
	k = an
	V = 382
t:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aT = m.G1
	Fn9258(m, aT+70911, V, aT+3054)
	a = m.M
	W = 0
	if z == W {
		f = W
		goto d
	}
	q = z
	r = W
v:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		f = r
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		f = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		s = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		s = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = f
	goto c
n:
	switch l2 + -2 {
	case 0:
		O = H
		goto w
	case 1:
		goto P
	default:
		goto E
	}
o:
	bb = m.G1
	bc = Fn9409(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+70929)
	a = m.M
	if bc < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		t = ab
		goto Q
	}
	bd = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ac {
		goto R
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	t = ad
Q:
	if 1 < uint32(l2) {
		c = t
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bf == 0 {
		a2 = l2
		goto r
	}
	N = l2 + 1
	if N == 2 {
		c = t
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bg == 0 {
		a2 = N
		goto r
	}
	c = t
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		c = O
		goto a
	}
	bh = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto X
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	c = ai
	goto a
P:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	O = u
	goto w
F:
	aj = l + 8549
	goto G
H:
	ak = 2
	goto I
h:
	aO = m.G1
	Fn9258(m, aO+70911, 382, aO+3054)
	a = m.M
	f = 0
	goto d
J:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto h
	}
	am = al
	goto K
x:
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[96])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102])))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, S, bz)
	a = m.M
	if n == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	e = n
y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[103])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto aa
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bF
ab:
	av = 383
	if g != 0 {
		goto ac
	}
	p = e
	z = h
	k = 0
	V = av
	goto t
L:
	if w == 0 {
		goto ad
	}
	bw = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = bw
ae:
	if R == 0 {
		goto h
	}
	h = R
	goto x
M:
	bv = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	x = bv
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	h = y
	goto x
ad:
	bx = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	R = bx
	goto ae
l:
	aN = m.G1
	Fn9258(m, aN+70911, 383, aN+3054)
	a = m.M
	q = h
	r = 0
	goto v
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn9265(m, S)
	a = m.M
	if as == 0 {
		goto l
	}
	e = as
	goto y
aa:
	bG = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bG
	goto ab
ac:
	bH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ax == 0 {
		goto ah
	}
	bJ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	i = bJ
ai:
	if i == 0 {
		p = e
		z = h
		k = g
		V = av
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G32
	if bL == bM {
		goto aj
	}
	o = e
	aC = b + 80 | 4
	j = 0
	aD = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aE = Fn9251(m, o, aC, aD)
	a = m.M
	if j == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aE != 0 {
		q = h
		r = aE
		goto v
	}
	goto l
ah:
	bK = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	i = bK
	goto ai
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
al:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
am:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = T
	aC = b + 80
	j = U
	aD = 5
	goto ak
}
func Fn9484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, a3, b, d, a4, a5, K, a6, a7, a8, a9, h, L, ba, bb, bc int32
	var N, bd, be, bf, A, O, P, B, Q, l, R, bg, bh, bi, bj, S int32
	var bk, bl, bm, T, e, n, bn, bo, C, D, U, V, W, X, i, Y int32
	var o, Z, bp, f, aa, ab, ac, ad, ae, af, bq, br, bs, bt, ag, s int32
	var ah, ai, aj, ak, al, bu, am, t, an, bv, bw, bx, ao, by, bz, g int32
	var bA, bB, E, F, ap, aq, ar, as, at, j, au, p, bC, bD, q, av int32
	var aw, ax, ay, az, aA, aB, aC, G, aD, aE, u, v, aF, aG, H, aH int32
	var bE, aI, bF, aJ, aK, I, aL, bG, bH, k, bI, aM, aN, bJ, bK, bL int32
	var bM, r, aO, aP, aQ, aR, aS, w, aT, aU, J, aV, aW, bN, aX, aY int32
	var bO, x, y, aZ, a0, c, bP, a1, bQ, a2 int32
	_, _, _, _ = bc, bi, bx, bL
	z = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = z
	}
E:
	m.G0 = b + 80
	return a2
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = bQ
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9269(m, l0)
	a = m.M
	goto c
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto b
	}
	a1 = m.G1
	Fn9426(m)
	a = m.M
	Fn9258(m, a1+60669, c, a1+3054)
	a = m.M
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		c = y
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
j:
	I = aJ
	aL = aK
k:
	switch I {
	case 0:
		goto F
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	aL = bN
	goto k
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		aI = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = bE
H:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	aJ = 0
	aK = u
	goto j
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
e:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto G
	}
	c = 491
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if t != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 7323
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, an+68169, b+32)
	a = m.M
	c = 490
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = bu
	goto l
K:
	aJ = 1
	aK = z
	goto j
L:
	s = 489
	if e == 0 {
		c = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
D:
	if l2 != 0 {
		goto K
	}
	c = 493
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 490
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto M
	}
	K = 486
	if l2 == 0 {
		c = K
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+38944)
	a = m.M
	c = K
	goto a
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if h == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = L + 59867
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, L+68169, b)
		a = m.M
		c = 487
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if A == 0 {
		c = 487
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	B = m.Env.PyObject_Size(m, A)
	a = m.M
	if B == -1 {
		c = 488
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 58440
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, R+68169, b+16)
		a = m.M
		c = 489
		goto a
	}
	bj = m.G5
	if l == bj {
		am = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		T = B
		e = l
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	T = bk
	e = bm
O:
	n = m.Env.PyLong_FromSsize_t(m, T)
	a = m.M
	if n == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto P
	}
	i = 0
	Y = b + 68
	o = e
	Z = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f = Fn9251(m, o, Y, Z)
	a = m.M
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if f != 0 {
		goto R
	}
	c = 489
	goto a
P:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	i = D
	Y = b + 64
	o = C
	Z = 3
	goto Q
R:
	bq = m.G26
	if f == bq {
		goto s
	}
	br = m.G14
	if f == br {
		goto s
	}
	bs = m.G5
	if f != bs {
		goto U
	}
s:
	bt = m.G26
	aj = base.B2i32(f == bt)
	goto m
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		aj = ag
		goto m
	}
	x = f
	y = 489
	goto i
J:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		g = t
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	g = bz
V:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G32
	if bA == bB {
		goto W
	}
	at = b + 68
	j = 0
	au = -2147483646
	p = g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	q = Fn9251(m, p, at, au)
	a = m.M
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	az = 490
	if q == 0 {
		c = az
		goto a
	}
	aA = Fn9424(m, l0, q, b+76)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aA == 1 {
		goto I
	}
	if aA != 0 {
		c = az
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
W:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	at = b + 64
	j = F
	au = 3
	p = E
	goto X
x:
	x = k
	y = 493
	goto i
aa:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		goto b
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aY + 1
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bG == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = m.Env.PyLong_FromSsize_t(m, bH)
	a = m.M
	if k == 0 {
		c = 493
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	if aM == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 46697
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aN+68169, b+48)
		a = m.M
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = Fn9485(m, aM, bM, k)
	a = m.M
	if r == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aQ = Fn9424(m, l0, r, b+76)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aQ == 1 {
		goto ab
	}
	if aQ != 0 {
		c = 493
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = 1
	goto k
ab:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn10271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, E, ag, N, ah, O, ai, P, bf, bg, Q, aj, R int32
	var ak, F, bh, bi, bj, S, bk, bl, al, T, U, am, bm, an, ao, V int32
	var o, p, bn, bo, bp, bq, ap, W, X, Y, w, aq, G, br, bs, x int32
	var bt, y, d, ar, bu, as, bv, at, bw, bx, e, au, av, by, bz, c int32
	var aw, Z, ax, ay, az, aA, aB, k, bA, bB, f, j, z, aa, bC, q int32
	var aC, aD, A, r, aE, aF, aG, aH, bD, bE, ab, ac, aI, aJ, aK, aL int32
	var B, aM, ad, aN, s, aO, aP, aQ, aR, aS, aT, ae, aU, aV, aW, aX int32
	var aY, l, n, g, h, i, aZ, t, u, v, a0, a1, a2, a3, H, a4 int32
	var a5, I, a6, a7, C, J, bF, bG, bH, K, a8, a9, L, ba, bb, bc int32
	var D int32
	var bI int64
	_, _ = bj, bH
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 46858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29282
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, F+107209, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bc = m.G1
	Fn10082(m, bc+46833, 697, bc+1036)
	a = m.M
	D = 0
f:
	m.G0 = b + 96
	return D
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 46858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29282
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+107209, b+32)
	a = m.M
	goto d
C:
	C = o + 2
	goto c
D:
	C = o + 3
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	w = 699
	aq = m.Env.PyObject_Size(m, X)
	a = m.M
	if aq == -1 {
		goto o
	}
	G = m.Env.PyLong_FromSsize_t(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bs = m.G27
	if br == bs {
		d = G
		goto E
	}
	x = 0
	bt = Fn10272(m, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt < x {
		goto F
	}
	d = y
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[108])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == ar {
		goto G
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, W, as)
	a = m.M
	e = bw
H:
	au = 700
	if e == 0 {
		l = d
		n = au
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	Z = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		ay = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax
J:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if c == 0 {
		l = d
		n = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = Fn10214(m, c, d)
	a = m.M
	if aA <= aB {
		goto K
	}
	g = c
	h = d
	i = 701
a:
	aZ = m.G1
	Fn10082(m, aZ+46833, i, aZ+1036)
	a = m.M
	t = Y
	u = g
	v = h
p:
	if v == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		D = t
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		D = t
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		D = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = t
	goto f
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto L
	}
	T = l2
	U = b + 64 + l2<<2
	am = al
M:
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm == 0 {
		C = T
		goto c
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto M
	}
	V = an
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = V
	p = b + 64 + V<<2
N:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == 0 {
		C = o
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bo != 0 {
		goto O
	}
	C = o + 1
	goto c
z:
	S = 0
	bk = m.G1
	bl = Fn10183(m, l3, ag, b+72, S, b+64, l2, E, bk+46858, S)
	a = m.M
	if bl < S {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bf = m.G1
	bg = Fn10183(m, l3, ag, b+72, P, b+64, l2, E, bf+46858, P)
	a = m.M
	if bg < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bq == 0 {
		goto D
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto N
	}
	goto g
b:
	g = 0
	h = l
	i = n
	goto a
o:
	l = 0
	n = w
	goto b
F:
	if y == 0 {
		l = x
		n = w
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		l = x
		n = w
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		l = x
		n = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = x
	n = w
	goto b
G:
	bx = m.Env.PyObject_GetAttr(m, W, as)
	a = m.M
	e = bx
	goto H
K:
	if aB == 0 {
		goto T
	}
	k = 702
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	f = Fn10063(m, bB)
	a = m.M
	if f == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	j = 0
	z = Fn10192(m, X, j, j, j, b+92, j, j, j)
	a = m.M
	if z == j {
		r = j
		goto r
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	bC = m.G42
	q = Fn10066(m, bC, b+76, -2147483647, aa)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if q == 0 {
		r = aa
		goto r
	}
	A = Fn10273(m, d, c)
	a = m.M
	if A != 0 {
		goto U
	}
	r = q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if r == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		g = c
		h = d
		i = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		g = c
		h = d
		i = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = c
	h = d
	i = k
	goto a
T:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto V
	}
	t = c
	u = c
	v = d
	goto p
U:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G32
	if bD == bE {
		goto W
	}
	B = f
	aM = b + 76
	ad = 0
	aN = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	s = Fn10066(m, B, aM, aN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn10049(m, ad)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if s == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	ae = 0
	Fn10119(m, s, ae, ae, ae)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = c
	h = d
	i = k
	goto a
W:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	B = ab
	aM = b + 72
	ad = ac
	aN = 3
	goto X
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	t = c
	u = c
	v = d
	goto p
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ab, bi, C, ac, N, ad, O, ae, P, bj, bk, Q, af, R int32
	var ag, D, bl, bm, bn, S, bo, bp, ah, T, U, ai, bq, aj, ak, V int32
	var q, r, br, bs, bt, bu, al, bv, u, s, am, h, bw, bx, g, an int32
	var ao, v, ap, by, W, bz, w, aq, ar, bA, bB, bC, as, bD, bE, bF int32
	var at, au, av, i, bG, X, j, bH, aw, Y, ax, Z, ay, bI, E, k int32
	var l, c, bJ, az, bK, aA, bL, bM, t, aB, F, aC, aD, aE, aF, aG int32
	var aH, aI, bN, bO, bP, G, aJ, aK, aL, bQ, bR, aM, aN, aO, aP, aQ int32
	var aR, n, aS, aT, aU, aV, aW, bS, aa, aX, bT, bU, x, aY, aZ, a0 int32
	var a1, a2, a3, a4, e, f, a5, y, z, o, p, a6, a7, d, H, a8 int32
	var a9, I, ba, bb, A, J, bV, bW, bX, K, bc, bd, L, be, bf, bg int32
	var B int32
	var bY int64
	_, _ = bn, bX
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+107209, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bg = m.G1
	Fn10082(m, bg+56625, 885, bg+1036)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29282
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+107209, b+32)
	a = m.M
	goto e
B:
	A = q + 2
	goto c
C:
	A = q + 3
	goto c
h:
	bv = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != u {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
E:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	v = 896
	if g == 0 {
		e = h
		f = v
		goto a
	}
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, by, W, bz)
	a = m.M
	if w == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		n = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	n = w
r:
	aS = m.Env.PySequence_Contains(m, n, g)
	a = m.M
	if aS < 0 {
		x = n
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if aS != 1 {
		goto G
	}
	bS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[116])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[116])))
	d = bU
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		B = d
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		B = d
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = d
	goto g
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	ai = ah
I:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if bq == 0 {
		A = T
		goto c
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto I
	}
	V = aj
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 72 + V<<2
J:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if br == 0 {
		A = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bs != 0 {
		goto K
	}
	A = q + 1
	goto c
y:
	S = 0
	bo = m.G1
	bp = Fn10183(m, l3, ac, b+56, S, b+72, l2, C, bo+56652, S)
	a = m.M
	if bp < S {
		goto e
	}
	goto v
o:
	if l2 != 2 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bj = m.G1
	bk = Fn10183(m, l3, ac, b+56, P, b+72, l2, C, bj+56652, P)
	a = m.M
	if bk < P {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
K:
	bt = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bu == 0 {
		goto C
	}
	al = q + 4
	if al != 2 {
		q = al
		r = r + 16
		goto J
	}
	goto h
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		d = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto b
i:
	if y == 0 {
		d = z
		goto b
	}
	o = y
	p = z
	goto d
a:
	a5 = m.G1
	Fn10082(m, a5+56625, f, a5+1036)
	a = m.M
	y = e
	z = 0
	goto i
G:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if x == 0 {
		e = h
		f = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		e = h
		f = v
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		e = h
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = h
	f = v
	goto a
x:
	x = 0
	goto s
D:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
	bF = m.Env.PyObject_HasAttrWithError(m, u, bE)
	a = m.M
	switch bF + 1 {
	case 0:
		e = 0
		f = 901
		goto a
	case 1:
		goto P
	default:
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		d = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	d = av
	goto b
F:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Q
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	as = Fn10085(m, W)
	a = m.M
	if as != 0 {
		n = as
		goto r
	}
	goto x
P:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = bG
R:
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	if j == 0 {
		goto S
	}
	bH = m.G5
	if j != bH {
		goto T
	}
S:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aw != 0 {
		X = aw
		goto R
	}
	Y = 0
	E = Y
	k = Y
	l = Y
U:
	c = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if c != 0 {
		goto V
	}
	aI = 907
W:
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn10080(m, i, bO)
	a = m.M
	if bP == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aJ
	if G == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	Fn10081(m, i, k, E, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&16 == 0 {
		goto Y
	}
	aM = 913
	aN = m.Env.PyObject_Size(m, u)
	a = m.M
	if aN == -1 {
		e = c
		f = aM
		goto a
	}
	aO = m.Env.PyLong_FromSsize_t(m, aN)
	a = m.M
	if aO != 0 {
		y = c
		z = aO
		goto i
	}
	e = c
	f = aM
	goto a
T:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aa:
	bI = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	E = j
	k = Z
	l = bI
	goto U
V:
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[118])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aA == 0 {
		goto ab
	}
	bL = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	t = bL
ac:
	if t != 0 {
		goto ad
	}
	aI = 908
	goto W
ab:
	bM = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	t = bM
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	if F == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		o = c
		p = t
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		o = c
		p = t
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		o = c
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = t
	goto d
X:
	Fn10081(m, i, k, E, l)
	a = m.M
	e = c
	f = aI
	goto a
Y:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		y = c
		z = aP
		goto i
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	y = c
	z = aR
	goto i
}
func Fn10334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bf, b, c, K, L, n, N, O, bg, D, E, P, Q, R, bh int32
	var bi, k, S, T, U, V, W, X, Y, Z, aa, ab, w, ac, x, bj int32
	var bk, bl, p, ad, bm, F, bn, t, ae, af, bo, bp, bq, ag, f, br int32
	var ah, bs, ai, bt, bu, l, y, aj, bv, bw, G, H, ak, al, am, an int32
	var s, u, ao, ap, bx, by, aq, z, ar, as, at, au, av, aw, bz, ax int32
	var bA, I, bB, ay, bC, bD, d, J, q, az, aA, e, aB, aC, g, bE int32
	var aD, bF, bG, aE, bH, bI, bJ, bK, aF, A, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, a2, v, B, a3, a4, a5, a6, a7, a8, a9, C, bL, bM int32
	var bN, ba, bb, bc, bd, be, r int32
	var bO int64
	_, _ = bl, bN
	o = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == o {
		r = o
		goto d
	}
	K = 1
	if K < l2 {
		goto D
	}
	L = K
E:
	n = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if n != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = o
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		a9 = o
		goto i
	}
	r = o
d:
	m.G0 = b + 80
	return r
b:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	be = m.G1
	Fn10082(m, be+87412, 1609, be+1036)
	a = m.M
	r = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107829
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+107209, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = a9
	goto d
F:
	bg = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	if l2 == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
G:
	Q = 1
	if l2 < Q {
		goto I
	}
	R = Q
J:
	bh = m.G1
	bi = Fn10183(m, l3, l1+l2<<2, b+64, c, b+60, R, D, bh+87686, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto K
	}
	if 0 < l2 {
		p = k
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto L
	}
	T = l2
	U = S
M:
	if k == 0 {
		goto l
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto M
	}
	X = V
L:
	if uint32(l2+6) < 7 {
		p = k
		goto e
	}
	Y = X + -1
N:
	if k == 0 {
		goto l
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto N
	}
	p = k
e:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[120])))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, F, bn)
	a = m.M
	if t == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	f = t
n:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto P
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	l = bt
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto R
	}
	if 1073741823 < y {
		goto o
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto S
	}
	s = 0
	u = l
	ao = -2147483646
	ap = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	aq = 0
	z = Fn10066(m, u, ap, ao, aq)
	a = m.M
	if s == aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if z != 0 {
		goto U
	}
	j = 1610
a:
	a2 = m.G1
	Fn10082(m, a2+87412, j, a2+1036)
	a = m.M
	v = 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		r = v
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		r = v
		goto d
	}
	a9 = v
	goto i
D:
	L = l2
	goto E
m:
	if l2 < 1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	p = w
	goto e
I:
	R = l2
	goto J
K:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107829
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+107209, b)
	a = m.M
	goto b
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	j = 1610
	goto a
s:
	ag = Fn10085(m, F)
	a = m.M
	if ag != 0 {
		f = ag
		goto n
	}
	j = 1610
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
P:
	bu = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	l = bu
	goto Q
t:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	j = a1
	goto a
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		j = J
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		j = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	aZ = 1611
	if aY != 0 {
		j = aZ
		goto a
	}
	a0 = i
	a1 = aZ
	goto t
R:
	if y <= 1073741823 {
		goto Y
	}
	j = 1610
	goto a
S:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
Z:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	s = H
	u = G
	ao = 3
	ap = b + 64
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[121])))
	bA = m.G78
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto ab
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	d = bC
ac:
	J = 1611
	if d == 0 {
		j = J
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto ad
	}
	az = 0
	h = az
	i = az
	goto c
ab:
	bD = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	d = bD
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	e = m.Env.PyNumber_Add(m, q, n)
	a = m.M
	if e == 0 {
		h = 0
		i = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if aD == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+14230)
	a = m.M
	if bG != 0 {
		h = e
		i = g
		goto c
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		A = aE
		goto y
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		h = e
		i = g
		goto c
	}
	bI = m.G1
	bJ = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53462)
	a = m.M
	h = e
	i = g
	goto c
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		v = aO
		goto q
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	v = aQ
	goto q
af:
	aF = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aF == 0 {
		h = e
		i = g
		goto c
	}
	A = aF
	goto y
Y:
	aR = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 1610
	if aR != 0 {
		j = aS
		goto a
	}
	a0 = f
	a1 = aS
	goto t
}
func Fn10467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, be, b, bf, G, H, ac, bg, bh, h, z, bi, bj, bk, A, ad int32
	var c, I, ae, af, bl, ag, B, bm, bn, bo, ah, ai, bp, J, C, K int32
	var d, aj, bq, ak, br, bs, bt, bu, p, L, al, am, bv, an, bw, bx int32
	var by, bz, bA, ao, bB, ap, bC, q, aq, bD, ar, r, as, at, e, au int32
	var bE, av, bF, bG, bH, bI, s, N, aw, ax, bJ, ay, bK, bL, bM, bN int32
	var bO, az, bP, aA, bQ, t, aB, bR, aC, u, aD, aE, aF, aG, aH, aI int32
	var bS, bT, bU, bV, bW, O, bX, bY, D, aJ, aK, aL, bZ, P, b0, v int32
	var aM, aN, b1, b2, b3, aO, f, aP, b4, Q, b5, w, aQ, aR, b6, b7 int32
	var b8, aS, i, b9, ca, R, S, aT, aU, aV, aW, j, x, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, T, U, V, W, a7, k, l, n, o int32
	var a8, a9, X, cb, Y, Z, E, aa, ba, g, F, bb, bc, bd, y int32
	var cc int64
	_, _, _ = bk, bo, bW
	ab = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bf = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == ab {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 63326
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 107829
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, B+107209, b+16)
	a = m.M
a:
	bd = m.G1
	Fn10363(m, bd+63313, 205, bd+2132)
	a = m.M
	y = 0
d:
	m.G0 = b + 96
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		y = g
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		y = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = g
	goto d
o:
	if 1073741823 < Z {
		g = E
		goto c
	}
	ba = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	if ba != 0 {
		g = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	g = E
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	E = c
	aa = c
	goto o
q:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = cb
	E = a9
	aa = X
	goto o
b:
	Fn10337(m, k)
	a = m.M
	Fn10337(m, n)
	a = m.M
	a8 = m.G1
	Fn10363(m, a8+63313, o, a8+2132)
	a = m.M
	a9 = 0
	X = l
	goto q
i:
	a7 = 0
	k = a7
	l = c
	n = a7
	o = W
	goto b
E:
	C = 210
	K = 0
	d = Fn10461(m, c, K, K)
	a = m.M
	if d != 0 {
		goto F
	}
	k = 0
	l = c
	n = K
	o = C
	goto b
r:
	if J <= 1073741823 {
		goto G
	}
	g = c
	goto c
H:
	if 1 < ag {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bp
	goto r
I:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		af = I
		goto J
	}
	ae = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
J:
	bl = m.G5
	if c == bl {
		J = af
		goto r
	}
	ag = m.Env.PyObject_Size(m, c)
	a = m.M
	if ag != -1 {
		goto H
	}
	W = 208
	goto i
m:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto j
n:
	bg = m.G1
	bh = Fn10455(m, l3, l1+l2<<2, b+80, b+76, l2, G, bg+63326)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 63326
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 107829
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+107209, b+48)
	a = m.M
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
G:
	Y = J + 1
	goto p
F:
	aj = 0
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	if d == ak {
		r = aj
		goto e
	}
	br = m.G5
	if d != br {
		goto M
	}
	r = 1
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if r != 0 {
		goto N
	}
	e = Fn10461(m, c, -1, 1)
	a = m.M
	if e == 0 {
		W = C
		goto i
	}
	au = 0
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	if e == av {
		u = au
		goto f
	}
	bF = m.G5
	if e != bF {
		goto O
	}
	u = 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if u == 0 {
		goto P
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Q
	}
	g = c
	goto c
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G33
	if bs != bt {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 1 {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = p & 32
	al = int32(uint32(p)>>2) & 7
	if al == 1 {
		goto T
	}
	if al != 2 {
		goto U
	}
	if L == 0 {
		goto V
	}
	if p&64 != 0 {
		goto W
	}
	am = 28
X:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+am))))
	q = bv
g:
	if q == 34 {
		r = aj
		goto e
	}
S:
	r = 1
	goto e
R:
	aq = 0
	bD = m.Env.PyObject_RichCompare(m, d, ak, int32(3))
	a = m.M
	ar = Fn10468(m, bD)
	a = m.M
	if ar < aq {
		k = d
		l = c
		n = aq
		o = C
		goto b
	}
	r = ar
	goto e
U:
	if L == 0 {
		goto Y
	}
	if p&64 != 0 {
		goto Z
	}
	ao = 28
aa:
	ap = d + ao
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = bC
	goto g
V:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	q = bA
	goto g
T:
	if L == 0 {
		goto ac
	}
	if p&64 != 0 {
		goto ad
	}
	an = 28
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+an))))
	q = bw
	goto g
W:
	am = 20
	goto X
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	q = by
	goto g
ad:
	an = 20
	goto ae
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = bB
	goto ab
Z:
	ao = 20
	goto aa
P:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aH == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 0 {
		goto ag
	}
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+72129, b)
	a = m.M
	W = 217
	goto i
O:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G33
	if bG != bH {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI != 1 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = s & 32
	aw = int32(uint32(s)>>2) & 7
	if aw == 1 {
		goto aj
	}
	if aw != 2 {
		goto ak
	}
	if N == 0 {
		goto al
	}
	if s&64 != 0 {
		goto am
	}
	ax = 28
an:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+ax))))
	t = bJ
h:
	if t == 34 {
		u = au
		goto f
	}
ai:
	u = 1
	goto f
ah:
	aB = 0
	bR = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	aC = Fn10468(m, bR)
	a = m.M
	if aC < aB {
		k = e
		l = c
		n = aB
		o = C
		goto b
	}
	u = aC
	goto f
ak:
	if N == 0 {
		goto ao
	}
	if s&64 != 0 {
		goto ap
	}
	az = 28
aq:
	aA = e + az
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bQ
	goto h
al:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	t = bO
	goto h
aj:
	if N == 0 {
		goto as
	}
	if s&64 != 0 {
		goto at
	}
	ay = 28
au:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	t = bK
	goto h
am:
	ax = 20
	goto an
as:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	t = bM
	goto h
at:
	ay = 20
	goto au
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aA = bP
	goto ar
ap:
	az = 20
	goto aq
Q:
	Y = aF + 1
	goto p
ag:
	O = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[125])))
	D = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	if D == 0 {
		k = O
		l = c
		n = 0
		o = 217
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[126])))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[127])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, P, b0)
	a = m.M
	if v == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	f = v
v:
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[126])))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Q, b5)
	a = m.M
	if w == 0 {
		goto aw
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	i = w
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G32
	if b9 == ca {
		goto ax
	}
	j = 0
	x = f
	aX = b + 84
	aY = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aZ = Fn10355(m, x, aX, aY)
	a = m.M
	if j == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aZ == 0 {
		goto az
	}
	a9 = aZ
	X = D
	goto q
l:
	k = T
	l = D
	n = U
	o = V
	goto b
z:
	T = O
	U = 0
	V = 223
	goto l
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto aA
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aN, b2)
	a = m.M
	if b3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aO = Fn10356(m, P)
	a = m.M
	if aO == 0 {
		goto z
	}
	f = aO
	goto v
A:
	T = O
	U = f
	V = 223
	goto l
aw:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aB
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aR, b7)
	a = m.M
	if b8 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aS = Fn10356(m, Q)
	a = m.M
	if aS == 0 {
		goto A
	}
	i = aS
	goto w
ax:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	j = S
	x = R
	aX = b + 80
	aY = 3
	goto ay
az:
	a6 = 0
	T = a6
	U = a6
	V = 223
	goto l
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, d, b, bN, bO, ar, bP, bQ, bR, k, as, bS, bT, bU, J, bV int32
	var bW, at, au, K, bX, av, A, L, aw, ax, ay, bY, Z, h, l, bZ int32
	var az, b0, aa, aA, ab, aB, aC, ac, ad, x, aD, ae, aE, aF, b1, b2 int32
	var b3, y, aG, aH, aI, aJ, aK, aL, n, aM, aN, N, aO, aP, aQ, b4 int32
	var af, b5, B, aR, aS, b6, b7, b8, aT, c, b9, aU, ag, ca, aV, cb int32
	var cc, f, O, aW, cd, aX, ce, aY, cf, cg, e, aZ, a0, a1, ch, a2 int32
	var ah, ci, a3, cj, ck, g, cl, a4, cm, a5, cn, co, i, a6, a7, cp int32
	var a8, ai, cq, a9, cr, cs, o, ct, cu, aj, ak, ba, bb, bc, bd, be int32
	var p, z, bf, cv, q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, P, bu, bv, al, am, an, ao, bw, bx, by, Q, C, D int32
	var E, F, G, H, I, R, S, T, U, V, W, X, bz, bA, r, s int32
	var t, u, v, w, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, ap int32
	var cw, bL, Y, aq int32
	_ = bU
	bM = m.G0
	d = bM - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto H
	case 1:
		goto I
	default:
		aq = 0
	}
o:
	m.G0 = d + 32
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10805(m, l0)
	a = m.M
	aq = Y
	goto o
a:
	ap = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == ap {
		Y = ap
		goto b
	}
	bL = m.G1
	Fn10995(m)
	a = m.M
	Fn10794(m, bL+37302, j, bL+3421)
	a = m.M
	Y = ap
	goto b
c:
	if t == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		j = s
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		j = s
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = s
	goto a
p:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = R
	s = S
	t = U
	u = V
	v = W
	w = X
	goto c
d:
	if E == 0 {
		r = C
		s = D
		t = F
		u = G
		v = H
		w = I
		goto c
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	X = I
	goto p
q:
	Q = 0
	C = Q
	D = bw
	E = bx
	F = Q
	G = Q
	H = Q
	I = by
	goto d
j:
	bw = an
	bx = ao
	by = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if N == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if B == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		c = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aR + 1
	c = B
s:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[131])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto K
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ag, aU)
	a = m.M
	f = cb
L:
	O = 368
	aW = 0
	if f != 0 {
		goto M
	}
	aZ = 0
N:
	al = aZ
	am = 0
t:
	C = al
	D = O
	E = n
	F = aW
	G = 0
	H = am
	I = c
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Y = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Y = aK
	goto b
v:
	aE = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aE != 0 {
		aL = aE
		n = x
		aM = aD
		aN = ae
		goto r
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		y = x
		goto e
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn10817(m, aF, b2)
	a = m.M
	if b3 != 0 {
		goto O
	}
	an = 369
	ao = x
	goto j
l:
	bZ = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z != bZ {
		goto P
	}
	if az <= l {
		y = h
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		aC = aA
		ac = aa
		goto w
	}
	ad = aa
x:
	aL = ad
	n = h
	aM = l + 1
	aN = 0
	goto r
I:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	if l2 != 0 {
		goto Q
	}
	bw = 368
	bx = L
	by = aw
	goto q
H:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	ar = 368
	if l2 == 0 {
		j = ar
		goto a
	}
	bP = m.G1
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+38944)
	a = m.M
	j = ar
	goto a
R:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = as + 99019
		bS = m.G43
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, as+10711, d)
		a = m.M
		j = 369
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G11
	if J == bV {
		goto S
	}
	bW = m.G13
	if J != bW {
		goto T
	}
S:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		Z = J
		h = k
		l = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	Z = J
	h = k
	l = at
	goto l
T:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K == 0 {
		j = 369
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if av != 0 {
		x = K
		aD = -1
		ae = av
		goto v
	}
	A = 0
	R = A
	S = 369
	T = K
	U = A
	V = A
	W = A
	X = A
	goto p
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		x = L
		aD = ax
		ae = ay
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Z = bY
	h = L
	l = ax
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto x
P:
	if az <= l {
		y = h
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto x
	}
	aC = aB
	ac = ab
	goto w
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = x
	goto e
y:
	an = 368
	ao = n
	goto j
J:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto U
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aS, b7)
	a = m.M
	if b8 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aT = Fn10801(m, af)
	a = m.M
	if aT == 0 {
		goto y
	}
	c = aT
	goto s
K:
	cc = m.Env.PyObject_GetAttr(m, ag, aU)
	a = m.M
	f = cc
	goto L
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto W
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, ah, a2)
	a = m.M
	g = cj
X:
	if g != 0 {
		goto Y
	}
	al = 0
	am = e
	goto t
M:
	cd = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[132])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aY == 0 {
		goto Z
	}
	cf = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, aX)
	a = m.M
	e = cf
aa:
	if e != 0 {
		goto V
	}
	aZ = f
	goto N
Z:
	cg = m.Env.PyObject_GetAttr(m, f, aX)
	a = m.M
	e = cg
	goto aa
W:
	ck = m.Env.PyObject_GetAttr(m, ah, a2)
	a = m.M
	g = ck
	goto X
Y:
	cl = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[131])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a5 == 0 {
		goto ab
	}
	cn = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cn
ac:
	if i == 0 {
		al = g
		am = e
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a9 == 0 {
		goto ad
	}
	cr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ai, a8)
	a = m.M
	o = cr
ae:
	if o != 0 {
		goto af
	}
	C = 0
	D = O
	E = n
	F = aW
	G = i
	H = e
	I = c
	goto d
ab:
	co = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = co
	goto ac
ad:
	cs = m.Env.PyObject_GetAttr(m, ai, a8)
	a = m.M
	o = cs
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if ct == cu {
		goto ag
	}
	be = d + 16 | 4
	p = 0
	z = c
	bf = -2147483648
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	cv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	if q == 0 {
		C = o
		D = O
		E = n
		F = p
		G = i
		H = e
		I = z
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ai:
	bh = m.Env.PyObject_Vectorcall(m, z, be, bf, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if bh == 0 {
		an = O
		ao = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = bh
	goto o
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	be = d + 16
	p = ak
	z = aj
	bf = 1
	goto ah
}
func Fn11101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, K, L, R, N, ba, bb, n, D, bc, bd, be, E int32
	var S, k, q, bf, bg, e, T, bh, U, bi, V, bj, F, bk, bl, bm int32
	var W, X, bn, r, Y, bo, bp, c, Z, aa, ab, ac, ad, bq, ae, br int32
	var af, bs, bt, f, ag, ah, ai, bu, bv, d, aj, O, ak, al, am, bw int32
	var an, bx, ao, by, bz, j, ap, bA, aq, bB, ar, bC, bD, as, G, at int32
	var bE, au, bF, av, H, aw, bG, ax, ay, o, bH, bI, az, aA, aB, aC int32
	var aD, aE, aF, p, aG, bJ, w, bK, bL, bM, bN, bO, x, aH, aI, bP int32
	var bQ, aJ, aK, aL, bR, aM, bS, aN, aO, y, I, aP, aQ, bT, aR, bU int32
	var bV, s, t, u, v, aS, aT, aU, aV, aW, aX, g, h, i, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, l, J, a5, a6, a7, C int32
	var bW, P int64
	_, _, _ = be, bm, bH
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a9 = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == Q {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 50852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 107829
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, F+107209, b)
	a = m.M
b:
	a7 = m.G1
	Fn10794(m, a7+50824, 852, a7+3421)
	a = m.M
	C = 0
d:
	m.G0 = b + 64
	return C
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		C = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		C = l
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if A == 0 {
		l = B
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = B
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		l = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = B
	goto c
a:
	aY = m.G1
	Fn10794(m, aY+50824, i, aY+3421)
	a = m.M
	z = g
	A = h
	B = 0
	goto l
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	g = aU
	h = aV
	i = aX
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		g = s
		h = t
		i = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		g = s
		h = t
		i = v
		goto a
	}
	aU = s
	aV = t
	aW = u
	aX = v
	goto n
g:
	I = 860
	aP = m.G1
	Fn10794(m, aP+35735, I, aP+3421)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = m.G9
	if 1073741823 < aQ {
		s = c
		t = d
		u = bT
		v = I
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	bU = m.G9
	if aR != 0 {
		s = c
		t = d
		u = bU
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bV = m.G9
	s = c
	t = d
	u = bV
	v = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
z:
	bJ = m.G2
	w = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	x = Fn10994(m, bK, bJ+6148, bL, p, bM, bN, bO)
	a = m.M
	if x == 0 {
		y = p
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[144])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto q
	}
	bR = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	if aM != 0 {
		goto q
	}
	bS = m.G9
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aK != 0 {
		z = c
		A = d
		B = aK
		goto l
	}
	g = c
	h = d
	i = 860
	goto a
A:
	aF = m.G1
	Fn10794(m, aF+50824, 854, aF+3421)
	a = m.M
	l = q
	goto c
s:
	if r != 0 {
		goto B
	}
	Y = 0
	s = Y
	t = Y
	u = e
	v = 856
	goto e
C:
	bn = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	r = bn
	goto s
D:
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	q = 0
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	e = Fn10779(m, bg, q, q, q, q)
	a = m.M
	if e == q {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
E:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if V == 0 {
		goto C
	}
	bj = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	r = bj
	goto s
j:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	k = E
	goto h
k:
	N = 0
	ba = m.G1
	bb = Fn10983(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, ba+50852, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < N {
		goto D
	}
	if l2 != 0 {
		k = n
		goto h
	}
	if n != 0 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 50852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107829
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, D+107209, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	ad = 0
	if c == 0 {
		g = 0
		h = ad
		i = 856
		goto a
	}
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[136])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto H
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bs
I:
	ag = 857
	if f == 0 {
		g = c
		h = ad
		i = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
J:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	O = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		al = O
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d != 0 {
		goto L
	}
	g = c
	h = 0
	i = ag
	goto a
H:
	bt = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bt
	goto I
L:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[145])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto M
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	j = by
N:
	ap = 858
	if j == 0 {
		g = c
		h = d
		i = ap
		goto a
	}
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[145])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, k, aq, j)
	a = m.M
	as = bC
P:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if as < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto v
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bE = m.G9
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < au {
		goto R
	}
	bF = m.G9
	*(*int32)(unsafe.Add(a, uint32(bF))) = au + 1
R:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[146])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[147])))
	if aw < 1 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bG != 28 {
		goto w
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[147]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+1021604+ay<<2)+3976))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = P
	bH = m.Env.PyObject_Init(m, o, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
	goto o
M:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	j = bz
	goto N
O:
	bD = m.Env.PyObject_SetAttr(m, k, aq, j)
	a = m.M
	as = bD
	goto P
Q:
	if 1073741823 < G {
		g = c
		h = d
		i = ap
		goto a
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = 858
	if aD != 0 {
		g = c
		h = d
		i = aE
		goto a
	}
	aU = c
	aV = d
	aW = j
	aX = aE
	goto n
w:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+152))
	az = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if az != 0 {
		p = az
		goto o
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto g
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto g
}
func Fn12174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, B, U, H, V, I, W, bk, bl, J, X, K, Y int32
	var C, bm, bn, bo, bp, bq, Z, L, N, aa, br, ab, ac, O, v, w int32
	var bs, bt, bu, bv, ad, bw, ae, o, c, bx, af, by, bz, g, P, Q int32
	var bA, ag, bB, ah, bC, bD, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, bE, R, bF, y, as, at, bG, bH, bI, au, q, av, aw, ax, ay int32
	var az, aA, bJ, aB, bK, aC, bL, bM, d, x, S, aD, aE, aF, bN, aG int32
	var bO, aH, bP, bQ, e, bR, aI, bS, aJ, bT, bU, r, aK, aL, s, aM int32
	var aN, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, aS, b0, aT, b1, b2 int32
	var t, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i int32
	var j, k, a7, a8, l, n, a9, ba, u, D, bb, bc, z, E, b3, b4 int32
	var b5, F, bd, be, G, bf, bg, bh, A int32
	var b6 int64
	_, _ = bo, b5
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto k
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 89201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+107209, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn11851(m, bh+89040, 731, bh+1278)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 89201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29282
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+107209, b+32)
	a = m.M
	goto d
D:
	z = v + 2
	goto b
E:
	z = v + 3
	goto b
g:
	bw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[150])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if af == 0 {
		goto F
	}
	by = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	g = by
G:
	P = 733
	Q = 0
	if g == Q {
		a2 = P
		goto l
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[150])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ah == 0 {
		goto H
	}
	bC = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, ag)
	a = m.M
	p = bC
I:
	if p == 0 {
		aD = g
		aE = P
		goto m
	}
	ai = 0
	aj = Fn12058(m, g, p)
	a = m.M
	if aj < ai {
		h = g
		i = p
		j = ai
		k = P
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if aj == 0 {
		goto J
	}
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		n = c
		goto c
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	n = c
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		u = l
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		u = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = u
	goto f
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
L:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		z = L
		goto b
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto L
	}
	O = ab
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = O
	w = b + 72 + O<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs == 0 {
		z = v
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bt != 0 {
		goto N
	}
	z = v + 1
	goto b
A:
	bp = m.G1
	bq = Fn12037(m, l3, U, b+56, b+72, l2, B, bp+89201)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto p
j:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bk = m.G1
	bl = Fn12037(m, l3, U, b+56, b+72, l2, B, bk+89201)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
N:
	bu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bu == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bv == 0 {
		goto E
	}
	ad = v + 4
	if ad != 2 {
		v = ad
		w = w + 16
		goto M
	}
	goto g
F:
	bz = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	g = bz
	goto G
a:
	Fn11810(m, h)
	a = m.M
	Fn11810(m, i)
	a = m.M
	Fn11810(m, j)
	a = m.M
	a7 = m.G1
	Fn11851(m, a7+89040, k, a7+1278)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		u = Q
		goto i
	}
	l = Q
	n = a8
	goto c
q:
	h = 0
	i = a4
	j = a5
	k = a6
	goto a
l:
	a3 = 0
	a4 = a3
	a5 = a3
	a6 = a2
	goto q
H:
	bD = m.Env.PyObject_GetAttr(m, o, ag)
	a = m.M
	p = bD
	goto I
r:
	a2 = 736
	goto l
S:
	bN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[151])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aH == 0 {
		goto T
	}
	bP = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	e = bP
U:
	if e != 0 {
		goto V
	}
	h = S
	i = d
	j = 0
	k = x
	goto a
m:
	aF = 0
	h = aD
	i = aF
	j = aF
	k = aE
	goto a
J:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[152])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[153])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if y == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	q = y
s:
	av = m.Env.PyObject_IsInstance(m, o, q)
	a = m.M
	if av != -1 {
		goto X
	}
	a4 = q
	a5 = 0
	a6 = 736
	goto q
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Y
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	au = Fn11858(m, R)
	a = m.M
	if au == 0 {
		goto r
	}
	q = au
	goto s
X:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if av == 0 {
		goto Z
	}
	ay = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		n = c
		goto c
	}
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	n = c
	goto c
Z:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[154])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto aa
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, o, aB)
	a = m.M
	d = bL
ab:
	x = 741
	S = 0
	if d != 0 {
		goto S
	}
	aD = S
	aE = x
	goto m
aa:
	bM = m.Env.PyObject_GetAttr(m, o, aB)
	a = m.M
	d = bM
	goto ab
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	e = bQ
	goto U
V:
	bR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[154])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aJ == 0 {
		goto ac
	}
	bT = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	r = bT
ad:
	if r != 0 {
		goto ae
	}
	h = e
	i = d
	j = 0
	k = x
	goto a
ac:
	bU = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	r = bU
	goto ad
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	s = Fn12068(m, d, r)
	a = m.M
	if s == 0 {
		h = S
		i = d
		j = r
		k = x
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[155])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto af
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = bX
ag:
	if f != 0 {
		goto ah
	}
	aU = 0
ai:
	h = s
	i = 0
	j = aU
	k = x
	goto a
af:
	bY = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = bY
	goto ag
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = Fn12139(m, s, t)
	a = m.M
	if aX != 0 {
		goto ak
	}
	h = s
	i = t
	j = 0
	k = x
	goto a
ah:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[154])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto al
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	t = b1
am:
	if t != 0 {
		goto aj
	}
	aU = f
	goto ai
al:
	b2 = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	t = b2
	goto am
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	l = aX
	n = c
	goto c
}
func Fn12256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, u, P, z, Q, A, R, aT, aU, B, S, C, T int32
	var v, aV, aW, aX, aY, aZ, U, D, E, V, a0, W, X, F, i, j int32
	var a1, a2, a3, a4, Y, a5, Z, c, k, a6, aa, a7, a8, e, ab, ac int32
	var a9, ba, d, ad, G, ae, af, ag, bb, bc, bd, be, ah, ai, aj, ak int32
	var bf, H, bg, al, bh, bi, bj, bk, l, o, bl, bm, p, am, an, I int32
	var ao, ap, aq, bn, J, ar, bo, bp, h, bq, as, br, bs, bt, bu, n int32
	var bv, bw, q, at, au, K, av, aw, ax, r, ay, az, aA, bx, aB, by int32
	var bz, L, bA, bB, aC, bC, aD, bD, bE, bF, bG, N, aE, aF, aG, f int32
	var aH, g, aI, aJ, aK, aL, s, w, bH, bI, bJ, x, aM, aN, y, aO int32
	var aP, aQ, t int32
	var bK int64
	_, _ = aX, bJ
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+107209, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn11851(m, aQ+12564, 1761, aQ+1278)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 12582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+107209, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto b
A:
	s = i + 3
	goto b
g:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aa == 0 {
		goto B
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, k, Z)
	a = m.M
	e = a7
C:
	ab = 1777
	if e == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		af = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		f = ab
		goto a
	}
	bb = m.G26
	if d == bb {
		goto m
	}
	bc = m.G14
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto F
	}
m:
	be = m.G26
	ai = base.B2i32(d == be)
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto H
	}
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[160])))
	bg = m.G5
	if H == bg {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+84))
	bi = m.G33
	if al == bi {
		goto o
	}
	if bh&268435456 == 0 {
		goto o
	}
I:
	bj = m.Env.PyNumber_Remainder(m, H, c)
	a = m.M
	l = bj
J:
	o = 1778
	if l == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bl = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = Fn11844(m, bm, b+68, -2147483647)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if p == 0 {
		f = o
		goto a
	}
	I = 0
	Fn11885(m, p, I, I, I)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		f = o
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = o
a:
	aH = m.G1
	Fn11851(m, aH+12564, f, aH+1278)
	a = m.M
K:
	g = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		t = g
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		t = g
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		t = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto f
r:
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	V = U
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		s = D
		goto b
	}
	W = D + 1
	X = V + -1
	if X != 0 {
		D = W
		E = E + 4
		V = X
		goto M
	}
	F = W
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = F
	j = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	s = i + 1
	goto b
w:
	aY = m.G1
	aZ = Fn12037(m, l3, P, b+64, b+56, l2, u, aY+12582)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn12037(m, l3, P, b+64, b+56, l2, u, aT+12582)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto N
	}
	goto g
B:
	a8 = m.Env.PyObject_GetAttr(m, k, Z)
	a = m.M
	e = a8
	goto C
T:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = m.G1
	Fn11851(m, aG+12564, 1777, aG+1278)
	a = m.M
	goto K
F:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto G
H:
	aq = m.Env.PyObject_Size(m, c)
	a = m.M
	if aq != -1 {
		goto U
	}
	f = 1781
	goto a
o:
	bk = m.Env.PyUnicode_Format(m, H, c)
	a = m.M
	l = bk
	goto J
U:
	if aq < 5 {
		goto V
	}
	bn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[161])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		h = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[161])))
	h = bp
W:
	bq = m.G5
	if h == bq {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)+84))
	bs = m.G33
	if as == bs {
		goto t
	}
	if br&268435456 == 0 {
		goto t
	}
X:
	bt = m.Env.PyNumber_Remainder(m, h, c)
	a = m.M
	n = bt
Y:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bv = m.G34
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = Fn11844(m, bw, b+68, -2147483647)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto h
	}
	K = 0
	Fn11885(m, q, K, K, K)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ax = m.G1
	Fn11851(m, ax+12564, 1783, ax+1278)
	a = m.M
	r = 0
	if h == r {
		g = r
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		g = r
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aB = b + 68
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[163])))
	bz = m.G27
	L = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if by != L {
		goto Z
	}
	aC = 24
aa:
	bC = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(bC+aC)))
	if aD == 0 {
		goto v
	}
	bD = m.G27
	bE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, aB, -2147483646, 0)
	a = m.M
	N = bE
ab:
	if N != 0 {
		g = N
		goto c
	}
	f = 1785
	goto a
t:
	bu = m.Env.PyUnicode_Format(m, h, c)
	a = m.M
	n = bu
	goto Y
v:
	bF = m.G27
	bG = m.Env.PyObject_VectorcallDict(m, bF, aB, int32(-2147483646), int32(0))
	a = m.M
	N = bG
	goto ab
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bA&8 == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aC = bB
	goto aa
}
func Fn12265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bj, b, bk, O, P, ac, bl, bm, j, E, bn, bo, bp, F, ad int32
	var c, bq, ae, br, af, bs, G, bt, bu, bv, ag, ah, bw, e, ai, bx int32
	var k, by, bz, f, bA, bB, aj, ak, bC, al, bD, am, bE, bF, d, an int32
	var bG, bH, bI, ao, Q, ap, aq, ar, as, bJ, bK, bL, bM, bN, at, au int32
	var bO, bP, z, R, bQ, S, H, av, h, bR, aw, bS, ax, bT, bU, l int32
	var I, ay, T, n, az, aA, bV, aB, J, bW, bX, bY, aC, i, aD, aE int32
	var bZ, b0, aF, b1, g, aG, b2, b3, aH, b4, b5, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, U, V, o, b6, b7, A, aS, aT, b8, b9, W int32
	var X, aU, aV, aW, aX, aY, Y, B, aZ, C, a0, a1, a2, a3, Z, s int32
	var a4, a5, t, u, a6, a7, a8, a9, v, w, x, p, y, ba, K, L int32
	var bb, bc, q, r, bd, be, N, bf, bg, bh, D int32
	var ca, cb, cc, bi, aa int64
	_, _ = bp, bv
	ab = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bk = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == ab {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 29480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 107829
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+107209, b)
	a = m.M
a:
	bh = m.G1
	Fn11851(m, bh+29458, 1980, bh+1278)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
m:
	ai = 0
	if e != 0 {
		goto D
	}
	t = 0
	u = 1992
b:
	a6 = 0
	a7 = t
	a8 = u
E:
	a9 = 0
	v = a6
	w = a9
	x = a7
	p = a9
	y = a8
c:
	Fn11810(m, w)
	a = m.M
	Fn11810(m, x)
	a = m.M
	Fn11810(m, v)
	a = m.M
	ba = m.G1
	Fn11851(m, ba+29458, y, ba+1278)
	a = m.M
	if e == 0 {
		q = p
		r = ai
		goto f
	}
	K = p
	L = ai
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		q = K
		r = L
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		q = K
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = K
	r = L
f:
	if q == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = r
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		D = r
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = r
	goto d
G:
	bw = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bw
	goto m
H:
	if j == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[165])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto G
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bs
	goto m
k:
	if l2 != 1 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto h
l:
	bl = m.G1
	bm = Fn12037(m, l3, l1+l2<<2, b+64, b+60, l2, O, bl+29480)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto H
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 29480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107829
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, E+107209, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto l
D:
	bx = m.G5
	if e != bx {
		goto K
	}
	k = 1994
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[168])))
	f = Fn11846(m, bz)
	a = m.M
	if f == 0 {
		Z = k
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G33
	if bA != bB {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	o = c
o:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[169])))
	A = m.Env.PyUnicode_Format(m, b7, o)
	a = m.M
	if A == 0 {
		a6 = o
		a7 = f
		a8 = k
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G32
	if b8 == b9 {
		goto M
	}
	aY = b + 68
	Y = 0
	B = f
	aZ = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	C = Fn11844(m, B, aY, aZ)
	a = m.M
	Fn11810(m, Y)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	Z = k
n:
	t = 0
	u = Z
	goto b
O:
	s = 0
	Fn11885(m, C, s, s, s)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		t = s
		u = k
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		t = s
		u = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	u = k
	goto b
K:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[154])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if am == 0 {
		goto P
	}
	bE = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bE
Q:
	an = 1995
	if d == 0 {
		Z = an
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G27
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166])))
	if bG != bH {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q&1 == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto S
	}
	h = d
j:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ax == 0 {
		goto T
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = bT
U:
	I = 1996
	if l != 0 {
		goto V
	}
	ay = 0
	U = ay
	V = ay
s:
	v = U
	w = 0
	x = V
	p = h
	y = I
	goto c
L:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		o = ak
		goto o
	}
	t = f
	u = k
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bF
	goto Q
t:
	if 1073741823 < S {
		h = H
		goto j
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = H
	goto j
e:
	if z != 0 {
		goto W
	}
	R = 0
	v = R
	w = d
	x = R
	p = R
	y = an
	goto c
X:
	bP = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	z = bP
	goto e
i:
	bO = m.Env.PyNumber_Rshift(m, d, ao)
	a = m.M
	z = bO
	goto e
R:
	ar = Q & 2
	as = int32(uint32(Q) >> 3)
	if as == 1 {
		goto Y
	}
	if as != 2 {
		goto Z
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bi = cb<<30 | cc
	if ar != 0 {
		goto aa
	}
	aa = bi
ab:
	if aa < 0 {
		goto i
	}
	bJ = m.Env.PyLong_FromLongLong(m, int64(uint64(aa)>>32))
	a = m.M
	z = bJ
	goto e
S:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	S = aq
	H = d
	goto t
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar != 0 {
		goto ac
	}
	au = at
ad:
	if 0 <= au {
		goto X
	}
	goto i
Z:
	bK = m.G27
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	z = bN
	goto e
aa:
	aa = 0 - bi
	goto ab
ac:
	au = 0 - at
	goto ad
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bQ
	H = z
	goto t
T:
	bU = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bU
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	n = Fn11844(m, l, b+68, -2147483647)
	a = m.M
	if n == T {
		U = T
		V = l
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bV = m.G1
	aB = 0
	J = m.Env.PyObject_Str(m, n)
	a = m.M
	if J == 0 {
		v = 0
		w = n
		x = aB
		p = h
		y = I
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[170])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = m.G33
	if bX == bY {
		i = J
		goto v
	}
	aC = Fn12038(m, J, bW)
	a = m.M
	if aC != 0 {
		i = aC
		goto v
	}
	v = 0
	w = n
	x = aB
	p = h
	y = I
	goto c
v:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G33
	if bZ != b0 {
		goto ae
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		g = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	g = e
x:
	aG = 0
	if g != 0 {
		goto af
	}
	U = aG
	V = i
	goto s
ae:
	b1 = m.Env.PyObject_Str(m, e)
	a = m.M
	g = b1
	goto x
af:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn12081(m, b+64, 3, b4+b5+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		v = aG
		w = g
		x = i
		p = h
		y = I
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	K = h
	L = aN
	goto F
M:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aY = b + 64
	Y = X
	B = W
	aZ = 2
	goto N
}
func Fn12302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bf, b, c, bg, bh, ad, J, bi, bj, bk, bl, ae, K, bm, af int32
	var bn, bo, e, bp, bq, ag, ah, ai, br, L, y, aj, z, ak, bs, al int32
	var N, bt, am, bu, bv, d, bw, bx, O, an, ao, P, A, Q, ap, j int32
	var aq, by, bz, p, R, ar, as, at, bA, bB, bC, bD, bE, bF, bG, bH int32
	var au, S, bI, T, av, aw, ax, bJ, q, n, k, ay, bK, bL, r, U int32
	var az, aA, aB, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, bU, s, t int32
	var aE, bV, bW, bX, V, bY, bZ, aF, b0, aG, b1, b2, b3, b4, o, aH int32
	var aI, aJ, aK, W, B, u, b5, C, aL, aM, f, w, x, aN, b6, b7 int32
	var b8, aO, b9, ca, aP, cb, cc, X, D, aQ, aR, v, aS, cd, ce, cf int32
	var aT, Y, aU, aV, E, aW, aX, aY, aZ, a0, a1, a2, Z, a3, F, G int32
	var g, h, i, H, a4, a5, a6, a7, a8, a9, l, aa, cg, ba, I, ab int32
	var ch, ci, bb, bc, cj, ck, bd, be int64
	var cl, cm float64
	ac = 0
	bf = m.G0
	b = bf - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bg {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ab = ac
	}
p:
	m.G0 = b + 16
	return ab
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11862(m, l0)
	a = m.M
	ab = I
	goto p
a:
	aa = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == aa {
		I = aa
		goto e
	}
	ba = m.G1
	Fn12059(m)
	a = m.M
	Fn11851(m, ba+15611, l, ba+1278)
	a = m.M
	I = aa
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		l = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		l = g
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = g
	goto a
f:
	g = F
	h = G
	i = 0
	goto b
j:
	a3 = 0
	g = Z
	h = a3
	i = a3
	goto b
g:
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x != 0 {
		goto C
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto q
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn11874(m, aN, b7)
	a = m.M
	if b8 != 0 {
		goto D
	}
	g = 2355
	h = 0
	i = f
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G27
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[173])))
	if ay != bK {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if U&1 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		t = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	t = r
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aE = b + 4
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	bX = m.G41
	V = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bW != V {
		goto G
	}
	aF = 24
H:
	b0 = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(b0+aF)))
	if aG == 0 {
		goto s
	}
	b1 = m.G41
	b2 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b1, aE, -2147483646, 0)
	a = m.M
	o = b2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	W = 2355
	B = 0
	if o == B {
		F = W
		G = B
		goto f
	}
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		F = W
		G = B
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if C == 0 {
		g = W
		h = B
		i = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		f = u
		w = C
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = u
		w = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = u
	w = C
	goto g
c:
	if q != 0 {
		n = q
		goto k
	}
	Z = 2355
	goto j
J:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		goto K
	}
	ax = aw
L:
	bJ = m.Env.PyLong_FromLong(m, ax+1)
	a = m.M
	q = bJ
	goto c
M:
	T = 2354
	if 1073741823 < P {
		l = T
		goto a
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = T
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if l2 == S {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = au
	w = bI
	goto g
A:
	bh = m.G5
	if l2 == bh {
		goto O
	}
	ad = 2346
	J = 0
	if l2 == J {
		F = ad
		G = J
		goto f
	}
	bi = m.G1
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+38944)
	a = m.M
	F = ad
	G = J
	goto f
O:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[155])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto P
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	e = bn
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto R
	}
	l = 2353
	goto a
P:
	bo = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	e = bo
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G27
	if bp != bq {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto T
	}
	z = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[172])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == ak {
		goto U
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, N, al)
	a = m.M
	d = bu
V:
	if d != 0 {
		goto W
	}
	Z = 2354
	goto j
v:
	if 1073741823 < L {
		z = y
		goto l
	}
	aj = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		z = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = y
	goto l
S:
	ai = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ai != 0 {
		goto X
	}
	Z = 2353
	goto j
T:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	L = ah
	y = e
	goto v
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	L = br
	y = ai
	goto v
U:
	bv = m.Env.PyObject_GetAttr(m, N, al)
	a = m.M
	d = bv
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G27
	if bw != bx {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 1073741823 {
		goto Z
	}
	A = O
	Q = d
w:
	if 1073741823 < A {
		goto x
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = m.G27
	bz = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
	if aq != by {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&1 == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		n = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = p
	goto k
Y:
	ao = m.Env.PyNumber_Long(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto M
	}
	A = P
	Q = ao
	goto w
Z:
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	A = an
	Q = d
	goto w
aa:
	bF = m.G25
	if aq != bF {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_add(cl, float64(1)))
	a = m.M
	q = bG
	goto c
ab:
	as = R & 2
	at = int32(uint32(R) >> 3)
	if at == 1 {
		goto J
	}
	if at != 2 {
		goto ad
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bb = ch<<30 | ci
	if as != 0 {
		goto ae
	}
	bc = bb
af:
	bA = m.Env.PyLong_FromLongLong(m, bc+1)
	a = m.M
	q = bA
	goto c
ad:
	bB = m.G27
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	q = bE
	goto c
ae:
	bc = 0 - bb
	goto af
ac:
	bH = m.Env.PyNumber_Add(m, j, p)
	a = m.M
	q = bH
	goto c
N:
	g = 2356
	h = S
	i = au
	goto b
K:
	ax = 0 - aw
	goto L
d:
	if s != 0 {
		t = s
		goto r
	}
	g = 2355
	h = n
	i = 0
	goto b
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aA != 0 {
		goto ah
	}
	aD = aC
ai:
	bU = m.Env.PyLong_FromLong(m, aD+1)
	a = m.M
	s = bU
	goto d
E:
	bR = m.G25
	if ay != bR {
		goto aj
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	bS = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	s = bS
	goto d
F:
	aA = U & 2
	aB = int32(uint32(U) >> 3)
	if aB == 1 {
		goto ag
	}
	if aB != 2 {
		goto ak
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bd = cj<<30 | ck
	if aA != 0 {
		goto al
	}
	be = bd
am:
	bM = m.Env.PyLong_FromLongLong(m, be+1)
	a = m.M
	s = bM
	goto d
ak:
	bN = m.G27
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, k, r)
	a = m.M
	s = bQ
	goto d
al:
	be = 0 - bd
	goto am
aj:
	bT = m.Env.PyNumber_Add(m, k, r)
	a = m.M
	s = bT
	goto d
ah:
	aD = 0 - aC
	goto ai
s:
	b3 = m.G41
	b4 = m.Env.PyObject_VectorcallDict(m, b3, aE, int32(-2147483646), int32(0))
	a = m.M
	o = b4
	goto I
G:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if bY&8 == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aF = bZ
	goto H
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		I = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	I = a2
	goto e
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	aO = m.G5
	if x == aO {
		X = aO
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = m.G27
	if b9 == ca {
		X = x
		goto m
	}
	aP = 0
	cb = Fn12167(m, b+12)
	a = m.M
	if aP <= cb {
		goto an
	}
	g = 2355
	h = aP
	i = f
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aT = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cf, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if Y != 0 {
		goto ap
	}
	g = 2356
	h = aT
	i = f
	goto b
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cc
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = Y
	goto p
}
func Fn12578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, d, aR, A, B, S, aS, aT, n, v, aU, aV, aW, w, T int32
	var c, U, x, V, aX, W, X, i, aY, y, aZ, a0, a1, Y, Z, C int32
	var a2, aa, ab, ac, ad, ae, af, b, a3, ag, a4, ah, a5, a6, D, h int32
	var a7, ai, a8, aj, a9, ba, E, bb, ak, bc, al, bd, be, F, am, bf int32
	var G, bg, q, an, ao, bh, bi, bj, ap, j, bk, aq, bl, ar, bm, bn int32
	var H, as, at, bo, au, bp, av, bq, br, I, bs, aw, bt, ax, bu, bv int32
	var J, bw, ay, bx, az, by, bz, K, bA, aA, bB, aB, bC, bD, L, bE int32
	var aC, bF, aD, bG, bH, N, bI, aE, bJ, aF, bK, bL, O, bM, aG, bN int32
	var aH, bO, bP, P, bQ, aI, bR, aJ, bS, bT, Q, r, bU, bV, bW, bX int32
	var aK, s, bY, bZ, b0, b1, k, t, e, f, g, aL, l, o, aM, aN int32
	var z, aO, aP, u int32
	var b2, p int64
	_, _, _ = aW, aY, a1
	R = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	aR = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = b2
	if l3 == R {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 42161
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 107829
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+107209, d)
	a = m.M
b:
	af = m.G1
	Fn12522(m, af+42148, 15, af+2304)
	a = m.M
	u = 0
d:
	m.G0 = d + 80
	return u
c:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z == 0 {
		u = l
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		u = l
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = l
	goto d
a:
	Fn12512(m, g)
	a = m.M
	aL = m.G1
	Fn12522(m, aL+42148, e, aL+2304)
	a = m.M
	l = 0
	o = f
	goto c
i:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[178])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto p
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	D = a5
q:
	h = 0
	if D != 0 {
		goto r
	}
	e = 16
	f = b
	g = h
	goto a
j:
	C = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aa = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, C)
	a = m.M
	if aa != 0 {
		b = aa
		goto i
	}
	ab = 15
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		e = ab
		f = ac
		g = C
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	e = ab
	f = ae
	g = C
	goto a
s:
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
e:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[176])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
	if V < 1 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aX != 60 {
		goto j
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177]))) = X
	i = *(*int32)(unsafe.Add(a, uint32(W+1036132+X<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	aY = m.Env.PyObject_Init(m, i, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto i
f:
	if l2 != 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	c = w
	goto e
g:
	aS = m.G1
	aT = Fn12579(m, l3, l1+l2<<2, d+64, d+76, l2, A, aS+42161)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aT < 0 {
		goto s
	}
	if l2 != 0 {
		c = n
		goto e
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v + 42161
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v + 107829
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+107209, d+32)
	a = m.M
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	goto g
p:
	a6 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	D = a6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[179])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto v
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	E = a9
w:
	if E != 0 {
		goto x
	}
	e = 17
	f = b
	g = h
	goto a
v:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	E = ba
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bb = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[180])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if al == 0 {
		goto y
	}
	bd = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	F = bd
z:
	if F != 0 {
		goto A
	}
	e = 18
	f = b
	g = h
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	F = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[181])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[182])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		j = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
	j = q
k:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[183])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto C
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	H = bm
D:
	if H != 0 {
		goto E
	}
	e = 19
	f = b
	g = j
	goto a
B:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bh = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto F
	}
	e = 19
	f = b
	g = h
	goto a
l:
	ap = Fn12532(m, G)
	a = m.M
	if ap != 0 {
		j = ap
		goto k
	}
	e = 19
	f = b
	g = h
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	bn = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	H = bn
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[184])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto G
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	I = bq
H:
	if I != 0 {
		goto I
	}
	e = 20
	f = b
	g = h
	goto a
G:
	br = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	I = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[185])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto J
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	J = bu
K:
	if J != 0 {
		goto L
	}
	e = 21
	f = b
	g = h
	goto a
J:
	bv = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	J = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[186])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto M
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	K = by
N:
	if K != 0 {
		goto O
	}
	e = 22
	f = b
	g = h
	goto a
M:
	bz = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	K = bz
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[187])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto P
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	L = bC
Q:
	if L != 0 {
		goto R
	}
	e = 23
	f = b
	g = h
	goto a
P:
	bD = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	L = bD
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	bE = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[188])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aD == 0 {
		goto S
	}
	bG = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	N = bG
T:
	if N != 0 {
		goto U
	}
	e = 24
	f = b
	g = h
	goto a
S:
	bH = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	N = bH
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[189])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto V
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	O = bK
W:
	if O != 0 {
		goto X
	}
	e = 25
	f = b
	g = h
	goto a
V:
	bL = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	O = bL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[190])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto Y
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	P = bO
Z:
	if P != 0 {
		goto aa
	}
	e = 26
	f = b
	g = h
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	P = bP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[191])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aJ == 0 {
		goto ab
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	Q = bS
ac:
	if Q != 0 {
		goto ad
	}
	e = 27
	f = b
	g = h
	goto a
ab:
	bT = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	Q = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	r = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	aK = Fn12528(m, r+909720, bU, b, bV, bW, bX)
	a = m.M
	if aK == 0 {
		e = 29
		f = b
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	k = Fn12528(m, s+909736, bY, b, bZ, b0, b1)
	a = m.M
	if k == 0 {
		e = 66
		f = b
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		l = k
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = b
	goto c
}
