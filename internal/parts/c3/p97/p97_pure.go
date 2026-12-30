//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p96"
	"unsafe"
)

func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 57394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+88888, b)
	a = m.M
a:
	be = m.G1
	Fn363(m, be+57358, 1013, be+1587)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn363(m, a9+57358, B, a9+1587)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 1016
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn363(m, aU+57358, 1015, aU+1587)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 1015
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 1016
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G26
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn705(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn574(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+57394)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 57394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 89434
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+88888, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G10
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 1016
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G26
	if X != bx {
		goto W
	}
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 1016
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G27
	if X == bB {
		bC = m.G27
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn572(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn706(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G10
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn687(m, b+64, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G26
	if ac != bW {
		goto ac
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G27
	if ac == b0 {
		b1 = m.G27
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[4])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn363(m, aT+57358, 1015, aT+1587)
	a = m.M
	goto s
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, br, b, bs, R, S, ao, bt, bu, n, C, bv, bw, bx, D, ap int32
	var d, aq, by, bz, ar, E, bA, bB, bC, as, at, t, bD, T, o, bE int32
	var au, U, av, V, aw, bF, W, h, i, X, bG, Y, ax, F, ay, az int32
	var aA, aB, aC, aD, Z, aE, bH, c, bI, p, bJ, f, bK, bL, bM, u int32
	var aa, ab, aF, aG, ac, ad, aH, ae, bN, af, aI, bO, aJ, ag, aK, ah int32
	var ai, aL, aM, aj, aN, bP, e, G, bQ, bR, aO, H, bS, ak, bT, v int32
	var aP, aQ, bU, bV, bW, aR, j, bX, aS, bY, aT, bZ, b0, k, w, aU int32
	var aV, b1, b2, x, y, aW, aX, al, am, aY, aZ, l, I, q, J, a0 int32
	var z, a1, a2, a3, a4, A, a5, a6, a7, g, r, a8, K, a9, ba, bb int32
	var bc, bd, be, L, bf, bg, N, bh, bi, O, bj, bk, bl, bm, bn, b3 int32
	var s, P, Q, bo, bp, bq, B int32
	var b4 int64
	_, _ = bx, bC
	an = 0
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bs = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == an {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 23122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 89434
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+88888, b)
	a = m.M
b:
	bq = m.G1
	Fn1227(m, bq+23099, 252, bq+1069)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
v:
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		B = Q
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		B = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	goto d
D:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = bD
E:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto F
	}
	bE = m.G5
	if o != bE {
		goto G
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if au != 0 {
		T = au
		goto E
	}
	U = 0
	W = U
	h = U
	i = U
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bG = m.G9
	Y = Fn1223(m, bG, b+60, -2147483647)
	a = m.M
	if Y == X {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = W
	if F == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		s = d
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		s = d
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		s = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = d
e:
	if s == 0 {
		B = Y
		goto d
	}
	P = s
	Q = Y
	goto v
J:
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+87)))
	if bz&32 == aq {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
K:
	P = d
	Q = d
	goto v
t:
	if l2 != 1 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	d = D
	goto i
u:
	bt = m.G1
	bu = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, R, bt+23122)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto J
	}
	if l2 != 0 {
		d = n
		goto i
	}
	if n != 0 {
		d = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 23122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 89434
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+88888, b+32)
	a = m.M
	goto b
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto u
G:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
O:
	bF = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	W = o
	h = V
	i = bF
	goto H
I:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if aE == Z {
		c = X
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c = bH
P:
	bI = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = m.G38
	if c == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if c == f {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if -1 < bL {
		goto w
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bM&64 == 0 {
		goto w
	}
	if p == 0 {
		goto Q
	}
	u = 1
	if c == p {
		e = u
		goto a
	}
	if c == f {
		e = u
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aa != 0 {
		goto R
	}
	ab = c
S:
	if ab == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if aF != p {
		ab = aF
		goto S
	}
	e = u
a:
	G = e
j:
	aO = G
U:
	if aO != 0 {
		goto f
	}
	g = 0
	r = 257
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = W
	if K == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bn = m.G1
	Fn1227(m, bn+23099, r, bn+1069)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = b3
	goto e
f:
	H = m.G1
	Fn1227(m, H+23099, 257, H+1069)
	a = m.M
	Fn1364(m, t, b+76, b+72, b+68)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	bT = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, ak, bT)
	a = m.M
	if v == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		j = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	j = v
x:
	bX = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aT == 0 {
		goto W
	}
	bZ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	k = bZ
X:
	w = 259
	if k == 0 {
		g = j
		r = w
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = m.G28
	if b1 == b2 {
		goto Y
	}
	l = 0
	I = b + 60
	q = k
	J = -2147483648
r:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	z = Fn1223(m, q, I, J)
	a = m.M
	if l == a0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	A = 0
	if z == A {
		g = A
		r = w
		goto c
	}
	a5 = 0
	Fn1264(m, z, a5, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		g = A
		r = w
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		g = A
		r = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	r = w
	goto c
w:
	bQ = m.Env.PyErr_GivenExceptionMatches(m, c, p)
	a = m.M
	if bQ != 0 {
		goto f
	}
	bR = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aO = bR
	goto U
Q:
	aJ = 1
	if c == f {
		e = aJ
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ag == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 1 <= aK {
		goto aa
	}
	G = 0
	goto j
T:
	bN = m.G18
	if p == bN {
		e = u
		goto a
	}
	af = c
ab:
	if af == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if aI != f {
		af = aI
		goto ab
	}
	e = u
	goto a
R:
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if !(1 <= aG) {
		G = 0
		goto j
	}
	ac = aa + 16
	ad = aG + -1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(aH == p) | base.B2i32(aH == f)
	if ae != 0 {
		e = ae
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto ad
	}
	e = ae
	goto a
ac:
	bO = m.G18
	G = base.B2i32(f == bO)
	goto j
Z:
	aj = c
ae:
	if aj == 0 {
		goto af
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if aN != f {
		aj = aN
		goto ae
	}
	e = aJ
	goto a
aa:
	ah = ag + 16
	ai = aK + -1
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	aM = base.B2i32(aL == f)
	if aL == f {
		e = aM
		goto a
	}
	if ai != 0 {
		ah = ah + 4
		ai = ai + -1
		goto ag
	}
	e = aM
	goto a
af:
	bP = m.G18
	e = base.B2i32(f == bP)
	goto a
A:
	g = 0
	r = 259
	goto c
V:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto ah
	}
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aQ, bV)
	a = m.M
	if bW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aR = Fn1230(m, ak)
	a = m.M
	if aR == 0 {
		goto A
	}
	j = aR
	goto x
W:
	b0 = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	k = b0
	goto X
Y:
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
aj:
	al = 1
	am = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		l = y
		I = am
		q = x
		J = al
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		l = y
		I = am
		q = x
		J = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = y
	I = am
	q = x
	J = al
	goto r
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, B, C, K, aM, aN, h, t, aO, aP, aQ, u, L int32
	var d, N, aR, D, aS, o, O, v, aT, aU, aV, P, Q, R, aW, aX int32
	var aY, S, T, g, U, w, V, W, X, Y, aZ, E, a0, p, Z, aa int32
	var a1, a2, a3, ab, ac, ad, e, a4, ae, a5, af, a6, a7, f, x, ag int32
	var a8, a9, k, i, ah, ai, aj, ak, ba, al, F, bb, am, j, an, q int32
	var r, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG, aH, y, z, c, aI, G, bc, A, H, I int32
	var aJ, n int32
	var bd int64
	_, _ = aQ, aV
	J = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aL = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == J {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+88888, b)
	a = m.M
b:
	T = m.G1
	Fn1227(m, T+23987, 467, T+1069)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
l:
	if 1073741823 < I {
		n = A
		goto c
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		n = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = A
	goto c
a:
	aI = m.G1
	Fn1227(m, aI+23987, c, aI+1069)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		goto v
	}
	n = 0
	goto c
f:
	U = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == -1 {
		goto w
	}
	if 1073741823 < w {
		goto m
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if U == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		n = d
		goto c
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	A = d
	H = d
	I = X
	goto l
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto z
	}
	c = 468
	goto a
A:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, D, aS)
	a = m.M
	if o == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	g = o
	goto f
j:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto g
k:
	aM = m.G1
	aN = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+24010)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto A
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 24010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+88888, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	S = Fn1230(m, D)
	a = m.M
	if S != 0 {
		g = S
		goto f
	}
	c = 468
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
h:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	f = a6
E:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G28
	if a8 != a9 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
H:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	if al == 0 {
		goto J
	}
	j = al
	an = b + 56
	q = k
	r = i
	ao = 1
K:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	s = m.Env.PyObject_Vectorcall(m, q, an, ao, j)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 471
	if s == 0 {
		c = aw
		goto a
	}
	ax = 0
	Fn1264(m, s, ax, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		c = aw
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = 471
	if az == 0 {
		y = aA
		z = s
		goto d
	}
	c = aA
	goto a
w:
	if w <= 1073741823 {
		goto M
	}
	c = 468
	goto a
x:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		e = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	e = p
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto s
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, aa, a2)
	a = m.M
	if a3 != 0 {
		goto O
	}
	c = 471
	goto a
s:
	ab = Fn1230(m, E)
	a = m.M
	if ab != 0 {
		e = ab
		goto h
	}
	c = 471
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 468
	if ac == 0 {
		y = ad
		z = g
		goto d
	}
	c = ad
	goto a
D:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	f = a7
	goto E
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto P
	}
	c = 471
	goto a
Q:
	l = f
	goto e
F:
	if x <= 1073741823 {
		goto R
	}
	c = 471
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto S
	}
	l = k
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	if am == F {
		goto Q
	}
	j = am
	an = b + 60
	q = f
	r = F
	ao = -2147483648
	goto K
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
R:
	aD = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 471
	if aD == 0 {
		y = aE
		z = e
		goto d
	}
	c = aE
	goto a
P:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 471
	if aG != 0 {
		c = aH
		goto a
	}
	y = aH
	z = l
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 0
	H = G
	I = bc
	goto l
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68321, 60, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68321, 61, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68106, 67, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68106, 68, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[21])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68053, 74, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68053, 75, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68374, 81, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68374, 82, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68267, 88, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68267, 89, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68213, 95, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68213, 96, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn1734(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+68419)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+88888, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn1693(m, aY+68159, 102, aY+1498)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+36336)
	a = m.M
b:
	aL = m.G1
	Fn1693(m, aL+68159, 103, aL+1498)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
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
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+9520)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+36487)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn1923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, E, F, G, R, H, S, I, a2, a3, T, a4, U, a5 int32
	var V, k, W, a6, X, a7, Y, l, Z, a8, aa, a9, ab, n, ba, J int32
	var bb, K, ac, L, ad, bc, g, bd, ae, be, af, bf, o, p, bg, bh int32
	var bi, q, r, s, ag, bj, bk, bl, N, bm, h, ah, ai, bn, bo, bp int32
	var aj, d, bq, br, O, P, ak, al, am, an, e, c, ao, ap, aq, bs int32
	var f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, aO, y int32
	var bt, bu, bv, z, aP, aQ, A, aR, aS, B, aT, aU, C, aV, aW, D int32
	var aX, aY, aZ, j int32
	var a0, bw, bx, by int64
	_, _ = bi, bv
	Q = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	E = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	if l3 == Q {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+88888, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aZ = m.G1
	Fn1783(m, aZ+56504, 524, aZ+2303)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 56530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+88888, b+32)
	a = m.M
	goto e
