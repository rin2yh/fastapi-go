//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p119"
	"math"
	"unsafe"
)

func Fn689(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a0, b, a1, D, E, T, a2, a3, l, F, U, G, V, n, a4 int32
	var W, X, a5, a6, a7, Y, Z, H, aa, y, I, p, J, ab, a8, K int32
	var a9, q, ac, ad, ba, bb, bc, ae, c, af, bd, L, be, r, ag, ah int32
	var bf, bg, bh, ai, e, bi, bj, z, h, aj, ak, al, am, bk, an, N int32
	var bl, ao, i, s, t, ap, aq, ar, d, as, at, au, av, aw, ax, ay int32
	var az, bm, aA, bn, O, bo, u, aB, aC, bp, bq, br, aD, aE, aF, o int32
	var j, aG, aH, aI, aJ, aK, aL, f, aM, A, aN, aO, bs, P, bt, v int32
	var aP, aQ, bu, bv, bw, aR, aS, aT, Q, aU, k, aV, bx, R, by, B int32
	var w, aW, g, C, aX, aY, aZ, x int32
	var bz int64
	_ = a7
	S = 0
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	a1 = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	if l3 == S {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50114
	a4 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if -1 < l2 {
		goto F
	}
	W = n + 7219
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if -1 < l2 {
		goto H
	}
	X = n + 27635
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, n+124861, b)
	a = m.M
b:
	aZ = m.G1
	Fn2249(m, aZ+50082, 24, aZ+4136)
	a = m.M
	x = 0
c:
	m.G0 = b + 48
	return x
m:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a8, K, a9)
	a = m.M
	if q == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	c = q
n:
	af = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(L)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, L, be)
	a = m.M
	if r == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	e = r
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G12
	if bi != bj {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	if an == 0 {
		goto O
	}
	i = an
	s = z
	t = h
	ap = b + 32
	aq = 2
P:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
Q:
	d = m.Env.PyObject_Vectorcall(m, s, ap, aq, i)
	a = m.M
	if t == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto h
	}
	bm = m.G5
	if d == bm {
		goto R
	}
	aA = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bn, O, bo)
	a = m.M
	if u == 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		f = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	f = u
t:
	aM = m.Env.PyObject_IsInstance(m, d, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == -1 {
		goto T
	}
	if 1073741823 < A {
		goto u
	}
	aN = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aM != 0 {
		goto U
	}
R:
	aO = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if v == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		R = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	R = v
v:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	B = by
	w = R
w:
	if 1073741823 < B {
		g = w
		goto d
	}
	aW = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		x = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		x = g
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = g
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	J = p
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
	p = y
	goto e
W:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= aa {
		p = H
		goto e
	}
	y = H
	I = aa
	goto i
X:
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto W
	default:
		goto E
	}
l:
	a2 = m.G1
	a3 = Fn2289(m, l3, l1+l2<<2, b+32, b+28, l2, D, a2+50114)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 < 0 {
		goto X
	}
	if l != 0 {
		J = l
		goto m
	}
	F = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U < 1073741824 {
		y = F
		I = U
		goto i
	}
	p = F
	goto e
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto l
Y:
	G = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V < 1073741824 {
		y = G
		I = V
		goto i
	}
	p = G
	goto e
F:
	W = n + 6745
	goto G
H:
	X = n + 125320
	goto I
a:
	aV = m.G1
	Fn2249(m, aV+50082, k, aV+4136)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bx
	w = 0
	goto w
T:
	Q = 35
	if 1073741823 < A {
		k = Q
		goto a
	}
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		k = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = Q
	goto a
U:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 1073741823 {
		goto aa
	}
	g = d
	goto d
x:
	g = 0
	goto d
h:
	aL = m.G1
	Fn2249(m, aL+50082, 34, aL+4136)
	a = m.M
	goto x
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto ab
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ad, bb)
	a = m.M
	if bc == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ae = Fn2251(m, K)
	a = m.M
	if ae == 0 {
		goto h
	}
	c = ae
	goto n
f:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if j == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aK = m.G1
	Fn2249(m, aK+50082, 34, aK+4136)
	a = m.M
	goto x
K:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto z
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ah, bg)
	a = m.M
	if bh != 0 {
		goto ac
	}
	o = c
	j = 0
	goto f
z:
	ai = Fn2251(m, L)
	a = m.M
	if ai != 0 {
		e = ai
		goto o
	}
	o = c
	j = 0
	goto f
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	o = z
	j = e
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if ao == N {
		o = c
		j = e
		goto f
	}
	i = ao
	s = c
	t = N
	ap = b + 36
	aq = -2147483647
	goto P
S:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto B
	}
	bp = m.G22
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aC, bq)
	a = m.M
	if br != 0 {
		goto ad
	}
	k = 35
	goto a
B:
	aD = Fn2251(m, O)
	a = m.M
	if aD != 0 {
		f = aD
		goto t
	}
	k = 35
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
V:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto C
	}
	bu = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aQ, bv)
	a = m.M
	if bw != 0 {
		goto ae
	}
	k = 36
	goto a
C:
	aR = Fn2251(m, P)
	a = m.M
	if aR != 0 {
		R = aR
		goto v
	}
	k = 36
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aa:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	B = aT
	w = d
	goto w
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, c, bd, q, k, N, be, bf, bg, O, bh, bi, P, Q, x, bj int32
	var R, b, z, S, T, i, bk, bl, U, bm, A, V, B, W, C, X int32
	var D, Y, Z, bn, bo, bp, aa, ab, ac, ad, ae, af, ag, y, ah, ai int32
	var aj, bq, E, br, r, ak, al, bs, bt, bu, am, g, bv, an, bw, ao int32
	var bx, by, d, ap, aq, s, bz, bA, bB, e, ar, bC, as, at, bD, bE int32
	var bF, bG, bH, t, au, F, av, aw, ax, bI, bJ, G, H, ay, az, aA int32
	var aB, aC, u, l, aD, f, aE, aF, aG, aH, aI, aJ, bK, bL, bM, bN int32
	var aK, aL, aM, aN, aO, bO, aP, bP, aQ, bQ, aR, bR, bS, I, J, aS int32
	var v, aT, aU, aV, aW, aX, n, o, w, p, h, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, K, a7, a8, a9, L, bT, ba, j, bb int32
	_, _ = bg, bF
	bc = m.G0
	c = bc - 32
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bd != 0 {
		bb = 0
		goto x
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		goto y
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 117444
	be = m.G41
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, N+9038, c)
	a = m.M
a:
	L = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bT == L {
		j = L
		goto b
	}
	ba = m.G1
	Fn2832(m)
	a = m.M
	Fn2724(m, ba+35888, 100, ba+1481)
	a = m.M
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2735(m, l0)
	a = m.M
	bb = j
x:
	m.G0 = c + 32
	return bb
y:
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = m.G14
	if O == bh {
		goto z
	}
	bi = m.G13
	if O != bi {
		goto A
	}
z:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		Q = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	Q = 0
B:
	b = k
	z = Q
	S = 0
C:
	T = c + 28
	i = S
D:
	if z != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != bl {
		goto F
	}
	if U <= i {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(bm+i<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V < 1073741824 {
		C = A
		X = V
		goto l
	}
	D = A
m:
	af = D
	ag = i + 1
G:
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	if y == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aj = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, E, br)
	a = m.M
	if r == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		g = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	g = r
n:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[9])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ao == 0 {
		goto I
	}
	bx = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	d = bx
J:
	if d != 0 {
		goto K
	}
	aU = g
	aV = 0
	aW = b
L:
	aX = 0
	n = aU
	o = aV
	w = aW
	p = aX
	h = aX
o:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if o == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if p == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if h == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto a
	}
	K = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		a8 = K
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7
M:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
c:
	aT = 0
	aU = aT
	aV = aT
	aW = v
	goto L
A:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	if R == 0 {
		v = x
		goto c
	}
	b = x
	z = R
	S = -1
	goto C
i:
	aS = 0
	n = aS
	o = I
	w = b
	p = J
	h = aS
	goto o
N:
	bO = m.G18
	aP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aP {
		goto O
	}
	bP = m.G18
	*(*int32)(unsafe.Add(a, uint32(bP))) = aP + 1
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = m.G18
	if 1073741823 < aQ {
		j = bQ
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	bR = m.G18
	if aR != 0 {
		j = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bS = m.G18
	j = bS
	goto b
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	ac = m.G17
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		goto b
	}
	ae = m.G17
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	goto b
E:
	Y = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		af = Y
		ag = i
		goto G
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto d
	}
	bn = m.G25
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = Fn2746(m, Z, bo)
	a = m.M
	if bp == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	D = C
	goto m
F:
	if U <= i {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		D = B
		goto m
	}
	C = B
	X = W
	goto l
H:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto P
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, al, bt)
	a = m.M
	if bu == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	am = Fn2727(m, E)
	a = m.M
	if am == 0 {
		v = b
		goto c
	}
	g = am
	goto n
I:
	by = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	d = by
	goto J
K:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	e = Fn2715(m, bB, T, -2147483647)
	a = m.M
	if e == s {
		I = s
		J = d
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if as == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + 64819
		bD = m.G11
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, at+62705, c+16)
		a = m.M
		n = 0
		o = s
		w = b
		p = d
		h = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bH, c+24, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		aw = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av
R:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if t == 0 {
		I = s
		J = d
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G12
	if bI == bJ {
		goto S
	}
	aC = -2147483647
	u = d
	l = 0
	aD = T
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	f = Fn2715(m, u, aD, aC)
	a = m.M
	if l == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if f == 0 {
		v = b
		goto c
	}
	bK = m.G18
	if f == bK {
		goto u
	}
	bL = m.G17
	if f == bL {
		goto u
	}
	bM = m.G5
	if f != bM {
		goto U
	}
u:
	bN = m.G18
	aM = base.B2i32(f == bN)
V:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aM == 0 {
		i = ag
		goto D
	}
	goto N
S:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aC = 2
	u = G
	l = H
	aD = c + 24
	goto T
U:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aL < aK {
		I = f
		J = aK
		goto i
	}
	aM = aL
	goto V
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, O, aA, p, P, v, Q, w, R, x, aB, aC, y, S, z int32
	var T, q, aD, aE, aF, A, aG, aH, U, B, C, V, aI, W, X, D int32
	var f, g, aJ, aK, aL, aM, Y, c, d, i, aN, Z, aO, aP, aQ, E int32
	var aR, aS, aa, aT, aU, ab, aV, r, F, ac, ad, ae, af, j, aW, ag int32
	var G, H, I, aX, aY, J, ah, aZ, K, a0, a1, ai, a2, a3, a4, a5 int32
	var a6, a7, a8, aj, a9, ba, ak, bb, L, bc, bd, be, bf, bg, al, bh int32
	var bi, bj, bk, bl, bm, am, bn, bo, bp, bq, br, bs, an, ao, N, bt int32
	var bu, h, ap, e, aq, ar, as, at, k, s, bv, bw, bx, t, au, av int32
	var u, aw, ax, ay, l int32
	var by int64
	var bz, bA, n, o float64
	_, _ = aF, bx
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto n
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 45003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+124861, b)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ay = m.G1
	Fn3199(m, ay+44994, 35, ay+2677)
	a = m.M
	l = 0
