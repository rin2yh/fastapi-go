//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p110"
	"unsafe"
)

func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, s, O, A, P, B, Q, C, aX, aY, D, R, E int32
	var S, t, aZ, a0, a1, F, a2, a3, T, G, H, U, a4, V, W, I int32
	var k, l, a5, a6, a7, a8, X, Y, a9, n, ba, J, bb, p, Z, aa int32
	var bc, bd, be, ab, c, bf, ac, bg, ad, bh, bi, d, bj, ae, bk, af int32
	var bl, bm, e, bn, bo, K, L, ag, ah, ai, aj, g, f, ak, al, am int32
	var bp, j, an, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, h, i, aF, aG, aH, aI, aJ, aK, aL, o, v int32
	var aM, aN, w, aO, aP, q, x, bq, br, bs, y, aQ, aR, z, aS, aT int32
	var aU, r int32
	var bt int64
	_, _ = a1, bs
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+99579, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn265(m, aU+91300, 258, aU+1573)
	a = m.M
	r = 0
f:
	m.G0 = b + 96
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+99579, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	c = p
n:
	bf = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ad == 0 {
		goto D
	}
	bh = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	d = bh
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aL = m.G1
	Fn265(m, aL+91300, 260, aL+1573)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		r = o
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		q = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto H
	}
	I = V
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = I
	l = b + 56 + I<<2
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		q = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	F = 0
	a2 = m.G1
	a3 = Fn393(m, l3, O, b+64, F, b+56, l2, s, a2+91776, F)
	a = m.M
	if a3 < F {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = 0
	aX = m.G1
	aY = Fn393(m, l3, O, b+64, C, b+56, l2, s, aX+91776, C)
	a = m.M
	if aY < C {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto B
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto I
	}
	goto g
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto O
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, aa, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ab = Fn268(m, J)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
D:
	bi = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	d = bi
	goto E
F:
	bj = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if af == 0 {
		goto P
	}
	bl = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	e = bl
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bm = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	e = bm
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G23
	if bn == bo {
		goto S
	}
	g = c
	f = 0
	ak = b + 64 | 4
	al = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	am = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	if j == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ak, al, j)
	a = m.M
	if f == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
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
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		o = aA
		goto p
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	o = aC
	goto p
S:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
X:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = K
	f = L
	ak = b + 64
	al = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = e
		i = g
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, N, aY, u, O, E, P, F, Q, aZ, a0, G, R, H, S int32
	var v, a1, a2, a3, a4, a5, T, I, J, U, a6, V, W, K, j, k int32
	var a7, a8, a9, ba, X, c, Y, Z, bb, bc, d, aa, ab, ac, bd, be int32
	var bf, bg, ad, ae, af, ag, p, bh, bi, g, bj, ah, bk, ai, bl, bm int32
	var f, w, aj, bn, bo, l, h, ak, al, am, an, bp, ao, L, bq, ap int32
	var aq, i, q, ar, as, at, r, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, x, y, e, aN, o int32
	var z, aO, aP, A, aQ, aR, s, B, br, bs, bt, C, aS, aT, D, aU int32
	var aV, aW, t int32
	var bu int64
	_, _ = a3, bt
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+99579, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aW = m.G1
	Fn942(m, aW+49803, 804, aW+1742)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 20997
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+99579, b+32)
	a = m.M
	goto c
y:
	s = j + 2
	goto b
z:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
A:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ac = 806
	if d == 0 {
		e = ac
		goto a
	}
	bd = m.G9
	if d == bd {
		goto n
	}
	be = m.G10
	if d == be {
		goto n
	}
	bf = m.G5
	if d != bf {
		goto B
	}
n:
	bg = m.G9
	ae = base.B2i32(d == bg)
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ae != 0 {
		goto D
	}
	p = 807
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[11])))
	g = Fn929(m, bi)
	a = m.M
	if g == 0 {
		e = p
		goto a
	}
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto E
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	f = bl
F:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto G
	}
	if 1073741823 < w {
		goto p
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G23
	if bn != bo {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	if ao == 0 {
		goto K
	}
	aq = b + 56
	i = ao
	q = l
	ar = h
	as = 1
L:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
M:
	r = m.Env.PyObject_Vectorcall(m, q, aq, as, i)
	a = m.M
	Fn894(m, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		e = p
		goto a
	}
	ay = 0
	Fn983(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 807
	if aA == 0 {
		x = r
		y = aB
		goto g
	}
	e = aB
a:
	aN = m.G1
	Fn942(m, aN+49803, e, aN+1742)
	a = m.M
	o = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = o
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = o
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = o
	goto e
u:
	T = (2 - l2) & 3
	if T == 0 {
		K = l2
		goto N
	}
	I = l2
	J = b + 72 + l2<<2
	U = T
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		s = I
		goto b
	}
	V = I + 1
	W = U + -1
	if W != 0 {
		I = V
		J = J + 4
		U = W
		goto O
	}
	K = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		s = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto Q
	}
	s = j + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn1153(m, l3, O, b+56, b+72, l2, u, a4+49986)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto u
k:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aZ = m.G1
	a0 = Fn1153(m, l3, O, b+56, b+72, l2, u, aZ+49986)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto P
	}
	goto f
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		e = p
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	aM = 807
	if aL != 0 {
		e = aM
		goto a
	}
	x = n
	y = aM
	goto g
V:
	n = f
	goto h
G:
	if 1073741823 < w {
		e = p
		goto a
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 807
	if aI == 0 {
		x = g
		y = aJ
		goto g
	}
	e = aJ
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 1073741823 {
		goto W
	}
	n = l
	goto h
X:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = ac
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 806
	if aE == 0 {
		x = d
		y = aF
		goto g
	}
	e = aF
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto X
	}
	ae = ad
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	o = c
	goto t
E:
	bm = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	f = bm
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[13])))
	if ap == L {
		goto V
	}
	aq = b + 60
	i = ap
	q = f
	ar = L
	as = -2147483648
	goto L
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	goto h
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, N, aY, u, O, E, P, F, Q, aZ, a0, G, R, H, S int32
	var v, a1, a2, a3, a4, a5, T, I, J, U, a6, V, W, K, j, k int32
	var a7, a8, a9, ba, X, c, Y, Z, bb, bc, d, aa, ab, ac, bd, be int32
	var bf, bg, ad, ae, af, ag, p, bh, bi, g, bj, ah, bk, ai, bl, bm int32
	var f, w, aj, bn, bo, l, h, ak, al, am, an, bp, ao, L, bq, ap int32
	var aq, i, q, ar, as, at, r, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, x, y, e, aN, o int32
	var z, aO, aP, A, aQ, aR, s, B, br, bs, bt, C, aS, aT, D, aU int32
	var aV, aW, t int32
	var bu int64
	_, _ = a3, bt
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+99579, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aW = m.G1
	Fn942(m, aW+49762, 822, aW+1742)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 20997
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+99579, b+32)
	a = m.M
	goto c
y:
	s = j + 2
	goto b
z:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
A:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ac = 824
	if d == 0 {
		e = ac
		goto a
	}
	bd = m.G9
	if d == bd {
		goto n
	}
	be = m.G10
	if d == be {
		goto n
	}
	bf = m.G5
	if d != bf {
		goto B
	}
n:
	bg = m.G9
	ae = base.B2i32(d == bg)
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ae != 0 {
		goto D
	}
	p = 825
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[11])))
	g = Fn929(m, bi)
	a = m.M
	if g == 0 {
		e = p
		goto a
	}
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto E
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	f = bl
F:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto G
	}
	if 1073741823 < w {
		goto p
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G23
	if bn != bo {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	if ao == 0 {
		goto K
	}
	aq = b + 56
	i = ao
	q = l
	ar = h
	as = 1
L:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
M:
	r = m.Env.PyObject_Vectorcall(m, q, aq, as, i)
	a = m.M
	Fn894(m, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		e = p
		goto a
	}
	ay = 0
	Fn983(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 825
	if aA == 0 {
		x = r
		y = aB
		goto g
	}
	e = aB
a:
	aN = m.G1
	Fn942(m, aN+49762, e, aN+1742)
	a = m.M
	o = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = o
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = o
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = o
	goto e
u:
	T = (2 - l2) & 3
	if T == 0 {
		K = l2
		goto N
	}
	I = l2
	J = b + 72 + l2<<2
	U = T
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		s = I
		goto b
	}
	V = I + 1
	W = U + -1
	if W != 0 {
		I = V
		J = J + 4
		U = W
		goto O
	}
	K = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		s = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto Q
	}
	s = j + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn1153(m, l3, O, b+56, b+72, l2, u, a4+49986)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto u
k:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aZ = m.G1
	a0 = Fn1153(m, l3, O, b+56, b+72, l2, u, aZ+49986)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto P
	}
	goto f
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		e = p
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	aM = 825
	if aL != 0 {
		e = aM
		goto a
	}
	x = n
	y = aM
	goto g
V:
	n = f
	goto h
G:
	if 1073741823 < w {
		e = p
		goto a
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 825
	if aI == 0 {
		x = g
		y = aJ
		goto g
	}
	e = aJ
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 1073741823 {
		goto W
	}
	n = l
	goto h
X:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = ac
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 824
	if aE == 0 {
		x = d
		y = aF
		goto g
	}
	e = aF
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto X
	}
	ae = ad
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	o = c
	goto t
E:
	bm = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	f = bm
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[13])))
	if ap == L {
		goto V
	}
	aq = b + 60
	i = ap
	q = f
	ar = L
	as = -2147483648
	goto L
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	goto h
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Y, a1, u, Z, F, aa, G, ab, H, a2, a3, I, ac, J int32
	var ad, v, a4, a5, a6, K, a7, a8, ae, L, N, af, a9, ag, ah, O int32
	var k, l, ba, bb, bc, bd, ai, q, n, g, be, P, j, bf, aj, Q int32
	var ak, R, al, bg, o, c, d, bh, bi, S, am, an, bj, bk, w, ao int32
	var T, ap, p, aq, x, ar, as, at, au, av, aw, ax, bl, bm, bn, U int32
	var bo, e, ay, az, aA, bp, aB, bq, V, aC, aD, W, aE, aF, X, aG int32
	var aH, br, bs, bt, bu, bv, y, z, aI, aJ, h, i, A, aK, aL, B int32
	var aM, aN, aO, aP, r, aQ, f, aR, aS, aT, aU, s, C, bw, bx, by int32
	var D, aV, aW, E, aX, aY, aZ, t int32
	var bz int64
	_, _ = a6, by
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 13664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+99579, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aZ = m.G1
	Fn1535(m, aZ+13646, 181, aZ+1545)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 13664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 20997
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, C+99579, b+32)
	a = m.M
	goto c
B:
	s = k + 2
	goto a
C:
	s = k + 3
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)+92))
	P = be
D:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto E
	}
	bf = m.G5
	if j != bf {
		goto F
	}
E:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aj != 0 {
		P = aj
		goto D
	}
	Q = 0
	o = Q
	c = Q
	d = Q
G:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if bi < 0 {
		goto H
	}
	S = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if am < 1073741824 {
		T = S
		ap = am
		goto p
	}
	p = S
q:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = o
	if x == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		f = p
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		f = p
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
b:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if q == 0 {
		t = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		t = f
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = f
	goto e
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto I
	}
	L = l2
	N = b + 80 + l2<<2
	af = ae
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a9 == 0 {
		s = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto J
	}
	O = ag
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 80 + O<<2
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		s = k
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto L
	}
	s = k + 1
	goto a
y:
	K = 0
	a7 = m.G1
	a8 = Fn1673(m, l3, Z, b+64, K, b+80, l2, u, a7+13664, K)
	a = m.M
	if a8 < K {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a2 = m.G1
	a3 = Fn1673(m, l3, Z, b+64, H, b+80, l2, u, a2+13664, H)
	a = m.M
	if a3 < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
L:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto C
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto K
	}
	goto f
F:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
Q:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
R:
	bg = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	c = R
	d = bg
	goto G
S:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = Fn1675(m, g, bm)
	a = m.M
	if bn != 0 {
		goto T
	}
	Fn1679(m, g, c, o, d)
	a = m.M
	h = 183
	i = ax
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if i == 0 {
		r = h
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		r = h
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		r = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
h:
	aQ = m.G1
	Fn1535(m, aQ+13646, r, aQ+1545)
	a = m.M
	f = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
	p = T
	goto q
H:
	an = m.Env.PyObject_IsSubclass(m, n, q)
	a = m.M
	if an == -1 {
		goto S
	}
	bj = m.G10
	bk = m.G9
	if an != 0 {
		goto U
	}
	w = bj
V:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		p = w
		goto q
	}
	T = w
	ap = ao
	goto p