d:
	ag = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bl, N, bm)
	a = m.M
	if h == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	d = h
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G28
	if bq == br {
		goto B
	}
	e = d
	c = 0
	ao = b + 96 | 4
	ap = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	f = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	if f == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
E:
	as = m.Env.PyObject_Vectorcall(m, e, ao, ap, f)
	a = m.M
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if as == 0 {
		goto a
	}
	i = as
F:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		j = i
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		j = i
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = i
	goto c
p:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bc = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g < 1073741824 {
		goto I
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
J:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
w:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	q = o
	r = o
	s = o
	goto d
q:
	I = 0
	a2 = m.G1
	a3 = Fn1888(m, l3, l1+l2<<2, b+96, I, b+64, l2, F, a2+56530, I)
	a = m.M
	if a3 < I {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		k = T
		goto K
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto L
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	k = V
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		l = W
		goto M
	}
	a6 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
N:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	l = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		n = Z
		goto O
	}
	a8 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	n = ab
O:
	if 1 < uint32(l2) {
		q = k
		r = n
		s = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ba == 0 {
		aO = l2
		goto s
	}
	J = l2 + 1
	if J == 2 {
		q = k
		r = n
		s = l
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bb == 0 {
		aO = J
		goto s
	}
	q = k
	r = n
	s = l
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto q
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto r
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if 1073741821 < g {
		goto w
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = g + 3
	goto w
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if g != 1073741823 {
		goto S
	}
	goto J
a:
	aD = m.G1
	Fn1783(m, aD+56504, 541, aD+2303)
	a = m.M
	i = 0
	goto F
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn1799(m, N)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto t
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	e = O
	c = P
	ao = b + 96
	ap = 1
	goto C
D:
	if c == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, E, F, G, R, H, S, I, a2, a3, T, a4, U, a5 int32
	var V, k, W, a6, X, a7, Y, l, Z, a8, aa, a9, ab, n, ba, J int32
	var bb, K, ac, L, ad, bc, g, bd, ae, be, af, bf, o, p, bg, bh int32
	var bi, q, r, s, ag, bj, bk, bl, N, bm, h, ah, ai, bn, bo, bp int32
	var aj, d, bq, br, O, P, ak, al, am, an, e, c, ao, ap, aq, bs int32
	var f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, aO, y int32
	var bt, bu, bv, z, aP, aQ, A, aR, aS, B, aT, aU, C, aV, aW, D int32
	var aX, aY, aZ, j int32
	var a0, bw, bx, by int64
	_, _ = bi, bv
	Q = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	E = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	if l3 == Q {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61014
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+88888, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aZ = m.G1
	Fn1783(m, aZ+60988, 3424, aZ+2303)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 61014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+88888, b+32)
	a = m.M
	goto e
d:
	ag = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bl, N, bm)
	a = m.M
	if h == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	d = h
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G28
	if bq == br {
		goto B
	}
	e = d
	c = 0
	ao = b + 96 | 4
	ap = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	f = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[38])))
	if f == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
E:
	as = m.Env.PyObject_Vectorcall(m, e, ao, ap, f)
	a = m.M
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if as == 0 {
		goto a
	}
	i = as
F:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		j = i
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		j = i
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = i
	goto c
p:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bc = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g < 1073741824 {
		goto I
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
J:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
w:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	q = o
	r = o
	s = o
	goto d
q:
	I = 0
	a2 = m.G1
	a3 = Fn1888(m, l3, l1+l2<<2, b+96, I, b+64, l2, F, a2+61014, I)
	a = m.M
	if a3 < I {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		k = T
		goto K
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto L
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	k = V
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		l = W
		goto M
	}
	a6 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
N:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	l = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		n = Z
		goto O
	}
	a8 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	n = ab
O:
	if 1 < uint32(l2) {
		q = k
		r = n
		s = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ba == 0 {
		aO = l2
		goto s
	}
	J = l2 + 1
	if J == 2 {
		q = k
		r = n
		s = l
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bb == 0 {
		aO = J
		goto s
	}
	q = k
	r = n
	s = l
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto q
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto r
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if 1073741821 < g {
		goto w
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = g + 3
	goto w
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if g != 1073741823 {
		goto S
	}
	goto J
a:
	aD = m.G1
	Fn1783(m, aD+60988, 3462, aD+2303)
	a = m.M
	i = 0
	goto F
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn1799(m, N)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto t
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	e = O
	c = P
	ao = b + 96
	ap = 1
	goto C
D:
	if c == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, b, V, k, B, W, C, X, a2, a3, D, Y, E, F, G int32
	var H, Z, I, aa, J, a4, ab, ac, ad, K, ae, a5, L, af, ag, a6 int32
	var ah, a7, l, ai, n, aj, N, O, ak, a8, al, am, P, e, f, a9 int32
	var ba, bb, bc, an, Q, ao, R, ap, bd, o, aq, h, d, be, bf, bg int32
	var p, bh, bi, bj, q, ar, bk, as, at, r, S, bl, bm, bn, au, av int32
	var bo, bp, c, aw, ax, ay, az, bq, br, s, aA, T, aB, aC, aD, aE int32
	var aF, bs, aG, bt, aH, bu, bv, aI, aJ, aK, aL, t, aM, g, u, aN int32
	var aO, v, aP, aQ, w, aR, aS, i, x, bw, bx, by, aT, bz, bA, bB int32
	var y, aU, aV, z, aW, aX, A, aY, aZ, a0, j int32
	var bC, bD int64
	_, _, _ = bj, by, bB
	U = 0
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	V = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == U {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, p+88888, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a0 = m.G1
	Fn2137(m, a0+64626, 10, a0+1244)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT + 68419
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, aT+89390, b+64)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, x+88888, b+32)
	a = m.M
	goto a
v:
	i = e + 2
	goto b
w:
	i = e + 3
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		j = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		j = g
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = g
	goto d
e:
	aM = m.G1
	Fn2137(m, aM+64626, t, aM+1244)
	a = m.M
	g = 0
	goto i
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	as = b + 84
	at = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	if S != bl {
		goto z
	}
	au = 24
A:
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == 0 {
		goto p
	}
	bo = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, as, -2147483646, 0)
	a = m.M
	c = bo
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ay = 11
	if c == 0 {
		t = ay
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	T = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aC = T
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB
D:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if s == 0 {
		t = ay
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bs = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if aH == 0 {
		goto E
	}
	bu = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, q, aG, h)
	a = m.M
	aI = bu
F:
	if 0 <= aI {
		goto G
	}
	t = 12
	goto e
H:
	if ad != -1 {
		goto u
	}
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+36336)
	a = m.M
	t = 11
	goto e
m:
	if l2 != 2 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bd = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[45])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	h = o
	goto f
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&4 == 0 {
		goto L
	}
	D = l2 << 2
	Y = l1 + D
	E = b + 80 + D
	F = 0
M:
	G = F << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+G)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		goto N
	}
	I = E + 4
	aa = Z
	J = b + 96 + D
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a4 == H {
		goto P
	}
	ab = 4
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if ac != 0 {
		I = I + ab
		aa = ac
		J = J + ab
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ad = Fn2177(m, H, b+80, E, b+108)
	a = m.M
	if ad != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(Y+G)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+a5<<2))) = K
R:
	ag = F + 1
	if ag != k {
		F = ag
		goto M
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		n = ah
		goto T
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[45])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	n = l
T:
	if 1 < l2 {
		h = n
		goto f
	}
	aj = (2 - l2) & 3
	if aj == 0 {
		P = l2
		goto V
	}
	N = l2
	O = b + 96 + l2<<2
	ak = aj
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a8 == 0 {
		i = N
		goto b
	}
	al = N + 1
	am = ak + -1
	if am != 0 {
		N = al
		O = O + 4
		ak = am
		goto W
	}
	P = al
V:
	if uint32(l2+1) < 3 {
		h = n
		goto f
	}
	e = P
	f = b + 96 + P<<2
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 == 0 {
		i = e
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ba != 0 {
		goto Y
	}
	i = e + 1
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto o
L:
	a6 = Fn2178(m, l3, b+80, b+96, l2, k)
	a = m.M
	if a6 < 0 {
		goto a
	}
	goto S
P:
	L = *(*int32)(unsafe.Add(a, uint32(Y+G)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	goto R
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bb == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bc == 0 {
		goto w
	}
	an = e + 4
	if an != 2 {
		e = an
		f = f + 16
		goto X
	}
	h = n
	goto f
p:
	bp = m.Env.PyObject_VectorcallDict(m, r, as, int32(-2147483646), int32(0))
	a = m.M
	c = bp
	goto B
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)+28))
	au = bn
	goto A
E:
	bv = m.Env.PyObject_SetAttr(m, q, aG, h)
	a = m.M
	aI = bv
	goto F
G:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		g = aJ
		goto i
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	g = aL
	goto i
}
func Fn2608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, y, a0, z, A, L, B, N, C, O, D, P, a1, a2, Q int32
	var a3, R, a4, S, l, a5, a6, T, a7, a8, a9, E, ba, U, F, V int32
	var W, n, X, Y, G, H, Z, I, aa, bb, ab, bc, ac, J, bd, ad int32
	var be, bf, j, bg, ae, af, bh, bi, bj, g, bk, ag, e, f, bl, ah int32
	var bm, bn, c, o, bo, bp, ai, p, aj, bq, br, bs, ak, q, al, am int32
	var bt, an, ao, ap, aq, bu, ar, bv, as, bw, bx, d, at, au, av, by int32
	var bz, r, aw, K, ax, ay, az, aA, aB, aC, aD, aE, h, aF, i, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO, t, bA, bB, bC, u, aP, aQ int32
	var v, aR, aS, w, aT, aU, x, aV, aW, aX, k int32
	var aY, bD, bE int64
	_, _, _ = bg, bj, bC
	aZ = m.G0
	b = aZ - 112
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4289
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ae = j + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto E
	}
	af = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, j+88888, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aX = m.G1
	Fn2503(m, aX+4252, 329, aX+2152)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, t+88888, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	o = 335
	if c == 0 {
		h = o
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G20
	if bo != bp {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai <= p {
		goto r
	}
	if p <= ai>>1 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bq+p<<2))) = e
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[51])))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto K
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = bw
L:
	at = 336
	if d == 0 {
		h = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
M:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto j
	}
	K = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ay = K
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax
N:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if r == 0 {
		h = at
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		i = aC
		goto u
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	i = aE
u:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = i
	goto d
l:
	U = 1
	switch l2 + -2 {
	case 0:
		Y = U
		G = 0
		goto x
	case 1:
		W = U
		goto y
	case 2:
		goto O
	default:
		goto B
	}
m:
	a1 = m.G1
	a2 = Fn2558(m, l3, l1+l2<<2, b+64, b+96, l2, z, a1+4289)
	a = m.M
	if a2 < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		l = Q
		goto P
	}
	a3 = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < R {
		goto Q
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = R + 1
Q:
	S = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	l = S
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 != 0 {
		goto R
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto S
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
S:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
R:
	if 1 < uint32(l2) {
		g = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aO = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		g = l
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if ba == 0 {
		aO = E
		goto q
	}
	g = l
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto n
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto p
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto Z
	}
	bb = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto aa
	}
	bc = m.G11
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
aa:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	J = ac
Z:
	if Y == 0 {
		g = J
		goto b
	}
	bd = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ad {
		goto ab
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ad + 1
ab:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	g = J
	goto b
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	Y = W
	G = n
	goto x
O:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	W = 0
	goto y
C:
	ae = j + 5029
	goto D
E:
	af = 2
	goto F
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
a:
	aF = m.G1
	Fn2503(m, aF+4252, h, aF+2152)
	a = m.M
	i = 0
	goto u
z:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		h = o
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = o
	goto a
r:
	bt = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= bt {
		goto e
	}
	goto z
I:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), ak)
	a = m.M
	if q == ak {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
K:
	bx = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = bx
	goto L
}
func Fn3463(m *base.Module) int32 {
	a := m.M
	var aI, b, t, aJ, u, i, aK, v, w, aL, x, y, aM, z, A, aN int32
	var B, j, aO, aP, C, D, aQ, E, F, aR, G, H, I, J, aS, K int32
	var c, aT, aU, aV, aW, aX, aY, aZ, a0, L, e, a1, a2, a3, N, O int32
	var a4, P, Q, R, k, a5, a6, S, T, a7, U, V, a8, W, l, a9 int32
	var ba, X, Y, Z, bb, aa, bc, ab, ac, ad, ae, bd, af, f, be, bf int32
	var bg, ag, ah, bh, ai, bi, bj, aj, ak, al, g, n, bk, am, an, h int32
	var ao, ap, aq, bl, ar, bm, as, o, bn, bo, at, p, bp, bq, au, q int32
	var br, bs, av, r, bt, bu, aw, bv, ax, bw, ay, d, az, aA, aB, aC int32
	var aD, s, bx, by, aE, aF, bz, aG, aH int32
	var bA, bB, bC, bD, bE, bF, bG int64
	aI = m.G0
	b = aI - 32
	m.G0 = b
	t = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bA = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	v = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bB, int64(32))
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	L = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bC, int64(32))
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bD, int64(32))
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97]))) = Z
	if Z == 0 {
		goto a
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[103]))) = af
	if af == 0 {
		goto a
	}
	f = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	ag = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109]))) = ai
	if ai == 0 {
		goto a
	}
	bi = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[110]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[112]))) = al
	if al == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = an
	if an == 0 {
		goto a
	}
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115]))) = aq
	if aq == 0 {
		goto a
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	as = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[117]))) = as
	if as == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	at = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = at
	if at == 0 {
		goto a
	}
	p = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = av
	if av == 0 {
		goto a
	}
	r = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))) = aw
	if aw == 0 {
		goto a
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[126]))) = ay
	if ay == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[127]))) = aB
	if aB == 0 {
		goto a
	}
	aC = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	aD = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[129]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	aE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[133]))) = aG
	if aG != 0 {
		aH = 0
		goto b
	}
a:
	aH = -1
b:
	m.G0 = b + 32
	return aH
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bh, b, bi, N, O, Y, bj, Z, bk, l, y, bl, bm, bn, z int32
	var aa, P, ab, bo, Q, bp, s, ac, A, bq, br, bs, ad, ae, af, bt int32
	var bu, bv, ag, d, bw, bx, R, S, ah, ai, aj, ak, o, t, al, am int32
	var an, g, ao, ap, aq, ar, as, by, T, bz, u, at, au, bA, bB, bC int32
	var av, e, bD, aw, bE, ax, bF, bG, h, ay, az, aA, bH, U, bI, v int32
	var aB, aC, bJ, bK, bL, aD, f, bM, aE, bN, aF, bO, bP, B, C, aG int32
	var aH, aI, c, aJ, aK, bQ, bR, bS, aL, aM, aN, bT, aO, bU, aP, bV int32
	var bW, n, aQ, aR, aS, aT, bX, bY, w, aU, aV, aW, aX, aY, D, E int32
	var F, aZ, a0, a1, a2, a3, a4, p, q, r, G, H, I, a5, a6, J int32
	var K, a7, V, W, a8, a9, i, j, ba, bb, bc, bd, k, L, be, bf int32
	var bg, x int32
	var bZ int64
	_, _ = bn, bs
	X = 0
	bh = m.G0
	b = bh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bi = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == X {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 51697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+88888, b)
	a = m.M
a:
	bg = m.G1
	Fn3477(m, bg+51690, 962, bg+1979)
	a = m.M
	x = 0
e:
	m.G0 = b + 64
	return x
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		x = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		x = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = k
	goto e
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	i = a9
	j = 0
	goto c
g:
	a8 = m.G1
	Fn3477(m, a8+51690, W, a8+1979)
	a = m.M
	a9 = V
	goto o
p:
	V = 0
	W = 964
	goto g
f:
	a7 = m.G1
	Fn3477(m, a7+51690, K, a7+1979)
	a = m.M
	a9 = J
	goto o
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		J = G
		K = I
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		J = G
		K = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = G
	K = I
	goto f
r:
	G = 0
	H = h
	I = 964
	goto q
d:
	if q == 0 {
		J = p
		K = r
		goto f
	}
	G = p
	H = q
	I = r
	goto q
s:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	p = a1
	q = a3
	r = a4
	goto d
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		p = c
		q = E
		r = F
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		p = c
		q = E
		r = F
		goto d
	}
	a1 = c
	a2 = D
	a3 = E
	a4 = F
	goto s
h:
	aY = m.G1
	Fn3477(m, aY+51690, 963, aY+1979)
	a = m.M
	k = 0
	goto b
i:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G28
	if bw == bx {
		goto D
	}
	o = 0
	t = d
	al = b + 60
	am = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	an = 0
	g = Fn3502(m, t, al, am, an)
	a = m.M
	if o == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if g == 0 {
		goto h
	}
	as = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, by, T, bz)
	a = m.M
	if u == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	e = u
v:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[137])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto G
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	h = bF
H:
	if h == 0 {
		C = e
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[135])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	bI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, U, bI)
	a = m.M
	if v == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	f = v
x:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[138])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto K
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	B = bO
L:
	if B != 0 {
		goto M
	}
	C = f
I:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG <= 1073741823 {
		goto N
	}
	p = 0
	q = h
	r = 964
	goto d
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto P
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, af, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ag = Fn3501(m, Q)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = ag
	goto i
Q:
	if l == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	ab = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[135])))
	Q = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bo, Q, bp)
	a = m.M
	if s == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
	goto i
l:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	P = z
	goto k
m:
	bj = m.G1
	Z = 0
	bk = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, N, bj+51697, Z)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bk < Z {
		goto Q
	}
	if l2 != 0 {
		P = l
		goto k
	}
	if l != 0 {
		P = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 51697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+88888, b+32)
	a = m.M
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	o = S
	t = R
	al = b + 56
	am = 2
	goto E
F:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, au, bB)
	a = m.M
	if bC == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	av = Fn3501(m, T)
	a = m.M
	if av == 0 {
		goto p
	}
	e = av
	goto v
G:
	bG = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	h = bG
	goto H
N:
	aV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	aW = 0
	aX = 964
	if aV != 0 {
		p = aW
		q = h
		r = aX
		goto d
	}
	a1 = aW
	a2 = C
	a3 = h
	a4 = aX
	goto s
M:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c = m.Env.PyList_New(m, int32(2))
	a = m.M
	if c != 0 {
		goto W
	}
	D = B
	E = h
	F = 964
	goto t
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto X
	}
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aC, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aD = Fn3501(m, U)
	a = m.M
	if aD == 0 {
		goto r
	}
	f = aD
	goto x
K:
	bP = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	B = bP
	goto L
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h
	aK = 965
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
	bS = m.Env.PyObject_HasAttrWithError(m, g, bR)
	a = m.M
	switch bS + 1 {
	case 0:
		V = c
		W = aK
		goto g
	case 1:
		goto Y
	default:
	}
	bT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[139])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aP == 0 {
		goto Z
	}
	bV = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	n = bV
aa:
	if n == 0 {
		V = c
		W = aK
		goto g
	}
	aQ = 0
	aR = m.Env.PySequence_Contains(m, c, n)
	a = m.M
	if aQ <= aR {
		goto ab
	}
	D = n
	E = aQ
	F = 965
	goto t
Y:
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		i = c
		j = aL
		goto c
	}
	aN = m.G12
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	i = c
	j = aN
	goto c
Z:
	bW = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	n = bW
	goto aa
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bX = m.G12
	bY = m.G11
	if aR == 1 {
		goto ac
	}
	w = bX
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = c
		j = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	i = c
	j = w
	goto c