g:
	m.G0 = b + 80
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, s+124861, b+32)
	a = m.M
	goto e
t:
	k = f + 2
	goto d
u:
	k = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G10
	if i != aN {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G10
	if Z != aO {
		goto w
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aP = m.G18
	if base.F64_ne(bA, bz) != 0 {
		goto b
	}
	e = aP
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		l = e
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		l = e
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		l = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	V = U
y:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		k = B
		goto d
	}
	W = B + 1
	X = V + -1
	if X != 0 {
		B = W
		C = C + 4
		V = X
		goto y
	}
	D = W
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = D
	g = b + 72 + D<<2
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto A
	}
	k = f + 1
	goto d
q:
	A = 0
	aG = m.G1
	aH = Fn3314(m, l3, P, b+56, A, b+72, l2, p, aG+45003, A)
	a = m.M
	if aH < A {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aB = m.G1
	aC = Fn3314(m, l3, P, b+56, x, b+72, l2, p, aB+45003, x)
	a = m.M
	if aC < x {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto n
A:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto u
	}
	Y = f + 4
	if Y != 2 {
		f = Y
		g = g + 16
		goto z
	}
	goto h
j:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	e = h
	goto a
k:
	bu = m.G17
	h = bu
	goto j
l:
	bt = m.G18
	if N == 0 {
		h = bt
		goto j
	}
	goto k
c:
	an = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if an != 0 {
		e = an
		goto a
	}
	ao = m.G1
	Fn3199(m, ao+44994, 37, ao+2677)
	a = m.M
	e = 0
	goto a
F:
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = br - bs
	goto l
G:
	bl = m.G32
	if i != bl {
		goto c
	}
	bm = m.G18
	if d == c {
		e = bm
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G32
	if am != bn {
		goto H
	}
	bo = Fn3329(m, d, c)
	a = m.M
	e = bo
	goto a
I:
	bj = m.G32
	if ak != bj {
		goto c
	}
	bk = Fn3328(m, d, c)
	a = m.M
	e = bk
	goto a
b:
	bi = m.G17
	e = bi
	goto a
v:
	aT = m.G26
	if i != aT {
		goto J
	}
	aU = m.G18
	if d == c {
		e = aU
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G26
	if ab != aV {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != F {
		goto L
	}
	j = int32(uint32(r) >> 3)
M:
	aW = m.G18
	if j == 0 {
		h = aW
		goto j
	}
	if j == 1 {
		goto F
	}
	ag = j<<2 + 8
	G = j
	H = d + ag
	I = c + ag
N:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aX - aY
	if uint32(G) < 2 {
		N = J
		goto l
	}
	ah = -4
	if J == 0 {
		G = G + -1
		H = H + ah
		I = I + ah
		goto N
	}
	N = J
	goto l
w:
	aQ = m.G26
	if Z != aQ {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(E) {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G18
	if base.F64_ne(n, base.F64_convert_i32_s(aR*(1-E&3))) != 0 {
		goto b
	}
	e = aS
	goto a
O:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(n)<<1) {
		goto b
	}
	aa = E & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto P
	}
	if 1 < uint32(aa) {
		goto b
	}
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
P:
	if aa == 0 {
		goto b
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
J:
	a2 = m.G27
	if i != a2 {
		goto Q
	}
	a3 = m.G18
	if d == c {
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G27
	if a4 != a5 {
		goto c
	}
	a6 = m.G17
	a7 = m.G18
	a8 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if a8 != 0 {
		goto R
	}
	aj = a6
S:
	e = aj
	goto a
K:
	aZ = m.G10
	if ab != aZ {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(K) {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = m.G18
	if base.F64_ne(o, base.F64_convert_i32_s(a0*(1-K&3))) != 0 {
		goto b
	}
	e = a1
	goto a
L:
	ac = 3
	ad = r & ac
	if ad != F&ac {
		goto k
	}
	ae = 3
	af = int32(uint32(r) >> (uint(ae) % 32))
	if base.B2i32(af-int32(uint32(F)>>(uint(ae)%32)) != 0)&base.B2i32(ad != 1) != 0 {
		goto k
	}
	j = af
	goto M
T:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		goto b
	}
	ai = K & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(ai) {
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
U:
	if ai == 0 {
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	a9 = m.G31
	if i != a9 {
		goto G
	}
	ba = m.G18
	if d == c {
		e = ba
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G31
	if ak != bb {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != bc {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bd != be {
		goto b
	}
	bf = m.G18
	if L == 1 {
		e = bf
		goto a
	}
	bg = m.G18
	al = 16
	bh = m.Env.Memcmp(m, d+al, c+al, L)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	goto b
R:
	aj = a7
	goto S
H:
	bp = m.G31
	if am != bp {
		goto c
	}
	bq = Fn3330(m, d, c)
	a = m.M
	e = bq
	goto a
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a0, g, G, H, e, I, a1, c, J, h, K, L, x, N, a2 int32
	var O, P, o, a3, y, a4, a5, a6, Q, a7, R, S, T, U, V, W int32
	var X, b, Y, Z, a8, k, a9, ba, bb, bc, aa, ab, d, B, ac, bd int32
	var ad, be, ae, bf, af, bg, bh, ag, ah, ai, p, bi, bj, bk, bl, q int32
	var bm, aj, bn, ak, bo, bp, al, C, am, bq, an, br, f, ao, ap, bs int32
	var aq, bt, ar, bu, bv, as, z, D, at, au, av, aw, r, bw, bx, by int32
	var bz, s, bA, ax, bB, ay, bC, bD, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, t, u, aI, aJ, A, aK, aL, aM, aN, v, aO, i, j, aP int32
	var aQ, l, n, aR, aS, aT, aU, aV, aW, aX, aY, w int32
	var aZ int64
	_, _ = a3, a6
	F = 0
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	G = 2
	if G < l2 {
		goto x
	}
	H = G
y:
	e = m.Env.PyTuple_FromArray(m, l1+8, H+-2)
	a = m.M
	if e == 0 {
		w = F
		goto c
	}
	if l3 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto f
	}
	a1 = m.G1
	Fn3395(m, a1+94045, l3)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q < 1073741824 {
		goto z
	}
h:
	X = m.G1
	Fn3199(m, X+90600, 287, X+2677)
	a = m.M
	w = F
c:
	m.G0 = g + 32
	return w
x:
	H = l2
	goto y
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		w = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = n
	goto c
l:
	l = aQ
	n = 0
	goto d
a:
	aP = m.G1
	Fn3199(m, aP+90600, i, aP+2677)
	a = m.M
	aQ = j
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		k = e
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a8
B:
	a9 = m.G18
	if k == a9 {
		goto n
	}
	ba = m.G17
	if k == ba {
		goto n
	}
	bb = m.G5
	if k != bb {
		goto C
	}
n:
	bc = m.G18
	ab = base.B2i32(k == bc)
D:
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto E
	}
	if d != 0 {
		goto F
	}
	i = 289
	j = b
	goto a
z:
	W = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	R = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if R != 0 {
		b = R
		goto m
	}
	S = 287
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		i = S
		j = T
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	i = S
	j = V
	goto a
f:
	if l2 < 2 {
		goto G
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
I:
	L = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	if N < 1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a2 != 16 {
		goto o
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15]))) = P
	o = *(*int32)(unsafe.Add(a, uint32(O+975540+P<<2)+1568))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	a3 = m.Env.PyObject_Init(m, o, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	b = o
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 94045
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + 7219
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+124861, g)
	a = m.M
	goto g
C:
	aa = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	i = 288
	j = b
	goto a
b:
	aO = m.G1
	Fn3199(m, aO+90600, v, aO+2677)
	a = m.M
	aQ = b
	goto l
p:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	v = aN
	goto b
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		v = A
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		v = A
		goto b
	}
	aM = d
	aN = A
	goto p
e:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		l = b
		n = u
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		l = b
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = u
	goto d
r:
	aH = m.G1
	Fn3199(m, aH+90600, aG, aH+2677)
	a = m.M
	t = aF
	u = 0
	goto e
J:
	if 1073741823 < z {
		v = 294
		goto b
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	aE = 294
	if aD != 0 {
		v = aE
		goto b
	}
	aM = f
	aN = aE
	goto p
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		t = E
		u = aA
		goto e
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	t = E
	u = aC
	goto e
E:
	if d != 0 {
		goto K
	}
	i = 294
	j = b
	goto a
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		ad = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bd
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	be = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if af == 0 {
		goto M
	}
	bg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, d)
	a = m.M
	ag = bg
N:
	if 0 <= ag {
		goto O
	}
	A = 289
	goto q
M:
	bh = m.Env.PyObject_SetAttr(m, c, ae, d)
	a = m.M
	ag = bh
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	q = Fn3191(m, p+818268, bi, b, bj, bk, bl)
	a = m.M
	if q == 0 {
		i = 290
		j = b
		goto a
	}
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[21])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ak == 0 {
		goto P
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, q)
	a = m.M
	al = bo
Q:
	if 0 <= al {
		E = q
		goto s
	}
	aF = q
	aG = 292
	goto r
P:
	bp = m.Env.PyObject_SetAttr(m, c, aj, q)
	a = m.M
	al = bp
	goto Q
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		an = C
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = bq
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = m.Env.PyNumber_Add(m, d, br)
	a = m.M
	if f == 0 {
		A = 294
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ar == 0 {
		goto S
	}
	bu = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, f)
	a = m.M
	as = bu
T:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto J
	}
	if 1073741823 < z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	s = Fn3191(m, r+818284, bw, b, bx, by, bz)
	a = m.M
	if s != 0 {
		goto V
	}
	i = 295
	j = b
	goto a
S:
	bv = m.Env.PyObject_SetAttr(m, c, aq, f)
	a = m.M
	as = bv
	goto T
V:
	bA = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[21])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ay == 0 {
		goto W
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = bC
X:
	if 0 <= az {
		E = s
		goto s
	}
	aF = s
	aG = 297
	goto r
W:
	bD = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bD
	goto X
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aV, b, d, aW, aX, x, aY, aZ, a0, R, g, S, a1, a2, a3 int32
	var a4, T, a5, a6, a7, U, a8, a9, V, ba, W, X, Y, Z, h, aa int32
	var ab, bb, bc, y, z, ac, ad, bd, o, p, k, A, B, ae, af, be int32
	var bf, bg, ag, ah, ai, c, C, D, bh, bi, bj, bk, bl, E, aj, bm int32
	var ak, F, al, bn, am, an, bo, G, bp, H, ao, bq, I, br, bs, J int32
	var ap, K, aq, ar, bt, q, as, at, au, av, aw, f, bu, bv, ax, L int32
	var ay, N, az, aA, aB, bw, r, bx, aC, aD, s, by, aE, aF, aG, bz int32
	var bA, l, bB, bC, bD, O, i, bE, bF, n, bG, bH, bI, P, j, bJ int32
	var bK, aH, bL, bM, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bN, t int32
	var aS, aT, e, bO, bP, u, bQ, aU, v, Q int32
	_, _ = a3, a7
	w = 0
	aV = m.G0
	b = aV - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto u
	case 1:
		goto v
	default:
		Q = w
	}
j:
	m.G0 = b + 48
	return Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3213(m, l0)
	a = m.M
	Q = v
	goto j
a:
	Fn3174(m, e)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3174(m, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3174(m, bP)
	a = m.M
	u = 0
	Fn3174(m, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bQ == u {
		v = u
		goto b
	}
	aU = m.G1
	Fn3400(m)
	a = m.M
	Fn3199(m, aU+35888, 332, aU+2677)
	a = m.M
	v = u
	goto b
k:
	if D == 0 {
		goto w
	}
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	if C == bh {
		goto x
	}
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+48711)
	a = m.M
	q = -1
e:
	switch q + 1 {
	case 0:
		e = c
		goto a
	case 1:
		goto f
	default:
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx
	if r == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	if s == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = m.Env.PyObject_Str(m, bA)
	a = m.M
	if l != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = c
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = ag
	C = ah
	D = ai
	goto k
n:
	ag = h
	ah = 0
	ai = Z
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	if l2 == af {
		e = ae
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ae
	C = bg
	D = bf
	goto k
u:
	aX = m.G5
	if l2 == aX {
		goto z
	}
	x = 0
	if l2 == x {
		e = x
		goto a
	}
	aY = m.G1
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+36591)
	a = m.M
	e = x
	goto a
z:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = S + 117444
		a1 = m.G41
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, S+9038, b)
		a = m.M
		e = R
		goto a
	}
	a4 = m.G5
	if g == a4 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 20102
		a5 = m.G4
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a7 = m.Env.PyErr_Format(m, a6, T+125025, b+16)
		a = m.M
		e = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G16
	a9 = m.G1
	if U == a8 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	ba = m.G35
	if U != ba {
		goto B
	}
A:
	W = m.Env.PyDict_Size(m, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X <= 1073741823 {
		goto C
	}
	k = g
	A = W
	B = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		ag = k
		ah = A
		ai = B
		goto m
	}
	e = 0
	goto a
B:
	if V == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, V, b+20, int32(-2147483647), Z)
	a = m.M
	if h != 0 {
		goto E
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	e = aa
	goto a
C:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X + Y
	k = g
	A = W
	B = Y
	goto o
c:
	k = o
	A = p
	B = 0
	goto o
D:
	bd = m.Env.PyObject_GetIter(m, g)
	a = m.M
	o = bd
	p = 0
	goto c
E:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = m.G13
	if ab == bb {
		goto n
	}
	bc = m.G14
	if ab == bc {
		goto n
	}
	y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	z = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		o = y
		p = z
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		o = y
		p = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
	p = z
	goto c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&4 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
H:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
I:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	goto l
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		v = au
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	v = aw
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G13
	if an != bo {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp <= G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(c+G<<2+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao < 1073741824 {
		K = H
		aq = ao
		goto r
	}
	f = H
	goto d
x:
	bl = m.Env.PyDict_Next(m, c, b+40, b+20, b+44)
	a = m.M
	if bl == 0 {
		q = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		ak = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bm
K:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		am = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = bn
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	q = 1
	goto e
M:
	ar = m.Env.PyIter_Next(m, c)
	a = m.M
	if ar != 0 {
		f = ar
		goto d
	}
	bt = Fn3418(m)
	a = m.M
	q = bt
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	f = K
	goto d
J:
	bq = m.G14
	if an != bq {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bs+I<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= ap {
		f = J
		goto d
	}
	K = J
	aq = ap
	goto r
F:
	bw = Fn3420(m, f, b+36, b+32)
	a = m.M
	if bw != 0 {
		e = c
		goto a
	}
	goto l
G:
	if ax < 0 {
		e = c
		goto a
	}
	Fn3419(m, f)
	a = m.M
	e = c
	goto a
y:
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = m.G27
	if bC != bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	i = l
O:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if n != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e = c
	goto a
N:
	O = Fn3404(m, l, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O == 0 {
		e = c
		goto a
	}
	i = O
	goto O
P:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[23])))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = m.G27
	if bH != bI {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	j = n
R:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn3405(m, b+20, 3, bL+bM+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bN
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = aN
	goto j
Q:
	P = Fn3404(m, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if P == 0 {
		e = c
		goto a
	}
	j = P
	goto R
}
func Fn3782(m *base.Module) int32 {
	a := m.M
	var T, b, w, c, s, U, V, W, X, Y, x, o, Z, aa, ab, ac int32
	var ad, ae, y, p, af, ag, ah, ai, aj, ak, z, q, al, am, an, ao int32
	var ap, aq, A, f, ar, as, at, au, av, aw, ax, ay, az, B, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, C, r, aJ, aK, aL, aM, aN, aO int32
	var D, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, k int32
	var a1, a2, a3, a4, a5, a6, a7, a8, F, h, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, G, i, bi, bj, bk, bl, bm, bn, bo, bp, bq, H, d int32
	var br, bs, bt, bu, bv, bw, bx, by, I, bz, bA, bB, bC, J, l, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, K, n, bL, bM, bN, bO, bP, bQ, bR int32
	var L, j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, O, P, u, Q int32
	var v, R, S, t int32
	T = m.G0
	b = T - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	x = Fn3795(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	y = Fn3795(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	z = Fn3795(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	A = Fn3795(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	B = Fn3795(m, b+44, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	C = Fn3795(m, b+40, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	D = Fn3795(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	E = Fn3795(m, b+32, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	F = Fn3795(m, b+28, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	G = Fn3795(m, b+24, b+64, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	H = Fn3795(m, b+20, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	J = Fn3795(m, b+16, b+64, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	K = Fn3795(m, b+12, b+64, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	L = Fn3795(m, b+8, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))) = L
	if L == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	N = Fn3795(m, b+4, b+64, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = 0
	if P == u {
		S = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = w
		goto b
	}
	v = -1
	R = Q + v
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = v
		goto b
	}
	S = v
	goto c
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, B, C, O, D, aW, aX, f, v, aY, aZ, a0, w int32
	var P, j, Q, a1, E, a2, q, R, x, a3, a4, a5, S, T, U, a6 int32
	var a7, a8, V, c, W, a9, F, ba, r, X, Y, bb, bc, bd, Z, d int32
	var be, bf, G, H, aa, ab, ac, ad, s, ae, k, af, ag, g, ah, ai int32
	var aj, ak, I, bg, al, bh, am, bi, bj, e, bk, an, bl, ao, bm, bn int32
	var l, ap, aq, bo, bp, J, K, ar, as, at, au, n, t, av, aw, ax int32
	var h, ay, az, aA, aB, aC, aD, aE, aF, L, y, z, aG, aH, aI, o int32
	var p, aJ, aK, aL, aM, aN, aO, aP, aQ, i, A, aR, aS, aT, u int32
	var bq int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == N {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 39341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+124861, b)
	a = m.M
b:
	aT = m.G1
	Fn3936(m, aT+39313, 113, aT+2454)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = i
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		u = i
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = i
	goto c
a:
	aQ = m.G1
	Fn3936(m, aQ+39313, 116, aQ+2454)
	a = m.M
	i = 0
	goto d
e:
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, F, ba)
	a = m.M
	if r == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		d = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	d = r
l:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G12
	if be == bf {
		goto A
	}
	s = d
	ae = b + 68
	k = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ag = 0
	g = Fn3935(m, s, ae, af, ag)
	a = m.M
	if k == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	I = 0
	if g == I {
		aI = I
		goto n
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[122])))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto C
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, j, al)
	a = m.M
	e = bi
D:
	if e == 0 {
		o = I
		p = g
		goto o
	}
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[123])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ao == 0 {
		goto E
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	l = bm
F:
	if l != 0 {
		goto G
	}
	o = e
	p = g
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if p == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if o == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto a
	}
	aP = o
H:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto a
I:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, U, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn3943(m, E)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto e
K:
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if q == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		c = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	c = q
	goto e
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	j = w
	goto h
k:
	D = 0
	aW = m.G1
	aX = Fn4020(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aW+39341, D)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < D {
		goto K
	}
	if l2 != 0 {
		j = f
		goto h
	}
	if f != 0 {
		j = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 39341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+124861, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
n:
	o = aI
	p = 0
	goto o
q:
	aI = 0
	goto n
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Y, bc)
	a = m.M
	if bd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn3943(m, F)
	a = m.M
	if Z == 0 {
		goto q
	}
	d = Z
	goto l
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = G
	ae = b + 64
	k = H
	af = 2
	goto B
C:
	bj = m.Env.PyObject_GetAttr(m, j, al)
	a = m.M
	e = bj
	goto D
E:
	bn = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	l = bn
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G12
	if bo == bp {
		goto Q
	}
	n = 0
	t = c
	av = b + 68
	aw = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	h = Fn3935(m, t, av, aw, ax)
	a = m.M
	if n == ax {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if h == 0 {
		goto a
	}
	L = 0
	y = Fn4052(m, h, L, L)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == L {
		goto S
	}
	if 1073741823 < z {
		i = y
		goto d
	}
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		i = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	goto d
Q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
T:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	n = K
	t = J
	av = b + 64
	aw = 3
	goto R
S:
	if 1073741823 < z {
		goto a
	}
	aH = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	aP = h
	goto H
}
func Fn4361(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, F, G, O, aR, aS, k, A, aT, aU, aV, B, P int32
	var r, Q, C, R, aW, S, T, s, aX, D, aY, aZ, a0, U, V, a1 int32
	var W, X, Y, Z, aa, ab, c, ac, ad, a2, H, a3, t, ae, af, a4 int32
	var a5, a6, ag, h, a7, a8, I, J, ah, ai, aj, ak, u, n, al, am int32
	var a9, e, an, ao, ap, aq, o, d, ar, ba, bb, bc, as, bd, be, bf int32
	var at, bg, bh, bi, v, bj, bk, bl, bm, p, w, bn, bo, K, L, au int32
	var av, aw, ax, ay, x, q, az, i, aA, aB, aC, aD, aE, aF, y, aG int32
	var aH, aI, aJ, f, g, aK, j, l, aL, aM, E, aN, aO, z int32
	var bp int64
	_, _, _ = aV, aX, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == N {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 43425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, D+124861, b)
	a = m.M
b:
	ab = m.G1
	Fn4666(m, ab+43394, 77, ab+3647)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		z = j
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		z = j
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = j
	goto e
a:
	aK = m.G1
	Fn4666(m, aK+43394, f, aK+3647)
	a = m.M
	j = 0
	l = g
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
y:
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[127])))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a2, H, a3)
	a = m.M
	if t == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	h = t
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = m.G12
	if a7 == a8 {
		goto A
	}
	u = h
	n = 0
	al = b + 60
	am = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	e = Fn4659(m, u, al, am)
	a = m.M
	if n == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	o = 80
	if e == 0 {
		f = o
		g = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ar = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[129])))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[130])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto d
	}
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[131])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[132])))
	bf = m.Env.PyDict_SetItem(m, d, bd, be)
	a = m.M
	if bf < 0 {
		goto d
	}
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	bh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[134])))
	bi = m.Env.PyDict_SetItem(m, d, bg, bh)
	a = m.M
	if bi < 0 {
		goto d
	}
	v = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	p = Fn4664(m, v+836352, bj, c, bk, bl, bm)
	a = m.M
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G12
	if bn == bo {
		goto C
	}
	ay = b + 60
	x = e
	q = 0
	az = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	i = Fn4659(m, x, ay, az)
	a = m.M
	if q == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if i == 0 {
		f = o
		g = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= y {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	if y == 1073741823 {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		j = i
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	l = c
	goto c
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	W = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if W != 0 {
		c = W
		goto m
	}
	X = 77
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = X
		g = Y
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = X
	g = aa
	goto a
E:
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
i:
	Q = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	if R < 1 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aW != 12 {
		goto r
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126]))) = T
	s = *(*int32)(unsafe.Add(a, uint32(S+990852+T<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	aX = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto m
j:
	if l2 != 1 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	r = B
	goto i
k:
	aR = m.G1
	aS = Fn4717(m, l3, l1+l2<<2, b+56, b+52, l2, F, aR+43425)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		r = k
		goto i
	}
	if k != 0 {
		r = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 43425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 125320
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, A+124861, b+32)
	a = m.M
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
z:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, af, a5)
	a = m.M
	if a6 != 0 {
		goto H
	}
	f = 80
	g = c
	goto a
s:
	ag = Fn4668(m, H)
	a = m.M
	if ag != 0 {
		h = ag
		goto n
	}
	f = 80
	g = c
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
I:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
J:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	u = I
	n = J
	al = b + 56
	am = 2
	goto B
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if d == 0 {
		f = o
		g = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		f = o
		g = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		f = o
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = o
	g = c
	goto a
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
K:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
L:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ay = b + 56
	x = K
	q = L
	az = 2
	goto D
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, J, aO, s, K, z, L, A, N, aP, aQ, B, O, C, P int32
	var t, aR, aS, aT, aU, aV, Q, D, E, R, aW, S, T, F, f, g int32
	var aX, aY, aZ, a0, U, V, a1, e, a2, G, a3, i, W, X, a4, a5 int32
	var a6, Y, c, Z, j, aa, a7, a8, k, ab, ac, ad, ae, l, af, ag int32
	var ah, ai, aj, a9, ba, H, I, ak, al, am, an, n, h, ao, ap, bb int32
	var bc, o, aq, ar, as, at, au, av, aw, bd, be, bf, ax, ay, az, aA int32
	var aB, p, aC, aD, d, u, aE, aF, v, aG, aH, q, w, bg, bh, bi int32
	var x, aI, aJ, y, aK, aL, aM, r int32
	var bj int64
	_, _ = aT, bi
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74523
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aM = m.G1
	Fn5199(m, aM+74483, 28, aM+3164)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+124861, b+32)
	a = m.M
	goto b
z:
	q = f + 2
	goto a
A:
	q = f + 3
	goto a
e:
	V = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a2, G, a3)
	a = m.M
	if i == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aa = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k != 0 {
		goto E
	}
	l = 0
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aj = m.G1
	Fn5199(m, aj+74483, 29, aj+3164)
	a = m.M
	d = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		r = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
G:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW == 0 {
		q = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = F
	g = b + 56 + F<<2
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		q = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto I
	}
	q = f + 1
	goto a
w:
	aU = m.G1
	aV = Fn5240(m, l3, K, b+64, b+56, l2, s, aU+74523)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aP = m.G1
	aQ = Fn5240(m, l3, K, b+64, b+56, l2, s, aP+74523)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto H
	}
	goto e
j:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto f
N:
	aB = m.G1
	Fn5199(m, aB+74483, 30, aB+3164)
	a = m.M
	p = aw
	goto j
k:
	aA = m.G1
	Fn5199(m, aA+74483, 29, aA+3164)
	a = m.M
	d = 0
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto O
	}
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Y = Fn5201(m, G)
	a = m.M
	if Y == 0 {
		goto k
	}
	c = Y
	goto o
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G12
	if a9 == ba {
		goto P
	}
	n = c
	h = 0
	ao = b + 68
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	o = Fn5202(m, n, ao, ap)
	a = m.M
	if h == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		goto k
	}
	aw = 0
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[145])))
	bf = m.Env.PyObject_SetItem(m, o, be, a1)
	a = m.M
	if bf < aw {
		goto N
	}
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		p = ax
		goto j
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	p = az
	goto j
P:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	n = H
	h = I
	ao = b + 64
	ap = 3
	goto Q
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, Q, aX, t, R, C, S, D, T, aY, aZ, E, U, F, V int32
	var u, a0, a1, a2, a3, a4, W, G, H, X, a5, Y, Z, I, h, i int32
	var a6, a7, a8, a9, aa, ba, ab, o, j, bb, ac, bc, bd, c, ad, be int32
	var J, bf, p, ae, af, bg, bh, bi, ag, d, bj, ah, bk, ai, bl, bm int32
	var g, aj, ak, al, am, an, ao, ap, aq, bn, ar, bo, as, bp, bq, e int32
	var br, at, bs, au, bt, bu, f, av, aw, bv, ax, bw, ay, bx, by, az int32
	var aA, aB, aC, aD, aE, aF, K, L, N, v, O, q, P, aG, aH, aI int32
	var aJ, w, x, aK, aL, k, aM, bz, l, n, aN, aO, y, aP, aQ, r int32
	var z, bA, bB, bC, A, aR, aS, B, aT, aU, aV, s int32
	var bD int64
	_, _ = a2, bC
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bD = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 49456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+124861, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aV = m.G1
	Fn5316(m, aV+49403, 25, aV+3034)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+124861, b+32)
	a = m.M
	goto c