U:
	w = bk
	goto V
T:
	U = m.G1
	Fn1535(m, U+13646, 183, U+1545)
	a = m.M
	Fn1676(m, g, b+64, b+92, b+88)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	e = Fn1525(m, bo)
	a = m.M
	if e == 0 {
		goto t
	}
	ay = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	if ay == -1 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ay == 0 {
		goto W
	}
	bp = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aB {
		goto X
	}
	bq = m.G10
	*(*int32)(unsafe.Add(a, uint32(bq))) = aB + 1
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Fn1679(m, g, c, o, d)
	a = m.M
	br = m.G10
	f = br
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1679(m, g, c, o, d)
	a = m.M
	z = 185
	if y == 0 {
		h = z
		i = e
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		h = z
		i = e
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		h = z
		i = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	i = e
	goto g
W:
	bs = m.Env.PyThreadState_Get(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1561(m, bs, bt, bu, bv)
	a = m.M
	Fn1679(m, g, c, o, d)
	a = m.M
	r = 187
	goto h
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, U, a3, v, V, H, W, I, X, a4, a5, J, Y, K, Z int32
	var w, a6, a7, a8, a9, ba, aa, L, N, ab, bb, ac, ad, O, h, i int32
	var bc, bd, be, bf, ae, af, x, P, Q, ag, bg, ah, ai, q, bh, aj int32
	var bi, ak, al, am, an, ao, c, ap, aq, bj, ar, R, bk, as, bl, bm int32
	var d, at, y, au, z, av, bn, aw, ax, j, bo, bp, ay, az, aA, aB int32
	var f, aC, aD, bq, r, br, bs, bt, bu, bv, e, aE, aF, aG, aH, bw int32
	var bx, S, by, bz, bA, s, A, aI, aJ, aK, bB, bC, T, B, aL, aM int32
	var aN, k, l, n, o, aO, g, p, aP, aQ, C, aR, aS, D, aT, aU int32
	var t, E, bD, bE, bF, F, aV, aW, G, aX, aY, aZ, u int32
	var bG, a0, a1 int64
	_, _, _, _, _ = a8, bh, bo, bC, bF
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto k
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 42781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+99579, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	aZ = m.G1
	Fn1806(m, aZ+42749, 644, aZ+1136)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 42781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+99579, b+32)
	a = m.M
	goto c
v:
	t = h + 2
	goto a
w:
	t = h + 3
	goto a
f:
	af = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	if ag < 1 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bg != 16 {
		goto m
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22]))) = ai
	q = *(*int32)(unsafe.Add(a, uint32(ah+849524+ai<<2)+2380))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(q))) = a0
	bh = m.Env.PyObject_Init(m, q, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
z:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto A
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, R, ar)
	a = m.M
	d = bl
B:
	at = 645
	y = 0
	if d != 0 {
		goto C
	}
	k = c
	l = 0
	n = at
	o = y
b:
	Fn1782(m, l)
	a = m.M
	Fn1782(m, o)
	a = m.M
	aO = m.G1
	Fn1806(m, aO+42749, n, aO+1136)
	a = m.M
	g = 0
	p = k
h:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		u = g
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		u = g
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		u = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	goto e
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto D
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
E:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb == 0 {
		t = L
		goto a
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto E
	}
	O = ac
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = O
	i = b + 72 + O<<2
F:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc == 0 {
		t = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bd != 0 {
		goto G
	}
	t = h + 1
	goto a
s:
	a9 = m.G1
	ba = Fn1933(m, l3, V, b+56, b+72, l2, v, a9+42781)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a4 = m.G1
	a5 = Fn1933(m, l3, V, b+56, b+72, l2, v, a4+42781)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
G:
	be = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if be == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bf == 0 {
		goto w
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto F
	}
	goto f
m:
	aj = 0
	bi = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ak = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, x, aj)
	a = m.M
	if ak != 0 {
		c = ak
		goto x
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		ao = al
		goto L
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	ao = an
L:
	k = ao
	l = aj
	n = 644
	o = 0
	goto b
A:
	bm = m.Env.PyObject_GetAttr(m, R, ar)
	a = m.M
	d = bm
	goto B
C:
	au = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	if av < 1 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bn != 20 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25]))) = ax
	j = *(*int32)(unsafe.Add(a, uint32(aw+849524+ax<<2)+2416))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(j))) = a1
	bo = m.Env.PyObject_Init(m, j, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
O:
	bq = m.G2
	r = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	e = Fn2034(m, br, bq+962, bs, f, bt, bu, bv)
	a = m.M
	if e == 0 {
		s = f
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bx)
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if bw == S {
		goto P
	}
	by = m.G1
	bz = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+44080)
	a = m.M
	aN = S
Q:
	k = c
	l = aN
	n = at
	o = e
	goto b
P:
	bB = m.G5
	bC = Fn1824(m, e, bB, b+56)
	a = m.M
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(T)
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == T {
		aN = T
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		g = B
		p = c
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = B
		p = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	p = c
	goto h
j:
	A = 645
	aI = m.G1
	Fn1806(m, aI+24481, A, aI+1136)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		k = c
		l = d
		n = A
		o = y
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		k = c
		l = d
		n = A
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = c
	l = d
	n = A
	o = y
	goto b
p:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ay = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ay != 0 {
		f = ay
		goto M
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		s = az
		goto j
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	s = aB
	goto j
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 37117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+99579, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn2362(m, aS+37091, 5031, aS+2486)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 37117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+99579, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn2362(m, aB+37091, 5033, aB+2486)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aZ+37117, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aU+37117, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn2378(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G33
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G33
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2595(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2596(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G23
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 36410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+99579, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn2362(m, aS+36384, 5041, aS+2486)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 36410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+99579, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn2362(m, aB+36384, 5043, aB+2486)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aZ+36410, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aU+36410, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn2378(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G33
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G33
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2595(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2596(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G23
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aT, b, c, P, q, Q, A, R, B, S, C, T, aU, aV, D int32
	var U, E, V, F, W, r, aW, aX, aY, aZ, a0, X, Y, G, H, a1 int32
	var I, J, f, g, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, K, ba int32
	var k, ab, ac, bb, bc, bd, ad, d, e, ae, af, be, bf, bg, L, bh int32
	var bi, bj, bk, bl, bm, ag, ah, bn, bo, N, O, ai, aj, ak, al, l int32
	var h, am, an, ao, ap, aq, ar, as, at, au, i, j, av, aw, ax, ay int32
	var az, aA, aB, s, t, aC, aD, u, aE, aF, v, aG, aH, aI, aJ, n int32
	var w, bp, bq, br, x, aK, aL, y, aM, aN, z, aO, aP, aQ, aR, aS int32
	var o int32
	var bs, bt int64
	_, _ = aY, br
	p = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto c
	}
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 36643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+99579, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aS = m.G1
	Fn2362(m, aS+36617, 5051, aS+2486)
	a = m.M
	o = p
c:
	m.G0 = b + 96
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 36643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+99579, b+32)
	a = m.M
	goto d
C:
	n = g + 2
	goto b
D:
	n = g + 3
	goto b
E:
	n = l2 + H
	goto b
f:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if k == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto G
	}
	ae = 0
	i = ae
	j = ae
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	aB = m.G1
	Fn2362(m, aB+36617, 5055, aB+2486)
	a = m.M
	s = 0
H:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		o = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = s
	goto c
u:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		goto E
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		n = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto L
	}
	n = g + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aZ+36643, 1)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aU = m.G1
	aV = Fn2467(m, l3, Q, b+64, c, b+80, l2, q, aU+36643, 1)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto p
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto D
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto K
	}
	goto f
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ac, bc)
	a = m.M
	if bd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn2378(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	d = ad
	goto r
G:
	af = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	bg = m.Env.PyDict_SetItem(m, e, bf, a7)
	a = m.M
	if !(af <= bg) {
		i = af
		j = e
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+84))
	bi = m.G33
	if L == bi {
		goto v
	}
	if bh&536870912 != 0 {
		goto v
	}
	bj = m.G33
	bk = m.Env.PyType_IsSubtype(m, L, bj)
	a = m.M
	if bk == 0 {
		goto T
	}
v:
	bl = Fn2595(m, e, c)
	a = m.M
	ag = bl
U:
	ah = 0
	if ah <= ag {
		goto V
	}
	i = e
	j = ah
	goto s
T:
	bm = Fn2596(m, e, c)
	a = m.M
	ag = bm
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G23
	if bn == bo {
		goto W
	}
	l = d
	h = 0
	am = b + 68
	an = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ao = m.Env.PyObject_VectorcallDict(m, l, am, an, e)
	a = m.M
	if h == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ao != 0 {
		s = ao
		goto H
	}
	goto a
W:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	l = N
	h = O
	am = b + 64
	an = 3
	goto X
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, aa, a4, D, ab, N, ac, O, ad, a5, a6, P, ae, Q, af int32
	var E, a7, a8, a9, ba, bb, ag, R, S, ah, bc, ai, aj, T, q, r int32
	var bd, be, bf, bg, ak, al, j, d, bh, U, bi, u, am, an, bj, bk int32
	var bl, ao, k, ap, aq, ar, bm, as, bn, at, bo, bp, g, s, t, bq int32
	var au, br, av, bs, bt, l, c, aw, ax, ay, az, bu, bv, bw, bx, aA int32
	var aB, by, F, aC, aD, n, aE, bz, aF, bA, aG, bB, bC, h, bD, aH int32
	var bE, aI, bF, bG, o, aJ, i, aK, aL, aM, aN, v, V, W, X, Y int32
	var aO, Z, aP, aQ, aR, aS, w, x, y, z, A, aT, bH, G, H, e int32
	var f, aU, aV, p, I, aW, aX, B, J, bI, bJ, bK, K, aY, aZ, L int32
	var a0, a1, a2, C int32
	var bL int64
	_, _ = a9, bK
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto j
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto k
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, E+99579, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a2 = m.G1
	Fn2794(m, a2+86047, 378, a2+779)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 20997
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, J+99579, b+32)
	a = m.M
	goto c
E:
	B = q + 2
	goto b
F:
	B = q + 3
	goto b
f:
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[40])))
	U = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bh, U, bi)
	a = m.M
	if u == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		k = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	k = u
l:
	ap = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ap != -1 {
		goto H
	}
	W = k
	X = 0
	Y = 379
m:
	aO = 0
	w = W
	x = aO
	y = X
	z = aO
	A = Y
g:
	Fn2762(m, w)
	a = m.M
	Fn2762(m, y)
	a = m.M
	Fn2762(m, x)
	a = m.M
	Fn2762(m, z)
	a = m.M
	aT = m.G1
	Fn2794(m, aT+86047, A, aT+779)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = 0
	H = bH
n:
	if H == 0 {
		p = G
		goto i
	}
	e = G
	f = H
a:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		p = e
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		p = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		C = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		C = p
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		C = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = p
	goto e
o:
	ag = (2 - l2) & 3
	if ag == 0 {
		T = l2
		goto I
	}
	R = l2
	S = b + 72 + l2<<2
	ah = ag
J:
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc == 0 {
		B = R
		goto b
	}
	ai = R + 1
	aj = ah + -1
	if aj != 0 {
		R = ai
		S = S + 4
		ah = aj
		goto J
	}
	T = ai
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = T
	r = b + 72 + T<<2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if bd == 0 {
		B = q
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if be != 0 {
		goto L
	}
	B = q + 1
	goto b
B:
	ba = m.G1
	bb = Fn2901(m, l3, ab, b+56, b+72, l2, D, ba+86133)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	a5 = m.G1
	a6 = Fn2901(m, l3, ab, b+56, b+72, l2, D, a5+86133)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto k
L:
	bf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bg == 0 {
		goto F
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto K
	}
	goto f
p:
	w = 0
	x = aP
	y = aQ
	z = aR
	A = aS
	goto g
q:
	Z = 0
	aP = Z
	aQ = Z
	aR = Z
	aS = 379
	goto p
G:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Q
	}
	bj = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, an, bk)
	a = m.M
	if bl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ao = Fn2797(m, U)
	a = m.M
	if ao == 0 {
		goto q
	}
	k = ao
	goto l
H:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if ap == 0 {
		goto R
	}
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[42])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto S
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	g = bo
T:
	s = 380
	t = 0
	if g == t {
		goto s
	}
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	l = bs
V:
	if l == 0 {
		W = t
		X = g
		Y = s
		goto m
	}
	c = Fn2935(m, g, l)
	a = m.M
	if c != 0 {
		goto W
	}
	w = t
	x = l
	y = g
	z = 0
	A = s
	goto g
s:
	W = t
	X = 0
	Y = s
	goto m
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto X
	}
	if 1073741823 < n {
		goto u
	}
	aE = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bz = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[43])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aG == 0 {
		goto Y
	}
	bB = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = bB
Z:
	if h == 0 {
		goto s
	}
	bD = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[43])))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aI == 0 {
		goto aa
	}
	bF = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	o = bF
ab:
	if o != 0 {
		goto ac
	}
	aJ = 0
	w = t
	x = aJ
	y = aJ
	z = h
	A = s
	goto g
R:
	by = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		G = F
		H = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	G = F
	H = d
	goto n
S:
	bp = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	g = bp
	goto T
U:
	bt = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	l = bt
	goto V
W:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bu = m.G9
	if c == bu {
		goto x
	}
	bv = m.G10
	if c == bv {
		goto x
	}
	bw = m.G5
	if c != bw {
		goto ad
	}
x:
	bx = m.G9
	aD = base.B2i32(c == bx)
	goto t
ad:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aD = aB
		goto t
	}
	aP = 0
	aQ = aA
	aR = c
	aS = s
	goto p
y:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = V
	f = d
	goto a
aa:
	bG = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	o = bG
	goto ab
X:
	if 1073741823 < n {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		V = c
		goto y
	}
	e = c
	f = d
	goto a
Y:
	bC = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = bC
	goto Z
ac:
	i = Fn2935(m, h, o)
	a = m.M
	if i == 0 {
		w = t
		x = o
		y = 0
		z = h
		A = s
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	if v == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		e = i
		f = d
		goto a
	}
	V = i
	goto y
}
func Fn4455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, bm, e, j, aa, bn, L, bo, w, ab, ac, bp, bq, br, ad, k int32
	var bs, ae, bt, af, bu, bv, l, ag, ah, bw, bx, N, O, ai, aj, ak int32
	var al, s, am, x, an, ao, d, ap, aq, ar, as, D, at, by, bz, au int32
	var av, aw, E, bA, ax, bB, P, F, G, H, ay, I, b, y, c, n int32
	var bC, bD, az, bE, Q, aA, R, aB, aC, S, T, aD, aE, bF, bG, bH int32
	var aF, aG, aH, aI, U, o, J, aJ, aK, aL, bI, V, bJ, z, aM, aN int32
	var bK, bL, bM, aO, i, aP, bN, W, bO, A, aQ, aR, bP, bQ, bR, aS int32
	var t, bS, bT, X, Y, aT, aU, aV, aW, B, aX, u, aY, v, aZ, a0 int32
	var a1, a2, a3, a4, a5, bU, a6, a7, a8, p, q, r, a9, ba, bb, bc int32
	var Z, f, g, h, bd, be, bf, bg, bh, bi, bj, bk, bl, C int32
	K = 0
	bm = m.G0
	e = bm - 16
	m.G0 = e
	j = m.Env.PySet_New(m, K)
	a = m.M
	if j == K {
		goto b
	}
	aa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	k = w
m:
	bs = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if af == 0 {
		goto F
	}
	bu = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	l = bu
G:
	if l == 0 {
		bb = k
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = m.G23
	if bw == bx {
		goto H
	}
	s = 0
	am = e + 8
	x = l
	an = -2147483648
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	d = Fn4353(m, x, am, an)
	a = m.M
	if s == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	D = 0
	if d == D {
		bb = D
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G31
	if at == by {
		goto J
	}
	bz = m.G32
	if at != bz {
		goto K
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au <= 1073741823 {
		goto L
	}
	I = 0
	b = d
	y = 0
g:
	c = 0
	n = I
h:
	if y != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto N
	}
	if az <= n {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA < 1073741824 {
		aC = aA
		S = Q
		goto q
	}
	T = Q
r:
	o = T
	J = n + 1
O:
	if c == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bI, V, bJ)
	a = m.M
	if z == 0 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		i = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	i = z
s:
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[45])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[49])))
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, W, bO)
	a = m.M
	if A == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	t = A
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G23
	if bS == bT {
		goto R
	}
	B = i
	aX = -2147483646
	u = 0
	aY = e + 8
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	v = Fn4353(m, B, aY, aX)
	a = m.M
	if u == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	a5 = 0
	if v != 0 {
		goto T
	}
	p = a5
	q = 0
	r = o
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		f = p
		g = q
		h = b
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		f = p
		g = q
		h = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = p
	g = q
	h = b
a:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if g == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	bl = m.G1
	Fn4354(m, bl+44888, 78, bl+2151)
	a = m.M
	C = K
e:
	m.G0 = e + 16
	return C
x:
	Z = 0
	f = Z
	g = Z
	h = Z
	goto a
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bp = m.G18
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ac, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn4357(m, L)
	a = m.M
	if ad == 0 {
		goto x
	}
	k = ad
	goto m
F:
	bv = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	l = bv
	goto G
n:
	bc = 0
	f = bb
	g = bc
	h = bc
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	s = O
	am = e + 4
	x = N
	an = 1
	goto I
z:
	if 1073741823 < P {
		I = F
		b = G
		y = H
		goto g
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		I = F
		b = G
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	b = G
	y = H
	goto g
K:
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto X
	}
	f = D
	g = d
	h = 0
	goto a
L:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 0
	P = av
	F = aw
	G = d
	H = aw
	goto z
X:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		f = D
		g = d
		h = E
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bB
	F = -1
	G = E
	H = ax
	goto z
A:
	a8 = 0
	p = a8
	q = a8
	r = o
	goto d
Y:
	p = i
	q = 0
	r = o
	goto d
Z:
	U = 0
	if c != 0 {
		p = U
		q = U
		r = c
		goto d
	}
	f = 0
	g = U
	h = b
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if c != 0 {
		goto aa
	}
	C = j
	goto e
M:
	aD = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aD != 0 {
		o = aD
		J = n
		goto O
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	bF = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn4376(m, aE, bG)
	a = m.M
	if bH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	T = S
	goto r
N:
	if az <= n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		T = R
		goto r
	}
	aC = aB
	S = R
	goto q
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		C = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = j
	goto e
P:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ab
	}
	bK = m.G18
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aN, bL)
	a = m.M
	if bM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aO = Fn4357(m, V)
	a = m.M
	if aO == 0 {
		goto A
	}
	i = aO
	goto s
C:
	goto Y
Q:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	bP = m.G18
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aR, bQ)
	a = m.M
	if bR == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aS = Fn4357(m, W)
	a = m.M
	if aS == 0 {
		goto C
	}
	t = aS
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	B = X
	aX = 3
	u = Y
	aY = e + 4
	goto S
T:
	bU = m.Env.PySet_Add(m, j, v)
	a = m.M
	if bU != 0 {
		p = a5
		q = v
		r = o
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		c = o
		n = J
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		c = o
		n = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = o
	n = J
	goto h
}
func Fn4457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, bm, e, j, aa, bn, L, bo, w, ab, ac, bp, bq, br, ad, k int32
	var bs, ae, bt, af, bu, bv, l, ag, ah, bw, bx, N, O, ai, aj, ak int32
	var al, s, am, x, an, ao, d, ap, aq, ar, as, D, at, by, bz, au int32
	var av, aw, E, bA, ax, bB, P, F, G, H, ay, I, b, y, c, n int32
	var bC, bD, az, bE, Q, aA, R, aB, aC, S, T, aD, aE, bF, bG, bH int32
	var aF, aG, aH, aI, U, o, J, aJ, aK, aL, bI, V, bJ, z, aM, aN int32
	var bK, bL, bM, aO, i, aP, bN, W, bO, A, aQ, aR, bP, bQ, bR, aS int32
	var t, bS, bT, X, Y, aT, aU, aV, aW, B, aX, u, aY, v, aZ, a0 int32
	var a1, a2, a3, a4, a5, bU, a6, a7, a8, p, q, r, a9, ba, bb, bc int32
	var Z, f, g, h, bd, be, bf, bg, bh, bi, bj, bk, bl, C int32
	K = 0
	bm = m.G0
	e = bm - 16
	m.G0 = e
	j = m.Env.PySet_New(m, K)
	a = m.M
	if j == K {
		goto b
	}
	aa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	k = w
m:
	bs = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if af == 0 {
		goto F
	}
	bu = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	l = bu
G:
	if l == 0 {
		bb = k
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = m.G23
	if bw == bx {
		goto H
	}
	s = 0
	am = e + 8
	x = l
	an = -2147483648
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	d = Fn4353(m, x, am, an)
	a = m.M
	if s == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	D = 0
	if d == D {
		bb = D
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G31
	if at == by {
		goto J
	}
	bz = m.G32
	if at != bz {
		goto K
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au <= 1073741823 {
		goto L
	}
	I = 0
	b = d
	y = 0
g:
	c = 0
	n = I
h:
	if y != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto N
	}
	if az <= n {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA < 1073741824 {
		aC = aA
		S = Q
		goto q
	}
	T = Q
r:
	o = T
	J = n + 1
O:
	if c == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bI, V, bJ)
	a = m.M
	if z == 0 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		i = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	i = z
s:
	aP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[45])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[49])))
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, W, bO)
	a = m.M
	if A == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	t = A
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G23
	if bS == bT {
		goto R
	}
	B = i
	aX = -2147483646
	u = 0
	aY = e + 8
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	v = Fn4353(m, B, aY, aX)
	a = m.M
	if u == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	a5 = 0
	if v != 0 {
		goto T
	}
	p = a5
	q = 0
	r = o
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		f = p
		g = q
		h = b
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		f = p
		g = q
		h = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = p
	g = q
	h = b
a:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if g == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	bl = m.G1
	Fn4354(m, bl+16453, 91, bl+2151)
	a = m.M
	C = K
e:
	m.G0 = e + 16
	return C
x:
	Z = 0
	f = Z
	g = Z
	h = Z
	goto a
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	bp = m.G18
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ac, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn4357(m, L)
	a = m.M
	if ad == 0 {
		goto x
	}
	k = ad
	goto m
F:
	bv = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	l = bv
	goto G
n:
	bc = 0
	f = bb
	g = bc
	h = bc
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto y
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	s = O
	am = e + 4
	x = N
	an = 1
	goto I
z:
	if 1073741823 < P {
		I = F
		b = G
		y = H
		goto g
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		I = F
		b = G
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	b = G
	y = H
	goto g
K:
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto X
	}
	f = D
	g = d
	h = 0
	goto a
L:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 0
	P = av
	F = aw
	G = d
	H = aw
	goto z
X:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		f = D
		g = d
		h = E
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bB
	F = -1
	G = E
	H = ax
	goto z
A:
	a8 = 0
	p = a8
	q = a8
	r = o
	goto d
Y:
	p = i
	q = 0
	r = o
	goto d
Z:
	U = 0
	if c != 0 {
		p = U
		q = U
		r = c
		goto d
	}
	f = 0
	g = U
	h = b
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if c != 0 {
		goto aa
	}
	C = j
	goto e
M:
	aD = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aD != 0 {
		o = aD
		J = n
		goto O
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	bF = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn4376(m, aE, bG)
	a = m.M
	if bH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	T = S
	goto r
N:
	if az <= n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		T = R
		goto r
	}
	aC = aB
	S = R
	goto q
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		C = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = j
	goto e
P:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ab
	}
	bK = m.G18
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aN, bL)
	a = m.M
	if bM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aO = Fn4357(m, V)
	a = m.M
	if aO == 0 {
		goto A
	}
	i = aO
	goto s
C:
	goto Y
Q:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	bP = m.G18
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aR, bQ)
	a = m.M
	if bR == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aS = Fn4357(m, W)
	a = m.M
	if aS == 0 {
		goto C
	}
	t = aS
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	B = X
	aX = 3
	u = Y
	aY = e + 4
	goto S