ac:
	w = bY
	goto ad
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, E, a7, n, Y, F, Z, G, aa, H, ab, I, ac, J, a8 int32
	var a9, K, ad, L, ae, N, af, O, ag, o, ba, bb, bc, P, bd, be int32
	var ah, ai, Q, aj, R, bf, ak, al, S, f, g, bg, bh, bi, bj, am int32
	var an, ao, p, T, U, V, W, ap, bk, aq, ar, h, bl, bm, as, at int32
	var au, av, d, aw, ax, ay, az, i, q, r, s, t, bn, c, bo, aA int32
	var u, aB, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, aM, e, v int32
	var aN, aO, w, aP, aQ, x, aR, aS, y, aT, aU, k, z, bp, bq, br int32
	var A, aV, aW, B, aX, aY, C, aZ, a0, D, a1, a2, a3, l int32
	var a4, bs, bt, X, a5 int64
	_, _, _ = bc, bl, br
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	E = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, o+88888, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a3 = m.G1
	Fn4298(m, a3+79343, 92, a3+1355)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+88888, b+32)
	a = m.M
	goto b
B:
	k = g + 2
	goto a
C:
	k = g + 3
	goto a
e:
	ao = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[143])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	if ap < 1 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bk != 24 {
		goto r
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144]))) = ar
	h = *(*int32)(unsafe.Add(a, uint32(aq+792868+ar<<2)+800))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	bl = m.Env.PyObject_Init(m, h, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
H:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	c = m.Env.X_PyObject_GC_New(m, bn)
	a = m.M
	if c == 0 {
		j = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bo = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo + 2258
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
I:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		e = c
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG == 0 {
		aL = c
		aM = d
		goto w
	}
	e = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		l = e
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = e
	goto d
x:
	ah = 0
	ai = (ah - l2) & 3
	if ai == ah {
		S = l2
		goto J
	}
	Q = b + 96 + l2<<2
	aj = ai
	R = l2
K:
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bf == 0 {
		k = R
		goto a
	}
	ak = R + 1
	al = aj + -1
	if al != 0 {
		Q = Q + 4
		aj = al
		R = ak
		goto K
	}
	S = ak
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + S<<2
	g = S
L:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg == 0 {
		k = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bh != 0 {
		goto M
	}
	k = g + 1
	goto a
y:
	P = 0
	bd = m.G1
	be = Fn4385(m, l3, Y, b+64, P, b+96, l2, n, bd+79869, P)
	a = m.M
	if be < P {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = 0
	a8 = m.G1
	a9 = Fn4385(m, l3, Y, b+64, J, b+96, l2, n, a8+79869, J)
	a = m.M
	if a9 < J {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
M:
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bi == 0 {
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bj == 0 {
		goto C
	}
	am = 4
	an = g + am
	if an != am {
		f = f + 16
		g = an
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	e = aL
	goto f
j:
	aH = m.G1
	Fn4298(m, aH+79343, 92, aH+1355)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		e = 0
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	aK = 0
	if aJ != 0 {
		e = aK
		goto f
	}
	aL = aK
	aM = j
	goto w
r:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+152))
	as = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if as != 0 {
		d = as
		goto D
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto j
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto j
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a0, b, a1, D, E, R, a2, a3, h, q, a4, a5, a6, r, S int32
	var c, T, l, a7, F, i, a8, U, G, s, a9, ba, bb, V, W, X int32
	var H, Y, bc, t, d, e, Z, aa, bd, be, j, ab, ac, bf, ad, u int32
	var ae, af, ag, ah, ai, aj, ak, al, bg, am, bh, v, w, k, g, bi int32
	var an, bj, bk, bl, bm, bn, I, bo, ao, J, ap, bp, aq, K, ar, bq int32
	var br, L, bs, as, at, bt, bu, n, au, av, bv, N, aw, ax, O, ay int32
	var az, P, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, o, p, aK int32
	var y, aL, aM, aN, aO, aP, aQ, z, aR, aS, A, aT, aU, B, aV, aW int32
	var bw, f, aX, aY, aZ, C int32
	var bx int64
	_, _ = a6, bb
	Q = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a1 = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == Q {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 53451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+88888, b)
	a = m.M
b:
	aZ = m.G1
	Fn5010(m, aZ+53429, 60, aZ+1176)
	a = m.M
	C = 0
f:
	m.G0 = b + 80
	return C
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
D:
	aa = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bf = m.G1
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+92))
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	if u == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		f = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		f = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj == 0 {
		aJ = j
		goto v
	}
	f = j
a:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		C = f
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		C = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = f
	goto f
F:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
G:
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
H:
	bc = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	t = i
	d = H
	e = bc
	goto t
I:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = a7
J:
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
		goto K
	}
	a8 = m.G5
	if i != a8 {
		goto F
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if U != 0 {
		F = U
		goto J
	}
	G = 0
	t = G
	d = G
	e = G
	goto t
r:
	if l2 != 1 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
s:
	a2 = m.G1
	a3 = Fn5114(m, l3, l1+l2<<2, b+56, b+52, l2, D, a2+53451)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto i
	}
	if h != 0 {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 53451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+88888, b+32)
	a = m.M
	goto b
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto s
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if y == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bw = m.G1
	Fn5010(m, bw+53429, o, p)
	a = m.M
	f = 0
	goto a
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aJ
	goto a
E:
	ak = 62
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bg = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+88))
	bh = m.G75
	if am == 0 {
		o = ak
		p = bg + 1176
		goto c
	}
	if j != 0 {
		goto N
	}
	v = 62
O:
	if j != 0 {
		goto P
	}
	w = bf + 1176
Q:
	k = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	if k == g {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if an&67108864 == 0 {
		goto R
	}
	bj = Fn5022(m, k, g)
	a = m.M
	L = bj
w:
	if L != 0 {
		goto d
	}
	o = v
	p = w
	goto c
N:
	v = 0
	goto O
P:
	w = 0
	goto Q
d:
	bs = m.G1
	Fn5010(m, bs+53429, v, w)
	a = m.M
	Fn5011(m, l, b+76, b+72, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
S:
	at = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bv = m.G1
	if n != 0 {
		goto T
	}
	o = 64
	p = bv + 1176
	goto c
R:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	if -1 < bl {
		goto e
	}
	if -1 < an {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if bm&1073741824 == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bn&64 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if I == 0 {
		goto U
	}
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= ao {
		goto V
	}
	o = ak
	p = bo + 1176
	goto c
e:
	br = m.Env.PyErr_GivenExceptionMatches(m, k, g)
	a = m.M
	L = br
	goto w
U:
	K = k
W:
	if K == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if ar == g {
		goto d
	}
	K = ar
	goto W
V:
	J = I + 16
	ap = ao
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bp == g {
		goto d
	}
	aq = ap + -1
	if aq != 0 {
		J = J + 4
		ap = aq
		goto Y
	}
	o = v
	p = w
	goto c
X:
	bq = m.G18
	L = base.B2i32(g == bq)
	goto w
T:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	if x == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		f = n
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		f = n
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		f = n
		goto a
	}
	aJ = n
	goto v
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a4, b, B, l, X, C, Y, D, Z, E, aa, F, ab, G, ac int32
	var a5, a6, H, ad, I, ae, J, af, K, ag, L, ah, n, a7, a8, a9 int32
	var ba, bb, ai, N, aj, O, bc, ak, al, P, f, g, bd, be, bf, bg int32
	var am, an, o, Q, R, S, T, U, ao, bh, ap, aq, e, bi, bj, ar int32
	var as, at, au, c, av, aw, ax, ay, az, bk, h, bl, bm, bn, bo, bp int32
	var p, aA, aB, i, aC, aD, aE, aF, aG, aH, d, q, aI, aJ, r, aK int32
	var aL, s, aM, aN, t, aO, aP, u, aQ, aR, j, v, bq, br, bs, w int32
	var aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, a2, k int32
	var a3, bt, bu, bv, V int64
	_, _, _ = a9, bi, bs
	W = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	B = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == W {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, n+88888, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn5422(m, a2+46609, 147, a2+1140)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 46650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+88888, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	an = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[157])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[158])))
	if ao < 1 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bh != 28 {
		goto u
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158]))) = aq
	e = *(*int32)(unsafe.Add(a, uint32(ap+800916+aq<<2)+872))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	bi = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
H:
	bk = m.G2
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	p = Fn5531(m, bl, bk+2903, bm, c, bn, bo, bp)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		d = p
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		k = d
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ai = (1 - l2) & 3
	if ai == 0 {
		P = l2
		goto I
	}
	N = b + 96 + l2<<2
	aj = ai
	O = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc == 0 {
		j = O
		goto a
	}
	ak = O + 1
	al = aj + -1
	if al != 0 {
		N = N + 4
		aj = al
		O = ak
		goto J
	}
	P = ak
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + P<<2
	g = P
K:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		j = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	ba = m.G1
	bb = Fn5522(m, l3, X, b+64, b+96, l2, l, ba+46650)
	a = m.M
	if bb < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a5 = m.G1
	a6 = Fn5522(m, l3, X, b+64, b+96, l2, l, a5+46650)
	a = m.M
	if a6 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto B
	}
	am = g + 4
	if am != 5 {
		f = f + 16
		g = am
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aH
	goto f
k:
	aC = m.G1
	Fn5422(m, aC+46609, 147, aC+1140)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		d = 0
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 0
	if aE != 0 {
		d = aF
		goto f
	}
	aG = i
	aH = aF
	goto v
u:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ar = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto k
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, g, h, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, i, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, j, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, k, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, l int32
	var a2, bq, br, n, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+88888, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn6067(m, a1+79562, 10, a1+854)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 18628
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+88888, b+32)
	a = m.M
	goto b
B:
	k = h + 2
	goto a
C:
	k = h + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[167])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[168])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 40 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[168]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+805076+ap<<2)+424))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	i = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		j = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 3274
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = c
		aK = d
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		l = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		l = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		k = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + R<<2
	h = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be == 0 {
		k = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bf != 0 {
		goto M
	}
	k = h + 1
	goto a
y:
	bb = m.G1
	bc = Fn6155(m, l3, W, b+64, b+96, l2, o, bb+79869)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn6155(m, l3, W, b+64, b+96, l2, o, a6+79869)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = h + ak
	if al != ak {
		g = g + 16
		h = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f = aJ
	goto f
j:
	aF = m.G1
	Fn6067(m, aF+79562, 10, aF+854)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = aI
	aK = j
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, W, a0, w, X, H, Y, I, Z, a1, a2, J, aa, K, ab int32
	var x, a3, a4, a5, a6, a7, ac, L, N, ad, a8, ae, af, O, i, j int32
	var a9, ba, bb, bc, ag, d, ah, bd, be, ai, bf, bg, bh, c, P, aj int32
	var bi, l, bj, bk, Q, bl, bm, bn, f, ak, bo, bp, bq, br, bs, R int32
	var al, am, an, bt, n, ao, ap, g, bu, bv, e, aq, bw, bx, ar, by int32
	var bz, bA, h, as, at, bB, bC, au, o, av, aw, bD, bE, S, T, ax int32
	var ay, az, aA, aB, p, U, aC, q, aD, aE, aF, aG, aH, aI, V, r int32
	var aJ, aK, aL, aM, aN, s, t, aO, y, z, A, B, aP, k, C, aQ int32
	var aR, D, aS, aT, u, E, bF, bG, bH, F, aU, aV, G, aW, aX, aY int32
	var v int32
	var bI int64
	_, _ = a5, bH
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto l
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 9139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 18628
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+88888, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aY = m.G1
	Fn6933(m, aY+9108, 118, aY+944)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 9139
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+88888, b+32)
	a = m.M
	goto b
B:
	u = i + 2
	goto a
C:
	u = i + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G9
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176])))
	if ah == bd {
		goto D
	}
	bf = m.G22
	if ah != bf {
		goto E
	}