z:
	r = h + 2
	goto a
A:
	r = h + 3
	goto a
f:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[148])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto B
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	c = bc
C:
	if c != 0 {
		goto D
	}
	k = 26
b:
	aM = m.G1
	Fn5316(m, aM+49403, k, aM+3034)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bz
	n = 0
n:
	if l == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = n
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		s = n
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = n
	goto e
o:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 72 + l2<<2
	X = W
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		r = G
		goto a
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto F
	}
	I = Y
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 72 + I<<2
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == 0 {
		r = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a7 != 0 {
		goto H
	}
	r = h + 1
	goto a
w:
	a3 = m.G1
	a4 = Fn5357(m, l3, R, b+56, b+72, l2, t, a3+49456)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aY = m.G1
	aZ = Fn5357(m, l3, R, b+56, b+72, l2, t, aY+49456)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a9 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto G
	}
	goto f
B:
	bd = m.Env.PyObject_GetAttr(m, j, ab)
	a = m.M
	c = bd
	goto C
D:
	ad = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if p == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
p:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[151])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto N
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	g = bl
O:
	aj = 26
	if g == 0 {
		K = c
		L = d
		N = aj
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto P
	}
	v = c
	O = g
	q = 0
	P = aj
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if O == 0 {
		k = P
		goto b
	}
	w = O
	x = P
R:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		k = x
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		k = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto b
j:
	v = K
	O = 0
	q = L
	P = N
	goto Q
s:
	K = c
	L = 0
	N = 26
	goto j
M:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bg = m.G22
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, af, bh)
	a = m.M
	if bi == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn5318(m, J)
	a = m.M
	if ag == 0 {
		goto s
	}
	d = ag
	goto p
N:
	bm = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	g = bm
	goto O
P:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if am == 0 {
		goto g
	}
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto T
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	e = bp
U:
	if e != 0 {
		goto V
	}
	k = 27
	goto b
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		l = o
		n = aD
		goto n
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	l = o
	n = aF
	goto n
T:
	bq = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	e = bq
	goto U
V:
	br = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if au == 0 {
		goto W
	}
	bt = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	f = bt
X:
	if f != 0 {
		goto Y
	}
	w = e
	x = 27
	goto R
W:
	bu = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	f = bu
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bv = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[148])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ay == 0 {
		goto Z
	}
	bx = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, o, ax, f)
	a = m.M
	az = bx
aa:
	aA = 0
	if aA <= az {
		goto ab
	}
	K = f
	L = aA
	N = 27
	goto j
Z:
	by = m.Env.PyObject_SetAttr(m, o, ax, f)
	a = m.M
	az = by
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
}
func Fn5518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, a3, g, U, a4, a5, n, a6, a7, c, q, V, W, X, a8, O int32
	var a9, r, Y, Z, ba, bb, bc, aa, C, D, b, ab, ac, ad, ae, e int32
	var af, ag, ah, P, s, ai, bd, E, be, bf, F, aj, Q, bg, d, ak int32
	var G, bh, bi, bj, bk, f, al, bl, bm, am, an, i, ao, ap, aq, bn int32
	var bo, bp, t, bq, br, bs, bt, j, u, bu, bv, bw, ar, bx, by, as int32
	var at, au, av, aw, bz, ax, R, bA, bB, bC, ay, az, bD, bE, h, v int32
	var aA, aB, aC, aD, aE, aF, aG, bF, bG, bH, aH, S, T, aI, aJ, aK int32
	var aL, aM, aN, o, H, I, J, K, L, aO, aP, w, x, y, z, A int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, k, l, aY, p, B, aZ, a0, a1 int32
	var a2 int32
	N = 0
	a3 = m.G0
	g = a3 - 16
	m.G0 = g
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	n = Fn5400(m, a5, g, 1, N, N)
	a = m.M
	if n != 0 {
		goto y
	}
	k = 98
	l = 0