T:
	bU = m.Env.PySet_Add(m, j, v)
	a = m.M
	if bU != 0 {
		p = a5
		q = v
		r = o
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		c = o
		n = J
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		c = o
		n = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = o
	n = J
	goto h
}
func Fn5662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, aT, b, aU, N, O, Y, P, aV, aW, q, w, aX, aY, aZ, x int32
	var Z, c, a0, aa, a1, ab, a2, y, a3, a4, a5, ac, ad, a6, h, r int32
	var a7, ae, a8, af, a9, ba, d, z, ag, ah, Q, bb, ai, aj, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, A, B, bn, R, C, ak, e int32
	var bo, al, bp, am, bq, br, s, S, bs, D, bt, bu, bv, an, f, ao int32
	var ap, bw, aq, bx, ar, by, bz, t, bA, E, bB, bC, bD, as, g, at int32
	var au, bE, av, bF, aw, bG, bH, i, ax, bI, F, bJ, bK, bL, ay, j int32
	var az, aA, G, bM, bN, bO, bP, aB, bQ, bR, bS, bT, H, I, J, K int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, T, U, V, aO int32
	var W, k, l, n, o, p, aP, u, L, aQ, aR, aS, v int32
	var bU int64
	_, _ = aZ, a5
	X = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aU = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == X {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+99579, b)
	a = m.M
b:
	aS = m.G1
	Fn5423(m, aS+83836, 502, aS+1681)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	r = 0
	if h == r {
		k = r
		l = r
		n = r
		o = r
		p = r
		goto a
	}
	a7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if af == 0 {
		goto y
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = a9
z:
	if d != 0 {
		goto A
	}
	z = 0
	k = z
	l = z
	n = z
	o = z
	p = h
a:
	Fn5398(m, p)
	a = m.M
	Fn5398(m, l)
	a = m.M
	Fn5398(m, k)
	a = m.M
	Fn5398(m, n)
	a = m.M
	Fn5398(m, o)
	a = m.M
	aP = m.G1
	Fn5423(m, aP+83836, 503, aP+1681)
	a = m.M
	u = r
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		v = u
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		v = u
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = u
	goto c
C:
	a6 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = a6
	goto h
D:
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[52])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto C
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = a2
	goto h
f:
	if l2 != 1 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto d
g:
	P = 0
	aV = m.G1
	aW = Fn5541(m, l3, l1+l2<<2, b+64, P, b+60, l2, N, aV+84038, P)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < P {
		goto D
	}
	if l2 != 0 {
		c = q
		goto d
	}
	if q != 0 {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 100125
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+99579, b+32)
	a = m.M
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
y:
	ba = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = ba
	goto z
A:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G14
	if Q != bb {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto H
	}
	e = d
e:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[55])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto I
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	s = bq
J:
	if s != 0 {
		goto K
	}
	S = 0
	T = S
	U = S
	V = S
j:
	k = T
	l = 0
	n = U
	o = V
	p = e
	goto a
k:
	if 1073741823 < R {
		e = C
		goto e
	}
	ak = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		e = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = C
	goto e
G:
	bc = m.G12
	if Q != bc {
		goto L
	}
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = bf
l:
	if A != 0 {
		goto M
	}
	B = 0
	k = B
	l = d
	n = B
	o = B
	p = B
	goto a
H:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	R = aj
	C = d
	goto k
L:
	bg = m.G34
	if Q == bg {
		bh = m.G34
		bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
		bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		A = bj
		goto l
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	bm = m.Env.PyObject_Format(m, d, bl)
	a = m.M
	A = bm
	goto l
M:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bn
	C = A
	goto k
I:
	br = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	s = br
	goto J
m:
	W = 0
	k = W
	l = s
	n = W
	o = W
	p = e
	goto a
n:
	aO = 0
	k = f
	l = t
	n = aO
	o = aO
	p = e
	goto a
K:
	bs = m.G1
	D = m.Env.PyObject_Repr(m, s)
	a = m.M
	if D == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[54])))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = m.G14
	if bu == bv {
		f = D
		goto N
	}
	an = Fn5601(m, D, bt)
	a = m.M
	if an == 0 {
		goto m
	}
	f = an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bw = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[56])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ar == 0 {
		goto O
	}
	by = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	t = by
P:
	if t != 0 {
		goto Q
	}
	ax = 0
R:
	T = f
	U = ax
	V = 0
	goto j
O:
	bz = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	t = bz
	goto P
S:
	bI = m.G1
	F = m.Env.PyObject_Repr(m, i)
	a = m.M
	if F != 0 {
		goto T
	}
	k = f
	l = i
	n = g
	o = 0
	p = e
	goto a
Q:
	bA = m.G1
	E = m.Env.PyObject_Repr(m, t)
	a = m.M
	if E == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[54])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bD = m.G14
	if bC == bD {
		g = E
		goto U
	}
	as = Fn5601(m, E, bB)
	a = m.M
	if as == 0 {
		goto n
	}
	g = as
U:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[57])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto V
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	i = bG
W:
	if i != 0 {
		goto S
	}
	ax = g
	goto R
V:
	bH = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	i = bH
	goto W
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = m.G14
	if bK == bL {
		j = F
		goto q
	}
	ay = Fn5601(m, F, bJ)
	a = m.M
	if ay != 0 {
		j = ay
		goto q
	}
	k = f
	l = i
	n = g
	o = 0
	p = e
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	G = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = 25
	I = 31
	J = 2
	K = 7
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aF = Fn5548(m, b+64, 8, bQ+bR+bS+bT+28, aB<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aB)>>(uint(J)%32))&K|(aC<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aC)>>(uint(J)%32))&K)|(aD<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aD)>>(uint(J)%32))&K)|(aE<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aE)>>(uint(J)%32))&K))
	a = m.M
	if aF == 0 {
		T = f
		U = g
		V = j
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	u = aF
	goto B
}
func Fn5921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, B, a0, q, R, C, S, D, T, E, U, F, V, a1, a2 int32
	var G, W, H, X, I, Y, J, Z, r, a3, a4, a5, a6, a7, aa, ab int32
	var K, ac, L, a8, ad, ae, N, h, i, a9, ba, bb, bc, af, ag, bd int32
	var ah, be, bf, ai, c, bg, aj, bh, bi, d, ak, O, bj, P, bk, n int32
	var bl, j, al, am, e, an, ao, ap, aq, bm, ar, bn, as, bo, bp, at int32
	var s, au, av, aw, ax, bq, br, bs, bt, bu, f, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, Q, k, l, aH, aI, g, t, aJ, aK, u, aL, aM int32
	var v, aN, aO, o, w, bv, bw, bx, x, aP, aQ, y, aR, aS, z, aT int32
	var aU, A, aV, aW, aX, p int32
	var aY, by, bz int64
	_, _, _ = a5, bu, bx
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	B = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 63169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 20997
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+99579, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aX = m.G1
	Fn5784(m, aX+63068, 191, aX+1243)
	a = m.M
	p = 0
e:
	m.G0 = b + 128
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 63169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, w+99579, b+48)
	a = m.M
	goto c
C:
	o = i + 2
	goto b
D:
	o = i + 3
	goto b
f:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto E
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bh
F:
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if O == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bj == 0 {
		goto s
	}
	P = 0
	bk = m.G5
	n = m.Env.PySlice_New(m, bf, be, bk)
	a = m.M
	if n == P {
		f = P
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ai, n)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		f = P
		goto j
	}
	e = Fn5898(m, d, j)
	a = m.M
	if e != 0 {
		goto G
	}
	f = j
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto a
	}
	aE = f
H:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5784(m, aF+63068, 192, aF+1243)
	a = m.M
	Q = 0
	if aG == Q {
		g = Q
		goto k
	}
	k = aG
	l = Q
l:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		g = l
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = l
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = g
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 112 + l2<<2
	ac = ab
	L = l2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a8 == 0 {
		o = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	h = b + 112 + N<<2
	i = N
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9 == 0 {
		o = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ba != 0 {
		goto L
	}
	o = i + 1
	goto b
z:
	a6 = m.G1
	a7 = Fn5888(m, l3, R, b+80, b+112, l2, q, a6+63169)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto v
o:
	if l2 != 4 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn5888(m, l3, R, b+80, b+112, l2, q, a1+63169)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto q
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto r
L:
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bc == 0 {
		goto D
	}
	af = 4
	ag = i + af
	if ag != af {
		h = h + 16
		i = ag
		goto K
	}
	goto f
E:
	bi = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bi
	goto F
a:
	aD = m.G1
	Fn5784(m, aD+63068, 192, aD+1243)
	a = m.M
	k = c
	l = 0
	goto l
U:
	if 1073741823 < s {
		goto a
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto H
	}
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = m.G1
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+58385, b)
	a = m.M
	f = 0
	goto j
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto V
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bo
W:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if at < 0 {
		goto U
	}
	if 1073741823 < s {
		goto y
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		k = c
		l = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	k = c
	l = ax
	goto l
V:
	bp = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = bp
	goto W
}
func Fn5922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, B, a0, q, R, C, S, D, T, E, U, F, V, a1, a2 int32
	var G, W, H, X, I, Y, J, Z, r, a3, a4, a5, a6, a7, aa, ab int32
	var K, ac, L, a8, ad, ae, N, h, i, a9, ba, bb, bc, af, ag, bd int32
	var ah, be, bf, ai, c, bg, aj, bh, bi, d, ak, O, bj, P, bk, n int32
	var bl, j, al, am, e, an, ao, ap, aq, bm, ar, bn, as, bo, bp, at int32
	var s, au, av, aw, ax, bq, br, bs, bt, bu, f, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, Q, k, l, aH, aI, g, t, aJ, aK, u, aL, aM int32
	var v, aN, aO, o, w, bv, bw, bx, x, aP, aQ, y, aR, aS, z, aT int32
	var aU, A, aV, aW, aX, p int32
	var aY, by, bz int64
	_, _, _ = a5, bu, bx
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	B = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 47109
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 20997
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, r+99579, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aX = m.G1
	Fn5784(m, aX+47008, 194, aX+1243)
	a = m.M
	p = 0
e:
	m.G0 = b + 128
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 47109
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, w+99579, b+48)
	a = m.M
	goto c
C:
	o = i + 2
	goto b
D:
	o = i + 3
	goto b
f:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[66])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto E
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bh
F:
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if O == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bj == 0 {
		goto s
	}
	P = 0
	bk = m.G5
	n = m.Env.PySlice_New(m, bf, be, bk)
	a = m.M
	if n == P {
		f = P
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ai, n)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		f = P
		goto j
	}
	e = Fn5898(m, d, j)
	a = m.M
	if e != 0 {
		goto G
	}
	f = j
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto a
	}
	aE = f
H:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5784(m, aF+47008, 195, aF+1243)
	a = m.M
	Q = 0
	if aG == Q {
		g = Q
		goto k
	}
	k = aG
	l = Q
l:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		g = l
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = l
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = g
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 112 + l2<<2
	ac = ab
	L = l2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a8 == 0 {
		o = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	h = b + 112 + N<<2
	i = N
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9 == 0 {
		o = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ba != 0 {
		goto L
	}
	o = i + 1
	goto b
z:
	a6 = m.G1
	a7 = Fn5888(m, l3, R, b+80, b+112, l2, q, a6+47109)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto v
o:
	if l2 != 4 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn5888(m, l3, R, b+80, b+112, l2, q, a1+47109)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto q
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto r
L:
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bc == 0 {
		goto D
	}
	af = 4
	ag = i + af
	if ag != af {
		h = h + 16
		i = ag
		goto K
	}
	goto f
E:
	bi = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bi
	goto F
a:
	aD = m.G1
	Fn5784(m, aD+47008, 195, aD+1243)
	a = m.M
	k = c
	l = 0
	goto l
U:
	if 1073741823 < s {
		goto a
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto H
	}
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = m.G1
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+58385, b)
	a = m.M
	f = 0
	goto j
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto V
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bo
W:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if at < 0 {
		goto U
	}
	if 1073741823 < s {
		goto y
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		k = c
		l = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	k = c
	l = ax
	goto l
V:
	bp = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = bp
	goto W
}
func Fn6175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aY, b, aZ, F, G, Q, a0, a1, g, u, a2, a3, a4, v, R int32
	var w, S, a5, H, a6, q, T, x, a7, a8, a9, U, V, W, ba, bb int32
	var bc, X, d, bd, be, y, h, Y, Z, aa, ab, bf, ac, I, bg, ad int32
	var i, r, s, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, bh int32
	var bi, c, ap, J, aq, ar, as, bj, at, au, av, aw, j, bk, K, k int32
	var bl, ax, L, ay, N, az, bm, z, l, n, bn, bo, aA, aB, bp, bq int32
	var br, A, aC, aD, aE, bs, aF, bt, bu, aG, aH, B, aI, aJ, aK, aL int32
	var aM, o, aN, C, aO, aP, aQ, aR, aS, aT, p, bv, O, D, aU, f int32
	var E, aV, aW, aX, t int32
	var bw int64
	_, _ = a4, a9
	P = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aZ = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == P {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 43274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 100125
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+99579, b)
	a = m.M
a:
	aX = m.G1
	Fn6036(m, aX+43242, 125, aX+816)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		t = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		t = f
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		t = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = f
	goto d
q:
	if 1073741823 < O {
		f = D
		goto b
	}
	aU = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		f = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	goto b
c:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bv
	D = p
	goto q
f:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	if C == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		p = o
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		p = o
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto c
y:
	Fn6164(m, j, l, z, n)
	a = m.M
	aM = m.G1
	Fn6036(m, aM+43242, 130, aM+816)
	a = m.M
	p = 0
	goto c
i:
	aL = m.G1
	Fn6036(m, aL+43242, 126, aL+816)
	a = m.M
	f = 0
	goto b
j:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G23
	if bd != be {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bf = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[68])))
	if ac == 0 {
		goto C
	}
	i = ac
	r = y
	s = h
	ae = b + 56
	af = 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