D:
	bg = Fn7133(m, d, ai)
	a = m.M
	c = bg
F:
	P = 119
	aj = 0
	if c == aj {
		V = P
		goto n
	}
	bi = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[177])))
	bj = m.G5
	if l != bj {
		goto G
	}
	bk = m.G5
	if c != bk {
		goto f
	}
	n = 1
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto H
	}
	g = 120
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[178])))
	e = Fn6925(m, bv)
	a = m.M
	if e == 0 {
		V = g
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G9
	bx = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[179])))
	if aq == bw {
		goto I
	}
	by = m.G22
	if aq != by {
		goto J
	}
I:
	bz = Fn7133(m, d, ar)
	a = m.M
	h = bz
K:
	if h == 0 {
		s = e
		t = g
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
L:
	at = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	au = 0
	o = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if o == 0 {
		y = h
		z = au
		A = e
		B = g
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G28
	if bD == bE {
		goto M
	}
	aB = b + 68
	p = e
	U = 0
	aC = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	q = Fn6937(m, p, aB, aC)
	a = m.M
	Fn6901(m, U)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto O
	}
	V = g
n:
	s = 0
	t = V
h:
	aO = 0
	y = aO
	z = aO
	A = s
	B = t
j:
	Fn6901(m, z)
	a = m.M
	Fn6901(m, A)
	a = m.M
	Fn6901(m, y)
	a = m.M
	aP = m.G1
	Fn6933(m, aP+9108, B, aP+944)
	a = m.M
	k = aj
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		v = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = k
	goto d
u:
	ac = (2 - l2) & 3
	if ac == 0 {
		O = l2
		goto P
	}
	L = l2
	N = b + 56 + l2<<2
	ad = ac
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		u = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		L = ae
		N = N + 4
		ad = af
		goto Q
	}
	O = ae
P:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = O
	j = b + 56 + O<<2
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		u = i
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	u = i + 1
	goto a
y:
	a6 = m.G1
	a7 = Fn7124(m, l3, X, b+64, b+56, l2, w, a6+9139)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto u
l:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	a1 = m.G1
	a2 = Fn7124(m, l3, X, b+64, b+56, l2, w, a1+9139)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto m
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto C
	}
	ag = i + 4
	if ag != 2 {
		i = ag
		j = j + 16
		goto R
	}
	goto e
E:
	bh = m.Env.PyObject_GetItem(m, d, ai)
	a = m.M
	c = bh
	goto F
H:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		k = aL
		goto t
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	k = aN
	goto t
O:
	r = 0
	Fn6970(m, q, r, r)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		s = r
		t = g
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		s = r
		t = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	t = g
	goto h
X:
	bt = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bt != 0)
	goto g
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f != 0 {
		goto Y
	}
	ak = 0
	y = ak
	z = c
	A = ak
	B = P
	goto j
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G27
	if Q == bl {
		goto f
	}
	bm = m.G26
	if Q != bm {
		goto Z
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
Z:
	bn = m.G10
	if Q != bn {
		goto f
	}
	if c != l {
		goto X
	}
	n = 1
	goto g
Y:
	bo = m.G11
	if f == bo {
		goto v
	}
	bp = m.G12
	if f == bp {
		goto v
	}
	bq = m.G5
	if f != bq {
		goto aa
	}
v:
	br = m.G11
	R = base.B2i32(f == br)
ab:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = 0
	if an <= R {
		n = R
		goto g
	}
	y = 0
	z = c
	A = an
	B = P
	goto j
aa:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	R = bs
	goto ab
J:
	bA = m.Env.PyObject_GetItem(m, d, ar)
	a = m.M
	h = bA
	goto K
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aB = b + 64
	p = S
	U = T
	aC = 3
	goto N
}
func Fn7419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, c, bl, d, J, z, l, f, K, L, bm, bn, N, bo, bp, bq int32
	var br, y, O, P, Q, bs, A, bt, s, R, S, bu, bv, bw, T, j int32
	var bx, U, by, V, bz, bA, b, n, W, X, Y, Z, aa, bB, B, bC int32
	var t, ab, ac, bD, bE, bF, ad, k, bG, ae, bH, af, bI, bJ, e, C int32
	var ag, ah, ai, aj, bK, D, bL, u, ak, al, bM, bN, bO, am, o, an int32
	var bP, bQ, v, ao, ap, aq, ar, as, at, bR, bS, g, au, av, aw, ax int32
	var ay, az, bT, bU, bV, bW, aA, aB, aC, aD, aE, aF, bX, aG, bY, aH int32
	var bZ, aI, b0, b1, aJ, aK, aL, aM, aN, w, aO, aP, aQ, E, F, G int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, h, H, i, I, p, q, r int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, x, bi, bj int32
	_ = br
	bk = m.G0
	c = bk - 32
	m.G0 = c
	bl = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[182])))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
J:
	z = 16
	l = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+z)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
L:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G10
	if L == bm {
		goto m
	}
	bn = m.G5
	if f == bn {
		goto m
	}
	N = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 18771
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, N+18399, c)
	a = m.M
	y = 0
	h = y
	H = l
	i = y
	I = 223
	p = f
	q = y
	r = y
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b:
	if h == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	if q == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	if h == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	bg = m.G1
	Fn7350(m, bg+56035, I, bg+2462)
	a = m.M
	bh = 0
	x = H
M:
	if x == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	m.G0 = c + 32
	return bh
p:
	h = aV
	H = f
	i = aW
	I = aX
	p = aY
	q = aZ
	r = 0
	goto n
q:
	aV = aR
	aW = 0
	aX = aS
	aY = aT
	aZ = aU
	goto p
j:
	aR = E
	aS = F
	aT = G
	aU = 0
	goto q
r:
	aQ = 0
	E = aQ
	F = aP
	G = aQ
	goto j
s:
	aP = 224
	goto r
k:
	E = b
	F = n
	G = 0
	goto j
t:
	aO = 0
	aV = b
	aW = e
	aX = n
	aY = aO
	aZ = aO
	goto p
a:
	bh = w
	x = f
	goto M
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		w = aL
		goto a
	}
	aN = m.G12
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	w = aN
	goto a
v:
	bX = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aG {
		goto O
	}
	bY = m.G11
	*(*int32)(unsafe.Add(a, uint32(bY))) = aG + 1
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = m.G11
	if 1073741823 < aH {
		w = bZ
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	b0 = m.G11
	if aI != 0 {
		w = b0
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b1 = m.G11
	w = b1
	goto a
m:
	if l == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	Q = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	bt = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bs, A, bt)
	a = m.M
	if s == 0 {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		j = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	j = s
w:
	bx = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if V == 0 {
		goto Q
	}
	bz = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	b = bz
R:
	n = 224
	if b != 0 {
		goto S
	}
	W = 0
	aR = W
	aS = n
	aT = W
	aU = j
	goto q
P:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto T
	}
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, S, bv)
	a = m.M
	if bw == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	T = Fn7352(m, A)
	a = m.M
	if T == 0 {
		goto s
	}
	j = T
	goto w
Q:
	bA = m.Env.PyObject_GetAttr(m, j, U)
	a = m.M
	b = bA
	goto R
S:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto x
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
U:
	aa = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[183])))
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, B, bC)
	a = m.M
	if t == 0 {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		k = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
	k = t
y:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[185])))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto W
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	e = bI
X:
	if e != 0 {
		goto Y
	}
	C = 0
	h = b
	H = f
	i = C
	I = n
	p = C
	q = C
	r = k
	goto n
V:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Z
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ac, bE)
	a = m.M
	if bF == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ad = Fn7352(m, B)
	a = m.M
	if ad == 0 {
		goto k
	}
	k = ad
	goto y
W:
	bJ = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	e = bJ
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto z
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
aa:
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[186])))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bK, D, bL)
	a = m.M
	if u == 0 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		o = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
	o = u
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	an = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	v = m.Env.PyObject_VectorcallMethod(m, bQ, c+16, int32(-2147483644), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto C
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto D
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	g = m.Env.PyObject_VectorcallMethod(m, bS, c+16, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto E
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
E:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto F
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto G
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	if g == 0 {
		aP = n
		goto r
	}
	bT = m.G11
	if g == bT {
		goto H
	}
	bU = m.G12
	if g == bU {
		goto H
	}
	bV = m.G5
	if g != bV {
		goto ac
	}
H:
	bW = m.G11
	aC = base.B2i32(g == bW)
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if aC != 0 {
		goto v
	}
	aF = z + 4
	if aF == 24 {
		goto N
	}
	z = aF
	l = f
	goto K
ab:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto ae
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	am = Fn7352(m, D)
	a = m.M
	if am == 0 {
		goto t
	}
	o = am
	goto A
ac:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aB < aA {
		E = aA
		F = n
		G = g
		goto j
	}
	aC = aB
	goto ad
	goto v
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aL, c, aM, z, A, P, B, aN, aO, g, u, aP, aQ, aR, v int32
	var Q, k, aS, R, aT, S, aU, w, aV, aW, aX, T, U, aY, d, V int32
	var aZ, C, a0, l, W, X, a1, a2, a3, Y, f, a4, a5, D, E, Z int32
	var aa, ab, ac, ad, n, i, ae, af, b, ag, ah, ai, aj, o, a6, ak int32
	var a7, a8, a9, F, ba, bb, al, bc, bd, am, be, x, G, an, ao, ap int32
	var aq, p, bf, ar, H, I, J, bg, bh, K, as, bi, L, bj, bk, at int32
	var bl, bm, bn, bo, bp, bq, br, bs, au, bt, bu, av, bv, bw, bx, by int32
	var bz, bA, aw, bB, bC, bD, bE, bF, bG, ax, N, bH, bI, j, ay, e int32
	var az, aA, aB, aC, q, aD, aE, aF, aG, aH, h, y, aI, aJ, aK, r int32
	var bJ int64
	var bK, bL, s, t float64
	_, _ = aR, aX
	O = 0
	aL = m.G0
	c = aL - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	aM = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bJ
	if l3 == O {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 57260
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 89434
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, w+88888, c)
	a = m.M
d:
	aK = m.G1
	Fn7925(m, aK+57243, 259, aK+2114)
	a = m.M
	r = 0
f:
	m.G0 = c + 64
	return r
p:
	if d == 0 {
		goto e
	}
	V = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[191])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[192])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, C, a0)
	a = m.M
	if l == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		f = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	f = l
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G28
	if a4 == a5 {
		goto z
	}
	ad = c + 60
	n = f
	i = 0
	ae = -2147483648
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b = Fn7937(m, n, ad, ae)
	a = m.M
	if i == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G27
	if o != a6 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G27
	if ak != a7 {
		goto C
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a8 = m.G11
	if base.F64_ne(bL, bK) != 0 {
		goto b
	}
	e = a8
a:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		h = e
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		h = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if y == 0 {
		r = h
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		r = h
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		r = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto f
D:
	aY = m.Env.PyObject_GetAttr(m, k, R)
	a = m.M
	d = aY
	goto p
E:
	if g == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
j:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[193])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto D
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, k, R)
	a = m.M
	d = aU
	goto p
n:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	k = v
	goto j
o:
	B = 0
	aN = m.G1
	aO = Fn8017(m, l3, l1+l2<<2, c+56, B, c+52, l2, z, aN+57260, B)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aO < B {
		goto E
	}
	if l2 != 0 {
		k = g
		goto j
	}
	if g != 0 {
		k = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 57260
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+88888, c+32)
	a = m.M
	goto d
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	goto o
e:
	aH = m.G1
	Fn7925(m, aH+57243, 260, aH+2114)
	a = m.M
	h = 0
	goto i
t:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if q == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
h:
	q = 0
	goto t
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto H
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Y = Fn7944(m, C)
	a = m.M
	if Y == 0 {
		goto h
	}
	f = Y
	goto q
z:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
J:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ad = c + 56
	n = D
	i = E
	ae = 1
	goto A
k:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ay + 1
	e = j
	goto a
l:
	bI = m.G12
	j = bI
	goto k
m:
	bH = m.G11
	if N == 0 {
		j = bH
		goto k
	}
	goto l
c:
	ax = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if ax == 0 {
		q = b
		goto t
	}
	e = ax
	goto a
K:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bF - bG
	goto m
L:
	bm = m.G10
	if o != bm {
		goto M
	}
	bn = m.G11
	if d == b {
		e = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = m.G10
	if bo != bp {
		goto c
	}
	bq = m.G12
	br = m.G11
	bs = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	if bs != 0 {
		goto N
	}
	au = bq
O:
	e = au
	goto a
b:
	bl = m.G12
	e = bl
	goto a
B:
	bc = m.G26
	if o != bc {
		goto L
	}
	bd = m.G11
	if d == b {
		e = bd
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G26
	if am != be {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != G {
		goto Q
	}
	p = int32(uint32(x) >> 3)
R:
	bf = m.G11
	if p == 0 {
		j = bf
		goto k
	}
	if p == 1 {
		goto K
	}
	ar = p<<2 + 8
	H = d + ar
	I = p
	J = b + ar
S:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bg - bh
	if uint32(I) < 2 {
		N = K
		goto m
	}
	as = -4
	if K == 0 {
		H = H + as
		I = I + -1
		J = J + as
		goto S
	}
	N = K
	goto m
C:
	a9 = m.G26
	if ak != a9 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(F) {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = m.G11
	if base.F64_ne(s, base.F64_convert_i32_s(ba*(1-F&3))) != 0 {
		goto b
	}
	e = bb
	goto a
T:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(s)<<1) {
		goto b
	}
	al = F & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(al) {
		goto b
	}
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
U:
	if al == 0 {
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
P:
	bi = m.G27
	if am != bi {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto V
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = m.G11
	if base.F64_ne(t, base.F64_convert_i32_s(bj*(1-L&3))) != 0 {
		goto b
	}
	e = bk
	goto a
Q:
	an = 3
	ao = x & an
	if ao != G&an {
		goto l
	}
	ap = 3
	aq = int32(uint32(x) >> (uint(ap) % 32))
	if base.B2i32(aq-int32(uint32(G)>>(uint(ap)%32)) != 0)&base.B2i32(ao != 1) != 0 {
		goto l
	}
	p = aq
	goto R
V:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	at = L & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto W
	}
	if 1 < uint32(at) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
W:
	if at == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
M:
	bt = m.G32
	if o != bt {
		goto X
	}
	bu = m.G11
	if d == b {
		e = bu
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G32
	if av != bv {
		goto Y
	}
	bw = Fn8064(m, d, b)
	a = m.M
	e = bw
	goto a
N:
	au = br
	goto O
X:
	bz = m.G41
	if o != bz {
		goto c
	}
	bA = m.G11
	if d == b {
		e = bA
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G41
	if aw != bB {
		goto Z
	}
	bC = Fn8066(m, d, b)
	a = m.M
	e = bC
	goto a
Y:
	bx = m.G41
	if av != bx {
		goto c
	}
	by = Fn8065(m, d, b)
	a = m.M
	e = by
	goto a
Z:
	bD = m.G32
	if aw != bD {
		goto c
	}
	bE = Fn8067(m, d, b)
	a = m.M
	e = bE
	goto a
}
func Fn9397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, Q, aW, q, R, E, S, F, T, G, aX, aY, H, U, I int32
	var V, r, aZ, a0, a1, J, a2, a3, W, K, L, X, a4, Y, Z, N int32
	var j, k, a5, a6, a7, a8, aa, ab, ac, d, a9, O, ba, l, ad, ae int32
	var bb, bc, bd, af, e, be, ag, bf, ah, bg, bh, f, s, ai, aj, t int32
	var ak, al, am, bi, bj, c, an, ao, ap, bk, bl, u, aq, ar, as, at int32
	var au, bm, bn, v, av, aw, ax, ay, az, aA, bo, w, aB, aC, aD, aE int32
	var bp, n, aF, aG, aH, bq, P, x, aI, aJ, aK, aL, y, z, g, h int32
	var aM, aN, i, A, aO, aP, o, B, br, bs, bt, C, aQ, aR, D, aS int32
	var aT, aU, p int32
	var bu int64
	_, _ = a1, bt
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+88888, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aU = m.G1
	Fn9206(m, aU+74712, 268, aU+2134)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 74740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto a
D:
	o = j + 3
	goto a
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, O, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
l:
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[198])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ah == 0 {
		goto F
	}
	bg = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	f = bg
G:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto H
	}
	if 1073741823 < s {
		goto m
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aj = m.Env.PyObject_IsInstance(m, ac, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == -1 {
		goto I
	}
	if 1073741823 < t {
		goto n
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c != 0 {
		goto L
	}
	aJ = 270
M:
	aK = m.G1
	Fn9206(m, aK+74712, aJ, aK+2134)
	a = m.M
	aL = d
N:
	y = aL
	z = 0
p:
	if y == 0 {
		i = z
		goto i
	}
	g = y
	h = z
g:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		i = h
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		i = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = i
	goto e
q:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto O
	}
	K = l2
	L = b + 72 + l2<<2
	X = W
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto P
	}
	N = Y
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 == 0 {
		o = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a6 != 0 {
		goto R
	}
	o = j + 1
	goto a
z:
	J = 0
	a2 = m.G1
	a3 = Fn9333(m, l3, R, b+56, J, b+72, l2, q, a2+74740, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aX = m.G1
	aY = Fn9333(m, l3, R, b+56, G, b+72, l2, q, aX+74740, G)
	a = m.M
	if aY < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a8 == 0 {
		goto D
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto Q
	}
	goto f
r:
	aJ = 269
	goto M
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto W
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ae, bc)
	a = m.M
	if bd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	af = Fn9209(m, O)
	a = m.M
	if af == 0 {
		goto r
	}
	e = af
	goto l
F:
	bh = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	f = bh
	goto G
s:
	if 1073741823 < P {
		g = d
		h = x
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		g = d
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = d
	h = x
	goto g
t:
	aH = m.G1
	Fn9206(m, aH+74712, aG, aH+2134)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bq
	x = 0
	goto s
b:
	aF = m.G1
	Fn9206(m, aF+74712, 269, aF+2134)
	a = m.M
	aL = n
	goto N
u:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = bp
	goto b
I:
	if 1073741823 < t {
		n = d
		goto b
	}
	aD = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		n = d
		goto b
	}
	aE = f
	goto u
H:
	if 1073741823 < s {
		n = d
		goto b
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto u
	}
	n = d
	goto b
J:
	bo = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[200])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		y = d
		z = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	y = d
	z = w
	goto p
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if u == 0 {
		aG = 271
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if v == 0 {
		aG = 272
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(az <= 1073741823) {
		g = d
		h = c
		goto g
	}
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	P = aA
	x = c
	goto s
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a1, b, S, s, T, B, U, C, V, D, W, E, a2, a3, F int32
	var X, G, Y, H, Z, t, a4, a5, a6, I, a7, a8, aa, ab, J, K int32
	var a9, L, N, e, f, ba, bb, bc, bd, ac, be, ad, bf, bg, g, bh int32
	var ae, bi, bj, d, af, bk, O, bl, o, ag, ah, bm, bn, bo, ai, c int32
	var bp, aj, bq, ak, br, bs, h, bt, bu, P, Q, al, am, an, ao, p int32
	var ap, i, aq, ar, j, as, at, au, av, aw, ax, ay, bv, az, aA, aB int32
	var aC, aD, aE, aF, aG, k, l, aH, aI, aJ, aK, aL, aM, aN, n, u int32
	var aO, aP, v, aQ, aR, w, aS, aT, q, x, bw, bx, by, y, aU, aV int32
	var z, aW, aX, A, aY, aZ, a0, r int32
	var bz, bA int64
	_, _ = a6, by
	R = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == R {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a0 = m.G1
	Fn9206(m, a0+77003, 334, a0+2134)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, x+88888, b+32)
	a = m.M
	goto b
D:
	q = f + 2
	goto a
E:
	q = f + 3
	goto a
F:
	q = l2 + K
	goto a
e:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[204])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto G
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bi
H:
	if d == 0 {
		goto f
	}
	af = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[205])))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, O, bl)
	a = m.M
	if o == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
q:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[206])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto J
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = br
K:
	if h != 0 {
		goto L
	}
	k = c
	l = 0
r:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aN = m.G1
	Fn9206(m, aN+77003, 335, aN+2134)
	a = m.M
	n = 0
t:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		r = n
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		r = n
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		r = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = n
	goto d
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto M
	}
	J = b + 80 + l2<<2
	K = 0
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		goto F
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto N
	}
	N = l2 + L
M:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + N<<2
	f = N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba == 0 {
		q = f
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bb != 0 {
		goto P
	}
	q = f + 1
	goto a
A:
	I = 0
	a7 = m.G1
	a8 = Fn9333(m, l3, T, b+64, I, b+80, l2, s, a7+77211, I)
	a = m.M
	if a8 < I {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = 0
	a2 = m.G1
	a3 = Fn9333(m, l3, T, b+64, E, b+80, l2, s, a2+77211, E)
	a = m.M
	if a3 < E {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
P:
	bc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bd == 0 {
		goto E
	}
	ac = f + 4
	if ac != 3 {
		e = e + 16
		f = ac
		goto O
	}
	goto e
G:
	bj = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bj
	goto H
l:
	aG = 0
	k = aG
	l = aG
	goto r
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto W
	}
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ah, bn)
	a = m.M
	if bo == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ai = Fn9209(m, O)
	a = m.M
	if ai == 0 {
		goto l
	}
	c = ai
	goto q
J:
	bs = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = bs
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G28
	if bt == bu {
		goto X
	}
	p = c
	ap = b + 68
	i = 0
	aq = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = 0
	j = Fn9204(m, p, ap, aq, ar)
	a = m.M
	if i == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if j == 0 {
		goto l
	}
	ay = 0
	bv = m.Env.PyObject_SetItem(m, d, j, bf)
	a = m.M
	if bv < ay {
		k = ay
		l = j
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		n = aD
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	n = aF
	goto t
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	p = P
	ap = b + 64
	i = Q
	aq = 3
	goto Y
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, a0, b, O, A, B, P, C, Q, D, R, E, a1, a2, S, a3 int32
	var T, a4, U, q, a5, F, a6, r, V, G, H, W, I, X, a7, Y int32
	var a8, Z, h, a9, aa, ab, ba, bb, bc, i, bd, ac, be, e, bf, ad int32
	var bg, bh, c, ae, af, bi, J, bj, j, ag, ah, bk, bl, bm, ai, d int32
	var bn, aj, bo, ak, bp, bq, f, br, bs, K, L, al, am, an, ao, k int32
	var g, ap, aq, ar, l, as, at, au, av, aw, ax, bt, bu, ay, az, aA int32
	var aB, aC, aD, aE, n, aF, N, aG, aH, aI, aJ, aK, aL, o, s, aM int32
	var aN, t, aO, aP, u, aQ, aR, aS, v, bv, bw, bx, w, aT, aU, x int32
	var aV, aW, y, aX, aY, aZ, p int32
	var by, bz int64
	_, _, _ = a9, bc, bx
	z = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aa = h + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto E
	}
	ab = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+88888, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aZ = m.G1
	Fn9206(m, aZ+6812, 407, aZ+2134)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+88888, b+32)
	a = m.M
	goto e
a:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[204])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto G
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	c = bg
H:
	if c == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	af = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[205])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if j == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	d = j
r:
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[206])))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ak == 0 {
		goto K
	}
	bp = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	f = bp
L:
	if f == 0 {
		n = d
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G28
	if br == bs {
		goto M
	}
	k = d
	g = 0
	ap = b + 68
	aq = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ar = 0
	l = Fn9204(m, k, ap, aq, ar)
	a = m.M
	if g == ar {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ay != 0 {
		o = ay
		goto O
	}
b:
	aL = m.G1
	Fn9206(m, aL+6812, 408, aL+2134)
	a = m.M
	o = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		p = o
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		p = o
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto d
m:
	switch l2 + -2 {
	case 0:
		G = z
		goto y
	case 1:
		goto P
	default:
		goto B
	}
n:
	E = 0
	a1 = m.G1
	a2 = Fn9333(m, l3, l1+l2<<2, b+64, E, b+80, l2, A, a1+6974, E)
	a = m.M
	if a2 < E {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		q = S
		goto Q
	}
	a3 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < T {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = T + 1
R:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	q = U
Q:
	if 1 < uint32(l2) {
		i = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		i = q
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if a6 == 0 {
		aS = F
		goto q
	}
	i = q
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		i = G
		goto a
	}
	a7 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Y {
		goto X
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = Y + 1
X:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	i = Z
	goto a
P:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	G = r
	goto y
C:
	aa = h + 5029
	goto D
E:
	ab = 2
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	c = bh
	goto H
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	N = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aH = N
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
Z:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if n == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	n = 0
	goto s
J:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto aa
	}
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ah, bl)
	a = m.M
	if bm == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ai = Fn9209(m, J)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = ai
	goto r
K:
	bq = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	f = bq
	goto L
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ab:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ac:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	k = K
	g = L
	ap = b + 64
	aq = 3
	goto N
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, Q, aW, q, R, E, S, F, T, G, aX, aY, H, U, I int32
	var V, r, aZ, a0, a1, J, a2, a3, W, K, L, X, a4, Y, Z, N int32
	var j, k, a5, a6, a7, a8, aa, ab, ac, d, a9, O, ba, l, ad, ae int32
	var bb, bc, bd, af, e, be, ag, bf, ah, bg, bh, f, s, ai, aj, t int32
	var ak, al, am, bi, bj, c, an, ao, ap, bk, bl, u, aq, ar, as, at int32
	var au, bm, bn, v, av, aw, ax, ay, az, aA, bo, w, aB, aC, aD, aE int32
	var bp, n, aF, aG, aH, bq, P, x, aI, aJ, aK, aL, y, z, g, h int32
	var aM, aN, i, A, aO, aP, o, B, br, bs, bt, C, aQ, aR, D, aS int32
	var aT, aU, p int32
	var bu int64
	_, _ = a1, bt
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+88888, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aU = m.G1
	Fn9206(m, aU+74678, 433, aU+2134)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 74740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto a
D:
	o = j + 3
	goto a
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, O, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
l:
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[198])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ah == 0 {
		goto F
	}
	bg = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	f = bg
G:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto H
	}
	if 1073741823 < s {
		goto m
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aj = m.Env.PyObject_IsInstance(m, ac, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == -1 {
		goto I
	}
	if 1073741823 < t {
		goto n
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c != 0 {
		goto L
	}
	aJ = 435
M:
	aK = m.G1
	Fn9206(m, aK+74678, aJ, aK+2134)
	a = m.M
	aL = d
N:
	y = aL
	z = 0
p:
	if y == 0 {
		i = z
		goto i
	}
	g = y
	h = z
g:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		i = h
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		i = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = i
	goto e
q:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto O
	}
	K = l2
	L = b + 72 + l2<<2
	X = W
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto P
	}
	N = Y
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 == 0 {
		o = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a6 != 0 {
		goto R
	}
	o = j + 1
	goto a
z:
	J = 0
	a2 = m.G1
	a3 = Fn9333(m, l3, R, b+56, J, b+72, l2, q, a2+74740, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aX = m.G1
	aY = Fn9333(m, l3, R, b+56, G, b+72, l2, q, aX+74740, G)
	a = m.M
	if aY < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a8 == 0 {
		goto D
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto Q
	}
	goto f
r:
	aJ = 434
	goto M
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto W
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ae, bc)
	a = m.M
	if bd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	af = Fn9209(m, O)
	a = m.M
	if af == 0 {
		goto r
	}
	e = af
	goto l
F:
	bh = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	f = bh
	goto G
s:
	if 1073741823 < P {
		g = d
		h = x
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		g = d
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = d
	h = x
	goto g
t:
	aH = m.G1
	Fn9206(m, aH+74678, aG, aH+2134)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bq
	x = 0
	goto s
b:
	aF = m.G1
	Fn9206(m, aF+74678, 434, aF+2134)
	a = m.M
	aL = n
	goto N
u:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = bp
	goto b
I:
	if 1073741823 < t {
		n = d
		goto b
	}
	aD = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		n = d
		goto b
	}
	aE = f
	goto u
H:
	if 1073741823 < s {
		n = d
		goto b
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto u
	}
	n = d
	goto b
J:
	bo = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[200])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		y = d
		z = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	y = d
	z = w
	goto p
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if u == 0 {
		aG = 436
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if v == 0 {
		aG = 437
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(az <= 1073741823) {
		g = d
		h = c
		goto g
	}
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	P = aA
	x = c
	goto s
}
func Fn10020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, Q, R, j, bb, I, J, S, T, U, bc, V, bd, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, C, ag, D, be, bf, bg int32
	var c, ah, bh, K, bi, u, ai, aj, bj, bk, bl, ak, h, bm, al, bn int32
	var am, bo, bp, d, an, ao, ap, bq, aq, br, ar, bs, bt, E, as, o int32
	var f, at, au, bu, av, L, bv, bw, N, aw, bx, by, bz, bA, ax, ay int32
	var v, az, aA, aB, aC, aD, bB, aE, bC, aF, bD, bE, e, aG, bF, bG int32
	var aH, w, aI, O, aJ, aK, aL, aM, bH, bI, aN, aO, aP, aQ, aR, aS int32
	var aT, i, k, l, n, aU, aV, x, q, r, s, aW, aX, aY, aZ, y int32
	var t, a0, P, z, A, a1, a2, p, F, a3, a4, a5, a6, G, bJ, bK int32
	var bL, a7, a8, a9, B int32
	var bM int64
	_, _ = bg, bL
	H = 0
	ba = m.G0
	b = ba - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	Q = 1
	if Q < l2 {
		goto y
	}
	R = Q
z:
	j = m.Env.PyTuple_FromArray(m, l1+4, R+-1)
	a = m.M
	if j == 0 {
		B = H
		goto c
	}
	bb = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	if l2 == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
A:
	T = 1
	if l2 < T {
		goto C
	}
	U = T
D:
	bc = m.G1
	V = 0
	bd = Fn9955(m, l3, l1+l2<<2, b+56, 0, b+52, U, I, bc+38544, V)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd < V {
		goto E
	}
	if 0 < l2 {
		c = g
		goto f
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto F
	}
	X = l2
	Y = W
G:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto G
	}
	ab = Z
F:
	if uint32(l2+6) < 7 {
		c = g
		goto f
	}
	ac = ab + -1
H:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto H
	}
	c = g