a:
	aY = m.G1
	Fn5410(m, aY+20926, k, aY+2478)
	a = m.M
	p = N
	B = l
z:
	if B == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b:
	if p == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	m.G0 = g + 16
	return p
y:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[153])))
	c = Fn5401(m, n, a7)
	a = m.M
	if c != 0 {
		goto A
	}
	ab = n
	ac = 98
B:
	aK = ab
	aL = ac
	aM = 0
C:
	aN = 0
	o = aK
	H = aL
	I = 0
	J = aN
	K = aM
	L = aN
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	w = H
	x = J
	y = K
	z = I
	A = L
D:
	if y == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if z == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if A == 0 {
		k = w
		l = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		k = w
		l = c
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		k = w
		l = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = w
	l = c
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
G:
	e = Fn5403(m, b)
	a = m.M
	if e != 0 {
		goto H
	}
	aK = b
	aL = D
	aM = b
	goto C
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, O, a9)
	a = m.M
	if r == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		C = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	C = r
n:
	D = 100
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto E
	}
	ab = C
	ac = D
	goto B
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto o
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, Z, bb)
	a = m.M
	if bc != 0 {
		goto J
	}
	k = 100
	l = c
	goto a
o:
	aa = Fn5413(m, O)
	a = m.M
	if aa != 0 {
		C = aa
		goto n
	}
	k = 100
	l = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
H:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ah {
		goto K
	}
	Q = 0
L:
	bg = m.G8
	if Q != 0 {
		goto M
	}
	d = bg
N:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
O:
	G = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	f = Fn5405(m, d, e, bh, bi, bj, bk)
	a = m.M
	if f != 0 {
		goto P
	}
	aI = 0
	aJ = b
Q:
	o = d
	H = D
	I = e
	J = aI
	K = aJ
	L = 0
	goto d
i:
	o = d
	H = 103
	I = e
	J = f
	K = S
	L = T
	goto d
q:
	S = i
	T = ap
	goto i
R:
	bF = m.G1
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+24493)
	a = m.M
	aH = 0
	w = 100
	x = aH
	y = b
	z = e
	A = aH
	goto D
K:
	P = e + 16
	s = 0
	ai = ah
S:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if s != 0 {
		goto T
	}
	F = E
r:
	aj = ai + -1
	if aj != 0 {
		P = P + 4
		s = F
		ai = aj
		goto S
	}
	Q = F
	goto L
T:
	be = m.Env.PyType_IsSubtype(m, s, E)
	a = m.M
	if be != 0 {
		F = s
		goto r
	}
	bf = m.Env.PyType_IsSubtype(m, E, s)
	a = m.M
	if bf == 0 {
		goto R
	}
	F = E
	goto r
M:
	d = Q
	goto N
P:
	if e == b {
		goto U
	}
	al = 0
	bl = m.G1
	bm = m.Env.PyDict_SetItemString(m, f, bl+96764, b)
	a = m.M
	if !(al <= bm) {
		o = d
		H = D
		I = e
		J = f
		K = b
		L = al
		goto d
	}
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ao = 0
		S = ao
		T = ao
		goto i
	}
	ap = 0
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[162])))
	bp = m.Env.PyDict_SetItem(m, i, bn, bo)
	a = m.M
	if bp < ap {
		goto q
	}
	t = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	j = Fn5408(m, t+847644, bq, br, bs, bt)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = i
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G16
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[165])))
	if bu != bv {
		goto V
	}
	bx = m.Env.PyDict_SetItem(m, f, ar, j)
	a = m.M
	as = bx
W:
	at = 0
	if at <= as {
		goto X
	}
	S = at
	T = j
	goto i
V:
	by = m.Env.PyObject_SetItem(m, f, ar, j)
	a = m.M
	as = by
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ax = g | 4
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[166])))
	if R != bA {
		goto Y
	}
	ay = 24
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if az == 0 {
		goto u
	}
	bD = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ax, -2147483645, 0)
	a = m.M
	h = bD
aa:
	if h != 0 {
		goto ab
	}
	aI = f
	aJ = 0
	goto Q
u:
	bE = m.Env.PyObject_VectorcallDict(m, d, ax, int32(-2147483645), int32(0))
	a = m.M
	h = bE
	goto aa
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bB&8 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ay = bC
	goto Z
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ac:
	p = h
	B = c
	goto z
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, x, y, J, aO, aP, i, p, aQ, aR, aS, q, K int32
	var z, j, aT, aU, aV, r, aW, aX, aY, L, N, O, P, Q, s, A int32
	var aZ, a0, a1, R, S, a2, a3, d, T, U, V, W, X, a4, a5, t int32
	var Y, B, Z, aa, ab, ac, ad, ae, a6, C, a7, n, af, ag, a8, a9 int32
	var ba, ah, e, bb, ai, bc, aj, bd, be, g, u, ak, bf, bg, D, E int32
	var al, am, an, ao, ap, h, f, aq, bh, bi, F, bj, bk, k, ar, v int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, aE, aF, H int32
	var aG, aH, c, aI, l, w, aJ, aK, aL, o int32
	var bl int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 95599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+124861, b)
	a = m.M
b:
	aL = m.G1
	Fn5700(m, aL+95484, 526, aL+3818)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = l
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		o = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = l
	goto c
a:
	aI = m.G1
	Fn5700(m, aI+95484, c, aI+3818)
	a = m.M
	l = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169])))
	if A != aZ {
		goto y
	}
	R = 24
z:
	S = *(*int32)(unsafe.Add(a, uint32(s+R)))
	if S == 0 {
		goto k
	}
	a2 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, P, -2147483646, 0)
	a = m.M
	d = a2
A:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	V = 527
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
B:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	B = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		aa = B
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
C:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if t == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	ae = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[171])))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, C, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
n:
	bb = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[173])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aj == 0 {
		goto E
	}
	bd = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = bd
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto G
	}
	if 1073741823 < u {
		goto o
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = m.G12
	if bf == bg {
		goto H
	}
	ap = b + 64 | 4
	h = g
	f = 0
	aq = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bh = m.G61
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	F = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
K:
	v = m.Env.PyObject_Vectorcall(m, h, ap, aq, k)
	a = m.M
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v != 0 {
		goto L
	}
	c = 528
	goto a
M:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto w
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+51400)
	a = m.M
	c = 527
	goto a
i:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	aO = m.G1
	aP = Fn5903(m, l3, l1+l2<<2, b+64, b+60, l2, x, aO+95599)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < 0 {
		goto M
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 95599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+124861, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
k:
	a3 = m.Env.PyObject_VectorcallDict(m, s, P, int32(-2147483646), int32(0))
	a = m.M
	d = a3
	goto A
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if a0&8 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	R = a1
	goto z
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto r
	}
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ag, a9)
	a = m.M
	if ba != 0 {
		goto P
	}
	c = 528
	goto a
r:
	ah = Fn5703(m, C)
	a = m.M
	if ah != 0 {
		e = ah
		goto n
	}
	c = 528
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	be = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = be
	goto F
J:
	if f == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	H = 528
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = H
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	goto a
G:
	G = 528
	if 1073741823 < u {
		c = G
		goto a
	}
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = G
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ap = b + 64
	h = D
	f = E
	aq = 3
	goto I
L:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto d
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto d
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aT, b, l, F, G, T, H, U, I, V, J, aU, aV, W, aW int32
	var X, aX, Y, c, Z, aY, aa, aZ, ab, d, ac, a0, ad, a1, ae, e int32
	var af, a2, ag, a3, ah, f, a4, K, a5, L, a6, N, ai, O, aj, P int32
	var ak, a7, n, a8, al, a9, ba, bb, am, bc, bd, be, an, bf, ao, ap int32
	var bg, o, bh, bi, bj, g, h, i, j, bk, bl, bm, p, q, aq, ar int32
	var r, as, at, s, au, av, t, aw, ax, u, ay, az, v, aA, aB, w int32
	var aC, aD, Q, x, bn, bo, bp, y, aE, aF, z, aG, aH, A, aI, aJ int32
	var B, aK, aL, C, aM, aN, D, aO, aP, E, aQ, aR, aS, k int32
	var R, bq, br, bs, bt int64
	_, _ = bj, bp
	S = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	l = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+124861, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aS = m.G1
	Fn6546(m, aS+16740, 561, aS+2985)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 16779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+124861, b+32)
	a = m.M
	goto d
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = Fn6718(m, bk, bl, bm, g, i, h, j)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		k = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		k = p
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = p
	goto c
r:
	if l2 != 3 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a7 = m.G18
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	if n < 1073741824 {
		goto B
	}
	a8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
v:
	ba = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < am {
		goto C
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = am + 1
C:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto D
	}
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
D:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = m.G18
	bg = m.G5
	g = ap
	h = bg
	i = ap
	j = ao
	goto a