E:
	e = m.Env.PyObject_Vectorcall(m, r, ae, af, i)
	a = m.M
	if s == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if e == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
F:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ar = J
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq
G:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if c == 0 {
		goto i
	}
	bj = m.G5
	if c != bj {
		goto H
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto b
	}
	av = m.G5
	aw = au + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	O = aw
	D = av
	goto q
I:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, W, bb)
	a = m.M
	if bc == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	X = Fn6039(m, H)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
	goto j
K:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
m:
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71])))
	H = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if q == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		d = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	d = q
	goto j
o:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = v
	goto m
p:
	a0 = m.G1
	a1 = Fn6142(m, l3, l1+l2<<2, b+56, b+52, l2, F, a0+43274)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto K
	}
	if l2 != 0 {
		w = g
		goto m
	}
	if g != 0 {
		w = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 43274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 100125
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+99579, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto p
e:
	aK = m.G1
	Fn6036(m, aK+43242, 126, aK+816)
	a = m.M
	f = 0
	goto b
u:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
C:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	B = y
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[68])))
	if ad == I {
		B = d
		goto u
	}
	i = ad
	r = d
	s = I
	ae = b + 60
	af = -2147483648
	goto D
H:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)+92))
	K = bk
N:
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto O
	}
	bl = m.G5
	if k != bl {
		goto P
	}
O:
	ax = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ax != 0 {
		K = ax
		goto N
	}
	L = 0
	z = L
	l = L
	n = L
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn != bo {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		o = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	o = c
	goto f
P:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
S:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
T:
	bm = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	z = k
	l = N
	n = bm
	goto Q
R:
	aB = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aB != 0 {
		o = aB
		goto f
	}
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = Fn6176(m, j, bq)
	a = m.M
	if br == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aC
	if A == aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bs = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aF {
		goto U
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aF + 1
U:
	Fn6164(m, j, l, z, n)
	a = m.M
	bu = m.G5
	p = bu
	goto c
}
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, F, a1, G, H, U, I, a2, a3, V, a4, o, W, J, X int32
	var a5, p, Y, K, Z, a6, q, aa, L, a7, r, a8, a9, ba, s, ab int32
	var ac, N, ad, bb, t, ae, bc, u, af, bd, v, ag, O, P, Q, ah int32
	var d, be, R, bf, g, ai, w, bg, bh, bi, x, aj, ak, y, al, am int32
	var z, an, ao, ap, aq, bj, bk, bl, ar, c, as, bm, e, at, bn, bo int32
	var h, au, av, aw, ax, i, ay, az, A, aA, aB, bp, bq, S, T, aC int32
	var aD, aE, aF, aG, f, j, aH, aI, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aQ, l, B, aR, aS, C, aT, aU, D, aV, aW, E, aX, aY, n int32
	var aZ, br, bs int64
	_, _ = ba, bi
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39826
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ap = m.G1
	Fn7086(m, ap+39799, 319, ap+964)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		n = l
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		n = l
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = l
	goto c
a:
	aQ = m.G1
	Fn7086(m, aQ+39799, k, aQ+964)
	a = m.M
	l = 0
	goto q
k:
	k = 326
	goto a
l:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	if e == 0 {
		i = d
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
B:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[81])))
	h = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if h != 0 {
		goto C
	}
	i = 0
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	A = 327
	if i == 0 {
		k = A
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		k = A
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = A
	goto a
D:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto E
	}
	bj = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ar = Fn7102(m, R)
	a = m.M
	if ar == 0 {
		goto k
	}
	c = ar
	goto l
m:
	ah = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, be, R, bf)
	a = m.M
	if g == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	c = g
	goto l
o:
	if l2 != 1 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[76])))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bd = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[77])))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	O = t
	P = u
	Q = v
	goto m
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	I = 0
	a2 = m.G1
	a3 = Fn7271(m, l3, l1+l2<<2, b+64, I, b+96, l2, G, a2+39826, I)
	a = m.M
	if a3 < I {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		J = V
		goto J
	}
	a4 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	J = o
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		K = X
		goto L
	}
	a5 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76])))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	K = p
L:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		L = Z
		goto N
	}
	a6 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[77])))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
N:
	if l2 != 0 {
		O = J
		P = K
		Q = L
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 != 0 {
		O = J
		P = K
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+99579, b+32)
	a = m.M
	goto d
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto p
C:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G23
	if bp == bq {
		goto Q
	}
	aG = b + 68
	f = 0
	j = c
	aH = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aI = 0
	aJ = Fn7097(m, j, aG, aH, aI)
	a = m.M
	if f == aI {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aJ != 0 {
		l = aJ
		goto q
	}
	goto k
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
S:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aD + 1
T:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aG = b + 64
	f = T
	j = S
	aH = 2
	goto R
}
func Fn8018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+99579, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn7746(m, aX+85913, 379, aX+2212)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+99579, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn7943(m, l3, V, b+56, L, b+72, l2, z, a5+86133, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn7943(m, l3, V, b+56, I, b+72, l2, z, a0+86133, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn7707(m, r)
	a = m.M
	Fn7707(m, q)
	a = m.M
	Fn7707(m, s)
	a = m.M
	aN = m.G1
	Fn7746(m, aN+85913, 380, aN+2212)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn7753(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn8006(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G9
	if c == bp {
		goto t
	}
	bq = m.G10
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G9
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[87])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn8006(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn8031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+99579, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn7746(m, aX+85659, 480, aX+2212)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+99579, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn7943(m, l3, V, b+56, L, b+72, l2, z, a5+86133, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn7943(m, l3, V, b+56, I, b+72, l2, z, a0+86133, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn7707(m, r)
	a = m.M
	Fn7707(m, q)
	a = m.M
	Fn7707(m, s)
	a = m.M
	aN = m.G1
	Fn7746(m, aN+85659, 481, aN+2212)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn7753(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn8006(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G9
	if c == bp {
		goto t
	}
	bq = m.G10
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G9
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn8006(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+99579, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn7746(m, aX+85629, 546, aX+2212)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+99579, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn7943(m, l3, V, b+56, L, b+72, l2, z, a5+86133, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn7943(m, l3, V, b+56, I, b+72, l2, z, a0+86133, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn7707(m, r)
	a = m.M
	Fn7707(m, q)
	a = m.M
	Fn7707(m, s)
	a = m.M
	aN = m.G1
	Fn7746(m, aN+85629, 547, aN+2212)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn7753(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[91])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[91])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn8006(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G9
	if c == bp {
		goto t
	}
	bq = m.G10
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G9
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn8006(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn8324(m *base.Module) int32 {
	a := m.M
	var aa, b, A, c, l, ab, ac, ad, ae, af, B, n, ag, ah, ai, aj int32
	var ak, C, h, al, am, an, ao, ap, aq, ar, D, o, as, at, au, av int32
	var aw, ax, E, p, ay, az, aA, aB, aC, aD, F, d, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, G, u, aM, aN, aO, aP, aQ, H, v, aR, aS, aT int32
	var aU, aV, I, w, aW, aX, aY, aZ, a0, J, q, a1, a2, a3, a4, a5 int32
	var a6, K, r, a7, a8, a9, ba, bb, bc, L, e, bd, be, bf, bg, bh int32
	var bi, bj, bk, N, i, bl, bm, bn, bo, bp, bq, br, O, s, bs, bt int32
	var bu, bv, bw, bx, P, f, by, bz, bA, bB, bC, bD, bE, bF, Q, j int32
	var bG, bH, bI, bJ, bK, bL, bM, R, g, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, S, t, bV, bW, bX, bY, bZ, b0, T, k, b1, b2, b3, b4, b5 int32
	var b6, b7, U, V, W, y, X, z, Y, Z, x int32
	var b8, b9 int64
	aa = m.G0
	b = aa - 96
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	l = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b8
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	B = Fn8352(m, b+76, b+80, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b9
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	C = Fn8352(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	D = Fn8352(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	E = Fn8352(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	F = Fn8352(m, b+60, b+80, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	G = Fn8352(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	H = Fn8352(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126]))) = H
	if H == 0 {
		goto a
	}
	v = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	I = Fn8352(m, b+48, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130]))) = I
	if I == 0 {
		goto a
	}
	w = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	J = Fn8352(m, b+44, b+80, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	K = Fn8352(m, b+40, b+80, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	L = Fn8352(m, b+36, b+80, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	N = Fn8352(m, b+32, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	O = Fn8352(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	P = Fn8352(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157]))) = P
	if P == 0 {
		goto a
	}
	f = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	Q = Fn8352(m, b+20, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	R = Fn8352(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	S = Fn8352(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = S
	if S == 0 {
		goto a
	}
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	T = Fn8352(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	U = Fn8352(m, b+4, b+80, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175]))) = U
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		x = 0
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	y = 0
	if W == y {
		Z = y
		goto c
	}
	x = y
b:
	m.G0 = b + 96
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = Z
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = A
		goto b
	}
	z = -1
	Y = X + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		x = z
		goto b
	}
	Z = z
	goto c
}
func Fn8596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aE, b, K, z, A, L, B, N, C, O, aF, aG, P, aH, k int32
	var Q, l, aI, D, aJ, n, R, E, F, S, G, T, aK, o, U, g int32
	var aL, V, W, aM, aN, aO, e, X, p, H, I, Y, aP, Z, aa, f int32
	var aQ, aR, ab, ac, ad, ae, c, af, ag, ah, aS, h, aT, aU, aV, aW int32
	var aX, q, ai, aj, i, ak, al, am, an, ao, ap, d, r, aq, ar, s int32
	var as, at, t, au, av, aw, u, aY, aZ, a0, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, j int32
	var a1, a2, J int64
	_, _, _, _ = aL, aO, aQ, a0
	y = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35584
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 4790
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+99579, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn8351(m, aD+35553, 177, aD+1011)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 35584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+99579, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[179])))
	if Y < 1 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aP != 24 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[179]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+906820+aa<<2)+1444))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	aQ = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aS = m.G2
	h = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	q = Fn8555(m, aT, aS+4654, aU, c, aV, aW, aX)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = q
		goto q
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		j = d
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = d
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		E = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn8542(m, l3, l1+l2<<2, b+64, b+80, l2, z, aF+35584)
	a = m.M
	if aG < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	aH = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
D:
	if 1 < uint32(l2) {
		e = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aI == 0 {
		aw = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		e = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aJ == 0 {
		aw = D
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		e = E
		goto a
	}
	aK = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[118])))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	e = o
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	E = n
	goto r
u:
	V = g + 5543
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto d
h:
	ak = m.G1
	Fn8351(m, ak+35553, 177, ak+1011)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto d
	}
	ao = i
	ap = an
	goto q
p:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto h
}
func Fn8850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aN, A, aO, s, L, N, aP, aQ, aR, O, h, aS, P, aT, Q int32
	var aU, aV, e, R, S, aW, t, aX, aY, B, aZ, a0, a1, T, i, a2 int32
	var a3, a4, a5, a6, C, U, V, a7, u, W, X, n, D, Y, a8, a9 int32
	var ba, Z, bb, bc, bd, aa, be, bf, bg, ab, bh, E, bi, v, ac, ad int32
	var bj, bk, bl, ae, j, bm, af, bn, ag, bo, bp, f, ah, ai, bq, w int32
	var br, bs, F, bt, bu, bv, aj, k, bw, bx, by, bz, bA, G, ak, al int32
	var bB, x, am, an, ao, bC, H, bD, y, ap, aq, bE, bF, bG, ar, l int32
	var bH, as, bI, at, bJ, bK, g, au, av, bL, bM, bN, bO, aw, ax, ay int32
	var az, o, I, aA, bP, bQ, bR, aB, bS, bT, bU, aC, bV, bW, bX, p int32
	var J, aD, bY, bZ, b0, aE, b1, b2, b3, aF, b4, b5, b6, b, c, aG int32
	var aH, q, r, aI, aJ, aK, aL, d, aM, z int32
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		h = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	h = s
i:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[185])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto B
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, h, P)
	a = m.M
	e = aU
C:
	if e != 0 {
		goto D
	}
	q = h
	r = 279
g:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		d = r
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		d = r
		goto a
	}
	aK = q
	aL = r
E:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
a:
	aM = m.G1
	Fn8768(m, aM+19193, d, aM+2674)
	a = m.M
	z = 0
h:
	return z
A:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto j
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR != 0 {
		goto F
	}
	d = 279
	goto a
j:
	O = Fn8770(m, A)
	a = m.M
	if O != 0 {
		h = O
		goto i
	}
	d = 279
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
B:
	aV = m.Env.PyObject_GetAttr(m, h, P)
	a = m.M
	e = aV
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[186])))
	aX = m.G5
	if t != aX {
		goto G
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	u = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if u == 0 {
		goto H
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto I
	}
	d = 281
	goto a
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		d = c
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		d = c
		goto a
	}
	aK = b
	aL = c
	goto E