f:
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[211])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[212])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bh, K, bi)
	a = m.M
	if u == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		h = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	h = u
k:
	bm = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[213])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto J
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	d = bo
K:
	if d != 0 {
		goto L
	}
	an = 0
	i = h
	k = an
	l = 444
	n = an
b:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if k == 0 {
		y = l
		t = n
		goto d
	}
	x = k
	q = l
	r = 0
	s = n
m:
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if r == 0 {
		y = q
		t = s
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		y = q
		t = s
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		y = q
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = q
	t = s
d:
	a0 = m.G1
	Fn9872(m, a0+38525, y, a0+2403)
	a = m.M
	P = 0
	if t == P {
		p = P
		goto e
	}
	z = P
	A = t
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		p = z
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		p = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = z
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		B = p
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		B = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	B = p
c:
	m.G0 = b + 64
	return B
y:
	R = l2
	goto z
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a9 = m.G1
	Fn9872(m, a9+38525, 443, a9+2403)
	a = m.M
	B = H
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 38544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, G+88888, b+32)
	a = m.M
	goto a
i:
	if l2 < 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto f
C:
	U = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 38544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, D+88888, b)
	a = m.M
	goto a
q:
	aT = m.G1
	Fn9872(m, aT+38525, 444, aT+2403)
	a = m.M
	p = 0
	goto e
I:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto O
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aj, bk)
	a = m.M
	if bl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ak = Fn9879(m, K)
	a = m.M
	if ak == 0 {
		goto q
	}
	h = ak
	goto k
J:
	bp = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	d = bp
	goto K
L:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[214])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ar == 0 {
		goto P
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	E = bs
Q:
	if E != 0 {
		goto R
	}
	as = 0
	x = d
	q = 444
	r = as
	s = as
	goto m
P:
	bt = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	E = bt
	goto Q
R:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		i = E
		k = d
		l = 444
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	f = m.Env.PyNumber_Add(m, o, j)
	a = m.M
	if f == 0 {
		x = d
		q = 444
		r = o
		s = 0
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	if av == 0 {
		goto S
	}
	L = 444
	bv = m.G1
	bw = m.Env.Py_EnterRecursiveCall(m, bv+9520)
	a = m.M
	if bw == 0 {
		goto T
	}
	i = f
	k = d
	l = L
	n = 0
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
U:
	bB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[215])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aF == 0 {
		goto V
	}
	bD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	e = bD
W:
	if e != 0 {
		goto X
	}
	aM = 0
Y:
	i = c
	k = aM
	l = 445
	n = v
	goto b
S:
	ax = 0
	ay = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if ay != 0 {
		v = ay
		goto t
	}
	i = f
	k = d
	l = 444
	n = ax
	goto b
T:
	N = 0
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, d, f, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		v = aw
		goto t
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx != 0 {
		i = f
		k = d
		l = L
		n = N
		goto b
	}
	by = m.G1
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+36487)
	a = m.M
	i = f
	k = d
	l = L
	n = N
	goto b
V:
	bE = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	e = bE
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if aN != 0 {
		z = aN
		A = v
		goto o
	}
	aS = m.G1
	Fn9872(m, aS+38525, 445, aS+2403)
	a = m.M
	z = 0
	A = v
	goto o
X:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aH = 0
	w = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto h
	}
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		aK = O
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ
ab:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if w != 0 {
		goto Z
	}
	aM = aH
	goto Y
}
func Fn10266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, B, J, Z, a9, ba, K, aa, L, N, O, P, ab int32
	var Q, ac, R, bb, ad, ae, af, S, ag, T, ah, ai, bc, t, aj, ak int32
	var al, am, an, ao, ap, aq, C, ar, D, bd, be, bf, c, bg, u, bh int32
	var bi, U, bj, bk, bl, bm, as, f, bn, bo, bp, bq, br, V, at, au int32
	var E, av, aw, bs, W, bt, v, ax, ay, bu, bv, bw, az, g, bx, aA int32
	var by, aB, bz, bA, w, aC, aD, d, q, bB, bC, n, aE, aF, aG, bD int32
	var F, bE, bF, bG, aH, e, aI, aJ, bH, G, bI, bJ, bK, aK, h, aL int32
	var bL, bM, aM, bN, bO, X, aN, aO, aP, aQ, x, aR, aS, aT, aU, y int32
	var bP, bQ, z, aV, aW, aX, aY, r, s, aZ, i, j, k, l, a0, bR int32
	var o, p, a1, a2, H, bS, bT, bU, a3, bV, bW, bX, I, a4, a5, a6 int32
	var A int32
	var bY int64
	_, _, _ = bf, bU, bX
	Y = 0
	a7 = m.G0
	b = a7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == Y {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+88888, b)
	a = m.M
d:
	a6 = m.G1
	Fn10221(m, a6+71913, 26, a6+2375)
	a = m.M
	A = 0
e:
	m.G0 = b + 112
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3 + 72022
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, a3+89390, b+64)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 89434
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+88888, b+32)
	a = m.M
	goto c
f:
	bg = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[219])))
	bh = m.G5
	if u != bh {
		goto A
	}
	bi = m.G5
	if c != bi {
		goto g
	}
h:
	aw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[220])))
	W = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[221])))
	bt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, W, bt)
	a = m.M
	if v == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		g = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
	g = v
m:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[219])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto C
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	w = bz
D:
	if w != 0 {
		goto E
	}
	aE = g
	aF = 28
F:
	aG = 0
	i = aE
	j = aG
	k = aG
	l = aF
a:
	Fn10211(m, i)
	a = m.M
	Fn10211(m, j)
	a = m.M
	Fn10211(m, k)
	a = m.M
	a0 = m.G1
	Fn10221(m, a0+71913, l, a0+2375)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = bR
	p = 0
i:
	if o == 0 {
		A = p
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		A = p
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = p
	goto e
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	c = C
	goto f
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba&4 == 0 {
		goto H
	}
	K = l2 << 2
	aa = l1 + K
	L = b + 96 + K
	N = 0
I:
	O = N << 2
	P = *(*int32)(unsafe.Add(a, uint32(l3+16+O)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if ab == 0 {
		goto J
	}
	Q = L + 4
	ac = ab
	R = b + 84 + K
K:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bb == P {
		goto L
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ae != 0 {
		Q = Q + ad
		ac = ae
		R = R + ad
		goto K
	}
J:
	af = Fn10267(m, P, b+96, L, b+88)
	a = m.M
	if af != 1 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(aa+O)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
O:
	ai = N + 1
	if ai != B {
		N = ai
		goto I
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 < l2 {
		c = t
		goto f
	}
	aj = (1 - l2) & 7
	if aj == 0 {
		ao = l2
		goto Q
	}
	ak = l2
	al = aj
R:
	if t == 0 {
		goto l
	}
	am = ak + 1
	an = al + -1
	if an != 0 {
		ak = am
		al = an
		goto R
	}
	ao = am
Q:
	if uint32(l2+6) < 7 {
		c = t
		goto f
	}
	ap = ao + -1
S:
	if t == 0 {
		goto l
	}
	aq = ap + 8
	if aq != 0 {
		ap = aq
		goto S
	}
	c = t
	goto f
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto k
M:
	if af != -1 {
		goto z
	}
	goto c
H:
	bc = Fn10268(m, l3, b+96, b+84, l2, B)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto P
L:
	T = *(*int32)(unsafe.Add(a, uint32(aa+O)))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto O
b:
	aZ = 0
	i = aZ
	j = aZ
	k = r
	l = s
	goto a
n:
	r = 0
	s = 28
	goto b
V:
	bD = m.G1
	F = m.Env.PyObject_Repr(m, n)
	a = m.M
	if F != 0 {
		goto W
	}
	i = q
	j = n
	k = 0
	l = d
	goto a
X:
	d = 30
	q = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[222])))
	n = Fn10224(m, bC)
	a = m.M
	if n != 0 {
		goto V
	}
	aE = q
	aF = d
	goto F
o:
	if av == 0 {
		goto X
	}
	goto h
g:
	as = 27
	f = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if f != 0 {
		goto Y
	}
	r = 0
	s = as
	goto b
A:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if U == bj {
		goto g
	}
	bk = m.G26
	if U != bk {
		goto Z
	}
	if c == u {
		goto h
	}
	goto g
Z:
	bl = m.G10
	if U != bl {
		goto g
	}
	if c == u {
		goto h
	}
	bm = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	av = base.B2i32(bm != 0)
	goto o
Y:
	bn = m.G11
	if f == bn {
		goto p
	}
	bo = m.G12
	if f == bo {
		goto p
	}
	bp = m.G5
	if f != bp {
		goto aa
	}
p:
	bq = m.G11
	V = base.B2i32(f == bq)
ab:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	E = 0
	if V < E {
		i = E
		j = E
		k = E
		l = as
		goto a
	}
	av = V
	goto o
aa:
	br = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	V = br
	goto ab
B:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ac
	}
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ay, bv)
	a = m.M
	if bw == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	az = Fn10228(m, W)
	a = m.M
	if az == 0 {
		goto n
	}
	g = az
	goto m
C:
	bA = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	w = bA
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		o = c
		p = w
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		o = c
		p = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = c
	p = w
	goto i
W:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[223])))
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bG = m.G10
	if bF == bG {
		e = F
		goto r
	}
	aH = Fn10269(m, F, bE)
	a = m.M
	if aH != 0 {
		e = aH
		goto r
	}
	i = q
	j = n
	k = 0
	l = d
	goto a
r:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bH = m.G1
	G = m.Env.PyObject_Repr(m, c)
	a = m.M
	if G == 0 {
		i = q
		j = 0
		k = e
		l = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[223])))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bK = m.G10
	if bJ == bK {
		h = G
		goto t
	}
	aK = Fn10269(m, G, bI)
	a = m.M
	if aK != 0 {
		h = aK
		goto t
	}
	i = q
	j = 0
	k = e
	l = d
	goto a
t:
	aL = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = 25
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = 31
	aP = 2
	aQ = 7
	x = Fn10270(m, b+96, bN+bO+X, aN<<(uint(X)%32)>>(uint(aO)%32)+int32(uint32(aN)>>(uint(aP)%32))&aQ|(aM<<(uint(X)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ))
	a = m.M
	if x == 0 {
		i = q
		j = h
		k = e
		l = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bP = m.G4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	z = Fn10247(m, bQ, b+92)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if z == 0 {
		r = y
		s = d
		goto b
	}
	Fn10271(m, z)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		r = y
		s = d
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		r = y
		s = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = y
	s = d
	goto b
}