s:
	J = 0
	aU = m.G1
	aV = Fn6648(m, l3, l1+l2<<2, b+64, J, b+96, l2, F, aU+16779, J)
	a = m.M
	if aV < J {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		c = W
		goto E
	}
	aW = m.G18
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto F
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
F:
	Y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	c = Y
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		d = Z
		goto G
	}
	aY = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto H
	}
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
H:
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = ab
G:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac != 0 {
		e = ac
		goto I
	}
	a0 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ad {
		goto J
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + 1
J:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	e = ae
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af != 0 {
		f = af
		goto K
	}
	a2 = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ag {
		goto L
	}
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag + 1
L:
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	f = ah
K:
	if 2 < uint32(l2) {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a4 != 0 {
		goto M
	}
	Q = l2
	goto k
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto t
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto u
M:
	K = l2 + 1
	if K == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if a5 == 0 {
		Q = K
		goto k
	}
	L = l2 + 2
	if L == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if a6 == 0 {
		Q = L
		goto k
	}
	g = c
	h = e
	i = d
	j = f
	goto a
B:
	al = m.G18
	*(*int32)(unsafe.Add(a, uint32(al))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if n == 1073741823 {
		goto v
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	goto v
}
func Fn7148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, N, q, O, B, P, C, Q, D, R, aN, aO, E, S int32
	var F, T, G, U, r, aP, aQ, aR, aS, aT, V, W, H, I, aU, J int32
	var K, j, k, aV, aW, aX, aY, X, aZ, Y, e, g, f, a0, Z, a1 int32
	var a2, aa, ab, a3, a4, a5, a6, ac, ad, ae, a7, af, a8, ag, a9, ba int32
	var d, n, c, bb, ah, bc, ai, bd, be, aj, ak, al, bf, am, bg, an int32
	var bh, bi, h, bj, ao, bk, ap, bl, bm, aq, ar, as, at, au, av, s int32
	var t, aw, ax, i, ay, l, u, az, aA, v, aB, aC, w, aD, aE, o int32
	var x, bn, bo, bp, y, aF, aG, z, aH, aI, A, aJ, aK, aL, p int32
	var bq, br int64
	_, _ = aR, bp
	L = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == L {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aL = m.G1
	Fn7104(m, aL+91249, 32, aL+3592)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+124861, b+32)
	a = m.M
	goto d
w:
	o = k + 2
	goto b
x:
	o = k + 3
	goto b
y:
	o = l2 + I
	goto b
g:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[183])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if Z == 0 {
		goto z
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, Y, g)
	a = m.M
	aa = a1
A:
	ab = 0
	if ab <= aa {
		goto B
	}
	i = 33
a:
	ay = m.G1
	Fn7104(m, ay+91249, i, ay+3592)
	a = m.M
	l = ab
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		p = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		p = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = l
	goto f
p:
	V = 3
	W = l2 & V
	if W == V {
		K = l2
		goto C
	}
	H = b + 80 + l2<<2
	I = 0
D:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == 0 {
		goto y
	}
	J = I + 1
	if W^J != 3 {
		H = H + 4
		I = J
		goto D
	}
	K = l2 + J
C:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
E:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = k
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto F
	}
	o = k + 1
	goto b
t:
	aS = m.G1
	aT = Fn7149(m, l3, O, b+64, b+80, l2, q, aS+94045)
	a = m.M
	if aT < 0 {
		goto d
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aN = m.G1
	aO = Fn7149(m, l3, O, b+64, b+80, l2, q, aN+94045)
	a = m.M
	if aO < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto p
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
F:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto x
	}
	X = k + 4
	if X != 3 {
		j = j + 16
		k = X
		goto E
	}
	goto g
z:
	a2 = m.Env.PyObject_SetAttr(m, f, Y, g)
	a = m.M
	aa = a2
	goto A
B:
	a3 = m.G18
	if e == a3 {
		goto q
	}
	a4 = m.G17
	if e == a4 {
		goto q
	}
	a5 = m.G5
	if e != a5 {
		goto M
	}
q:
	a6 = m.G18
	ad = base.B2i32(e == a6)
N:
	if ad == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
	c = e
c:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[184])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ai == 0 {
		goto P
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, ah, c)
	a = m.M
	aj = bd
Q:
	if 0 <= aj {
		goto R
	}
	s = c
	t = 34
S:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		i = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto a
M:
	ac = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ac {
		ad = ac
		goto N
	}
	i = 34
	goto a
O:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[185])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto T
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	d = a9
U:
	if d != 0 {
		goto V
	}
	i = 34
	goto a
T:
	ba = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	d = ba
	goto U
V:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = d
	goto c
P:
	be = m.Env.PyObject_SetAttr(m, f, ah, c)
	a = m.M
	aj = be
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[186])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if an == 0 {
		goto W
	}
	bh = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bh
X:
	if h != 0 {
		goto Y
	}
	i = 35
	goto a
W:
	bi = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bi
	goto X
Y:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[186])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if ap == 0 {
		goto Z
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, f, ao, h)
	a = m.M
	aq = bl
aa:
	if 0 <= aq {
		goto ab
	}
	s = h
	t = 35
	goto S
Z:
	bm = m.Env.PyObject_SetAttr(m, f, ao, h)
	a = m.M
	aq = bm
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto o
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	goto o
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, Q, o, R, z, S, A, T, B, U, C, aP, aQ, D int32
	var V, E, W, F, X, p, aR, aS, aT, G, aU, aV, Y, Z, H, I int32
	var aW, J, K, g, h, aX, aY, aZ, a0, aa, c, e, ab, ac, ad, a1 int32
	var a2, f, ae, af, ag, ah, a3, a4, ai, aj, j, a5, a6, q, ak, al int32
	var am, an, ao, ap, d, a7, aq, a8, ar, a9, ba, as, at, au, av, L int32
	var aw, ax, r, N, O, ay, i, k, az, aA, s, aB, aC, t, aD, aE int32
	var u, aF, aG, l, v, bb, bc, bd, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, n int32
	var be, bf int64
	_, _ = aT, bd
	P = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == P {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+124861, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn7353(m, aN+88512, 176, aN+2057)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+124861, b+32)
	a = m.M
	goto b
A:
	l = h + 2
	goto a
B:
	l = h + 3
	goto a
C:
	l = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f != 0 {
		goto F
	}
	N = e
	O = 177
p:
	ay = m.G1
	Fn7353(m, ay+88512, O, ay+2057)
	a = m.M
	i = 0
	k = N
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		n = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		n = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto G
	}
	H = b + 80 + l2<<2
	I = 0
H:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto C
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + K<<2
	h = K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		l = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto J
	}
	l = h + 1
	goto a
x:
	G = 0
	aU = m.G1
	aV = Fn7404(m, l3, R, b+64, G, b+80, l2, o, aU+94045, G)
	a = m.M
	if aV < G {
		goto b
	}
	goto s
l:
	if l2 != 3 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	aP = m.G1
	aQ = Fn7404(m, l3, R, b+64, C, b+80, l2, o, aP+94045, C)
	a = m.M
	if aQ < C {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto B
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto I
	}
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&6 != 0 {
		goto Q
	}
	d = f
k:
	a7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[190])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ar == 0 {
		goto R
	}
	a9 = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, d)
	a = m.M
	as = a9
S:
	if 0 <= as {
		goto T
	}
	N = d
	O = 182
	goto p
f:
	N = f
	O = r
	goto p
u:
	L = 180
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		r = L
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = L
	goto f
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
U:
	aj = m.Env.PyObject_Size(m, ad)
	a = m.M
	if aj == -1 {
		goto u
	}
	j = m.Env.PyLong_FromSsize_t(m, aj)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if q == 0 {
		r = 180
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		d = q
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		d = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	goto k
R:
	ba = m.Env.PyObject_SetAttr(m, c, aq, d)
	a = m.M
	as = ba
	goto S
T:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		k = d
		goto q
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	k = d
	goto q
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aG, b, aH, A, B, J, C, aI, aJ, g, r, aK, aL, aM, s int32
	var K, c, L, N, aN, D, aO, k, O, t, aP, aQ, aR, P, Q, R int32
	var aS, aT, aU, S, T, h, U, V, W, X, aV, E, aW, l, Y, Z int32
	var aX, aY, aZ, aa, i, ab, ac, ad, a0, ae, a1, a2, a3, a4, af, u int32
	var ag, a5, ah, a6, ai, aj, e, ak, al, am, a7, a8, d, F, a9, an int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, v, f, bl, bm, n int32
	var w, ao, bn, bo, o, ap, aq, ar, as, at, au, av, aw, ax, p, ay int32
	var az, x, aA, aB, aC, bp, G, y, H, aD, j, z, aE, aF, q int32
	var bq int64
	_, _ = aM, aR
	I = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == I {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 19988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124861, b)
	a = m.M
a:
	T = m.G1
	Fn7353(m, T+19951, 280, T+2057)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		q = j
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		q = j
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto e
l:
	if 1073741823 < G {
		j = y
		goto f
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	if aD != 0 {
		j = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = y
	goto f
c:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	G = bp
	y = 0
	H = c
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aC = m.G1
	Fn7353(m, aC+19951, az, aC+2057)
	a = m.M
	goto c
d:
	ay = m.G1
	Fn7353(m, ay+19951, p, ay+2057)
	a = m.M
	goto c
g:
	U = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if U != -1 {
		goto A
	}
	az = 282
	x = h
	goto m
B:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto C
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, R, aT)
	a = m.M
	if aU == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	S = Fn7355(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto g
	}
D:
	p = 282
	goto d
E:
	if g == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
F:
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[193])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[194])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if k == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	h = k
	goto g
j:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto h
k:
	C = 0
	aI = m.G1
	aJ = Fn7404(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aI+19988, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < C {
		goto E
	}
	if l2 != 0 {
		c = g
		goto h
	}
	if g != 0 {
		c = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 19988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124861, b+32)
	a = m.M
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if U == 0 {
		goto I
	}
	e = c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		j = e
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	G = al
	y = e
	H = e
	goto l
J:
	am = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197])))
	d = Fn7449(m, c, a7, a8)
	a = m.M
	if d != 0 {
		goto K
	}
	p = 287
	goto d
I:
	X = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[193])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[195])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if l == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		i = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	i = l
p:
	ab = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	if ab != -1 {
		goto M
	}
	az = 284
	x = i
	goto m
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto q
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Z, aY)
	a = m.M
	if aZ != 0 {
		goto N
	}
	p = 284
	goto d
q:
	aa = Fn7355(m, E)
	a = m.M
	if aa != 0 {
		i = aa
		goto p
	}
	p = 284
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ab == 0 {
		goto J
	}
	a0 = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ae {
		goto O
	}
	a1 = m.G16
	*(*int32)(unsafe.Add(a, uint32(a1))) = ae + 1
O:
	a2 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[200])))
	af = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	u = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto s
	}
	a5 = m.G16
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	if ah != 0 {
		goto s
	}
	a6 = m.G16
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if u == 0 {
		p = 285
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = u
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto i
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G27
	if F != a9 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = d
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	f = d
t:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[199])))
	n = m.Env.PyUnicode_Concat(m, bm, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto u
	}
	ao = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	o = Fn7346(m, bo, b+68, -2147483647)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		goto b
	}
	Fn7445(m, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as == 0 {
		au = o
		goto w
	}
b:
	av = m.G1
	Fn7353(m, av+19951, 288, av+2057)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	ba = m.G26
	if F != ba {
		goto R
	}
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = bd
x:
	if v == 0 {
		goto b
	}
	f = v
	goto t
R:
	be = m.G10
	if F == be {
		bf = m.G10
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = bh
		goto x
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[198])))
	bk = m.Env.PyObject_Format(m, d, bj)
	a = m.M
	v = bk
	goto x
w:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto b
Q:
	if 1073741823 < w {
		goto b
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto b
	}
	au = f
	goto w
}
func Fn8103(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn8387(m *base.Module, l0 int32) {
	a := m.M
	var aY, aZ, a0, a1, a2, a3, a4, b, J, K, c, L, N, d, O, P int32
	var e, Q, R, f, S, T, g, U, V, h, W, X, i, Y, Z, j int32
	var aa, ab, k, ac, ad, l, ae, af, n, ag, ah, o, ai, aj, p, ak int32
	var al, q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av int32
	var v, aw, ax, w, ay, az, x, aA, aB, y, aC, aD, z, aE, aF, A int32
	var aG, aH, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ int32
	var aR, G, aS, aT, H, aU, aV, I, aW, aX, a5, a6 int32
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+196))
	if aZ == 0 {
		goto a
	}
	a0 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a0 != 0 {
		goto a
	}
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if a3 != a1+4496 {
		goto a
	}
	a4 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a4 != 0 {
		goto I
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+160))
	m.T0[a6].(func(*base.Module, int32))(m, l0)
	a = m.M