J:
	a7 = m.Env.PyUnicode_Equal(m, e, t)
	a = m.M
	u = base.B2i32(a7 != 0)
	goto d
c:
	T = 279
	i = m.Env.PyObject_RichCompare(m, e, t, int32(2))
	a = m.M
	if i != 0 {
		goto K
	}
	b = e
	c = T
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G34
	if B == aZ {
		goto c
	}
	a0 = m.G12
	if B != a0 {
		goto L
	}
	if e != t {
		goto c
	}
	u = 1
	goto d
L:
	a1 = m.G14
	if B != a1 {
		goto c
	}
	if e != t {
		goto J
	}
	u = 1
	goto d
K:
	a2 = m.G9
	if i == a2 {
		goto m
	}
	a3 = m.G10
	if i == a3 {
		goto m
	}
	a4 = m.G5
	if i != a4 {
		goto M
	}
m:
	a5 = m.G9
	C = base.B2i32(i == a5)
N:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if 0 <= C {
		u = C
		goto d
	}
	b = e
	c = T
	goto b
M:
	a6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	C = a6
	goto N
H:
	ab = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[183])))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[187])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, E, bi)
	a = m.M
	if v == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		j = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	j = v
o:
	bm = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[188])))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ag == 0 {
		goto P
	}
	bo = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, af)
	a = m.M
	f = bo
Q:
	if f != 0 {
		goto R
	}
	b = j
	c = 285
	goto b
I:
	D = 281
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[189])))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[186])))
	ba = m.Env.PyDict_SetItem(m, n, a8, a9)
	a = m.M
	if ba < 0 {
		b = n
		c = D
		goto b
	}
	Z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[190])))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[191])))
	bd = m.Env.PyDict_SetItem(m, n, bb, bc)
	a = m.M
	if bd < 0 {
		b = n
		c = D
		goto b
	}
	aa = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[193])))
	bg = m.Env.PyDict_SetItem(m, n, be, bf)
	a = m.M
	if bg < 0 {
		b = n
		c = D
		goto b
	}
	z = n
	goto h
O:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto p
	}
	bj = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ad, bk)
	a = m.M
	if bl != 0 {
		goto S
	}
	d = 285
	goto a
p:
	ae = Fn8770(m, E)
	a = m.M
	if ae != 0 {
		j = ae
		goto o
	}
	d = 285
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
P:
	bp = m.Env.PyObject_GetAttr(m, j, af)
	a = m.M
	f = bp
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[194])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if f != bs {
		goto e
	}
	x = 1
f:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	ao = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[183])))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[187])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, H, bD)
	a = m.M
	if y == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		l = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	l = y
t:
	bH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[195])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if at == 0 {
		goto V
	}
	bJ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	g = bJ
W:
	if g != 0 {
		goto X
	}
	q = l
	r = 285
	goto g
Y:
	bB = m.Env.PyUnicode_Equal(m, f, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto f
e:
	aj = 285
	k = m.Env.PyObject_RichCompare(m, f, w, int32(2))
	a = m.M
	if k != 0 {
		goto Z
	}
	q = f
	r = aj
	goto g
T:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G34
	if F == bt {
		goto e
	}
	bu = m.G12
	if F != bu {
		goto aa
	}
	if f != w {
		goto e
	}
	x = 1
	goto f
aa:
	bv = m.G14
	if F != bv {
		goto e
	}
	if f != w {
		goto Y
	}
	x = 1
	goto f
Z:
	bw = m.G9
	if k == bw {
		goto u
	}
	bx = m.G10
	if k == bx {
		goto u
	}
	by = m.G5
	if k != by {
		goto ab
	}
u:
	bz = m.G9
	G = base.B2i32(k == bz)
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if 0 <= G {
		x = G
		goto f
	}
	q = f
	r = aj
	goto g
ab:
	bA = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	G = bA
	goto ac
s:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto ad
	}
	d = 293
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	bE = m.G18
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aq, bF)
	a = m.M
	if bG != 0 {
		goto ae
	}
	d = 285
	goto a
w:
	ar = Fn8770(m, H)
	a = m.M
	if ar != 0 {
		l = ar
		goto t
	}
	d = 285
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	bK = m.Env.PyObject_GetAttr(m, l, as)
	a = m.M
	g = bK
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bL = m.G9
	if g == bL {
		goto y
	}
	bM = m.G10
	if g == bM {
		goto y
	}
	bN = m.G5
	if g != bN {
		goto af
	}
y:
	bO = m.G9
	ax = base.B2i32(g == bO)
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ax == 0 {
		goto s
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	d = 287
	goto a
af:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto ag
	}
	b = g
	c = 285
	goto b
ah:
	I = 287
	aA = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[189])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[196])))
	bR = m.Env.PyDict_SetItem(m, o, bP, bQ)
	a = m.M
	if bR < 0 {
		b = o
		c = I
		goto b
	}
	aB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[190])))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[191])))
	bU = m.Env.PyDict_SetItem(m, o, bS, bT)
	a = m.M
	if bU < 0 {
		b = o
		c = I
		goto b
	}
	aC = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[197])))
	bX = m.Env.PyDict_SetItem(m, o, bV, bW)
	a = m.M
	if bX < 0 {
		b = o
		c = I
		goto b
	}
	z = o
	goto h
ad:
	J = 293
	aD = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[189])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[196])))
	b0 = m.Env.PyDict_SetItem(m, p, bY, bZ)
	a = m.M
	if b0 < 0 {
		b = p
		c = J
		goto b
	}
	aE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[190])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[191])))
	b3 = m.Env.PyDict_SetItem(m, p, b1, b2)
	a = m.M
	if b3 < 0 {
		b = p
		c = J
		goto b
	}
	aF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[198])))
	b6 = m.Env.PyDict_SetItem(m, p, b4, b5)
	a = m.M
	if 0 <= b6 {
		z = p
		goto h
	}
	b = p
	c = J
	goto b
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, be, b, ab, ac, J, K, ad, L, ae, N, af, bf, bg, h, y int32
	var ag, O, ah, bh, ai, bi, aj, P, ak, bj, al, bk, bl, z, am, an int32
	var A, ao, Q, R, l, ap, B, aq, ar, as, bm, at, bn, au, S, T int32
	var U, bo, av, bp, bq, n, br, aw, ax, bs, bt, bu, ay, az, C, aA int32
	var aB, D, aC, aD, aE, o, p, i, E, aF, V, bv, bw, aG, aH, aI int32
	var q, f, r, s, bx, aJ, by, W, bz, t, aK, aL, bA, bB, bC, aM int32
	var bD, X, bE, u, aN, aO, bF, bG, bH, aP, c, aQ, aR, aS, aT, bI int32
	var bJ, bK, bL, j, F, aU, Y, aV, d, bM, bN, Z, aa, aW, aX, aY int32
	var aZ, k, v, a0, a1, a2, a3, a4, a5, a6, e, a7, g, G, a8, a9 int32
	var H, ba, bb, I, bc, bd, w int32
	var bO, bP int64
	_, _ = br, bu
	x = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ab = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J <= -1 {
		goto b
	}
	if J == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16623
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	br = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto E
	}
	aw = n + 4790
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 0 {
		goto G
	}
	ax = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, n+99579, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aE = m.G1
	Fn8768(m, aE+16613, 488, aE+2674)
	a = m.M
	w = 0
e:
	m.G0 = b + 64
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		w = g
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		w = g
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		w = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = g
	goto e
a:
	a7 = m.G1
	Fn8768(m, a7+16613, e, a7+2674)
	a = m.M
	g = 0
	goto c
d:
	bx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[183])))
	if r == 0 {
		goto I
	}
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[202])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, W, bz)
	a = m.M
	if t == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		d = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aK + 1
	d = t
o:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G23
	if bM == bN {
		goto K
	}
	k = 0
	v = d
	a0 = -2147483646
	a1 = s
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	a2 = Fn8760(m, v, a1, a0)
	a = m.M
	if k == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if a2 != 0 {
		g = a2
		goto c
	}
	e = 495
	goto a
q:
	q = aH
	f = aI
	r = 1
	s = b + 36
	goto d
r:
	E = b + 36
	aF = m.G9
	V = base.B2i32(i == aF)
	if i == aF {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	bv = m.G10
	if i == bv {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	bw = m.G5
	if i == bw {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	aG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aG {
		q = o
		f = p
		r = aG
		s = E
		goto d
	}
	e = 494
	goto a
M:
	if h == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto N
	case 1:
		Q = 0
		R = x
		goto s
	case 2:
		an = x
		goto t
	case 3:
		goto O
	default:
		goto D
	}
l:
	bf = m.G1
	bg = Fn8824(m, l3, l1+l2<<2, b+32, b+48, l2, J, bf+16623)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg < 0 {
		goto M
	}
	if h != 0 {
		O = h
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	O = y
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		P = ah
		goto R
	}
	bh = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ai {
		goto S
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ai + 1
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	P = aj
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		o = P
		p = O
		i = ak
		goto r
	}
	bj = m.G9
	al = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < al {
		goto T
	}
	bk = m.G9
	*(*int32)(unsafe.Add(a, uint32(bk))) = al + 1
T:
	bl = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	aH = P
	aI = O
	goto q
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	goto l
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto m
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto n
u:
	if U != 0 {
		o = S
		p = T
		i = U
		goto r
	}
	bo = m.G9
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < av {
		goto X
	}
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(bp))) = av + 1
X:
	bq = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	aH = S
	aI = T
	goto q
v:
	bm = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < at {
		goto Y
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	S = au
	T = ar
	U = as
	goto u
N:
	B = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ar = B
	as = 0
	goto v
s:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if Q == 0 {
		ar = l
		as = R
		goto v
	}
	S = Q
	T = l
	U = R
	goto u
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	Q = A
	R = an
	goto s
O:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	an = z
	goto t
E:
	aw = n + 5543
	goto F
G:
	ax = 0
	goto H
I:
	bD = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[201])))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, X, bE)
	a = m.M
	if u == 0 {
		goto ad
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		c = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
	c = u
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aS == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto x
	}
	bI = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	j = bI
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto ae
	}
	if 1073741823 < F {
		g = j
		goto c
	}
	aU = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
J:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bA = m.G18
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aL, bB)
	a = m.M
	if bC != 0 {
		goto af
	}
	e = 495
	goto a
z:
	aM = Fn8770(m, W)
	a = m.M
	if aM != 0 {
		d = aM
		goto o
	}
	e = 495
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ad:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bF = m.G18
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aO, bG)
	a = m.M
	if bH != 0 {
		goto ag
	}
	e = 497
	goto a
A:
	aP = Fn8770(m, X)
	a = m.M
	if aP != 0 {
		c = aP
		goto w
	}
	e = 497
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
x:
	if aR == 0 {
		goto ah
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if bJ != 0 {
		bK = Fn8778(m, c, f)
		a = m.M
		j = bK
		goto y
	}
ah:
	bL = Fn8779(m, c, f)
	a = m.M
	j = bL
	goto y
ae:
	Y = 497
	if 1073741823 < F {
		e = Y
		goto a
	}
	aV = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = Y
	goto a
K:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	k = aa
	v = Z
	a0 = 3
	a1 = b + 32
	goto L
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, y, aT, p, O, z, P, A, Q, B, R, C, S, aU, aV int32
	var D, T, E, U, F, V, G, W, q, aW, aX, aY, aZ, a0, X, Y int32
	var H, Z, I, a1, aa, ab, J, h, i, a2, a3, a4, a5, ac, ad, a6 int32
	var ae, j, k, l, e, a7, af, a8, a9, c, ag, ba, bb, f, ah, K int32
	var ai, aj, ak, bc, al, bd, am, be, bf, d, an, ao, bg, bh, r, ap int32
	var L, aq, ar, as, at, au, av, aw, ax, ay, bi, s, N, az, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, n, t, bj, bk, bl, u, aI, aJ, v int32
	var aK, aL, w, aM, aN, x, aO, aP, aQ, o int32
	var aR, bm, bn int64
	_, _ = aY, bl
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bm = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+99579, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aQ = m.G1
	Fn8917(m, aQ+71087, 591, aQ+2374)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, t+99579, b+32)
	a = m.M
	goto b
A:
	n = i + 2
	goto a
B:
	n = i + 3
	goto a
e:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[206])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto C
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = a8
D:
	if c == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483644), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	K = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aj = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		goto r
	}
	bc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[208])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if am == 0 {
		goto G
	}
	be = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	d = be
H:
	if d == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto k
	}
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		ar = L
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq
J:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if r == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= 1073741823 {
		goto K
	}
	g = f
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if l == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if j == 0 {
		o = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		o = g
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = g
	goto d
v:
	X = 0
	Y = (X - l2) & 3
	if Y == X {
		J = l2
		goto L
	}
	H = b + 96 + l2<<2
	Z = Y
	I = l2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		n = I
		goto a
	}
	aa = I + 1
	ab = Z + -1
	if ab != 0 {
		H = H + 4
		Z = ab
		I = aa
		goto M
	}
	J = aa
L:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + J<<2
	i = J
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2 == 0 {
		n = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a3 != 0 {
		goto O
	}
	n = i + 1
	goto a
x:
	aZ = m.G1
	a0 = Fn9042(m, l3, O, b+64, b+96, l2, p, aZ+71290)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto v
n:
	if l2 != 4 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto e
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aU = m.G1
	aV = Fn9042(m, l3, O, b+64, b+96, l2, p, aU+71290)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto v
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto o
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto p
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto q
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a5 == 0 {
		goto B
	}
	ac = 4
	ad = i + ac
	if ad != ac {
		h = h + 16
		i = ad
		goto N
	}
	goto e
C:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = a9
	goto D
w:
	if 1073741823 < N {
		g = s
		goto f
	}
	az = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		g = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = s
	goto f
s:
	ay = m.G1
	Fn8917(m, ay+71087, 593, ay+2374)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 0
	N = bi
	goto w
r:
	ax = m.G1
	Fn8917(m, ax+71087, 592, ax+2374)
	a = m.M
	g = 0
	goto f
G:
	bf = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	d = bf
	goto H
K:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	s = f
	N = aw
	goto w
}
func Fn9172(m *base.Module) int32 {
	a := m.M
	var U, b, w, c, s, V, W, X, Y, Z, x, d, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, y, p, ar int32
	var as, at, au, av, aw, z, i, ax, ay, az, aA, aB, aC, aD, aE, A int32
	var j, aF, aG, aH, aI, aJ, aK, aL, aM, B, e, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, C, aW, aX, aY, aZ, D, f, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, E, q, bd, be, bf, bg, bh, bi int32
	var F, o, bj, bk, bl, bm, bn, bo, bp, G, r, bq, br, bs, bt, bu int32
	var bv, H, k, bw, bx, by, bz, bA, bB, bC, bD, I, l, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, J, n, bM, bN, bO, bP, bQ, bR, bS, bT, K int32
	var g, bU, bV, bW, bX, bY, bZ, L, b0, b1, b2, b3, N, h, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, O, P, Q, u, R, v, S, T, t int32
	var cd int64
	U = m.G0
	b = U - 128
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	x = Fn9185(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	y = Fn9185(m, b+56, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	z = Fn9185(m, b+52, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	A = Fn9185(m, b+48, b+64, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	B = Fn9185(m, b+44, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	D = Fn9185(m, b+40, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	E = Fn9185(m, b+36, b+64, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	F = Fn9185(m, b+32, b+64, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	G = Fn9185(m, b+28, b+64, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	H = Fn9185(m, b+24, b+64, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	I = Fn9185(m, b+20, b+64, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	J = Fn9185(m, b+16, b+64, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	K = Fn9185(m, b+12, b+64, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	cd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	N = Fn9185(m, b+8, b+64, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	O = Fn9185(m, b+4, b+64, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306]))) = O
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	u = 0
	if Q == u {
		T = u
		goto c
	}
	t = u
b:
	m.G0 = b + 128
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = T
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		t = w
		goto b
	}
	v = -1
	S = R + v
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		t = v
		goto b
	}
	T = v
	goto c
}
func Fn9860(m *base.Module) int32 {
	a := m.M
	var aw, b, c, ax, ay, az, aA, aB, aC, J, K, aD, L, N, O, P int32
	var d, aE, aF, Q, e, aG, aH, R, f, aI, aJ, S, g, aK, aL, T int32
	var h, aM, aN, U, i, aO, aP, V, j, aQ, aR, W, k, aS, aT, X int32
	var l, aU, aV, Y, n, aW, aX, Z, o, aY, aZ, aa, p, a0, a1, ab int32
	var q, a2, a3, ac, r, a4, a5, ad, s, a6, a7, ae, t, a8, a9, af int32
	var u, ba, bb, ag, v, bc, bd, ah, w, be, bf, ai, x, bg, bh, aj int32
	var y, bi, bj, ak, z, bk, bl, al, A, bm, bn, am, B, bo, bp, an int32
	var C, bq, br, ao, D, bs, bt, ap, E, bu, bv, aq, F, bw, bx, ar int32
	var G, by, bz, as, H, bA, bB, at, I, bC, bD, au, av int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	aw = m.G0
	b = aw - 144
	m.G0 = b
	c = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bJ
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	bR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	J = m.Env.PyTuple_FromArray(m, b, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[328])))
	L = m.G5
	N = m.Env.PySlice_New(m, L, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[329]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[331]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[338]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[341]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346]))) = V
	if V == 0 {
		goto a
	}
	j = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351]))) = X
	if X == 0 {
		goto a
	}
	l = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[353]))) = Y
	if Y == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[357]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[359]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[362]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[364]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[366]))) = ae
	if ae == 0 {
		goto a
	}
	t = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368]))) = af
	if af == 0 {
		goto a
	}
	u = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[371]))) = ag
	if ag == 0 {
		goto a
	}
	v = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[373]))) = ah
	if ah == 0 {
		goto a
	}
	w = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[376]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	aj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[379]))) = aj
	if aj == 0 {
		goto a
	}
	y = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[386]))) = am
	if am == 0 {
		goto a
	}
	B = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[389]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[391]))) = ao
	if ao == 0 {
		goto a
	}
	D = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[393]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[396]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	ar = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[399]))) = ar
	if ar == 0 {
		goto a
	}
	G = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	as = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[401]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	at = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[404]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[406]))) = au
	if au != 0 {
		av = 0
		goto b
	}
a:
	av = -1
b:
	m.G0 = b + 144
	return av
}
func Fn10788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, R, q, S, A, T, B, U, C, V, D, aY, aZ, E int32
	var W, F, X, G, Y, r, a0, a1, a2, H, a3, a4, Z, aa, I, J int32
	var a5, K, L, f, g, a6, a7, a8, a9, ab, ac, ba, ad, h, bb, N int32
	var bc, l, ae, af, bd, be, bf, ag, c, bg, ah, bh, ai, bi, bj, i int32
	var bk, bl, O, P, aj, ak, al, am, n, j, an, ao, ap, d, aq, ar int32
	var as, at, au, av, bm, aw, bn, ax, bo, bp, e, bq, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, s, aH, aI, aJ, k, t, aK, aL, u, aM, aN int32
	var v, aO, aP, o, w, br, bs, bt, x, aQ, aR, y, aS, aT, z, aU int32
	var aV, aW, p int32
	var bu, bv int64
	_, _ = a2, bt
	Q = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	if l3 == Q {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+99579, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aW = m.G1
	Fn10624(m, aW+86643, 138, aW+2289)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+99579, b+32)
	a = m.M
	goto c
C:
	o = g + 2
	goto b
D:
	o = g + 3
	goto b
E:
	o = l2 + J
	goto b
f:
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[409])))
	N = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[410])))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bb, N, bc)
	a = m.M
	if l == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	c = l
o:
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[411])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto G
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, ah)
	a = m.M
	i = bi
H:
	if i == 0 {
		s = c
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G23
	if bk == bl {
		goto I
	}
	n = c
	j = 0
	an = b + 80 | 4
	ao = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	ap = 0
	d = Fn10622(m, n, an, ao, ap)
	a = m.M
	if j == ap {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if d == 0 {
		goto a
	}
	bm = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[412])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ax == 0 {
		goto K
	}
	bo = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, h, aw)
	a = m.M
	e = bo
L:
	if e == 0 {
		goto s
	}
	bq = m.Env.PyObject_SetItem(m, e, ad, d)
	a = m.M
	if bq < 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		k = aC
		goto v
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	k = aE
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		p = k
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		p = k
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
w:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		L = l2
		goto M
	}
	I = b + 64 + l2<<2
	J = 0
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		goto E
	}
	K = J + 1
	if aa^K != 3 {
		I = I + 4
		J = K
		goto N
	}
	L = l2 + K
M:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 64 + L<<2
	g = L
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 == 0 {
		o = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a7 != 0 {
		goto P
	}
	o = g + 1
	goto b
z:
	H = 0
	a3 = m.G1
	a4 = Fn10751(m, l3, S, b+80, H, b+64, l2, q, a3+86813, H)
	a = m.M
	if a4 < H {
		goto c
	}
	goto w
l:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	aY = m.G1
	aZ = Fn10751(m, l3, S, b+80, D, b+64, l2, q, aY+86813, D)
	a = m.M
	if aZ < D {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto m
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto n
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a9 == 0 {
		goto D
	}
	ab = g + 4
	if ab != 3 {
		f = f + 16
		g = ab
		goto O
	}
	goto f
a:
	aJ = m.G1
	Fn10624(m, aJ+86643, 139, aJ+2289)
	a = m.M
	k = 0
	goto v
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto W
	}
	bd = m.G18
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, af, be)
	a = m.M
	if bf == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ag = Fn10627(m, N)
	a = m.M
	if ag == 0 {
		goto a
	}
	c = ag
	goto o
G:
	bj = m.Env.PyObject_GetAttr(m, h, ah)
	a = m.M
	i = bj
	goto H
p:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
X:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
Y:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = O
	j = P
	an = b + 80
	ao = 4
	goto J
K:
	bp = m.Env.PyObject_GetAttr(m, h, aw)
	a = m.M
	e = bp
	goto L
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if e == 0 {
		goto a
	}
	s = e
	goto p
}
func Fn10818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, L, a0, B, C, N, D, O, E, a1, a2, P, a3, Q, a4 int32
	var R, F, a5, t, a6, a7, a8, u, S, T, v, U, G, H, V, a9 int32
	var W, ba, X, l, c, f, j, bb, Y, Z, aa, bc, bd, be, w, ab int32
	var ac, ad, bf, ae, bg, af, bh, bi, ag, ah, ai, n, aj, bj, bk, bl int32
	var bm, d, bn, bo, ak, al, x, am, bp, I, bq, o, an, ao, br, bs int32
	var bt, ap, e, bu, bv, J, K, aq, ar, as, at, p, k, au, av, aw int32
	var ax, ay, az, aA, aB, bw, bx, by, aC, bz, aD, bA, bB, aE, aF, bC int32
	var aG, bD, bE, y, aH, aI, aJ, aK, aL, aM, aN, aO, aP, q, aQ, aR int32
	var g, h, aS, aT, r, aU, i, z, aV, aW, A, aX, aY, s int32
	var bF int64
	_, _, _ = a8, bb, be
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76841
	bb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Y = j + 4790
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto z
	}
	Z = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto B
	}
	aa = j + 20997
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+99579, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ad = m.G1
	Fn10624(m, ad+71393, 309, ad+2289)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		s = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = i
	goto c
a:
	aU = m.G1
	Fn10624(m, aU+71393, r, aU+2289)
	a = m.M
	i = 0
	goto d
D:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[412])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if af == 0 {
		goto E
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bh
F:
	if 0 <= ag {
		goto G
	}
	g = f
	h = 310
e:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		r = h
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto D
	}
	r = 310
	goto a
l:
	switch l2 + -1 {
	case 0:
		G = 0
		goto o
	case 1:
		goto H
	default:
		goto w
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	E = 0
	a1 = m.G1
	a2 = Fn10751(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, a1+76841, E)
	a = m.M
	if a2 < E {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P != 0 {
		F = P
		goto I
	}
	a3 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Q {
		goto J
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	F = R
I:
	if l2 != 0 {
		l = F
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 != 0 {
		l = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+99579, b+32)
	a = m.M
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto m
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		l = G
		goto f
	}
	a9 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < W {
		goto N
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = W + 1
N:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	l = X
	goto f
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	G = v
	goto o
x:
	Y = j + 5543
	goto y
z:
	Z = 1
	goto A
B:
	aa = j + 100125
	goto C
E:
	bi = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bi
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	n = m.G1
	aj = 0
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[416])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[409])))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[417])))
	d = Fn10618(m, n+817744, aj, bj, aj, bk, bl, bm)
	a = m.M
	if d == 0 {
		r = 311
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[418])))
	ak = 0
	al = m.Env.PyObject_CallObject(m, bo, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	x = 311
	if al == ak {
		g = d
		h = x
		goto e
	}
	am = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[409])))
	I = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[419])))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bp, I, bq)
	a = m.M
	if o == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	e = o
q:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G23
	if bu == bv {
		goto Q
	}
	p = e
	k = 0
	au = b + 60
	av = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aw = 0
	ax = Fn10622(m, p, au, av, aw)
	a = m.M
	if k == aw {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if ax == 0 {
		g = d
		h = x
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ax
	bx = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bx + 5910
	by = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[411])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aD == 0 {
		goto S
	}
	bA = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, d)
	a = m.M
	aE = bA
T:
	aF = 0
	if aF <= aE {
		goto U
	}
	aO = 318
V:
	aP = m.G1
	Fn10624(m, aP+71393, aO, aP+2289)
	a = m.M
	q = aF
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		i = q
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto d
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto W
	}
	br = m.G18
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ao, bs)
	a = m.M
	if bt == 0 {
		g = d
		h = x
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ap = Fn10627(m, I)
	a = m.M
	if ap == 0 {
		g = d
		h = x
		goto e
	}
	e = ap
	goto q
Q:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	p = J
	k = K
	au = b + 56
	av = 2
	goto R
S:
	bB = m.Env.PyObject_SetAttr(m, c, aC, d)
	a = m.M
	aE = bB
	goto T
U:
	bC = m.G5
	if l == bC {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if y != 0 {
		goto aa
	}
	aO = 320
	goto V
g:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		q = aL
		goto s
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	q = aN
	goto s
aa:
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
	goto g
}
func Fn11429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aR, b, aS, y, z, H, A, aT, aU, i, q, aV, aW, aX, r int32
	var I, c, J, K, aY, aZ, d, L, N, s, a0, a1, a2, O, P, a3 int32
	var a4, a5, a6, Q, R, S, T, U, a7, a8, t, a9, ba, n, V, W int32
	var X, bb, Y, bc, Z, bd, be, f, aa, bf, ab, bg, ac, bh, bi, e int32
	var ad, ae, bj, bk, o, af, B, ag, ah, ai, aj, ak, u, C, bl, bm int32
	var bn, al, am, bo, bp, k, an, ao, ap, aq, bq, ar, br, as, bs, bt int32
	var l, at, au, v, D, bu, bv, bw, av, aw, bx, by, E, ax, ay, az int32
	var w, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, F, x, aM int32
	var j, aN, g, h, aO, aP, aQ, p int32
	var bz int64
	_, _ = aX, a2
	G = 0
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aS = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == G {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+99579, b)
	a = m.M
b:
	aQ = m.G1
	Fn11290(m, aQ+29469, 404, aQ+2615)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
c:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		p = g
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = g
	goto d
a:
	aN = m.G1
	Fn11290(m, aN+29469, j, aN+2615)
	a = m.M
	g = 0
	h = c
	goto c
v:
	a3 = m.G9
	if d == a3 {
		goto j
	}
	a4 = m.G10
	if d == a4 {
		goto j
	}
	a5 = m.G5
	if d != a5 {
		goto w
	}
j:
	a6 = m.G9
	R = base.B2i32(d == a6)
x:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if R != 0 {
		goto y
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	t = 406
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = Fn11284(m, ba, b+68, -2147483647)
	a = m.M
	if n == U {
		j = t
		goto a
	}
	V = 0
	Fn11323(m, n, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		j = t
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = t
	goto a
z:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
A:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d != 0 {
		goto v
	}
	j = 405
	goto a
h:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto f
i:
	A = 0
	aT = m.G1
	aU = Fn11373(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aT+29488, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU < A {
		goto z
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 29488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+99579, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto i
e:
	aM = m.G1
	Fn11290(m, aM+29469, x, aM+2615)
	a = m.M
	g = 0
	h = c
	goto c
m:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11290(m, aK+29469, aI, aK+2615)
	a = m.M
	F = 0
	if aL == F {
		p = F
		goto d
	}
	g = F
	h = aL
	goto c
D:
	aG = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 405
	if aG != 0 {
		x = aH
		goto e
	}
	aI = aH
	aJ = d
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 1073741823 {
		goto E
	}
	x = 407
	goto e
F:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto D
	}
	x = 405
	goto e
w:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Q < 0 {
		goto F
	}
	R = Q
	goto x
y:
	bb = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[423])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Z == 0 {
		goto G
	}
	bd = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = bd
H:
	aa = 407
	if f == 0 {
		j = aa
		goto a
	}
	bf = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[424])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ac == 0 {
		goto I
	}
	bh = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = bh
J:
	if e == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto g
	}
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		ah = B
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag
L:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = b + 68
	ak = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[427])))
	C = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[428])))
	if C != bl {
		goto M
	}
	al = 24
N:
	am = *(*int32)(unsafe.Add(a, uint32(u+al)))
	if am == 0 {
		goto o
	}
	bo = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aj, -2147483646, 0)
	a = m.M
	k = bo
O:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if k == 0 {
		j = aa
		goto a
	}
	bq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[429])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if as == 0 {
		goto P
	}
	bs = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	l = bs
Q:
	if l == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	at = b + 68
	au = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[430])))
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[428])))
	if D != bu {
		goto S
	}
	av = 24
T:
	aw = *(*int32)(unsafe.Add(a, uint32(v+av)))
	if aw == 0 {
		goto r
	}
	bx = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, at, -2147483646, 0)
	a = m.M
	E = bx
U:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if E != 0 {
		w = E
		goto V
	}
R:
	az = m.G1
	Fn11290(m, az+29469, 408, az+2615)
	a = m.M
	w = 0
V:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		g = w
		h = c
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		g = w
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = w
	h = c
	goto c
G:
	be = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = be
	goto H
I:
	bi = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = bi
	goto J
o:
	bp = m.Env.PyObject_VectorcallDict(m, u, aj, int32(-2147483646), int32(0))
	a = m.M
	k = bp
	goto O
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if bm&8 == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+28))
	al = bn
	goto N
P:
	bt = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	l = bt
	goto Q
r:
	by = m.Env.PyObject_VectorcallDict(m, v, at, int32(-2147483646), int32(0))
	a = m.M
	E = by
	goto U
S:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if bv&8 == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+28))
	av = bw
	goto T
E:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 407
	if aE == 0 {
		aI = aF
		aJ = f
		goto m
	}
	x = aF
	goto e
}
func Fn11504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aX, b, c, L, N, f, O, P, Q, G, H, R, S, aY, aZ int32
	var a0, w, T, s, t, x, U, a1, a2, a3, y, a4, a5, a6, z, V int32
	var W, a7, X, a8, Y, a9, ba, h, bb, bc, u, A, Z, bd, B, aa int32
	var be, i, bf, bg, I, J, ab, ac, ad, ae, q, af, v, ag, g, ah int32
	var ai, aj, ak, bh, bi, bj, l, al, d, am, an, e, K, bk, ao, bl int32
	var bm, ap, bn, bo, bp, bq, aq, C, ar, as, at, au, av, aw, n, ax int32
	var ay, az, aA, aB, aC, aD, aE, br, bs, bt, bu, D, E, aF, j, k int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, o, F, aQ, aR, aS, aT int32
	var aU, aV, aW, p int32
	_, _, _ = a3, a6, bu
	r = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == r {
		p = r
		goto a
	}
	L = 1
	if L < l2 {
		goto z
	}
	N = L
A:
	f = m.Env.PyTuple_FromArray(m, l1+4, N+-1)
	a = m.M
	if f != 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		p = r
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		aW = r
		goto j
	}
	p = r
a:
	m.G0 = b + 80
	return p
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = aW
	goto a
B:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	if l3 == Q {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G <= -1 {
		goto b
	}
	if G == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	S = 0
	aY = m.G1
	aZ = Fn11497(m, l3, l1+l2<<2, b+68, c, b+64, S, G, aY+31097, 1)
	a = m.M
	if aZ < S {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = a0
E:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x != 0 {
		goto F
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 61028
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, U+54049, b+32)
	a = m.M
G:
	aP = m.G1
	Fn11451(m, aP+31004, 15, aP+1455)
	a = m.M
H:
	o = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		p = o
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		p = o
		goto a
	}
	aW = o
	goto j
z:
	N = l2
	goto A
b:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aO = m.G1
	Fn11451(m, aO+31004, 13, aO+1455)
	a = m.M
	p = 0
	goto a
F:
	a7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[431])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if Y == 0 {
		goto I
	}
	a9 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, x, X)
	a = m.M
	h = a9
J:
	if h == 0 {
		goto G
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[432])))
	u = m.Env.PyNumber_Add(m, bc, h)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto K
	}
	if 1073741823 < A {
		goto p
	}
	Z = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bd = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if B != 0 {
		goto L
	}
	aC = 0
	aD = 16
	aE = bd + 16633
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	br = m.G1
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+54049, b+48)
	a = m.M
	D = aC
	E = aD
h:
	aF = m.G1
	Fn11451(m, aF+31004, E, aF+1455)
	a = m.M
	j = D
	k = 0
e:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if j == 0 {
		o = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		o = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto d
D:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 31097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+99579, b)
	a = m.M
	goto b
k:
	if l2 < 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	s = w
	goto E
I:
	ba = m.Env.PyObject_GetAttr(m, x, X)
	a = m.M
	h = ba
	goto J
f:
	aB = m.G1
	Fn11451(m, aB+31004, 18, aB+1455)
	a = m.M
	j = g
	k = 0
	goto e
r:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
c:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if d == 0 {
		goto f
	}
	goto r
K:
	if 1073741823 < A {
		goto t
	}
	av = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = m.G1
	Fn11451(m, aw+31004, 15, aw+1455)
	a = m.M
	goto H
L:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		i = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = be
O:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = m.G23
	if bf == bg {
		goto P
	}
	q = 0
	af = b + 72
	v = i
	ag = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	g = Fn11477(m, v, af, ag)
	a = m.M
	if q == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if g != 0 {
		goto R
	}
	D = 0
	E = 16
	goto h
P:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
S:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
T:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	q = J
	af = b + 68
	v = I
	ag = 3
	goto Q
R:
	bh = m.Env.PyObject_SetAttr(m, s, u, g)
	a = m.M
	if bh == -1 {
		D = g
		E = 17
		goto h
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bj == 0 {
		aC = g
		aD = 18
		aE = bi + 61028
		goto M
	}
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		D = g
		E = 18
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	d = m.Env.PyNumber_Add(m, l, f)
	a = m.M
	if d == 0 {
		n = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	if ao == 0 {
		goto V
	}
	bl = m.G1
	bm = m.Env.Py_EnterRecursiveCall(m, bl+10430)
	a = m.M
	if bm != 0 {
		n = e
		goto c
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, K, d, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		C = ap
		goto x
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		n = e
		goto c
	}
	bo = m.G1
	bp = m.G19
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+41256)
	a = m.M
	n = e
	goto c
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		j = g
		k = C
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		j = g
		k = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = g
	k = C
	goto e
V:
	aq = m.Env.PyObject_Call(m, K, d, e)
	a = m.M
	if aq == 0 {
		n = e
		goto c
	}
	C = aq
	goto x
}