I:
	return
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aV, b, L, N, B, C, O, D, P, E, aW, aX, Q, n, R int32
	var F, S, aY, T, aZ, U, G, a0, o, a1, a2, a3, p, V, W, q int32
	var X, H, I, Y, r, Z, aa, a4, ab, a5, ac, s, i, a6, c, a7 int32
	var ad, a8, J, a9, j, ae, g, ba, af, ag, ah, bb, bc, bd, t, ai int32
	var aj, u, ak, al, am, an, be, bf, bg, ao, bh, ap, bi, aq, bj, bk int32
	var ar, e, bl, as, bm, at, bn, bo, au, av, aw, bp, ax, bq, ay, br int32
	var bs, az, aA, bt, K, bu, k, aB, aC, bv, bw, bx, aD, f, by, aE int32
	var bz, aF, bA, bB, aG, aH, aI, aJ, aK, aL, v, w, aM, aN, d, aO int32
	var h, x, aP, aQ, y, aR, aS, z, aT, aU, l int32
	var bC, bD int64
	_, _, _ = a3, ba, bd
	A = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 94045
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6745
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 27635
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, g+124861, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	am = m.G1
	Fn8325(m, am+88815, 1575, am+2515)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		l = h
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		l = h
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = h
	goto c
a:
	aO = m.G1
	Fn8325(m, aO+88815, d, aO+2515)
	a = m.M
	h = 0
	goto h
p:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = v
	goto a
d:
	bp = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[205])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ay == 0 {
		goto D
	}
	br = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = br
E:
	if 0 <= az {
		goto F
	}
	d = 1585
	goto a
k:
	bl = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if at == 0 {
		goto G
	}
	bn = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, e)
	a = m.M
	au = bn
H:
	if 0 <= au {
		goto I
	}
	v = 1582
	w = e
	goto p
J:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[204])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if aq == 0 {
		goto K
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, i)
	a = m.M
	ar = bj
L:
	if 0 <= ar {
		goto d
	}
	d = 1584
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	be = m.G22
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, an, bf)
	a = m.M
	if bg != 0 {
		goto N
	}
	d = 1582
	goto a
l:
	a6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[203])))
	if i != a7 {
		goto J
	}
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[206])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a8, J, a9)
	a = m.M
	if j == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	e = j
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = A
		goto r
	case 1:
		goto O
	default:
		goto w
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	E = 0
	aW = m.G1
	aX = Fn8451(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, aW+94045, E)
	a = m.M
	if aX < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		F = Q
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	F = n
P:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		G = S
		goto R
	}
	aY = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < T {
		goto S
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = T + 1
S:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	G = U
R:
	if l2 != 0 {
		s = G
		i = F
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 != 0 {
		s = G
		i = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, o+124861, b+32)
	a = m.M
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto n
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		aa = H
		goto W
	}
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	aa = r
W:
	a4 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ab {
		goto Y
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ab + 1
Y:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	s = ac
	i = aa
	goto l
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	goto r
x:
	af = g + 7219
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 125320
	goto C
q:
	ao = Fn8328(m, J)
	a = m.M
	if ao != 0 {
		e = ao
		goto k
	}
	d = 1582
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
K:
	bk = m.Env.PyObject_SetAttr(m, c, ap, i)
	a = m.M
	ar = bk
	goto L
G:
	bo = m.Env.PyObject_SetAttr(m, c, as, e)
	a = m.M
	au = bo
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
D:
	bs = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bs
	goto E
F:
	aA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206])))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[207])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bt, K, bu)
	a = m.M
	if k == 0 {
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		f = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	f = k
s:
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[208])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aF == 0 {
		goto ab
	}
	bA = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, f)
	a = m.M
	aG = bA
ac:
	if 0 <= aG {
		goto ad
	}
	v = 1586
	w = f
	goto p
aa:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto t
	}
	bv = m.G22
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aC, bw)
	a = m.M
	if bx != 0 {
		goto ae
	}
	d = 1586
	goto a
t:
	aD = Fn8328(m, K)
	a = m.M
	if aD != 0 {
		f = aD
		goto s
	}
	d = 1586
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ab:
	bB = m.Env.PyObject_SetAttr(m, c, aE, f)
	a = m.M
	aG = bB
	goto ac
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		goto h
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	goto h
}
func Fn8724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, aU, aV, B, R, C, S int32
	var t, aW, aX, aY, aZ, a0, T, D, E, U, a1, V, W, F, i, j int32
	var a2, a3, a4, a5, X, Y, G, a6, H, a7, n, Z, aa, a8, a9, ba int32
	var ab, c, ac, bb, I, bc, o, ad, ae, bd, be, bf, af, e, bg, bh int32
	var J, K, ag, ah, ai, aj, ak, p, k, al, am, L, an, ao, ap, aq int32
	var ar, d, as, at, au, av, aw, bi, bj, bk, bl, l, ax, ay, az, aA int32
	var aB, f, g, aC, aD, aE, aF, aG, aH, aI, h, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn8573(m, aR+101659, 839, aR+1635)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 101865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+124861, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto a
C:
	q = i + 3
	goto a
f:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[212])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
o:
	ac = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[212])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[214])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, I, bc)
	a = m.M
	if o == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	e = o
p:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G12
	if bg == bh {
		goto F
	}
	ak = b + 60
	p = e
	k = 0
	al = -2147483648
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	L = Fn8566(m, p, ak, al)
	a = m.M
	if k == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ar = 0
	if L != 0 {
		goto H
	}
	f = 0
	g = ar
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	aI = m.G1
	Fn8573(m, aI+101659, 840, aI+1635)
	a = m.M
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = h
	goto e
s:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		q = D
		goto a
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto J
	}
	F = V
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto L
	}
	q = i + 1
	goto a
y:
	aZ = m.G1
	a0 = Fn8678(m, l3, O, b+56, b+72, l2, s, aZ+101865)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
m:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aU = m.G1
	aV = Fn8678(m, l3, O, b+56, b+72, l2, s, aU+101865)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto C
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto K
	}
	goto f
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aa, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn8576(m, H)
	a = m.M
	if ab == 0 {
		goto b
	}
	c = ab
	goto o
t:
	aB = 0
	f = aB
	g = aB
	goto i
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn8576(m, I)
	a = m.M
	if af == 0 {
		goto t
	}
	e = af
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ak = b + 56
	p = J
	k = K
	al = 1
	goto G
H:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		f = L
		g = ar
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto v
	}
	bi = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	l = bi
w:
	if l != 0 {
		goto V
	}
	f = 0
	g = d
	goto i
v:
	if au == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 0 {
		bk = Fn8581(m, c, d)
		a = m.M
		l = bk
		goto w
	}
W:
	bl = Fn8582(m, c, d)
	a = m.M
	l = bl
	goto w
V:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		h = l
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		h = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto k
}
func Fn8976(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a1, b, a2, J, K, Y, a3, a4, p, B, a5, a6, a7, C, Z int32
	var n, aa, e, D, a8, a9, ba, ab, ac, ad, bb, bc, ae, af, ag, ah int32
	var E, L, N, bd, ai, O, d, F, q, f, be, bf, aj, bg, P, ak int32
	var Q, al, am, R, S, an, ao, bh, bi, bj, ap, aq, ar, as, at, G int32
	var au, av, c, aw, ax, ay, bk, bl, az, bm, bn, bo, w, T, U, aA int32
	var aB, aC, bp, bq, x, aD, aE, aF, aG, br, bs, bt, y, aH, g, aI int32
	var bu, V, bv, W, aJ, aK, H, r, s, t, u, v, aL, aM, h, i int32
	var j, k, l, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, z, aX, o int32
	var I, aY, aZ, a0, A int32
	var bw int64
	_, _ = a7, ba
	X = 0
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a2 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == X {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 26573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+124861, b)
	a = m.M
a:
	a0 = m.G1
	Fn8765(m, a0+26533, 1655, a0+3787)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		A = o
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		A = o
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		A = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = o
	goto e
c:
	aX = m.G1
	Fn8765(m, aX+26533, z, aX+3787)
	a = m.M
	o = aa
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G14
	if ad == bb {
		goto z
	}
	bc = m.G13
	if ad != bc {
		goto A
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 1073741823 {
		goto B
	}
	O = 0
	d = n
	F = 0
p:
	q = O
	f = 0
C:
	if F != 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != bf {
		goto E
	}
	if aj <= q {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bg+q<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		am = ak
		R = P
		goto q
	}
	S = P
r:
	av = q + 1
	c = S
F:
	if f == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G16
	bl = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[216])))
	if ay == bk {
		goto G
	}
	bm = m.G35
	if ay != bm {
		goto H
	}
G:
	bn = Fn8924(m, c, az)
	a = m.M
	w = bn
I:
	T = 0
	U = 1660
	if w != 0 {
		goto J
	}
	aA = 0
	r = aA
	s = c
	t = U
	u = T
	v = aA
g:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = r
	i = d
	j = t
	k = u
	l = v
d:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if i == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if h == 0 {
		z = j
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		z = j
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		z = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = j
	goto c
K:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
l:
	aa = 0
	e = m.Env.PyList_New(m, aa)
	a = m.M
	if e != 0 {
		goto y
	}
	z = 1659
	goto c
n:
	if l2 != 1 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	n = C
	goto l
o:
	a3 = m.G1
	a4 = Fn8903(m, l3, l1+l2<<2, b+56, b+52, l2, J, a3+26573)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 < 0 {
		goto K
	}
	if l2 != 0 {
		n = p
		goto l
	}
	if p != 0 {
		n = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 26573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+124861, b+32)
	a = m.M
	goto a
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto o
A:
	ag = 1660
	ah = 0
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if E != 0 {
		goto N
	}
	L = 0
	h = L
	i = L
	j = ag
	k = ah
	l = L
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	af = 0
	O = af
	d = n
	F = af
	goto p
N:
	N = 0
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ai == N {
		h = N
		i = E
		j = ag
		k = ah
		l = N
		goto d
	}
	O = -1
	d = E
	F = ai
	goto p
O:
	r = g
	s = c
	t = 1659
	u = T
	v = 0
	goto g
P:
	at = 1660
	G = 0
	if f != 0 {
		r = G
		s = f
		t = at
		u = G
		v = G
		goto g
	}
	au = 0
	h = au
	i = d
	j = at
	k = au
	l = G
	goto d
f:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f != 0 {
		goto Q
	}
	o = e
	goto b
D:
	an = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		av = q
		c = an
		goto F
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto f
	}
	bh = m.G25
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn8789(m, ao, bi)
	a = m.M
	if bj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto r
E:
	if aj <= q {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto r
	}
	am = al
	R = Q
	goto q
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ar <= 1073741823) {
		o = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
H:
	bo = m.Env.PyObject_GetItem(m, c, az)
	a = m.M
	w = bo
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
R:
	aC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x == 0 {
		r = 0
		s = c
		t = U
		u = T
		v = w
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	br = m.G5
	bs = m.G17
	bt = m.G18
	if x == br {
		goto S
	}
	y = bs
T:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
U:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto V
	}
	r = 0
	s = c
	t = U
	u = y
	v = w
	goto g
S:
	y = bt
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu <= V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bv+V<<2))) = g
	H = 0
m:
	if H == 0 {
		q = av
		f = c
		goto C
	}
	goto O
X:
	W = m.Env.PyList_Append(m, e, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		H = W
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		H = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = W
	goto m
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn9155(m, aN+106598, 1083, aN+2093)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124861, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G12
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn9148(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[224])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn9212(m, l3, U, b+64, b+80, l2, p, aU+107328)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn9212(m, l3, U, b+64, b+80, l2, p, aP+107328)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn9155(m, ay+106598, 1087, ay+2093)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn9155(m, ax+106598, 1088, ax+2093)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn9155(m, aN+106936, 1141, aN+2093)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124861, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G12
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn9148(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[224])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn9212(m, l3, U, b+64, b+80, l2, p, aU+107328)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn9212(m, l3, U, b+64, b+80, l2, p, aP+107328)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn9155(m, ay+106936, 1145, ay+2093)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn9155(m, ax+106936, 1146, ax+2093)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, f, x, y, H, z, I, aF, aG, J, aH, K, aI, L int32
	var g, aJ, aK, N, aL, aM, aN, aO, O, aP, aQ, aR, aS, P, aT, aU int32
	var aV, aW, Q, aX, aY, aZ, A, a0, B, R, C, S, a1, c, a2, T int32
	var U, a3, V, a4, a5, W, D, a6, a7, X, h, a8, a9, ba, bb, bc int32
	var E, bd, be, Y, d, bf, Z, bg, i, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, l, ai, aj, n, ak, al, bh, o, am, bi, an, bj, bk int32
	var ao, p, bl, bm, bn, q, ap, aq, r, ar, as, s, at, au, t, av int32
	var aw, u, ax, ay, v, az, aA, w, aB, aC, aD, e int32
	var F, bo, bp, bq, br int64
	_, _ = ba, bn
	G = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	f = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == G {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, h+124861, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aD = m.G1
	Fn9355(m, aD+40767, 171, aD+4187)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 40922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124861, b+32)
	a = m.M
	goto d
c:
	bf = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Z {
		goto y
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Z + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		e = bh
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = m.G5
	if 1073741823 < am {
		e = bi
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	bj = m.G5
	if an != 0 {
		e = bj
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bk = m.G5
	e = bk
	goto b
u:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	if 1073741823 < E {
		goto z
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = E + 1
z:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	d = Y
	goto c
v:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	E = bc
	goto u
p:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a1 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c < 1073741824 {
		goto C
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
D:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	D = a3
E:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	if 1073741823 < D {
		goto v
	}
	a7 = m.G5
	X = D + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = X
	E = X
	goto u
q:
	aF = m.G1
	aG = Fn9401(m, l3, l1+l2<<2, b+64, b+96, l2, x, aF+40922)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		g = J
		goto F
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	g = L
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < N {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = N + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Q {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
N:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		ao = l2
		goto s
	}
	A = l2 + 1
	if A == 2 {
		d = g
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+A<<2)))
	if a0 == 0 {
		ao = A
		goto s
	}
	d = g
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto r
R:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if c < 1073741822 {
		goto S
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	goto v
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if c != 1073741823 {
		goto R
	}
	goto D
S:
	a5 = m.G5
	W = c + 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	D = W
	goto E
}
func Fn9864(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, O, P, ak int32
	var al, am, an, ao, g, ap, f, aq, ar, as, at, au, av, h, o, aw int32
	var ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t, bc int32
	var bd, be, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y, aO int32
	var aP, aQ, j int32
	var aR, bf, bg, bh int64
	_, _, _ = aX, a7, be
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 115146
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+124861, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn10060(m, aQ+115032, 337, aQ+1596)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 115146
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124861, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 39035
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+62705, b)
	a = m.M
C:
	av = m.G1
	Fn10060(m, av+115032, 337, av+1596)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn10181(m, l3, R, b+80, b+112, l2, k, aY+115146)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn10181(m, l3, R, b+80, b+112, l2, k, aT+115146)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G12
	if ba == bb {
		goto T
	}
	ao = -2147483647
	g = c
	ap = b + 84
	f = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn10059(m, g, ap, ao)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = 2
	g = O
	ap = b + 80
	f = P
	goto U
}
func Fn10469(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, r, C, s, D, t, ah, ai, u, E, v int32
	var F, l, aj, ak, al, w, am, an, G, x, y, H, ao, I, J, z int32
	var c, d, ap, aq, ar, as, K, at, g, h, e, L, N, au, av, n int32
	var O, P, Q, R, S, T, U, V, f, W, X, Y, Z, i, o, aw int32
	var ax, ay, p, aa, ab, q, ac, ad, ae, j int32
	var az int64
	_, _ = al, ay
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ae = m.G1
	Fn10601(m, ae+87811, 255, ae+2275)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124861, b+32)
	a = m.M
	goto b
q:
	i = c + 2
	goto a
r:
	i = c + 3
	goto a
e:
	at = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	N = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483644), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = S
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = U
l:
	if h == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		j = f
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = f
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto u
	}
	x = l2
	y = b + 56 + l2<<2
	H = G
v:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto v
	}
	z = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = z
	d = b + 56 + z<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		i = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq != 0 {
		goto x
	}
	i = c + 1
	goto a
n:
	w = 0
	am = m.G1
	an = Fn10720(m, l3, B, b+64, w, b+56, l2, k, am+94045, w)
	a = m.M
	if an < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	ah = m.G1
	ai = Fn10720(m, l3, B, b+64, t, b+56, l2, k, ah+94045, t)
	a = m.M
	if ai < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto r
	}
	K = c + 4
	if K != 2 {
		c = K
		d = d + 16
		goto w
	}
	goto e
t:
	V = m.G1
	Fn10601(m, V+87811, 256, V+2275)
	a = m.M
	f = 0
	goto l
}
func Fn11695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aR, b, aS, G, H, P, I, aT, aU, k, u, aV, aW, aX, v int32
	var Q, h, w, f, R, aY, S, aZ, T, a0, x, a1, a2, a3, U, V int32
	var a4, c, y, a5, W, a6, a7, a8, X, a9, ba, Y, bb, Z, aa, ab int32
	var ac, l, ad, ae, bc, bd, J, K, af, ag, be, z, A, r, L, N int32
	var o, ah, ai, aj, ak, B, d, e, bf, g, al, am, an, p, ao, ap int32
	var bg, bh, bi, aq, bj, bk, n, ar, as, at, au, bl, av, aw, ax, ay int32
	var az, aA, q, C, aB, aC, s, aD, aE, i, aF, aG, aH, aI, D, aJ int32
	var aK, E, aL, aM, aN, j, F, aO, aP, aQ, t int32
	var bm int64
	_, _, _ = aX, a3, a8
	O = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	aS = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	if l3 == O {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 14634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+124861, b+16)
	a = m.M
a:
	aQ = m.G1
	Fn11546(m, aQ+14605, 189, aQ+2541)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		t = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		t = j
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = j
	goto d
c:
	aN = m.G1
	Fn11546(m, aN+14605, 195, aN+2541)
	a = m.M
	j = w
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	y = 0
	if c == y {
		i = y
		goto e
	}
	a5 = m.G5
	if c != a5 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 20102
	a6 = m.G4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, W+125025, b)
	a = m.M
	i = y
e:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if i == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
D:
	a4 = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = a4
	goto q
E:
	if k == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	f = m.Env.PySet_New(m, w)
	a = m.M
	if f == w {
		goto c
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	aY = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[239])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if T == R {
		goto D
	}
	a0 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = a0
	goto q
o:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	h = v
	goto i
p:
	I = 0
	aT = m.G1
	aU = Fn11665(m, l3, l1+l2<<2, b+72, I, b+80, l2, G, aT+14634, I)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU < I {
		goto E
	}
	if l2 != 0 {
		h = k
		goto i
	}
	if k != 0 {
		h = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 14634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 125320
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, b+48)
	a = m.M
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto p
C:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G16
	ba = m.G1
	if X == a9 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[240])))
	bb = m.G35
	if X != bb {
		goto I
	}
H:
	Z = m.Env.PyDict_Size(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto J
	}
	r = c
	L = Z
	N = 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		i = y
		goto e
	}
	o = r
	ah = L
	ai = N
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	d = B
	e = B
u:
	bf = Fn11696(m, o, ah, b+92, b+84, b+88, ai)
	a = m.M
	switch bf + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e == an {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&16 == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto v
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	n = bj
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		q = g
		C = p
		goto l
	}
	ar = Fn11685(m, n, p)
	a = m.M
	if ar < 0 {
		q = g
		C = p
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	if ar == au {
		d = g
		e = p
		goto u
	}
	bl = m.Env.PySet_Add(m, f, g)
	a = m.M
	if bl == 0 {
		d = g
		e = p
		goto u
	}
	q = g
	C = p
l:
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
	s = C
O:
	if s == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	i = o
	goto e
y:
	o = l
	ah = 0
	ai = ac
	goto K
I:
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = 0
	l = m.Env.PyObject_VectorcallMethod(m, Y, b+72, int32(-2147483647), ac)
	a = m.M
	if l != 0 {
		goto Q
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	i = ad
	goto e
J:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + ab
	r = c
	L = Z
	N = ab
	goto s
f:
	r = z
	L = A
	N = 0
	goto s
P:
	be = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = be
	A = 0
	goto f
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = m.G13
	if ae == bc {
		goto y
	}
	bd = m.G14
	if ae == bd {
		goto y
	}
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	K = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		z = J
		A = K
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		z = J
		A = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = J
	A = K
	goto f
L:
	if d == 0 {
		s = e
		goto O
	}
	q = d
	C = e
	goto l
M:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if d == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if e != 0 {
		goto R
	}
	j = f
	goto b
v:
	bk = m.Env.PyObject_GetAttr(m, h, g)
	a = m.M
	n = bk
	goto N
R:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(az <= 1073741823) {
		j = f
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = f
	goto b
}
