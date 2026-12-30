//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p117"
	"unsafe"
)

func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, R, aY, u, S, F, T, G, U, H, aZ, a0, I, V, J int32
	var W, v, a1, a2, a3, K, a4, a5, X, L, N, Y, a6, Z, aa, O int32
	var l, n, a7, a8, a9, ba, ab, ac, e, c, bb, P, bc, p, ad, ae int32
	var bd, be, bf, af, h, ag, ah, ai, w, aj, bg, bh, i, ak, al, am int32
	var an, bi, bj, o, ao, ap, aq, x, ar, as, at, au, av, bk, bl, j int32
	var aw, ax, ay, y, z, az, aA, aB, aC, aD, aE, aF, q, A, r, aG int32
	var aH, aI, aJ, aK, aL, d, aM, Q, aN, f, g, aO, aP, k, B, aQ int32
	var aR, s, C, bm, bn, bo, D, aS, aT, E, aU, aV, aW, t int32
	var bp int64
	_, _ = a3, bo
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto j
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+102398, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aW = m.G1
	Fn359(m, aW+88131, 928, aW+2146)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21592
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+102398, b+32)
	a = m.M
	goto d
y:
	s = l + 2
	goto b
z:
	s = l + 3
	goto b
g:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if p == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		h = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	h = p
l:
	ag = m.Env.PyObject_IsInstance(m, e, h)
	a = m.M
	if ag != -1 {
		goto B
	}
	aE = h
	aF = 929
C:
	q = 0
	A = aE
	r = aF
D:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if q == 0 {
		d = r
		goto a
	}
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
	Fn359(m, aM+88131, d, aM+2146)
	a = m.M
	Q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == Q {
		k = Q
		goto i
	}
	f = aN
	g = Q
c:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		k = g
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		k = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = k
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = k
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto f
n:
	X = (2 - l2) & 3
	if X == 0 {
		O = l2
		goto F
	}
	L = l2
	N = b + 72 + l2<<2
	Y = X
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 0 {
		s = L
		goto b
	}
	Z = L + 1
	aa = Y + -1
	if aa != 0 {
		L = Z
		N = N + 4
		Y = aa
		goto G
	}
	O = Z
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = O
	n = b + 72 + O<<2
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		s = l
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a8 != 0 {
		goto I
	}
	s = l + 1
	goto b
v:
	K = 0
	a4 = m.G1
	a5 = Fn490(m, l3, S, b+56, K, b+72, l2, u, a4+88411, K)
	a = m.M
	if a5 < K {
		goto d
	}
	goto n
j:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aZ = m.G1
	a0 = Fn490(m, l3, S, b+56, H, b+72, l2, u, aZ+88411, H)
	a = m.M
	if a0 < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto k
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ba == 0 {
		goto z
	}
	ab = l + 4
	if ab != 2 {
		l = ab
		n = n + 16
		goto H
	}
	goto g
A:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf != 0 {
		goto N
	}
	d = 929
	goto a
o:
	af = Fn362(m, P)
	a = m.M
	if af != 0 {
		h = af
		goto l
	}
	d = 929
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
B:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto O
	}
	if 1073741823 < w {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
P:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bh, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i != 0 {
		goto Q
	}
	d = 930
	goto a
r:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = c
	g = aD
	goto c
O:
	if 1073741823 < w {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
R:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ay = 932
	if j == 0 {
		d = ay
		goto a
	}
	y = Fn588(m, j, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		goto S
	}
	if 1073741823 < z {
		f = c
		g = y
		goto c
	}
	az = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az == 0 {
		aC = j
		aD = y
		goto r
	}
	f = c
	g = y
	goto c
Q:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aq = 930
	if o == 0 {
		aE = i
		aF = aq
		goto C
	}
	x = Fn588(m, i, o)
	a = m.M
	if x == 0 {
		q = o
		A = i
		r = aq
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		f = c
		g = x
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		f = c
		g = x
		goto c
	}
	aC = o
	aD = x
	goto r
S:
	if 1073741823 < z {
		d = ay
		goto a
	}
	aA = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	aB = 932
	if aA != 0 {
		d = aB
		goto a
	}
	aK = j
	aL = aB
	goto E
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, f, aP, g, aQ, y, N, aR, aS, z, O, A, B, C, P int32
	var Q, D, E, R, aT, S, T, aU, aV, F, U, G, V, aW, W, aX int32
	var aY, X, aZ, Y, a0, Z, h, aa, i, ab, j, ac, a1, ad, a2, ae int32
	var k, af, a3, ag, a4, ah, l, ai, aj, H, I, a5, ak, al, J, c int32
	var d, a6, a7, a8, a9, am, n, an, ba, bb, bc, bd, be, K, bf, bg int32
	var bh, bi, bj, ao, bk, o, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, bl, aA, bm, bn, p, bo, bp, bq, e, q, br, bs, bt, r, aB int32
	var aC, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var aN, x int32
	var L, bu, bv, bw int64
	_, _, _, _ = be, bi, bq, bt
	aO = m.G0
	b = aO - 160
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	f = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 42897
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, p+102398, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if v == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aN = m.G1
	Fn359(m, aN+42880, 959, aN+2146)
	a = m.M
	x = 0
j:
	m.G0 = b + 160
	return x
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 42897
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 102944
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, q+102398, b+64)
	a = m.M
	goto a
u:
	e = c + 2
	goto b
v:
	e = c + 3
	goto b
w:
	bj = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ao {
		goto x
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ao + 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = m.G5
	if 1073741823 < az {
		x = bl
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	bm = m.G5
	if aA != 0 {
		x = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bn = m.G5
	x = bn
	goto j
l:
	if l2 != 1 {
		goto t
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 42897
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, K+94253, b)
	a = m.M
	goto a
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if aS&4 == 0 {
		goto y
	}
	z = l2 << 2
	O = l1 + z
	A = b + 96 + z
	B = 0
z:
	C = B << 2
	P = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q == 0 {
		goto A
	}
	D = b + 128 + z
	E = A + 4
	R = Q
B:
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT == P {
		goto C
	}
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if T != 0 {
		D = D + S
		E = E + S
		R = T
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aU = m.G1
	aV = Fn492(m, P, b+96, A, b+156, aU+42897)
	a = m.M
	switch aV + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto D
	}
r:
	W = B + 1
	if W != g {
		B = W
		goto z
	}
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if X != 0 {
		h = X
		goto F
	}
	aZ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Y {
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y + 1
G:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	h = Z
F:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa != 0 {
		j = aa
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	j = i
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		k = ac
		goto J
	}
	a1 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ad {
		goto K
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad + 1
K:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af != 0 {
		l = af
		goto L
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto M
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
M:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	l = ah
L:
	if 0 < l2 {
		goto d
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		J = l2
		goto N
	}
	aj = ai
	H = l2
	I = b + 128 + l2<<2
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		e = H
		goto b
	}
	ak = H + 1
	al = aj + -1
	if al != 0 {
		aj = al
		H = ak
		I = I + 4
		goto O
	}
	J = ak
N:
	if uint32(l2+2) < 3 {
		goto d
	}
	c = J
	d = b + 128 + J<<2
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 == 0 {
		e = c
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a7 != 0 {
		goto Q
	}
	e = c + 1
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	goto m
y:
	aX = m.G1
	aY = Fn494(m, l3, b+96, b+128, l2, g, aX+42897, 1)
	a = m.M
	if aY < 0 {
		goto a
	}
	goto E
D:
	G = *(*int32)(unsafe.Add(a, uint32(O+C)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
S:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+128+aW<<2))) = G
	goto r
C:
	F = *(*int32)(unsafe.Add(a, uint32(O+C)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	goto r
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n != 0 {
		goto w
	}
	an = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 42897
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, an+94253, b+48)
	a = m.M
	goto a
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a8 == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a9 == 0 {
		goto v
	}
	am = c + 4
	if am != 1 {
		c = am
		d = d + 16
		goto P
	}
	goto d
	goto d
}
func Fn756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, d, U, ba, H, bb, v, V, bc, W, X, bd, be, bf, I, bg int32
	var w, J, Y, bh, bi, bj, K, Z, bk, bl, b, bm, L, aa, bn, bo int32
	var c, ab, bp, N, bq, x, ac, ad, br, bs, bt, ae, i, bu, af, bv int32
	var ag, bw, bx, e, ah, ai, aj, by, bz, ak, bA, bB, al, am, an, ao int32
	var ap, n, aq, bC, O, bD, y, ar, as, bE, bF, bG, at, j, bH, au int32
	var bI, av, bJ, bK, t, aw, ax, bL, bM, P, Q, ay, az, aA, aB, u int32
	var z, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN, bN int32
	var bO, bP, C, aO, aP, aQ, aR, D, R, S, aS, aT, E, F, aU, aV int32
	var p, q, aW, aX, aY, aZ, k, l, a0, bQ, T, bR, A, a1, a2, bS int32
	var bT, bU, a3, f, g, h, a4, r, s, G, a5, a6, a7, a8 int32
	a9 = m.G0
	d = a9 - 48
	m.G0 = d
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if v == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if V < 1073741824 {
		goto z
	}
	bc = m.G5
	if v == bc {
		goto b
	}
i:
	aZ = 0
	k = aZ
	l = aZ
c:
	a0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, T, bR)
	a = m.M
	if A == 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		r = k
		s = l
		G = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	r = k
	s = l
	G = A
d:
	if r == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	m.G0 = d + 48
	return G
a:
	a4 = m.G1
	Fn632(m, a4+3714, h, a4+1605)
	a = m.M
	r = f
	s = g
	G = 0
	goto d
j:
	aY = 0
	f = aY
	g = aY
	h = 143
	goto a
b:
	bj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		b = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	b = bl
B:
	bm = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		c = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	c = bo
C:
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if x == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		i = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	i = x
k:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[15])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto E
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, i, af)
	a = m.M
	e = bw
F:
	if e != 0 {
		goto G
	}
	aQ = i
	aR = 146
H:
	D = aQ
	R = 0
	S = aR
I:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if e == 0 {
		p = R
		q = S
		goto g
	}
	E = R
	F = S
J:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		p = E
		q = F
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		p = E
		q = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = E
	q = F
g:
	if p == 0 {
		f = b
		g = c
		h = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		f = b
		g = c
		h = q
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		f = b
		g = c
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = b
	g = c
	h = q
	goto a
m:
	if 1073741823 < J {
		goto n
	}
	Y = J + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bh = m.G5
	if w != bh {
		goto i
	}
	goto b
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto K
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, X, be)
	a = m.M
	if bf == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	I = Fn635(m, H)
	a = m.M
	if I == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	w = I
	J = bg
	goto m
z:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	w = v
	J = W
	goto m
n:
	bi = m.G5
	if w != bi {
		goto i
	}
	goto b
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	br = m.G17
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ad, bs)
	a = m.M
	if bt != 0 {
		goto L
	}
	f = b
	g = c
	h = 146
	goto a
o:
	ae = Fn635(m, N)
	a = m.M
	if ae != 0 {
		i = ae
		goto k
	}
	f = b
	g = c
	h = 146
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	bx = m.Env.PyObject_GetAttr(m, i, af)
	a = m.M
	e = bx
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = 25
	an = 31
	ao = 2
	ap = 7
	n = Fn754(m, d+16, 5, bA+bB<<1+8, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(ao)%32))&ap|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(ao)%32))&ap))
	a = m.M
	if n == 0 {
		E = 0
		F = 147
		goto J
	}
	aq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, O, bD)
	a = m.M
	if y == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	j = y
q:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[18])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto N
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	t = bJ
O:
	if t != 0 {
		goto P
	}
	D = n
	R = j
	S = 147
	goto I
r:
	aQ = n
	aR = 147
	goto H
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Q
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	at = Fn635(m, O)
	a = m.M
	if at == 0 {
		goto r
	}
	j = at
	goto q
N:
	bK = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	t = bK
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G28
	if bL == bM {
		goto R
	}
	u = 0
	z = e
	aC = d + 8
	aD = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	aE = 0
	o = Fn628(m, z, aC, aD, aE)
	a = m.M
	if u == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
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
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	B = 146
	if o == 0 {
		f = b
		g = c
		h = B
		goto a
	}
	aN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[10])))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[11])))
	bP = m.Env.PyDict_SetItem(m, bN, bO, o)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP < 0 {
		goto T
	}
	if 1073741823 < C {
		k = b
		l = c
		goto c
	}
	aO = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		k = b
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = b
	l = c
	goto c
R:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	u = Q
	z = P
	aC = d + 4
	aD = 3
	goto S
T:
	if 1073741823 < C {
		f = b
		g = c
		h = B
		goto a
	}
	aP = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		f = b
		g = c
		h = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = b
	g = c
	h = B
	goto a
A:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto x
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, a2, bT)
	a = m.M
	if bU != 0 {
		goto W
	}
	f = k
	g = l
	h = 149
	goto a
x:
	a3 = Fn635(m, T)
	a = m.M
	if a3 != 0 {
		r = k
		s = l
		G = a3
		goto d
	}
	f = k
	g = l
	h = 149
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aQ, b, f, H, aR, B, C, I, aS, aT, J, aU, K, aV, L int32
	var D, aW, r, aX, aY, aZ, s, N, O, E, P, a0, Q, a1, R, t int32
	var S, T, a2, F, a3, n, U, u, a4, a5, a6, V, a7, a8, a9, W int32
	var d, ba, bb, v, h, X, Y, Z, aa, bc, ab, G, bd, ac, o, ad int32
	var i, p, ae, af, g, ag, ah, ai, aj, ak, al, be, am, bf, an, bg int32
	var bh, c, ao, ap, e, bi, aq, bj, ar, bk, bl, as, bm, bn, bo, bp int32
	var at, w, au, av, aw, ax, ay, az, j, aA, aB, k, aC, aD, aE, l int32
	var x, aF, aG, y, aH, aI, aJ, aK, z, aL, aM, aN, aO, aP, q int32
	var bq int64
	_, _ = aZ, a6
	A = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == A {
		q = A
		goto b
	}
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+102398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = m.G1
	Fn1196(m, aP+46646, 85, aP+1522)
	a = m.M
	q = A
b:
	m.G0 = b + 80
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aJ {
		q = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = l
	goto b
a:
	aE = m.G1
	Fn1196(m, aE+46646, 87, aE+1522)
	a = m.M
	l = 0
	goto d
j:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba != bb {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
B:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	if ab == 0 {
		goto D
	}
	o = v
	ad = b + 64
	i = ab
	p = h
	ae = 2
E:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
F:
	g = m.Env.PyObject_Vectorcall(m, o, ad, ae, i)
	a = m.M
	if p == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if g == 0 {
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if an == 0 {
		goto G
	}
	bg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	c = bg
H:
	if c == 0 {
		j = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	e = m.Env.PyDict_Copy(m, f)
	a = m.M
	if e == 0 {
		k = c
		goto l
	}
	bi = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if ar == 0 {
		goto I
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+10679)
	a = m.M
	if bl != 0 {
		j = e
		goto e
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		w = as
		goto u
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		j = e
		goto e
	}
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+42561)
	a = m.M
	j = e
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	k = c
l:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
J:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, V, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn1198(m, F)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto j
m:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if n == 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	d = n
	goto j
n:
	if l2 != 1 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a0 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Q {
		goto M
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	t = R
	goto m
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	aS = m.G1
	aT = Fn1247(m, l3, l1+l2<<2, b+64, f, b+56, l2, B, aS+46664, 1)
	a = m.M
	if aT < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		D = J
		goto N
	}
	aU = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < K {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = K + 1
O:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	D = L
N:
	if l2 != 0 {
		t = D
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW != 0 {
		t = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 46664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+102398, b+32)
	a = m.M
	goto f
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	goto o
D:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	k = v
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	if ac == G {
		k = d
		goto l
	}
	o = d
	ad = b + 68
	i = ac
	p = G
	ae = -2147483647
	goto E
G:
	bh = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	c = bh
	goto H
u:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		l = w
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		l = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = w
	goto d
I:
	at = m.Env.PyObject_Call(m, c, aq, e)
	a = m.M
	if at == 0 {
		j = e
		goto e
	}
	w = at
	goto u
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aQ, b, f, H, aR, B, C, I, aS, aT, J, aU, K, aV, L int32
	var D, aW, r, aX, aY, aZ, s, N, O, E, P, a0, Q, a1, R, t int32
	var S, T, a2, F, a3, n, U, u, a4, a5, a6, V, a7, a8, a9, W int32
	var d, ba, bb, v, h, X, Y, Z, aa, bc, ab, G, bd, ac, o, ad int32
	var i, p, ae, af, g, ag, ah, ai, aj, ak, al, be, am, bf, an, bg int32
	var bh, c, ao, ap, e, bi, aq, bj, ar, bk, bl, as, bm, bn, bo, bp int32
	var at, w, au, av, aw, ax, ay, az, j, aA, aB, k, aC, aD, aE, l int32
	var x, aF, aG, y, aH, aI, aJ, aK, z, aL, aM, aN, aO, aP, q int32
	var bq int64
	_, _ = aZ, a6
	A = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == A {
		q = A
		goto b
	}
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+102398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = m.G1
	Fn1196(m, aP+46613, 90, aP+1522)
	a = m.M
	q = A
b:
	m.G0 = b + 80
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aJ {
		q = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = l
	goto b
a:
	aE = m.G1
	Fn1196(m, aE+46613, 92, aE+1522)
	a = m.M
	l = 0
	goto d
j:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba != bb {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
B:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	if ab == 0 {
		goto D
	}
	o = v
	ad = b + 64
	i = ab
	p = h
	ae = 2
E:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
F:
	g = m.Env.PyObject_Vectorcall(m, o, ad, ae, i)
	a = m.M
	if p == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if g == 0 {
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[26])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if an == 0 {
		goto G
	}
	bg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	c = bg
H:
	if c == 0 {
		j = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	e = m.Env.PyDict_Copy(m, f)
	a = m.M
	if e == 0 {
		k = c
		goto l
	}
	bi = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if ar == 0 {
		goto I
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+10679)
	a = m.M
	if bl != 0 {
		j = e
		goto e
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		w = as
		goto u
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		j = e
		goto e
	}
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+42561)
	a = m.M
	j = e
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	k = c
l:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
J:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, V, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn1198(m, F)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto j
m:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if n == 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	d = n
	goto j
n:
	if l2 != 1 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a0 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Q {
		goto M
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	t = R
	goto m
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	aS = m.G1
	aT = Fn1247(m, l3, l1+l2<<2, b+64, f, b+56, l2, B, aS+46631, 1)
	a = m.M
	if aT < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		D = J
		goto N
	}
	aU = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < K {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = K + 1
O:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	D = L
N:
	if l2 != 0 {
		t = D
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW != 0 {
		t = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 46631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+102398, b+32)
	a = m.M
	goto f
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	goto o
D:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	k = v
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	if ac == G {
		k = d
		goto l
	}
	o = d
	ad = b + 68
	i = ac
	p = G
	ae = -2147483647
	goto E
G:
	bh = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	c = bh
	goto H
u:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		l = w
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		l = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = w
	goto d
I:
	at = m.Env.PyObject_Call(m, c, aq, e)
	a = m.M
	if at == 0 {
		j = e
		goto e
	}
	w = at
	goto u
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+102398, b)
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
	Fn1902(m, aN+73756, 490, aN+1577)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+102398, b+32)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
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
	O = 491
p:
	ay = m.G1
	Fn1902(m, ay+73756, O, ay+1577)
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
	aV = Fn2040(m, l3, R, b+64, G, b+80, l2, o, aU+78734, G)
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
	aQ = Fn2040(m, l3, R, b+64, C, b+80, l2, o, aP+78734, C)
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
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[30])))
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
	O = 496
	goto p
f:
	N = f
	O = r
	goto p
u:
	L = 494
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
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
		r = 494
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
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, v, w, H, aA, aB, h, p, aC, aD, aE, q, I int32
	var e, aF, aG, J, aH, x, aI, k, K, r, aJ, aK, aL, L, N, O int32
	var aM, aN, aO, P, Q, g, R, s, S, T, U, V, aP, y, aQ, l int32
	var W, X, aR, aS, aT, Y, Z, aa, d, aU, ab, aV, ac, aW, aX, f int32
	var t, ad, aY, aZ, z, A, ae, af, ag, ah, n, i, ai, aj, ak, o int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, B, C, c, aw, D int32
	var a0, u, E, F, ax, j int32
	var a1 int64
	_, _ = aE, aL
	G = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	az = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == G {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 28011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+102398, b)
	a = m.M
b:
	Q = m.G1
	Fn2173(m, Q+27988, 75, Q+1168)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
k:
	if 1073741823 < E {
		j = u
		goto c
	}
	ax = E + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	j = u
	goto c
a:
	aw = m.G1
	Fn2173(m, aw+27988, c, aw+1168)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D != 0 {
		goto u
	}
	j = 0
	goto c
d:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
e:
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ac == 0 {
		goto v
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = aW
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto x
	}
	if 1073741823 < t {
		goto l
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G28
	if aY == aZ {
		goto y
	}
	n = f
	i = 0
	ai = b + 60
	aj = -2147483648
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn2169(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	ap = 78
	if o == 0 {
		c = ap
		goto a
	}
	aq = 0
	Fn2210(m, o, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 78
	if as == 0 {
		B = at
		C = o
		goto d
	}
	c = at
	goto a
A:
	if s <= 1073741823 {
		goto B
	}
	c = 76
	goto a
n:
	V = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	d = l
	goto e
g:
	R = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto A
	}
	if 1073741823 < s {
		goto o
	}
	S = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if R != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		j = e
		goto c
	}
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	u = e
	E = U
	F = e
	goto k
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO != 0 {
		goto E
	}
	c = 76
	goto a
F:
	if h == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&16 == 0 {
		goto n
	}
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aH, x, aI)
	a = m.M
	if k == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	g = k
	goto g
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto h
j:
	aA = m.G1
	aB = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, v, aA+28011)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto F
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 28011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+102398, b+32)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
p:
	P = Fn2176(m, x)
	a = m.M
	if P != 0 {
		g = P
		goto g
	}
	c = 76
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto I
	}
	c = 78
	goto a
q:
	Y = Fn2176(m, y)
	a = m.M
	if Y != 0 {
		d = Y
		goto e
	}
	c = 78
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	Z = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aa = 76
	if Z == 0 {
		B = aa
		C = g
		goto d
	}
	c = aa
	goto a
v:
	aX = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = aX
	goto w
x:
	if t <= 1073741823 {
		goto J
	}
	c = 78
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
K:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = z
	i = A
	ai = b + 56
	aj = 1
	goto z
J:
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 78
	if au != 0 {
		c = av
		goto a
	}
	B = av
	C = d
	goto d
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	u = 0
	E = a0
	F = D
	goto k
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bl, b, bm, i, X, d, c, Y, bn, bo, bp, Z, aa, ab, bq, br int32
	var G, ac, bs, ad, H, ae, bt, af, z, ag, ah, A, ai, aj, bu, h int32
	var ak, bv, B, bw, bx, j, l, by, bz, al, am, k, an, bA, bB, r int32
	var ao, ap, bC, bD, e, aq, ar, as, at, au, av, I, aw, bE, bF, bG int32
	var J, ax, bH, bI, ay, az, bJ, aA, aB, aC, bK, bL, bM, bN, bO, bP int32
	var bQ, aD, n, o, aE, aF, aG, s, t, u, v, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, bR, aT, aU, bS, f, bT, g, bU, bV int32
	var bW, bX, aV, bY, aW, K, aX, L, N, aY, aZ, O, a0, bZ, w, a1 int32
	var P, Q, a2, b0, a3, R, p, b1, b2, b3, C, S, a4, T, a5, b4 int32
	var a6, U, a7, b5, a8, x, V, b6, W, D, a9, ba, E, bb, bc, bd int32
	var b7, b8, q, y, be, bf, b9, ca, bg, bh, bi, bj, F, bk int32
	_, _ = bp, bN
	bl = m.G0
	b = bl - 64
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bm != 0 {
		bk = 0
		goto C
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto D
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 95682
	bn = m.G43
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, Y+7274, b+16)
	a = m.M
	Z = 0
	n = Z
	o = Z
c:
	aE = n
	aF = o
	aG = 0
E:
	s = aE
	t = aF
	u = 0
	v = aG
F:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if c == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == 0 {
		goto G
	}
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if aU != 0 {
		goto H
	}
	f = 0
I:
	bT = m.G30
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f == g {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if -1 < bV {
		goto k
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bW&64 == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < aV {
		goto r
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bY&64 == 0 {
		goto r
	}
	aW = 1
	if f == g {
		w = aW
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if K == 0 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 1 <= aX {
		goto L
	}
	a1 = 0
M:
	W = a1
s:
	if W == 0 {
		goto a
	}
J:
	Fn2428(m, aT, b+40, b+60, b+56)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 38916
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	q = m.Env.PyObject_CallFunction(m, b8, bd+21592, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto N
	}
	if y == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf == 0 {
		bi = y
		goto t
	}
a:
	bj = m.G1
	Fn2427(m, bj+26275, 38, bj+2116)
	a = m.M
G:
	F = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2441(m, l0)
	a = m.M
	bk = F
C:
	m.G0 = b + 64
	return bk
D:
	aa = m.Env.PyDict_Size(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
O:
	bq = m.Env.PyDict_Size(m, c)
	a = m.M
	if aa != bq {
		goto u
	}
P:
	br = m.Env.PyDict_Next(m, c, b+52, b+40, b+60)
	a = m.M
	if br == 0 {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		ad = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = bs
R:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		af = H
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = bt
S:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	if z == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	if A == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	bu = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[37])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	bv = m.G1
	B = 0
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[38])))
	j = m.Env.PyNumber_Add(m, bw, bx)
	a = m.M
	if j == B {
		n = B
		o = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = m.G11
	if by != bz {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		k = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	k = l
v:
	an = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	bB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	r = m.Env.PyUnicode_Replace(m, k, bA, bB, int32(-1))
	a = m.M
	if r == 0 {
		s = B
		t = h
		u = k
		v = j
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	e = m.Env.PyObject_VectorcallMethod(m, bD, b+40, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	I = 0
	if e != 0 {
		goto V
	}
	n = 0
	o = I
	goto c
u:
	bO = m.G1
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+38869)
	a = m.M
	aD = 0
	n = aD
	o = aD
	goto c
W:
	aC = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aC+21363, b+32)
	a = m.M
	n = e
	o = I
	goto c
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		F = d
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		F = d
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = d
	goto n
U:
	am = m.Env.PyObject_Str(m, l)
	a = m.M
	if am == 0 {
		aE = B
		aF = h
		aG = j
		goto E
	}
	k = am
	goto v
V:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G11
	if aw == bE {
		goto X
	}
	bF = m.G5
	if e != bF {
		goto W
	}
X:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG <= J {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = e
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bJ = m.Env.PyDict_Size(m, c)
	a = m.M
	if aa == bJ {
		goto P
	}
	goto u
Y:
	bI = m.Env.PyList_Append(m, d, e)
	a = m.M
	if bI != 0 {
		n = e
		o = I
		goto c
	}
	goto aa
H:
	bS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	f = bS
	goto I
k:
	b6 = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	W = b6
	goto s
r:
	if aV&67108864 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= P {
		goto ab
	}
	V = 0
B:
	W = V
	goto s
d:
	a1 = w
	goto M
K:
	O = f
ac:
	if O == 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if a0 != g {
		O = a0
		goto ac
	}
	w = aW
	goto d
L:
	L = K + 16
	N = aX + -1
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	aZ = base.B2i32(aY == g)
	if aY == g {
		w = aZ
		goto d
	}
	if N != 0 {
		L = L + 4
		N = N + -1
		goto ae
	}
	w = aZ
	goto d
ad:
	bZ = m.G20
	w = base.B2i32(g == bZ)
	goto d
ab:
	Q = g + 16
	a2 = P
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f == b0 {
		goto ag
	}
	a3 = a2 + -1
	if a3 != 0 {
		Q = Q + 4
		a2 = a3
		goto af
	}
	R = 0
ah:
	p = *(*int32)(unsafe.Add(a, uint32(g+16+R<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if -1 < b2 {
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if b3&64 == 0 {
		goto e
	}
	C = 1
	if f == p {
		x = C
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if S == 0 {
		goto ai
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if a4 < 1 {
		goto e
	}
	T = S + 16
	a5 = a4
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b4 == p {
		x = C
		goto f
	}
	a6 = a5 + -1
	if a6 == 0 {
		goto e
	}
	T = T + 4
	a5 = a6
	goto aj
ag:
	V = 1
	goto B
f:
	V = x
	goto B
ak:
	x = 0
	goto f
e:
	a8 = R + 1
	if a8 != P {
		R = a8
		goto ah
	}
	goto ak
ai:
	U = f
al:
	if U == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a7 != p {
		U = a7
		goto al
	}
	x = C
	goto f
am:
	b5 = m.G20
	if p == b5 {
		x = C
		goto f
	}
	goto e
t:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto a
N:
	m.Env.PyException_SetCause(m, q, y)
	a = m.M
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetObject(m, ca, q)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto a
	}
	bi = q
	goto t
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aF, b, f, x, y, I, z, J, A, aG, aH, K, aI, L, aJ int32
	var N, g, aK, aL, O, aM, aN, aO, aP, P, aQ, aR, aS, aT, Q, aU int32
	var aV, aW, aX, R, aY, aZ, a0, B, a1, C, S, D, T, a2, c, a3 int32
	var U, V, a4, W, a5, a6, X, E, a7, a8, Y, h, a9, ba, bb, bc int32
	var bd, F, be, bf, Z, d, bg, aa, bh, i, ab, ac, j, ad, ae, af int32
	var ag, k, ah, ai, l, aj, ak, n, al, am, bi, o, an, bj, ao, bk int32
	var bl, ap, p, bm, bn, bo, q, aq, ar, r, as, at, s, au, av, t int32
	var aw, ax, u, ay, az, v, aA, aB, w, aC, aD, aE, e int32
	var G, bp, bq, br, bs int64
	_, _ = bb, bo
	H = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	f = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == H {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, h+102398, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aE = m.G1
	Fn2729(m, aE+70269, 1418, aE+2572)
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
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, p+102398, b+32)
	a = m.M
	goto d
c:
	bg = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < aa {
		goto y
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bi = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		e = bi
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	bj = m.G5
	if 1073741823 < an {
		e = bj
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	bk = m.G5
	if ao != 0 {
		e = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bl = m.G5
	e = bl
	goto b
u:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if 1073741823 < F {
		goto z
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = F + 1
z:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	d = Z
	goto c
v:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	F = bd
	goto u
p:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	a2 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	if c < 1073741824 {
		goto C
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
D:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	E = a4
E:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	if 1073741823 < E {
		goto v
	}
	a8 = m.G5
	Y = E + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Y
	F = Y
	goto u
q:
	A = 0
	aG = m.G1
	aH = Fn2834(m, l3, l1+l2<<2, b+64, A, b+96, l2, x, aG+70295, A)
	a = m.M
	if aH < A {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K != 0 {
		g = K
		goto F
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto G
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
G:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	g = N
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK != 0 {
		goto H
	}
	aL = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < O {
		goto I
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = O + 1
I:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		goto J
	}
	aP = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < P {
		goto K
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P + 1
K:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != 0 {
		goto L
	}
	aT = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
M:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW != 0 {
		goto N
	}
	aX = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < R {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = R + 1
O:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
N:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a0 == 0 {
		ap = l2
		goto s
	}
	B = l2 + 1
	if B == 2 {
		d = g
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if a1 == 0 {
		ap = B
		goto s
	}
	d = g
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto r
R:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if c < 1073741822 {
		goto S
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	goto v
C:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if c != 1073741823 {
		goto R
	}
	goto D
S:
	a6 = m.G5
	X = c + 3
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	E = X
	goto E
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, v, a2, w, x, P, y, a3, a4, g, a5, Q, a6, R, z int32
	var S, a7, T, a8, U, A, V, a9, W, ba, X, B, Y, bb, Z, bc int32
	var aa, C, ab, bd, be, bf, ac, D, ad, ae, E, l, bg, af, bh, bi int32
	var F, bj, bk, ag, h, bl, ah, ai, bm, bn, bo, aj, ak, n, al, am int32
	var o, an, ao, p, ap, aq, ar, as, bp, bq, G, at, br, bs, q, H int32
	var I, J, K, au, bt, L, bu, i, av, aw, bv, bw, bx, ax, d, by int32
	var bz, N, O, ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, r, aS, aT, s int32
	var aU, aV, t, aW, aX, u, aY, aZ, k int32
	var a0, bB, bC int64
	_ = bo
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	v = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto b
	}
	if w == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70043
	bl = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	if -1 < l2 {
		goto x
	}
	ah = h + 5666
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if -1 < l2 {
		goto z
	}
	ai = h + 21592
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, h+102398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ar = m.G1
	Fn2729(m, ar+70017, 4501, ar+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[50])))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bt, L, bu)
	a = m.M
	if i == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		d = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	d = i
o:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto C
	}
	c = 0
	e = d
	aC = b + 48 | 4
	aD = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[52])))
	if f == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
F:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if aG == 0 {
		goto a
	}
	j = aG
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = j
	goto c
r:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	if 1073741823 < G {
		goto H
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = G + 1
H:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	H = q
	I = at
	J = q
	K = q
	goto g
s:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = bq
	at = as
	goto r
I:
	if g == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto w
	}
n:
	y = 0
	a3 = m.G1
	a4 = Fn2834(m, l3, l1+l2<<2, b+48, y, b+32, l2, w, a3+70043, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a4 < y {
		goto I
	}
	if g != 0 {
		z = g
		goto L
	}
	a5 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto M
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	z = R
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S != 0 {
		A = S
		goto N
	}
	a7 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T {
		goto O
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	A = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		B = V
		goto P
	}
	a9 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < W {
		goto Q
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	B = X
P:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != 0 {
		H = Y
		I = z
		J = A
		K = B
		goto g
	}
	bb = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Z {
		goto R
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z + 1
R:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	H = aa
	I = z
	J = A
	K = B
	goto g
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if 1073741823 < E {
		goto T
	}
	bg = m.G5
	af = E + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = af
	F = af
U:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	if 1073741823 < F {
		as = l
		goto s
	}
	bk = m.G5
	ag = F + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	G = ag
	at = l
	goto r
J:
	bf = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ac < 1073741824 {
		goto V
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	as = D
	goto s
K:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
W:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	E = be
	l = C
	goto t
V:
	ad = m.G5
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	E = ae
	l = ad
	goto t
T:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	F = bi
	goto U
x:
	ah = h + 4913
	goto y
z:
	ai = h + 102944
	goto A
a:
	aR = m.G1
	Fn2729(m, aR+70017, 4544, aR+2572)
	a = m.M
	j = 0
	goto G
B:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto X
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ax = Fn2745(m, L)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto o
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
Z:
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
	c = O
	e = N
	aC = b + 48
	aD = 1
	goto D
E:
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aV, b, aW, z, A, L, aX, aY, g, t, aZ, a0, a1, u, N int32
	var c, a2, O, a3, P, a4, v, a5, a6, a7, Q, R, a8, h, S, T int32
	var U, B, a9, ba, e, bb, V, bc, W, bd, be, i, C, X, Y, Z int32
	var l, bf, bg, n, aa, ab, bh, bi, D, E, ac, ad, ae, af, o, ag int32
	var F, ah, p, ai, aj, ak, al, am, an, ao, bj, ap, bk, aq, bl, bm int32
	var j, bn, bo, ar, as, at, bp, au, bq, av, br, bs, f, aw, ax, ay int32
	var bt, bu, w, az, G, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ int32
	var aK, aL, aM, aN, x, y, aO, aP, H, I, d, aQ, J, aR, q, r int32
	var aS, aT, aU, s int32
	var bv int64
	_, _ = a1, a7
	K = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aW = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == K {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+102398, b)
	a = m.M
b:
	aU = m.G1
	Fn3000(m, aU+47429, 97, aU+1307)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
j:
	if h != 0 {
		goto w
	}
	d = 106
a:
	aQ = m.G1
	Fn3000(m, aQ+47429, d, aQ+1307)
	a = m.M
	J = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == J {
		s = J
		goto c
	}
	q = J
	r = aR
k:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		s = q
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		s = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = q
	goto c
x:
	a8 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = a8
	goto j
y:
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
d:
	a2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if P == 0 {
		goto x
	}
	a4 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = a4
	goto j
h:
	if l2 != 1 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto d
i:
	aX = m.G1
	aY = Fn3046(m, l3, l1+l2<<2, b+56, b+52, l2, z, aX+47552)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY < 0 {
		goto y
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+102398, b+32)
	a = m.M
	goto b
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
w:
	S = m.Env.PyObject_Size(m, h)
	a = m.M
	if S != -1 {
		goto B
	}
	x = h
	y = 106
C:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		d = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		d = y
		goto a
	}
	H = x
	I = y
l:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = I
	goto a
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if S < 1 {
		goto D
	}
	B = 107
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[57])))
	e = Fn2993(m, ba)
	a = m.M
	if e == 0 {
		d = B
		goto a
	}
	bb = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[54])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if W == 0 {
		goto E
	}
	bd = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	i = bd
F:
	C = 0
	if i == C {
		k = C
		goto e
	}
	X = m.Env.PyObject_Size(m, i)
	a = m.M
	if X != -1 {
		goto G
	}
	k = i
e:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aK = 108
	if k == 0 {
		d = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		d = aK
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = 108
	if aM == 0 {
		H = k
		I = aN
		goto l
	}
	d = aN
	goto a
D:
	bj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aq == 0 {
		goto H
	}
	bl = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	j = bl
I:
	if j != 0 {
		goto J
	}
	d = 111
	goto a
E:
	be = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	i = be
	goto F
G:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	l = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if l == 0 {
		k = C
		goto e
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	n = m.Env.PyUnicode_Format(m, bg, l)
	a = m.M
	if n == 0 {
		k = l
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto K
	}
	o = e
	ag = b + 60
	F = 0
	ah = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	p = Fn3005(m, o, ag, ah)
	a = m.M
	Fn2985(m, F)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		d = B
		goto a
	}
	Fn3055(m, p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		d = B
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	ao = 107
	if an != 0 {
		d = ao
		goto a
	}
	H = p
	I = ao
	goto l
K:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = D
	ag = b + 56
	F = E
	ah = 2
	goto L
H:
	bm = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	j = bm
	goto I
J:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	ar = m.Env.PyObject_HasAttrWithError(m, j, bo)
	a = m.M
	if ar == -1 {
		x = j
		y = 111
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if ar == 0 {
		goto f
	}
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[55])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if av == 0 {
		goto O
	}
	br = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	f = br
P:
	aw = 112
	if f == 0 {
		d = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	w = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto g
	}
	G = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		aB = G
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA
R:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if w == 0 {
		d = aw
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		q = aF
		r = c
		goto k
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	q = aH
	r = c
	goto k
O:
	bs = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	f = bs
	goto P
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, b, k, h, D, aE, aF, aG, E, aH, aI, d, F, G, H, I int32
	var aJ, aK, e, J, w, K, L, N, O, aL, aM, P, aN, aO, aP, aQ int32
	var Q, R, aR, aS, aT, aU, aV, aW, aX, i, S, aY, aZ, a0, T, a1 int32
	var a2, f, U, V, W, q, a3, a4, g, X, x, Y, Z, aa, ab, a5 int32
	var a6, ac, a7, a8, a9, ba, ad, bb, bc, ae, af, ag, ah, r, ai, bd int32
	var be, bf, bg, bh, bi, bj, aj, y, bk, ak, z, o, bl, bm, al, am int32
	var s, an, bn, bo, bp, bq, br, bs, bt, ao, A, bu, ap, B, p, bv int32
	var bw, aq, ar, as, at, au, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var av, l, n, aw, ax, t, u, ay, az, j, v, aA, aB, c, aC, C int32
	_, _, _, _, _, _, _, _, _ = aG, aQ, aT, a0, ba, bf, bp, bB, bG
	aD = m.G0
	b = aD - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if h != 0 {
		goto s
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 48628
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, D+55644, b)
	a = m.M
	c = 2029
a:
	aC = m.G1
	Fn3161(m, aC+64004, c, aC+811)
	a = m.M
	C = 0
g:
	m.G0 = b + 144
	return C
s:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
t:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	d = m.Env.PyBytes_Join(m, aI, h)
	a = m.M
	if d != 0 {
		goto u
	}
	t = h
	u = 0
v:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		j = u
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = u
c:
	v = 2029
	if j == 0 {
		c = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		c = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = v
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
w:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aK, b+136, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto d
	}
	w = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		L = w
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto d
	}
	L = K
x:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e == 0 {
		c = 2029
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = m.G10
	if O == aL {
		goto i
	}
	aM = m.G5
	if e == aM {
		goto i
	}
	P = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P + 19152
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, P+21363, b+128)
	a = m.M
e:
	av = 0
	l = av
	n = av
b:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if l == 0 {
		j = n
		goto c
	}
	t = l
	u = n
	goto v
i:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 14865
		aR = m.G18
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, R+55644, b+16)
		a = m.M
		goto e
	}
	aU = m.G5
	if Q == aU {
		aV = m.G1
		aW = m.G15
		aX = *(*int32)(unsafe.Add(a, uint32(aW)))
		m.Env.PyErr_SetString(m, aX, aV+59626)
		a = m.M
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if i == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 57058
		aY = m.G18
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
		a0 = m.Env.PyErr_Format(m, aZ, S+55644, b+32)
		a = m.M
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	f = m.Env.PyBytes_Join(m, a2, i)
	a = m.M
	if f == 0 {
		l = i
		n = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
z:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	g = m.Env.PyObject_VectorcallMethod(m, a4, b+136, int32(-2147483647), q)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto f
	}
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		Z = x
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
A:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		l = q
		n = 0
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G10
	if ab == a5 {
		goto B
	}
	a6 = m.G5
	if g != a6 {
		ac = m.G1
		a7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac + 19152
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
		a8 = m.G15
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, ac+21363, b+112)
		a = m.M
		l = q
		n = g
		goto b
	}
B:
	ad = 0
	bb = *(*int32)(unsafe.Add(a, uint32(k)+40))
	bc = m.Env.PyDict_SetItem(m, bb, g, e)
	a = m.M
	if bc < ad {
		l = ad
		n = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if r == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 57058
		bd = m.G18
		be = *(*int32)(unsafe.Add(a, uint32(bd)))
		bf = m.Env.PyErr_Format(m, be, ai+55644, b+48)
		a = m.M
		c = 2030
		goto a
	}
	bg = m.G5
	if r == bg {
		bh = m.G1
		bi = m.G15
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		m.Env.PyErr_SetString(m, bj, bh+59626)
		a = m.M
		c = 2030
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if y == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bk == 0 {
		goto n
	}
	ak = 2030
	z = m.G5
	o = m.Env.PySlice_New(m, z, z, z)
	a = m.M
	if o == 0 {
		c = ak
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, r, o, 0)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if bm < 0 {
		c = ak
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if s != 0 {
		goto C
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 48628
	bn = m.G18
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, an+55644, b+80)
	a = m.M
p:
	c = 2031
	goto a
q:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, bD+37310, b+96)
	a = m.M
	goto p
n:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = m.G1
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, by+37310, b+64)
	a = m.M
	c = 2030
	goto a
C:
	bq = m.G5
	if s == bq {
		br = m.G1
		bs = m.G15
		bt = *(*int32)(unsafe.Add(a, uint32(bs)))
		m.Env.PyErr_SetString(m, bt, br+59626)
		a = m.M
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if A == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bu == 0 {
		goto q
	}
	ap = 2031
	B = m.G5
	p = m.Env.PySlice_New(m, B, B, B)
	a = m.M
	if p == 0 {
		c = ap
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, s, p, 0)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if bw < 0 {
		c = ap
		goto a
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		C = as
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	C = au
	goto g
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aR, b, aS, A, B, J, aT, aU, h, t, aV, aW, aX, u, K int32
	var g, L, aY, C, aZ, o, N, v, a0, a1, a2, O, P, Q, a3, a4 int32
	var a5, R, S, e, a6, a7, D, E, T, U, V, W, p, X, k, Y int32
	var Z, i, aa, ab, ac, ad, a8, ae, a9, af, ba, bb, ag, ah, ai, aj int32
	var bc, F, bd, q, ak, al, be, bf, bg, am, d, bh, an, bi, ao, bj int32
	var bk, f, w, ap, bl, bm, G, H, aq, ar, as, at, r, au, l, av int32
	var bn, bo, j, aw, ax, ay, az, bp, aA, bq, aB, br, bs, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, x, y, aK, aL, aM, aN, c, aO, n, z, aP int32
	var aQ, s int32
	var bt int64
	_, _ = aX, a2
	I = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aS = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == I {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+102398, b)
	a = m.M
b:
	S = m.G1
	Fn3449(m, S+76394, 325, S+2393)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = n
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		s = n
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = n
	goto c
a:
	aO = m.G1
	Fn3449(m, aO+76394, c, aO+2393)
	a = m.M
	n = 0
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G28
	if a6 == a7 {
		goto w
	}
	p = e
	X = b + 60
	k = 0
	Y = -2147483648
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = Fn3463(m, p, X, Y)
	a = m.M
	if k == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if i != 0 {
		goto y
	}
	c = 326
	goto a
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto l
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Q, a4)
	a = m.M
	if a5 != 0 {
		goto A
	}
	c = 326
	goto a
B:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	L = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[64])))
	C = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	g = u
	goto g
j:
	aT = m.G1
	aU = Fn3504(m, l3, l1+l2<<2, b+56, b+52, l2, A, aT+78734)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto B
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+102398, b+32)
	a = m.M
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
l:
	R = Fn3468(m, C)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	c = 326
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
w:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	p = D
	X = b + 56
	k = E
	Y = 1
	goto x
y:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[66])))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if af == 0 {
		goto G
	}
	ba = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, g, ae, i)
	a = m.M
	ag = ba
H:
	if 0 <= ag {
		goto I
	}
	x = 326
	y = i
J:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		c = x
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		c = x
		goto a
	}
	aM = x
	aN = y
K:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	c = aM
	goto a
G:
	bb = m.Env.PyObject_SetAttr(m, g, ae, i)
	a = m.M
	ag = bb
	goto H
I:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[64])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bc, F, bd)
	a = m.M
	if q == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
o:
	bh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ao == 0 {
		goto M
	}
	bj = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	f = bj
N:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto O
	}
	if 1073741823 < w {
		goto p
	}
	ap = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G28
	if bl == bm {
		goto P
	}
	r = f
	au = b + 60
	l = 0
	av = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	j = Fn3463(m, r, au, av)
	a = m.M
	if l == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if j != 0 {
		goto R
	}
	c = 327
	goto a
L:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto r
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, al, bf)
	a = m.M
	if bg != 0 {
		goto S
	}
	c = 327
	goto a
r:
	am = Fn3468(m, F)
	a = m.M
	if am != 0 {
		d = am
		goto o
	}
	c = 327
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bk = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	f = bk
	goto N
O:
	if w <= 1073741823 {
		goto T
	}
	c = 327
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	r = G
	au = b + 56
	l = H
	av = 2
	goto Q
R:
	bp = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if aB == 0 {
		goto W
	}
	br = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, g, aA, j)
	a = m.M
	aC = br
X:
	if 0 <= aC {
		goto Y
	}
	x = 327
	y = j
	goto J
W:
	bs = m.Env.PyObject_SetAttr(m, g, aA, j)
	a = m.M
	aC = bs
	goto X
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		n = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	n = aH
	goto d
T:
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = 327
	if aI != 0 {
		c = aJ
		goto a
	}
	aM = aJ
	aN = d
	goto K
}
func Fn4243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aN, b, aO, z, A, J, aP, aQ, i, q, aR, aS, aT, r, K int32
	var f, j, aU, aV, aW, s, aX, aY, aZ, L, N, O, P, Q, t, B int32
	var a0, a1, a2, R, S, a3, a4, d, T, U, V, W, X, a5, a6, u int32
	var Y, C, Z, aa, ab, ac, ad, ae, a7, D, a8, n, af, ag, a9, ba int32
	var bb, ah, e, bc, ai, bd, aj, be, bf, g, v, ak, bg, bh, E, F int32
	var al, am, an, ao, ap, k, o, aq, G, h, ar, as, at, au, w, bi int32
	var av, bj, aw, bk, bl, ax, x, ay, az, aA, aB, bm, aC, bn, bo, aD int32
	var aE, aF, aG, aH, H, aI, c, aJ, l, y, aK, aL, aM, p int32
	var bp int64
	_, _ = aT, aZ
	I = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aO = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == I {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn4131(m, aM+74117, 491, aM+1148)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		p = l
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		p = l
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto c
a:
	aJ = m.G1
	Fn4131(m, aJ+74117, c, aJ+1148)
	a = m.M
	l = 0
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	if B != a0 {
		goto w
	}
	R = 24
x:
	S = *(*int32)(unsafe.Add(a, uint32(t+R)))
	if S == 0 {
		goto j
	}
	a3 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, P, -2147483646, 0)
	a = m.M
	d = a3
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	V = 492
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	C = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		aa = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if u == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	ae = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[75])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, D, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
m:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[77])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto C
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = be
D:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < v {
		goto n
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = m.G28
	if bg == bh {
		goto F
	}
	ap = b + 68
	k = 0
	o = g
	aq = -2147483648
G:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn4124(m, o, ap, aq, G)
	a = m.M
	if k == G {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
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
	w = 493
	if h == 0 {
		c = w
		goto a
	}
	bi = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[78])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if aw == 0 {
		goto H
	}
	bk = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, f, av, h)
	a = m.M
	ax = bk
I:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto J
	}
	if 1073741823 < x {
		goto p
	}
	ay = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[80])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if aC == 0 {
		goto K
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, f, aB, aA)
	a = m.M
	aD = bn
L:
	if 0 <= aD {
		goto M
	}
	c = 494
	goto a
N:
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
		goto u
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+42410)
	a = m.M
	c = 492
	goto a
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto g
i:
	aP = m.G1
	aQ = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, z, aP+78734)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < 0 {
		goto N
	}
	if l2 != 0 {
		f = i
		goto g
	}
	if i != 0 {
		f = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+102398, b+32)
	a = m.M
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
j:
	a4 = m.Env.PyObject_VectorcallDict(m, t, P, int32(-2147483646), int32(0))
	a = m.M
	d = a4
	goto y
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a1&8 == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	R = a2
	goto x
B:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto q
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ag, ba)
	a = m.M
	if bb != 0 {
		goto Q
	}
	c = 493
	goto a
q:
	ah = Fn4137(m, D)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	c = 493
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bf = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = bf
	goto D
E:
	H = 493
	if 1073741823 < v {
		c = H
		goto a
	}
	aI = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto a
F:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
R:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ap = b + 64
	k = F
	o = E
	aq = 1
	goto G
H:
	bl = m.Env.PyObject_SetAttr(m, f, av, h)
	a = m.M
	ax = bl
	goto I
J:
	if 1073741823 < x {
		c = w
		goto a
	}
	aH = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = w
	goto a
K:
	bo = m.Env.PyObject_SetAttr(m, f, aB, aA)
	a = m.M
	aD = bo
	goto L
M:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		l = aE
		goto d
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	l = aG
	goto d
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, s, aM, t, u, J, v, K, w, L, x, N, aN, aO, aP int32
	var aQ, y, O, aR, aS, P, aT, aU, aV, z, aW, A, B, Q, R, C int32
	var S, T, U, D, V, E, W, aX, F, X, aY, Y, aZ, a0, e, a1 int32
	var Z, aa, a2, a3, a4, ab, a5, G, a6, f, ac, ad, a7, a8, a9, ae int32
	var c, ba, bb, H, I, af, ag, ah, ai, d, g, aj, ak, bc, bd, h int32
	var al, am, an, ao, ap, aq, ar, i, as, at, j, au, av, k, aw, ax int32
	var l, ay, az, aA, n, be, bf, bg, o, aB, aC, p, aD, aE, q, aF int32
	var aG, r, aH, aI, aJ int32
	var aK, bh, bi int64
	_, _, _ = a1, a4, bg
	aL = m.G0
	b = aL - 112
	m.G0 = b
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	s = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bh = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 58484
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21592
	a1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	Z = e + 4913
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 2 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, e+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = m.G1
	Fn4841(m, aJ+58470, 430, aJ+890)
	a = m.M
d:
	m.G0 = b + 112
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+102398, b+32)
	a = m.M
	goto e
a:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[86])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, a5, G, a6)
	a = m.M
	if f == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		c = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	c = f
s:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto E
	}
	d = 0
	g = c
	aj = -2147483647
	ak = b + 68
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	h = Fn4847(m, g, ak, aj)
	a = m.M
	if d == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		goto b
	}
	Fn4940(m, h, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	ar = m.G1
	Fn4841(m, ar+58470, 431, ar+890)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
m:
	A = 1
	switch l2 + -2 {
	case 0:
		T = A
		U = A
		goto u
	case 1:
		R = A
		goto v
	case 2:
		goto G
	default:
		goto y
	}
n:
	aN = m.G1
	aO = Fn4920(m, l3, l1+l2<<2, b+64, b+96, l2, t, aN+58484)
	a = m.M
	if aO < 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		goto H
	}
	aQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[84])))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
H:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR != 0 {
		goto J
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto K
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
K:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
J:
	if 1 < uint32(l2) {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aV == 0 {
		aA = l2
		goto r
	}
	z = l2 + 1
	if z == 2 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aW == 0 {
		aA = z
		goto r
	}
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto o
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto p
x:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto q
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	if U == 0 {
		goto R
	}
	aX = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
R:
	if T == 0 {
		goto a
	}
	aY = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Y {
		goto T
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y + 1
T:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	goto a
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	T = R
	U = 0
	goto u
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	R = 0
	goto v
z:
	Z = e + 5666
	goto A
B:
	aa = 2
	goto C
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto W
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ae = Fn4865(m, G)
	a = m.M
	if ae == 0 {
		goto b
	}
	c = ae
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	d = I
	g = H
	aj = 2
	ak = b + 64
	goto F
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, g, h, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, c, a8, a9, al, am, an, ao int32
	var d, ap, aq, ar, as, ba, i, bb, bc, bd, be, bf, q, at, au, j int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, k, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, l int32
	var aS, bj, bk, f int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+102398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn6403(m, aR+91200, 71, aR+848)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+102398, b+32)
	a = m.M
	goto b
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 60 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92]))) = ak
	c = *(*int32)(unsafe.Add(a, uint32(aj+918244+ak<<2)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	a8 = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	q = Fn6517(m, bb, ba+3456, bc, d, bd, be, bf)
	a = m.M
	if q == 0 {
		j = d
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au == 0 {
		az = d
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		l = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		l = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		k = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + L<<2
	h = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 == 0 {
		k = h
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a4 != 0 {
		goto H
	}
	k = h + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6509(m, l3, R, b+64, b+96, l2, n, a0+92072)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn6509(m, l3, R, b+64, b+96, l2, n, aV+92072)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = h + af
	if ag != af {
		g = g + 16
		h = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn6403(m, av+91200, 71, av+848)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = j
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		d = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		j = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	j = ao
	goto j
}
func Fn7956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, K, aG, p, L, B, N, C, O, aH, aI, D, P, E, Q int32
	var q, aJ, aK, aL, aM, aN, R, F, G, S, aO, T, U, H, j, k int32
	var aP, aQ, aR, aS, V, aT, e, c, aU, I, W, aV, aW, X, aX, aY int32
	var Y, aZ, Z, a0, a1, d, J, a2, a3, a4, a5, aa, r, a6, a7, ab int32
	var a8, ac, a9, ba, l, bb, bc, ad, ae, af, ag, ah, s, t, ai, aj int32
	var ak, al, am, u, an, bd, be, ao, ap, aq, ar, bf, bg, as, at, au int32
	var h, av, bh, f, g, v, w, aw, ax, i, x, ay, az, n, y, bi int32
	var bj, bk, z, aA, aB, A, aC, aD, aE, o int32
	var bl int64
	_, _ = aL, bk
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bl = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 32907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+102398, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aE = m.G1
	Fn7741(m, aE+32878, 49, aE+1683)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 32907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+102398, b+32)
	a = m.M
	goto d
w:
	n = j + 2
	goto c
x:
	n = j + 3
	goto c
g:
	aT = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT != c {
		goto y
	}
	aU = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[100])))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		f = e
		g = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[100])))
	f = e
	g = aW
b:
	if f == 0 {
		i = g
		goto i
	}
	v = f
	w = g
z:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		i = w
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		i = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		o = i
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		o = i
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		o = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = i
	goto f
l:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
B:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		n = F
		goto c
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto B
	}
	H = T
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	j = H
	k = b + 72 + H<<2
C:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP == 0 {
		n = j
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aQ != 0 {
		goto D
	}
	n = j + 1
	goto c
t:
	aM = m.G1
	aN = Fn7951(m, l3, L, b+56, b+72, l2, p, aM+32907)
	a = m.M
	if aN < 0 {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aH = m.G1
	aI = Fn7951(m, l3, L, b+56, b+72, l2, p, aH+32907)
	a = m.M
	if aI < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
D:
	aR = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aR == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aS == 0 {
		goto x
	}
	V = j + 4
	if V != 2 {
		j = V
		k = k + 16
		goto C
	}
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G77
	if X != aX {
		goto I
	}
	aY = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[101])))
	aZ = m.G77
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Z == 0 {
		goto J
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a0
K:
	J = 53
	if d == 0 {
		h = J
		goto a
	}
	a2 = m.G23
	if d == a2 {
		goto m
	}
	a3 = m.G24
	if d == a3 {
		goto m
	}
	a4 = m.G5
	if d != a4 {
		goto L
	}
m:
	a5 = m.G23
	ak = base.B2i32(d == a5)
M:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto N
	}
	if 1073741823 < u {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
O:
	an = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ao == 0 {
		h = J
		goto a
	}
	f = e
	g = ao
	goto b
a:
	av = m.G1
	Fn7741(m, av+32878, h, av+1683)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = bh
	g = 0
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		h = s
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = s
	goto a
I:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if a6&8 == 0 {
		goto P
	}
	if r <= 1073741823 {
		goto Q
	}
	f = e
	g = c
	goto b
J:
	a1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a1
	goto K
L:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aa {
		ak = aa
		goto M
	}
	s = 53
	t = d
	goto p
P:
	if 1073741823 < r {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
R:
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ac == 0 {
		goto S
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	l = a9
T:
	if l != 0 {
		goto U
	}
	s = 56
	t = c
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	f = e
	g = c
	goto b
S:
	ba = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	l = ba
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ad != 0 {
		v = e
		w = ad
		goto z
	}
	h = 56
	goto a
N:
	if 1073741823 < u {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
V:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	as = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483647), ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if as != 0 {
		f = e
		g = as
		goto b
	}
	h = J
	goto a
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, aI, c, e, aJ, aK, I, aL, aM, aN, y, J, aO, aP, K, aQ int32
	var aR, aS, i, L, aT, b, aU, l, aV, aW, z, aX, aY, aZ, a0, f int32
	var a1, a2, a3, a4, a5, A, N, O, P, a6, n, a7, a8, B, a9, ba int32
	var bb, bc, g, bd, be, bf, bg, bh, C, Q, R, o, S, T, U, V int32
	var W, u, bi, bj, bk, bl, bm, bn, X, bo, Y, p, Z, bp, bq, br int32
	var j, bs, bt, bu, aa, ab, D, ac, ad, bv, v, ae, bw, bx, by, af int32
	var bz, bA, h, bB, bC, E, F, ag, ah, ai, aj, k, q, ak, al, bD int32
	var r, am, an, ao, ap, aq, ar, as, at, G, au, av, aw, ax, bE, w int32
	var ay, az, aA, aB, s, x, t, aC, aD, aE, aF, d, bF, aG, bG, aH int32
	_ = by
	H = 0
	aI = m.G0
	c = aI - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto B
	case 1:
		goto C
	default:
		aH = H
	}
D:
	m.G0 = c + 16
	return aH
m:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = bG
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7754(m, l0)
	a = m.M
	goto m
a:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF == 0 {
		goto b
	}
	Fn7981(m, 0)
	a = m.M
	aG = m.G1
	Fn7741(m, aG+65922, d, aG+1683)
	a = m.M
	goto b
n:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if s == 0 {
		d = t
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		d = t
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = t
	goto a
p:
	s = 0
	x = aA
	t = aB
	goto n
E:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
c:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		goto b
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ax + 1
	goto b
d:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if v != 0 {
		goto F
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 63749
	bw = m.G18
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, ae+55644, c)
	a = m.M
	d = 164
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = m.G5
	if u != bi {
		goto G
	}
	bj = m.G1
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.Env.PyErr_SetString(m, bl, bj+55479)
	a = m.M
	d = 163
	goto a
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto e
g:
	U = 162
	if b == 0 {
		d = U
		goto a
	}
	aA = b
	aB = U
	goto p
q:
	if P != 0 {
		goto f
	}
	a6 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[108])))
	a7 = m.G5
	if n != a7 {
		goto H
	}
	a8 = m.G5
	if b != a8 {
		goto h
	}
	o = 1
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if o == 0 {
		goto d
	}
	goto e
j:
	f = m.Env.PyObject_RichCompare(m, b, l, int32(2))
	a = m.M
	if f == 0 {
		goto g
	}
	a1 = m.G23
	if f == a1 {
		goto s
	}
	a2 = m.G24
	if f == a2 {
		goto s
	}
	a3 = m.G5
	if f != a3 {
		goto I
	}
s:
	a4 = m.G23
	A = base.B2i32(f == a4)
J:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto t
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if A < 0 {
		goto g
	}
	P = A
	goto q
C:
	if l2 != 0 {
		goto c
	}
	d = 164
	goto a
B:
	aK = m.G5
	if l2 == aK {
		goto K
	}
	I = 160
	if l2 == 0 {
		d = I
		goto a
	}
	aL = m.G1
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+56199)
	a = m.M
	d = I
	goto a
K:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aO = m.G9
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	if J == aO {
		goto L
	}
	aQ = m.G33
	if J != aQ {
		goto M
	}
L:
	aR = Fn7979(m, y, K)
	a = m.M
	i = aR
N:
	if i != 0 {
		goto O
	}
	d = 161
	goto a
M:
	aS = m.Env.PyObject_GetItem(m, y, K)
	a = m.M
	i = aS
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		b = i
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = aT
P:
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[109])))
	aV = m.G5
	if l != aV {
		goto Q
	}
	aW = m.G5
	if b != aW {
		goto j
	}
	goto f
Q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = m.G22
	if z == aX {
		goto j
	}
	aY = m.G25
	if z != aY {
		goto R
	}
	if b == l {
		goto f
	}
	goto j
R:
	aZ = m.G11
	if z != aZ {
		goto j
	}
	if b == l {
		goto f
	}
	a0 = m.Env.PyUnicode_Equal(m, b, l)
	a = m.M
	P = base.B2i32(a0 != 0)
	goto q
I:
	a5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	A = a5
	goto J
h:
	g = m.Env.PyObject_RichCompare(m, b, n, int32(2))
	a = m.M
	if g == 0 {
		goto g
	}
	bd = m.G23
	if g == bd {
		goto u
	}
	be = m.G24
	if g == be {
		goto u
	}
	bf = m.G5
	if g != bf {
		goto S
	}
u:
	bg = m.G23
	C = base.B2i32(g == bg)
T:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto v
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if C < 0 {
		goto g
	}
	o = C
	goto i
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = m.G22
	if B == a9 {
		goto h
	}
	ba = m.G25
	if B != ba {
		goto U
	}
	if b != n {
		goto h
	}
	o = 1
	goto i
U:
	bb = m.G11
	if B != bb {
		goto h
	}
	if b == n {
		o = 1
		goto i
	}
	bc = m.Env.PyUnicode_Equal(m, b, n)
	a = m.M
	o = base.B2i32(bc != 0)
	goto i
S:
	bh = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	C = bh
	goto T
G:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = m.G9
	if bm != bn {
		goto V
	}
	X = m.Env.PyDict_Copy(m, u)
	a = m.M
	if X != 0 {
		p = X
		goto w
	}
	d = 163
	goto a
w:
	Z = 163
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[110])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = m.Env.PyNumber_Add(m, bq, br)
	a = m.M
	if j == 0 {
		aA = p
		aB = Z
		goto p
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[107])))
	bu = m.Env.PyDict_SetItem(m, p, bt, j)
	a = m.M
	if bu < 0 {
		s = j
		x = p
		t = Z
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto x
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bo = m.G9
	Y = Fn7732(m, bo, c+12, -2147483647)
	a = m.M
	if Y != 0 {
		p = Y
		goto w
	}
	d = 163
	goto a
F:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		h = v
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	h = bA
W:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G28
	if bB == bC {
		goto X
	}
	k = 0
	q = h
	ak = c + 12
	al = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	r = Fn7732(m, q, ak, al)
	a = m.M
	if k == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aq = 164
	if r == 0 {
		d = aq
		goto a
	}
	ar = Fn7980(m, l0, r, c+4)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if ar == 1 {
		goto E
	}
	if ar != 0 {
		d = aq
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
X:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto A
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	k = F
	q = E
	ak = c + 8
	al = 2
	goto Y
}
func Fn9190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aU, b, aV, D, E, R, aW, aX, j, t, aY, aZ, a0, u, S int32
	var f, h, a1, F, k, a2, T, G, v, a3, a4, a5, U, V, W, H int32
	var X, a6, w, c, d, Y, a7, I, a8, o, Z, aa, a9, ba, bb, ab int32
	var g, bc, bd, J, K, ac, ad, ae, af, n, p, ag, ah, q, ai, aj int32
	var ak, al, am, x, an, ao, ap, aq, ar, as, r, be, l, i, bf, at int32
	var bg, bh, bi, bj, bk, L, au, av, N, bl, aw, O, ax, bm, bn, P int32
	var bo, y, ay, z, az, aA, aB, aC, A, aD, aE, aF, aG, aH, aI, aJ int32
	var B, aK, aL, aM, aN, aO, aP, aQ, e, C, aR, aS, aT, s int32
	var bp int64
	_, _ = a0, a5
	Q = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aV = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == Q {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+102398, b)
	a = m.M
b:
	aT = m.G1
	Fn9135(m, aT+44847, 188, aT+2760)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
s:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[113])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if o == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		g = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	g = o
t:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = m.G28
	if bc == bd {
		goto B
	}
	n = 0
	p = g
	ag = b + 60
	ah = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	q = Fn9127(m, p, ag, ah)
	a = m.M
	if n == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+92))
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	if x == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		e = q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = q
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = e
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = e
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = e
	goto c
D:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
E:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
F:
	a6 = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	w = k
	c = H
	d = a6
	goto s
G:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
j:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	F = a1
H:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if k == 0 {
		goto I
	}
	a2 = m.G5
	if k != a2 {
		goto D
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto H
	}
	G = 0
	w = G
	c = G
	d = G
	goto s
q:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto j
r:
	aW = m.G1
	aX = Fn9191(m, l3, l1+l2<<2, b+56, b+52, l2, D, aW+44857)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < 0 {
		goto G
	}
	if l2 != 0 {
		f = j
		goto j
	}
	if j != 0 {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+102398, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto r
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	be = m.G55
	if r == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	if l != i {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	z = r
M:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
N:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	if A == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d != 0 {
		goto O
	}
	e = f
	goto a
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn9137(m, I)
	a = m.M
	if ab == 0 {
		goto g
	}
	g = ab
	goto t
B:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = K
	p = J
	ag = b + 56
	ah = 2
	goto C
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = w
	if B == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if c == 0 {
		goto o
	}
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
	if d == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aQ = m.G1
	Fn9135(m, aQ+44847, 190, aQ+2760)
	a = m.M
	e = 0
	goto a
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	if at&67108864 == 0 {
		goto S
	}
	bg = Fn9192(m, l, i)
	a = m.M
	P = bg
w:
	if P == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+88))
	y = bo
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ay
	if y == ay {
		goto k
	}
	z = y
	goto M
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if -1 < bi {
		goto e
	}
	if -1 < at {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bj&1073741824 == 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bk&64 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if L == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if au < 1 {
		goto d
	}
	av = au
	N = L + 16
U:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == i {
		y = r
		goto x
	}
	aw = av + -1
	if aw == 0 {
		goto d
	}
	av = aw
	N = N + 4
	goto U
e:
	bn = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	P = bn
	goto w
T:
	O = l
V:
	if O == 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if ax != i {
		O = ax
		goto V
	}
	y = r
	goto x
W:
	bm = m.G20
	P = base.B2i32(i == bm)
	goto w
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aH <= 1073741823) {
		e = f
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = f
	goto a
}
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, B, C, O, aW, aX, h, u, aY, aZ, a0, v, P int32
	var D, k, a1, E, i, a2, Q, F, w, a3, a4, a5, R, S, T, G int32
	var U, a6, j, c, d, V, a7, H, a8, q, W, X, a9, ba, bb, Y int32
	var e, bc, Z, bd, aa, be, bf, g, ab, ac, ad, bg, I, bh, r, ae int32
	var af, bi, bj, bk, ag, f, bl, bm, J, K, ah, ai, aj, ak, s, l int32
	var al, am, bn, bo, x, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, bp, bq, br, aA, aB, aC, y, aD, aE, aF, aG, aH, aI, aJ int32
	var z, L, aK, aL, n, aM, aN, aO, o, p, aP, aQ, A, aR, aS, aT int32
	var t int32
	var bs int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == N {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 17550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 102944
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+102398, b)
	a = m.M
a:
	aT = m.G1
	Fn9284(m, aT+17541, 277, aT+2460)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
p:
	V = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if q == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		e = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	e = q
q:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[117])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto D
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	g = be
E:
	if g == 0 {
		az = e
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[118])))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bg, I, bh)
	a = m.M
	if r == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
	f = r
t:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G28
	if bl == bm {
		goto G
	}
	s = f
	l = 0
	al = b + 64 | 4
	am = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	x = Fn9278(m, s, al, am)
	a = m.M
	if l == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if x == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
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
	if d == 0 {
		n = g
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		n = g
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
c:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		o = n
		p = aM
		goto w
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	o = n
	p = aO
w:
	if o == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		t = p
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		t = p
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		t = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = p
	goto b
I:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
J:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	a6 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	c = G
	d = a6
	goto p
L:
	if h == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
i:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	E = a1
M:
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto N
	}
	a2 = m.G5
	if i != a2 {
		goto I
	}
N:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Q != 0 {
		E = Q
		goto M
	}
	F = 0
	j = F
	c = F
	d = F
	goto p
n:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	D = v
	goto i
o:
	aW = m.G1
	aX = Fn9409(m, l3, l1+l2<<2, b+64, b+60, l2, B, aW+17550)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < 0 {
		goto L
	}
	if l2 != 0 {
		D = h
		goto i
	}
	if h != 0 {
		D = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 17550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 102944
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+102398, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto o
Q:
	z = *(*int32)(unsafe.Add(a, uint32(k)+88))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = L
	if z == L {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	Fn9286(m, k, c, j, d)
	a = m.M
	n = L
	goto c
x:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = j
	if y == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aJ = m.G1
	Fn9284(m, aJ+17541, aB, aJ+2460)
	a = m.M
	o = aA
	p = 0
	goto w
r:
	Fn9259(m, az)
	a = m.M
	bp = m.G4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = Fn9283(m, k, bq)
	a = m.M
	if br != 0 {
		goto Q
	}
	aA = 0
	aB = 279
	goto x
y:
	az = 0
	goto r
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto R
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, X, ba)
	a = m.M
	if bb == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	Y = Fn9297(m, H)
	a = m.M
	if Y == 0 {
		goto y
	}
	e = Y
	goto q
D:
	bf = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	g = bf
	goto E
e:
	aA = g
	aB = 283
	goto x
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, af, bj)
	a = m.M
	if bk == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn9297(m, I)
	a = m.M
	if ag == 0 {
		goto e
	}
	f = ag
	goto t
G:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	s = J
	l = K
	al = b + 64
	am = 4
	goto H
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, J, aO, r, K, C, L, D, N, aP, aQ, E, O, F, P int32
	var s, aR, aS, aT, aU, aV, Q, G, H, R, aW, S, T, I, i, j int32
	var aX, aY, aZ, a0, U, a1, V, k, d, a2, W, a3, a4, e, a5, a6 int32
	var a7, a8, X, Y, Z, aa, ab, ac, ad, ae, a9, af, ba, ag, bb, bc int32
	var c, bd, be, bf, bg, ah, ai, aj, ak, bh, bi, l, al, am, an, ao int32
	var ap, aq, ar, bj, bk, t, as, at, au, av, aw, ax, ay, u, v, w int32
	var az, aA, g, h, aB, n, o, aC, aD, f, x, aE, aF, y, aG, aH int32
	var p, z, bl, bm, bn, A, aI, aJ, B, aK, aL, aM, q int32
	var bo int64
	_, _ = aT, bn
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto k
	}
	K = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44109
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+102398, b)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aM = m.G1
	Fn9284(m, aM+44079, 786, aM+2460)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 44109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, z+102398, b+32)
	a = m.M
	goto e
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
h:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto A
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	e = a3
B:
	if e != 0 {
		goto C
	}
	g = 787
	h = 0
a:
	aB = m.G1
	Fn9284(m, aB+44079, g, aB+2460)
	a = m.M
	n = 0
	o = h
m:
	if o == 0 {
		f = n
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		f = n
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = f
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		q = f
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		q = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	goto g
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 72 + l2<<2
	R = Q
E:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		p = G
		goto b
	}
	S = G + 1
	T = R + -1
	if T != 0 {
		G = S
		H = H + 4
		R = T
		goto E
	}
	I = S
D:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = I
	j = b + 72 + I<<2
F:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if aX == 0 {
		p = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aY != 0 {
		goto G
	}
	p = i + 1
	goto b
v:
	aU = m.G1
	aV = Fn9409(m, l3, K, b+56, b+72, l2, r, aU+44109)
	a = m.M
	if aV < 0 {
		goto e
	}
	goto n
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aP = m.G1
	aQ = Fn9409(m, l3, K, b+56, b+72, l2, r, aP+44109)
	a = m.M
	if aQ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto l
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a0 == 0 {
		goto z
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto F
	}
	goto h
A:
	a4 = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	e = a4
	goto B
C:
	a5 = m.G23
	if e == a5 {
		goto o
	}
	a6 = m.G24
	if e == a6 {
		goto o
	}
	a7 = m.G5
	if e != a7 {
		goto L
	}
o:
	a8 = m.G23
	Z = base.B2i32(e == a8)
M:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if Z == 0 {
		goto N
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	f = ae
	goto c
q:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		g = u
		h = w
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		g = u
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = u
	h = w
	goto a
L:
	X = 0
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if X <= Y {
		Z = Y
		goto M
	}
	u = 787
	v = e
	w = X
	goto q
N:
	a9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[123])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ag == 0 {
		goto O
	}
	bb = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	c = bb
P:
	if c != 0 {
		goto Q
	}
	g = 788
	h = 0
	goto a
O:
	bc = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	c = bc
	goto P
Q:
	bd = m.G23
	if c == bd {
		goto r
	}
	be = m.G24
	if c == be {
		goto r
	}
	bf = m.G5
	if c != bf {
		goto R
	}
r:
	bg = m.G23
	ai = base.B2i32(c == bg)
S:
	if ai == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	l = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l != 0 {
		goto U
	}
	g = 789
	h = c
	goto a
R:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto S
	}
	g = 789
	h = c
	goto a
d:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		o = c
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	o = c
	goto m
U:
	an = Fn9478(m, l, c)
	a = m.M
	if !(0 <= an) {
		u = 789
		v = l
		w = c
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if an == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
V:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if t == 0 {
		g = 790
		h = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
}
func Fn9680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aJ, b, c, G, aK, y, z, H, A, I, aL, aM, J, aN, n int32
	var K, B, aO, o, aP, aQ, aR, p, L, N, q, O, C, D, P, aS int32
	var r, Q, s, R, aT, aU, E, aV, k, S, g, aW, T, U, V, aX int32
	var aY, aZ, W, a0, a1, a2, X, d, e, Y, Z, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, aa, ab, bc, ac, bd, ad, be, bf, ae, bg, bh int32
	var bi, bj, af, f, ag, ah, ai, aj, ak, bk, bl, t, al, am, an, ao int32
	var ap, aq, h, i, ar, as, at, au, av, aw, ax, j, u, ay, az, v int32
	var aA, aB, aC, aD, w, aE, aF, aG, aH, aI, l int32
	var bm int64
	_, _, _ = aR, aW, aZ
	x = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		l = x
		goto b
	}
	G = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35116
	aW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	T = g + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto E
	}
	U = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto G
	}
	V = g + 21592
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+102398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aI = m.G1
	Fn9551(m, aI+35055, 373, aI+1909)
	a = m.M
	l = x
b:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		l = j
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto b
r:
	j = 0
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = m.G1
	Fn9551(m, ax+35055, 383, ax+1909)
	a = m.M
	goto r
a:
	h = e
	i = ab
	goto j
t:
	aq = m.G1
	Fn9551(m, aq+35055, 383, aq+1909)
	a = m.M
	goto r
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	Y = 0
	h = Y
	i = Y
	goto j
J:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto K
	}
	a0 = m.G17
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, W, a1)
	a = m.M
	if a2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn9545(m, E)
	a = m.M
	if X == 0 {
		goto t
	}
	d = X
	goto m
e:
	R = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if k == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	d = k
	goto m
n:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto L
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
o:
	aL = m.G1
	aM = Fn9625(m, l3, l1+l2<<2, b+56, c, b+72, l2, y, aL+35116, 1)
	a = m.M
	if aM < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		B = J
		goto M
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = n
M:
	if l2 != 0 {
		s = B
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		s = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 35116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, o+102398, b+32)
	a = m.M
	goto f
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto o
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto p
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if C != 0 {
		s = C
		goto e
	}
	aS = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[128])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = r
	goto e
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = q
	goto u
C:
	T = g + 5666
	goto D
E:
	U = 1
	goto F
G:
	V = g + 102944
	goto H
I:
	Z = 0
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[131])))
	a5 = m.Env.PyDict_SetItem(m, e, a4, s)
	a = m.M
	if !(Z <= a5) {
		h = Z
		i = e
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	a7 = m.G33
	if F == a7 {
		goto v
	}
	if a6&536870912 != 0 {
		goto v
	}
	a8 = m.G33
	a9 = m.Env.PyType_IsSubtype(m, F, a8)
	a = m.M
	if a9 == 0 {
		goto T
	}
v:
	ba = Fn9681(m, e, c)
	a = m.M
	aa = ba
U:
	ab = 0
	if aa < ab {
		goto a
	}
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	if ad == 0 {
		goto V
	}
	be = m.G1
	bf = m.Env.Py_EnterRecursiveCall(m, be+10679)
	a = m.M
	if bf != 0 {
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		f = ae
		goto w
	}
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg != 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+42561)
	a = m.M
	goto a
T:
	bb = Fn9682(m, e, c)
	a = m.M
	aa = bb
	goto U
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto x
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto z
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if t != 0 {
		goto X
	}
	an = m.G1
	Fn9551(m, an+35055, 384, an+1909)
	a = m.M
X:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		j = t
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		j = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	goto d
V:
	af = m.Env.PyObject_Call(m, d, ac, e)
	a = m.M
	if af == 0 {
		goto a
	}
	f = af
	goto w
}
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aJ, b, c, G, aK, y, z, H, A, I, aL, aM, J, aN, n int32
	var K, B, aO, o, aP, aQ, aR, p, L, N, q, O, C, D, P, aS int32
	var r, Q, s, R, aT, aU, E, aV, k, S, g, aW, T, U, V, aX int32
	var aY, aZ, W, a0, a1, a2, X, d, e, Y, Z, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, aa, ab, bc, ac, bd, ad, be, bf, ae, bg, bh int32
	var bi, bj, af, f, ag, ah, ai, aj, ak, bk, bl, t, al, am, an, ao int32
	var ap, aq, h, i, ar, as, at, au, av, aw, ax, j, u, ay, az, v int32
	var aA, aB, aC, aD, w, aE, aF, aG, aH, aI, l int32
	var bm int64
	_, _, _ = aR, aW, aZ
	x = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		l = x
		goto b
	}
	G = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 42298
	aW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	T = g + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto E
	}
	U = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto G
	}
	V = g + 21592
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+102398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aI = m.G1
	Fn9551(m, aI+42289, 386, aI+1909)
	a = m.M
	l = x
b:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		l = j
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto b
r:
	j = 0
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = m.G1
	Fn9551(m, ax+42289, 395, ax+1909)
	a = m.M
	goto r
a:
	h = e
	i = ab
	goto j
t:
	aq = m.G1
	Fn9551(m, aq+42289, 395, aq+1909)
	a = m.M
	goto r
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	Y = 0
	h = Y
	i = Y
	goto j
J:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto K
	}
	a0 = m.G17
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, W, a1)
	a = m.M
	if a2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn9545(m, E)
	a = m.M
	if X == 0 {
		goto t
	}
	d = X
	goto m
e:
	R = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if k == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	d = k
	goto m
n:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto L
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
o:
	aL = m.G1
	aM = Fn9625(m, l3, l1+l2<<2, b+56, c, b+72, l2, y, aL+42298, 1)
	a = m.M
	if aM < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		B = J
		goto M
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = n
M:
	if l2 != 0 {
		s = B
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		s = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, o+102398, b+32)
	a = m.M
	goto f
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto o
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto p
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if C != 0 {
		s = C
		goto e
	}
	aS = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[128])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = r
	goto e
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = q
	goto u
C:
	T = g + 5666
	goto D
E:
	U = 1
	goto F
G:
	V = g + 102944
	goto H
I:
	Z = 0
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[131])))
	a5 = m.Env.PyDict_SetItem(m, e, a4, s)
	a = m.M
	if !(Z <= a5) {
		h = Z
		i = e
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	a7 = m.G33
	if F == a7 {
		goto v
	}
	if a6&536870912 != 0 {
		goto v
	}
	a8 = m.G33
	a9 = m.Env.PyType_IsSubtype(m, F, a8)
	a = m.M
	if a9 == 0 {
		goto T
	}
v:
	ba = Fn9681(m, e, c)
	a = m.M
	aa = ba
U:
	ab = 0
	if aa < ab {
		goto a
	}
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	if ad == 0 {
		goto V
	}
	be = m.G1
	bf = m.Env.Py_EnterRecursiveCall(m, be+10679)
	a = m.M
	if bf != 0 {
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		f = ae
		goto w
	}
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg != 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+42561)
	a = m.M
	goto a
T:
	bb = Fn9682(m, e, c)
	a = m.M
	aa = bb
	goto U
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto x
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto z
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if t != 0 {
		goto X
	}
	an = m.G1
	Fn9551(m, an+42289, 396, an+1909)
	a = m.M
X:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		j = t
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		j = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	goto d
V:
	af = m.Env.PyObject_Call(m, d, ac, e)
	a = m.M
	if af == 0 {
		goto a
	}
	f = af
	goto w
}
func Fn10045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, az, e, aA, y, z, P, aB, aC, g, s, aD, aE, aF, t, Q int32
	var c, R, aG, A, aH, l, S, u, aI, aJ, aK, T, U, V, aL, aM int32
	var aN, W, b, n, aO, X, aP, aQ, aR, B, aS, aT, aU, Y, aV, aW int32
	var aX, aY, Z, aZ, o, C, aa, D, ab, a0, ac, ad, ae, p, a1, af int32
	var E, F, G, a2, a3, H, ag, a4, I, a5, a6, a7, ah, a8, a9, ba int32
	var bb, bc, bd, ai, be, bf, bg, aj, bh, bi, ak, bj, v, J, w, bk int32
	var bl, bm, K, al, bn, x, bo, am, bp, bq, br, bs, bt, an, bu, bv int32
	var bw, bx, by, bz, ao, q, bA, ap, aq, bB, bC, f, ar, d, as, at int32
	var L, au, N, av, h, i, aw, ax, ay, r int32
	var bD int64
	var bE, bF, j, k float64
	_, _ = aF, aK
	O = 0
	az = m.G0
	e = az - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	aA = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bD
	if l3 == O {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 94403
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + 102944
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+102398, e)
	a = m.M
d:
	ay = m.G1
	Fn9991(m, ay+94397, 140, ay+2173)
	a = m.M
	r = 0
f:
	m.G0 = e + 80
	return r
g:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		r = h
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		r = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
	goto f
h:
	Fn9980(m, L)
	a = m.M
	au = m.G1
	Fn9991(m, au+94397, 141, au+2173)
	a = m.M
	N = 0
	av = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if av == N {
		r = N
		goto f
	}
	h = N
	i = av
	goto g
n:
	L = 0
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G22
	if n != aO {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = m.G22
	if X != aP {
		goto u
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aQ = m.G23
	if base.F64_ge(bF, bE) == 0 {
		goto b
	}
	d = aQ
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		h = d
		i = c
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		h = d
		i = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = d
	i = c
	goto g
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto w
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, V, aM)
	a = m.M
	if aN == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	W = Fn9996(m, A)
	a = m.M
	if W == 0 {
		goto n
	}
	b = W
	goto i
x:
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
	R = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if l == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		b = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	b = l
	goto i
l:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = t
	c = t
	goto j
m:
	aB = m.G1
	aC = Fn10037(m, l3, l1+l2<<2, e+64, e+76, l2, y, aB+94403)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aC < 0 {
		goto x
	}
	if l2 != 0 {
		c = g
		goto j
	}
	if g != 0 {
		c = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s + 94403
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+102398, e+32)
	a = m.M
	goto d
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = z
	goto m
e:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
	d = f
	goto a
o:
	bC = m.G24
	f = bC
	goto e
p:
	bB = m.G23
	if -1 < aq {
		f = bB
		goto e
	}
	goto o
k:
	bA = m.G23
	if q == 0 {
		f = bA
		goto e
	}
	if o&2 != 0 {
		goto A
	}
	ap = q
B:
	aq = ap
	goto p
c:
	ao = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if ao == 0 {
		L = b
		goto h
	}
	d = ao
	goto a
C:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = by - bz
	goto k
D:
	bs = m.G26
	if n != bs {
		goto c
	}
	bt = m.G23
	if c == b {
		d = bt
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = m.G26
	if an != bu {
		goto E
	}
	bv = Fn10047(m, c, b)
	a = m.M
	d = bv
	goto a
F:
	bq = m.G26
	if ak != bq {
		goto c
	}
	br = Fn10046(m, c, b)
	a = m.M
	d = br
	goto a
b:
	bp = m.G24
	d = bp
	goto a
t:
	aX = m.G25
	if n != aX {
		goto G
	}
	aY = m.G23
	if c == b {
		d = aY
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G25
	if Z != aZ {
		goto H
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != C {
		goto I
	}
	p = int32(uint32(o) >> 3)
J:
	a1 = m.G23
	if p == 0 {
		f = a1
		goto e
	}
	if p == 1 {
		goto C
	}
	af = p<<2 + 8
	E = c + af
	F = p
	G = b + af
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a2 - a3
	if uint32(F) < 2 {
		q = H
		goto k
	}
	ag = -4
	if H == 0 {
		E = E + ag
		F = F + -1
		G = G + ag
		goto K
	}
	q = H
	goto k
u:
	aR = m.G25
	if X != aR {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(B) {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = m.G23
	if base.F64_ge(j, base.F64_convert_i32_s(aS*(1-B&3))) == 0 {
		goto b
	}
	d = aT
	goto a
L:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto M
	}
	aU = m.G23
	if base.F64_ge(j, float64(0)) == 0 {
		goto b
	}
	d = aU
	goto a
M:
	Y = B & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto N
	}
	aV = m.G23
	if 1 < uint32(Y) {
		d = aV
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
N:
	if Y == 0 {
		goto b
	}
	aW = m.G23
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = aW
	goto a
G:
	ba = m.G11
	if n != ba {
		goto O
	}
	bb = m.G23
	if c == b {
		d = bb
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = m.G11
	if bc != bd {
		goto c
	}
	ai = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if ai != -1 {
		goto P
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be != 0 {
		L = b
		goto h
	}
P:
	bf = m.G24
	bg = m.G23
	if -1 < ai {
		goto Q
	}
	aj = bf
R:
	d = aj
	goto a
H:
	a4 = m.G22
	if Z != a4 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = m.G23
	if base.F64_le(k, base.F64_convert_i32_s(a5*(1-I&3))) == 0 {
		goto b
	}
	d = a6
	goto a
I:
	aa = 3
	D = o & aa
	ab = C & aa
	if uint32(ab) < uint32(D) {
		goto o
	}
	a0 = m.G23
	if uint32(D) < uint32(ab) {
		f = a0
		goto e
	}
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(C)>>(uint(ac)%32))) * (1 - D)
	if ae != 0 {
		aq = ae
		goto p
	}
	p = ad
	goto J
S:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto T
	}
	a7 = m.G23
	if base.F64_le(k, float64(0)) == 0 {
		goto b
	}
	d = a7
	goto a
T:
	ah = I & 3
	if base.F64_ge(k, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(ah) {
		goto b
	}
	a8 = m.G23
	if base.F64_lt(k, float64(1.073741824e+09)) != 0 {
		d = a8
		goto a
	}
	goto c
U:
	a9 = m.G23
	if ah == 0 {
		d = a9
		goto a
	}
	if base.F64_gt(k, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bh = m.G10
	if n != bh {
		goto D
	}
	bi = m.G23
	if c == b {
		d = bi
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = m.G10
	if ak != bj {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v < J {
		goto V
	}
	w = J
W:
	if w != 0 {
		goto X
	}
	bk = m.G23
	if v == 0 {
		goto b
	}
	d = bk
	goto a
Q:
	aj = bg
	goto R
X:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	K = bl - bm
	if w < 2 {
		x = K
		goto q
	}
	if K != 0 {
		x = K
		goto q
	}
	al = 16
	bn = m.Env.Memcmp(m, c+al, b+al, w)
	a = m.M
	x = bn
q:
	bo = m.G23
	if x != 0 {
		goto Y
	}
	am = v - J
Z:
	if -1 < am {
		d = bo
		goto a
	}
	goto b
V:
	w = v
	goto W
Y:
	am = x
	goto Z
E:
	bw = m.G10
	if an != bw {
		goto c
	}
	bx = Fn10048(m, c, b)
	a = m.M
	d = bx
	goto a
A:
	ap = 0 - q
	goto B
}
func Fn10624(m *base.Module) int32 {
	a := m.M
	var aB, b, d, C, k, aC, aD, D, l, aE, aF, E, n, aG, aH, F int32
	var o, aI, aJ, aK, G, e, aL, aM, aN, H, f, aO, aP, aQ, I, J int32
	var aR, K, L, N, aS, O, P, p, aT, aU, aV, Q, q, aW, aX, aY int32
	var R, r, aZ, a0, a1, S, T, a2, U, V, W, a3, X, Y, a4, Z int32
	var g, a5, a6, a7, aa, s, a8, a9, ab, c, ba, bb, bc, bd, ac, h int32
	var be, bf, bg, ad, i, bh, bi, bj, ae, af, bk, ag, ah, bl, ai, t int32
	var bm, bn, aj, u, bo, bp, ak, al, bq, am, an, br, ao, ap, v, bs int32
	var bt, aq, w, bu, bv, ar, x, bw, bx, as, y, by, bz, at, z, bA int32
	var bB, au, A, bC, bD, av, j, bE, bF, bG, aw, ax, ay, B, bH, az int32
	var aA int32
	var bI, bJ, bK, bL, bM int64
	aB = m.G0
	b = aB - 32
	m.G0 = b
	d = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144]))) = D
	if D == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	aK = m.G5
	G = m.Env.PySlice_New(m, aJ, aK, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	H = m.Env.PySlice_New(m, aL, aM, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	I = m.Env.PySlice_New(m, aO, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	K = m.G5
	L = m.Env.PySlice_New(m, aR, K, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[157]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	O = m.G5
	P = m.Env.PySlice_New(m, O, aS, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158]))) = P
	if P == 0 {
		goto a
	}
	p = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	aV = m.G5
	Q = m.Env.PySlice_New(m, aT, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160]))) = Q
	if Q == 0 {
		goto a
	}
	q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	aY = m.G5
	R = m.Env.PySlice_New(m, aW, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	a1 = m.G5
	S = m.Env.PySlice_New(m, aZ, a0, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163])))
	U = m.G5
	V = m.Env.PySlice_New(m, a2, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[165]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))) = aa
	if aa == 0 {
		goto a
	}
	s = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))) = ab
	if ab == 0 {
		goto a
	}
	c = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	ac = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = ac
	if ac == 0 {
		goto a
	}
	h = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	ad = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	ae = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[189]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[191]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	aj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193]))) = aj
	if aj == 0 {
		goto a
	}
	u = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	am = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[198]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, ao, br, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199]))) = ap
	if ap == 0 {
		goto a
	}
	v = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202]))) = aq
	if aq == 0 {
		goto a
	}
	w = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	ar = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205]))) = ar
	if ar == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	as = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208]))) = as
	if as == 0 {
		goto a
	}
	y = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	at = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214]))) = au
	if au == 0 {
		goto a
	}
	A = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[222]))) = ay
	if ay == 0 {
		goto a
	}
	B = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	bM = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	az = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225]))) = az
	if az != 0 {
		aA = 0
		goto b
	}
a:
	aA = -1
b:
	m.G0 = b + 32
	return aA
}
func Fn10861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, d, I, a5, y, a6, q, J, K, a7, a8, a9, L, b, ba, bb int32
	var bc, bd, N, O, P, Q, R, S, be, z, bf, r, T, U, bg, bh int32
	var bi, V, c, bj, bk, bl, bm, W, X, Y, Z, aa, ab, bn, A, bo int32
	var s, ac, ad, bp, bq, br, ae, f, bs, bt, B, C, af, ag, ah, ai int32
	var t, p, aj, ak, al, j, am, an, ao, ap, aq, bu, D, bv, u, ar int32
	var as, bw, bx, by, at, g, bz, bA, E, F, au, av, aw, ax, ay, h int32
	var e, az, bB, k, aA, i, aB, aC, aD, aE, aF, aG, aH, bC, aI, bD int32
	var aJ, bE, bF, v, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, w, aU int32
	var G, aV, aW, aX, H, l, n, aY, aZ, x, a0, a1, a2, a3, o int32
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	I = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, y, a6)
	a = m.M
	if q == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		b = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	b = q
h:
	ba = m.G23
	if b == ba {
		goto i
	}
	bb = m.G24
	if b == bb {
		goto i
	}
	bc = m.G5
	if b != bc {
		goto D
	}
i:
	bd = m.G23
	P = base.B2i32(b == bd)
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	S = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[226])))
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[228])))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, z, bf)
	a = m.M
	if r == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
	c = r
l:
	bj = m.G23
	if c == bj {
		goto m
	}
	bk = m.G24
	if c == bk {
		goto m
	}
	bl = m.G5
	if c != bl {
		goto G
	}
m:
	bm = m.G23
	Y = base.B2i32(c == bm)
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if Y == 0 {
		goto k
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	A = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[227])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, A, bo)
	a = m.M
	if s == 0 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		f = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	f = s
o:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G28
	if bs == bt {
		goto J
	}
	t = f
	p = 0
	aj = d + 12
	ak = -2147483648
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	j = Fn10635(m, t, aj, ak)
	a = m.M
	if p == al {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if j != 0 {
		goto L
	}
	x = 654
e:
	a0 = m.G1
	Fn10645(m, a0+61241, x, a0+2510)
	a = m.M
	o = 0
a:
	m.G0 = d + 16
	return o
k:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		o = a1
		goto a
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	o = a3
	goto a
c:
	x = 653
	goto e
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto M
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, K, a8)
	a = m.M
	if a9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	L = Fn10651(m, y)
	a = m.M
	if L == 0 {
		goto c
	}
	b = L
	goto h
b:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		o = l
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
q:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aX = m.G1
	Fn10645(m, aX+61241, aU, aX+2510)
	a = m.M
	H = 0
	if G == H {
		o = H
		goto a
	}
	l = H
	n = G
	goto b
s:
	w = aS
	aU = 653
	G = aT
	goto q
D:
	N = 0
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if O < N {
		aS = b
		aT = N
		goto s
	}
	P = O
	goto E
F:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto N
	}
	bg = m.G17
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, U, bh)
	a = m.M
	if bi == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	V = Fn10651(m, z)
	a = m.M
	if V == 0 {
		goto c
	}
	c = V
	goto l
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		aS = c
		aT = W
		goto s
	}
	Y = X
	goto H
I:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ad, bq)
	a = m.M
	if br != 0 {
		goto O
	}
	x = 654
	goto e
t:
	ae = Fn10651(m, A)
	a = m.M
	if ae != 0 {
		f = ae
		goto o
	}
	x = 654
	goto e
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
J:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	t = B
	p = C
	aj = d + 8
	ak = 1
	goto K
L:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[226])))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229])))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, D, bv)
	a = m.M
	if u == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	g = u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G28
	if bz == bA {
		goto S
	}
	ay = d + 12
	h = g
	e = 0
	az = -2147483648
T:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	bB = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[191])))
	if k == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
V:
	i = m.Env.PyObject_Vectorcall(m, h, ay, az, k)
	a = m.M
	if e == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i != 0 {
		goto W
	}
	aH = m.G1
	Fn10645(m, aH+61241, 655, aH+2510)
	a = m.M
y:
	l = 0
	n = j
	goto b
z:
	aR = m.G1
	Fn10645(m, aR+61241, 655, aR+2510)
	a = m.M
	goto y
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto X
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	at = Fn10651(m, D)
	a = m.M
	if at == 0 {
		goto z
	}
	g = at
	goto v
S:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	ay = d + 8
	h = E
	e = F
	az = 1
	goto T
U:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if e == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aQ = m.G1
	Fn10645(m, aQ+61241, 655, aQ+2510)
	a = m.M
	goto y
W:
	bC = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[230])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aJ == 0 {
		goto aa
	}
	bE = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	v = bE
ab:
	if v != 0 {
		goto ac
	}
	w = i
	aU = 655
	G = j
	goto q
aa:
	bF = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	v = bF
	goto ab
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		l = v
		n = j
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		l = v
		n = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = v
	n = j
	goto b
}
func Fn11128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aL, b, aM, p, I, y, J, z, aN, aO, A, aP, aQ, aR, q int32
	var aS, aT, aU, B, K, r, s, L, aV, aW, aX, t, aY, aZ, a0, N int32
	var a1, e, a2, a3, C, D, O, P, Q, R, S, h, T, j, E, d int32
	var U, V, W, X, a4, Y, a5, Z, a6, a7, c, a8, a9, ba, bb, aa int32
	var ab, ac, ad, bc, ae, bd, af, be, bf, bg, bh, ag, k, ah, bi, bj int32
	var bk, bl, ai, bm, f, bn, bo, F, G, aj, ak, al, am, an, i, l int32
	var ao, ap, u, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, v int32
	var aC, n, aD, aE, aF, g, w, aG, aH, x, aI, aJ, aK, o int32
	var bp int64
	_, _, _, _ = aU, aX, a0, bk
	H = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aM = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	if l3 == H {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+102398, b+32)
	a = m.M
a:
	aK = m.G1
	Fn10991(m, aK+67534, 53, aK+2375)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		o = g
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		o = g
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = g
	goto c
k:
	aF = m.G1
	Fn10991(m, aF+67534, 56, aF+2375)
	a = m.M
	g = 0
	goto d
w:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		e = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a1
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G28
	if a2 == a3 {
		goto y
	}
	S = -2147483648
	h = 0
	T = b + 92
	j = e
z:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn10989(m, j, T, S, E)
	a = m.M
	if h == E {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d == 0 {
		goto k
	}
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[232])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto A
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
B:
	if c != 0 {
		goto C
	}
	v = 57
f:
	aC = m.G1
	Fn10991(m, aC+67534, v, aC+2375)
	a = m.M
D:
	n = 0
m:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = n
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = n
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto w
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 21594
	aV = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, L+55644, b)
	a = m.M
	goto k
i:
	if l2 != 1 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto g
t:
	A = 0
	aP = m.G1
	aQ = Fn11118(m, l3, I, b+88, A, b+84, l2, p, aP+67561, A)
	a = m.M
	if aQ < A {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 67561
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 102944
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+102398, b+64)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = 0
	aN = m.G1
	aO = Fn11118(m, l3, I, b+88, z, b+84, l2, p, aN+67561, z)
	a = m.M
	if z <= aO {
		goto g
	}
	goto j
y:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	S = 1
	h = D
	T = b + 88
	j = C
	goto z
A:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto B
C:
	a8 = m.G23
	if c == a8 {
		goto o
	}
	a9 = m.G24
	if c == a9 {
		goto o
	}
	ba = m.G5
	if c != ba {
		goto I
	}
o:
	bb = m.G23
	ab = base.B2i32(c == bb)
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ab == 0 {
		goto b
	}
	bc = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[232])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if af == 0 {
		goto K
	}
	be = m.G24
	bf = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, be)
	a = m.M
	ag = bf
L:
	if 0 <= ag {
		goto M
	}
	v = 58
	goto f
N:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aB = m.G1
	Fn10991(m, aB+67534, 57, aB+2375)
	a = m.M
	goto D
I:
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < 0 {
		goto N
	}
	ab = aa
	goto J
b:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	goto m
K:
	bg = m.G24
	bh = m.Env.PyObject_SetAttr(m, d, ae, bg)
	a = m.M
	ag = bh
	goto L
M:
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah + 44411
		bi = m.G18
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, ah+55644, b+16)
		a = m.M
		v = 59
		goto f
	}
	bl = m.G5
	if k == bl {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		f = k
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f = bm
O:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G28
	if bn == bo {
		goto P
	}
	an = b + 92
	i = 0
	l = f
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ap = 0
	u = Fn10989(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto R
	}
	v = 60
	goto f
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	an = b + 88
	i = G
	l = F
	ao = 2
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, q, P, B, Q, C, R, D, aP, aQ, E, S, F int32
	var T, r, aR, aS, aT, G, aU, aV, U, H, I, V, aW, W, X, J int32
	var j, k, aX, aY, aZ, a0, Y, Z, aa, c, a1, K, a2, n, ab, ac int32
	var a3, a4, a5, ad, e, a6, ae, a7, af, a8, a9, i, s, ag, ah, t int32
	var ai, aj, ak, ba, bb, d, al, am, an, bc, bd, u, ao, ap, aq, ar int32
	var as, at, be, v, au, av, aw, ax, bf, l, ay, az, aA, bg, L, w int32
	var aB, aC, aD, N, f, g, aE, aF, h, x, aG, aH, o, y, bh, bi int32
	var bj, z, aI, aJ, A, aK, aL, aM, p int32
	var bk int64
	_, _ = aT, bj
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+102398, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn10991(m, aM+86429, 261, aM+2375)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+102398, b+32)
	a = m.M
	goto e
y:
	o = j + 2
	goto b
z:
	o = j + 3
	goto b
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[235])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[236])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
l:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[237])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto B
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	i = a8
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = m.Env.PyObject_IsInstance(m, aa, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah == -1 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ah == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
G:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d != 0 {
		goto H
	}
	aC = 263
I:
	aD = m.G1
	Fn10991(m, aD+86429, aC, aD+2375)
	a = m.M
	N = 0
	if c == N {
		h = N
		goto c
	}
	f = c
	g = N
a:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		h = g
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = h
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 72 + l2<<2
	V = U
K:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if aW == 0 {
		o = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto K
	}
	J = W
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = J
	k = b + 72 + J<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		o = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto b
v:
	G = 0
	aU = m.G1
	aV = Fn11118(m, l3, P, b+56, G, b+72, l2, q, aU+86504, G)
	a = m.M
	if aV < G {
		goto e
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aP = m.G1
	aQ = Fn11118(m, l3, P, b+56, D, b+72, l2, q, aP+86504, D)
	a = m.M
	if aQ < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a0 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto L
	}
	goto h
q:
	aC = 262
	goto I
A:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto R
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ad = Fn10994(m, K)
	a = m.M
	if ad == 0 {
		goto q
	}
	e = ad
	goto l
B:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	i = a9
	goto C
r:
	if 1073741823 < L {
		f = c
		g = w
		goto a
	}
	aB = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		f = c
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = w
	goto a
S:
	aA = m.G1
	Fn10991(m, aA+86429, 264, aA+2375)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bg
	w = 0
	goto r
d:
	ay = m.G1
	Fn10991(m, ay+86429, 262, ay+2375)
	a = m.M
	az = 0
	if l != 0 {
		f = l
		g = az
		goto a
	}
	h = az
	goto c
s:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bf
	goto d
E:
	if 1073741823 < t {
		l = c
		goto d
	}
	aw = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		l = c
		goto d
	}
	ax = i
	goto s
D:
	if 1073741823 < s {
		l = c
		goto d
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ax = e
		goto s
	}
	l = c
	goto d
F:
	be = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[239])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
T:
	if c != 0 {
		f = c
		g = v
		goto a
	}
	h = v
	goto c
H:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(as <= 1073741823) {
		f = c
		g = d
		goto a
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = at
	w = d
	goto r
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, x, aP, n, O, y, P, z, Q, A, R, B, S, C, aQ int32
	var aR, D, T, E, U, F, V, G, W, o, aS, aT, aU, H, aV, aW int32
	var X, Y, I, Z, J, aX, aa, ab, K, e, f, aY, aZ, a0, a1, ac int32
	var ad, h, i, j, d, a2, a3, a4, ae, af, ag, p, L, a5, a6, a7 int32
	var ah, ai, a8, a9, c, aj, ak, al, ba, bb, q, am, N, an, ao, ap int32
	var aq, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, r, aC, aD int32
	var k, s, bc, bd, be, t, aE, aF, u, aG, aH, v, aI, aJ, w, aK int32
	var aL, aM, l int32
	var aN, bf, bg int64
	_, _ = aU, be
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	x = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bf = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+102398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aM = m.G1
	Fn10991(m, aM+76342, 294, aM+2375)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+102398, b+32)
	a = m.M
	goto b
z:
	k = f + 2
	goto a
A:
	k = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto B
	}
	a2 = m.G1
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+42410)
	a = m.M
q:
	av = m.G1
	Fn10991(m, av+76342, 295, av+2375)
	a = m.M
	g = 0
r:
	if j == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		l = g
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		l = g
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = g
	goto d
s:
	X = 0
	Y = (X - l2) & 3
	if Y == X {
		K = l2
		goto C
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
D:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		k = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto D
	}
	K = aa
C:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
E:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY == 0 {
		k = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aZ != 0 {
		goto F
	}
	k = f + 1
	goto a
w:
	H = 0
	aV = m.G1
	aW = Fn11118(m, l3, O, b+64, H, b+96, l2, n, aV+78734, H)
	a = m.M
	if aW < H {
		goto b
	}
	goto s
m:
	if l2 != 4 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 0
	aQ = m.G1
	aR = Fn11118(m, l3, O, b+64, C, b+96, l2, n, aQ+78734, C)
	a = m.M
	if aR < C {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto o
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto p
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a1 == 0 {
		goto A
	}
	ac = 4
	ad = f + ac
	if ad != ac {
		e = e + 16
		f = ad
		goto E
	}
	goto e
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[244])))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[245])))
	if L != a5 {
		goto P
	}
	ah = 24
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(p+ah)))
	if ai == 0 {
		goto t
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, af, -2147483646, 0)
	a = m.M
	c = a8
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if c == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto l
	}
	N = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		ao = N
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an
T:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if q == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		g = as
		goto r
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	g = au
	goto r
t:
	a9 = m.Env.PyObject_VectorcallDict(m, p, af, int32(-2147483646), int32(0))
	a = m.M
	c = a9
	goto R
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if a6&8 == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ah = a7
	goto Q
}
func Fn11195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aS, b, L, x, y, N, z, O, A, P, B, aT, aU, Q, aV int32
	var R, aW, S, n, aX, C, aY, o, T, D, E, U, F, V, aZ, W int32
	var a0, X, f, a1, Y, Z, a2, a3, a4, g, a5, aa, a6, G, a7, ab int32
	var a8, a9, c, ac, ad, ba, H, bb, h, ae, af, bc, bd, be, ag, d int32
	var bf, bg, I, J, ah, ai, aj, ak, i, e, al, am, an, j, ao, ap int32
	var aq, ar, bh, bi, as, at, au, av, aw, ax, ay, az, K, aA, aB, aC int32
	var aD, k, p, aE, aF, q, aG, aH, r, aI, aJ, aK, s, bj, bk, bl int32
	var t, aL, aM, u, aN, aO, v, aP, aQ, aR, l int32
	var bm, bn int64
	_, _, _ = a1, a4, bl
	w = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == w {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21592
	a1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	Y = f + 4913
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto B
	}
	Z = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, f+102398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aR = m.G1
	Fn10991(m, aR+9695, 356, aR+2375)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+102398, b+32)
	a = m.M
	goto e
b:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[249])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto D
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, G, aa)
	a = m.M
	c = a8
E:
	if c == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
F:
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[235])))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[250])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if h == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	d = h
q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G28
	if bf == bg {
		goto H
	}
	i = d
	e = 0
	al = b + 68
	am = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	an = 0
	j = Fn10989(m, i, al, am, an)
	a = m.M
	if e == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	as = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483645), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if as == 0 {
		goto a
	}
	k = as
J:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		l = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		l = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto d
l:
	switch l2 + -2 {
	case 0:
		D = w
		goto v
	case 1:
		goto K
	default:
		goto y
	}
m:
	B = 0
	aT = m.G1
	aU = Fn11118(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aT+9858, B)
	a = m.M
	if aU < B {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		n = Q
		goto L
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto M
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
M:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	n = S
L:
	if 1 < uint32(l2) {
		g = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aX == 0 {
		aK = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		g = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aY == 0 {
		aK = C
		goto p
	}
	g = n
	goto b
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto n
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto o
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		g = D
		goto b
	}
	aZ = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < W {
		goto S
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	g = X
	goto b
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	D = o
	goto v
z:
	Y = f + 5666
	goto A
B:
	Z = 2
	goto C
D:
	a9 = m.Env.PyObject_GetAttr(m, G, aa)
	a = m.M
	c = a9
	goto E
a:
	aD = m.G1
	Fn10991(m, aD+9695, 357, aD+2375)
	a = m.M
	k = 0
	goto J
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aB = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA
U:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto V
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, af, bd)
	a = m.M
	if be == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ag = Fn10994(m, H)
	a = m.M
	if ag == 0 {
		goto i
	}
	d = ag
	goto q
H:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
W:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	i = I
	e = J
	al = b + 64
	am = 2
	goto I
}
func Fn11209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, q, P, B, Q, C, R, D, aP, aQ, E, S, F int32
	var T, r, aR, aS, aT, G, aU, aV, U, H, I, V, aW, W, X, J int32
	var j, k, aX, aY, aZ, a0, Y, Z, aa, c, a1, K, a2, n, ab, ac int32
	var a3, a4, a5, ad, e, a6, ae, a7, af, a8, a9, i, s, ag, ah, t int32
	var ai, aj, ak, ba, bb, d, al, am, an, bc, bd, u, ao, ap, aq, ar int32
	var as, at, be, v, au, av, aw, ax, bf, l, ay, az, aA, bg, L, w int32
	var aB, aC, aD, N, f, g, aE, aF, h, x, aG, aH, o, y, bh, bi int32
	var bj, z, aI, aJ, A, aK, aL, aM, p int32
	var bk int64
	_, _ = aT, bj
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+102398, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn10991(m, aM+86396, 426, aM+2375)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 86504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+102398, b+32)
	a = m.M
	goto e
y:
	o = j + 2
	goto b
z:
	o = j + 3
	goto b
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[235])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[236])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
l:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[237])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto B
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	i = a8
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = m.Env.PyObject_IsInstance(m, aa, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah == -1 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ah == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
G:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d != 0 {
		goto H
	}
	aC = 428
I:
	aD = m.G1
	Fn10991(m, aD+86396, aC, aD+2375)
	a = m.M
	N = 0
	if c == N {
		h = N
		goto c
	}
	f = c
	g = N
a:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		h = g
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = h
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 72 + l2<<2
	V = U
K:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if aW == 0 {
		o = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto K
	}
	J = W
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = J
	k = b + 72 + J<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		o = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto b
v:
	G = 0
	aU = m.G1
	aV = Fn11118(m, l3, P, b+56, G, b+72, l2, q, aU+86504, G)
	a = m.M
	if aV < G {
		goto e
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aP = m.G1
	aQ = Fn11118(m, l3, P, b+56, D, b+72, l2, q, aP+86504, D)
	a = m.M
	if aQ < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a0 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto L
	}
	goto h
q:
	aC = 427
	goto I
A:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto R
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ad = Fn10994(m, K)
	a = m.M
	if ad == 0 {
		goto q
	}
	e = ad
	goto l
B:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	i = a9
	goto C
r:
	if 1073741823 < L {
		f = c
		g = w
		goto a
	}
	aB = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		f = c
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = w
	goto a
S:
	aA = m.G1
	Fn10991(m, aA+86396, 429, aA+2375)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bg
	w = 0
	goto r
d:
	ay = m.G1
	Fn10991(m, ay+86396, 427, ay+2375)
	a = m.M
	az = 0
	if l != 0 {
		f = l
		g = az
		goto a
	}
	h = az
	goto c
s:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bf
	goto d
E:
	if 1073741823 < t {
		l = c
		goto d
	}
	aw = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		l = c
		goto d
	}
	ax = i
	goto s
D:
	if 1073741823 < s {
		l = c
		goto d
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ax = e
		goto s
	}
	l = c
	goto d
F:
	be = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[239])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
T:
	if c != 0 {
		f = c
		g = v
		goto a
	}
	h = v
	goto c
H:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(as <= 1073741823) {
		f = c
		g = d
		goto a
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = at
	w = d
	goto r
}
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, d, f, a8, a9, R, ba, bb, bc, bd, E, be, l, bf, bg, bh int32
	var bi, S, T, U, bj, F, bk, q, V, W, bl, bm, bn, X, Y, Z int32
	var aa, h, bo, ab, bp, ac, bq, br, i, ad, ae, bs, bt, G, H, af int32
	var ag, ah, ai, r, n, aj, ak, bu, b, al, am, an, ao, x, ap, bv int32
	var bw, aq, ar, y, as, bx, at, I, au, av, s, by, bz, bA, bB, aw int32
	var ax, bC, bD, bE, z, ay, J, az, aA, aB, K, t, u, aC, aD, e int32
	var aE, aF, bF, L, g, k, bG, bH, aG, aH, aI, aJ, aK, v, w, A int32
	var aL, aM, N, aN, aO, O, aP, bI, aQ, B, aR, aS, aT, aU, o, p int32
	var aV, aW, aX, aY, aZ, bJ, a0, a1, bK, bL, bM, j, C, a2, a3, a4 int32
	var a5, c, P, bN, a6, D, Q int32
	_, _, _ = bB, bE, bM
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		Q = 0
	}
j:
	m.G0 = d + 48
	return Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11281(m, l0)
	a = m.M
	Q = D
	goto j
a:
	P = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bN == P {
		D = P
		goto b
	}
	a6 = m.G1
	Fn11419(m)
	a = m.M
	Fn11252(m, a6+8879, c, a6+2891)
	a = m.M
	D = P
	goto b
k:
	bf = m.G23
	if l == bf {
		goto l
	}
	bg = m.G24
	if l == bg {
		goto l
	}
	bh = m.G5
	if l != bh {
		goto B
	}
l:
	bi = m.G23
	T = base.B2i32(l == bi)
C:
	if T == 0 {
		goto D
	}
	U = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[252])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[253])))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, F, bk)
	a = m.M
	if q == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		h = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	h = q
m:
	bo = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[254])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ac == 0 {
		goto F
	}
	bq = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, ab)
	a = m.M
	i = bq
G:
	if i != 0 {
		goto H
	}
	o = 0
	p = h
f:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		j = o
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		j = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = o
c:
	C = 222
	if j == 0 {
		c = C
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		c = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = C
	goto a
A:
	if l2 != 0 {
		goto I
	}
	c = 223
	goto a
z:
	a9 = m.G5
	if l2 == a9 {
		goto J
	}
	R = 217
	if l2 == 0 {
		c = R
		goto a
	}
	ba = m.G1
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+26685)
	a = m.M
	c = R
	goto a
J:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = m.Env.PyMemoryView_FromObject(m, bd)
	a = m.M
	if E == 0 {
		c = 220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	l = E
	goto k
I:
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = be
	goto k
B:
	S = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= S {
		T = S
		goto C
	}
	c = 221
	goto a
D:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		D = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	D = aa
	goto b
E:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto n
	}
	bl = m.G17
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, W, bm)
	a = m.M
	if bn != 0 {
		goto K
	}
	c = 222
	goto a
n:
	X = Fn11271(m, F)
	a = m.M
	if X != 0 {
		h = X
		goto m
	}
	c = 222
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	br = m.Env.PyObject_GetAttr(m, h, ab)
	a = m.M
	i = br
	goto G
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		c = x
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = x
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bJ = Fn11413(m)
	a = m.M
	if bJ != 0 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	a0 = m.G1
	if g != 0 {
		goto L
	}
	a1 = 21592
M:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a0 + a1
	bK = m.G35
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, a0+44210, d+32)
	a = m.M
	j = g
	goto c
H:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = m.G28
	if bs == bt {
		goto N
	}
	r = i
	n = 0
	aj = -2147483647
	ak = d + 44
O:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bu
	b = Fn11261(m, r, ak, aj)
	a = m.M
	if n == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	x = 222
	if b == 0 {
		c = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G29
	if ap == bv {
		goto P
	}
	bw = m.G12
	if ap != bw {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 2 {
		s = aq
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		at = ar
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = bx
R:
	I = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if au <= 1073741823 {
		aA = y
		aB = au
		K = I
		goto t
	}
	t = y
	u = I
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		v = t
		w = u
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD == 0 {
		aI = t
		aJ = u
		aK = b
		goto v
	}
	v = t
	w = u
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	if A == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		aQ = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = bI
S:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = aQ
	goto j
N:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	r = G
	n = H
	aj = 2
	ak = d + 40
	goto O
V:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		o = g
		p = e
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		o = g
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = g
	p = e
	goto f
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	v = aI
	w = aJ
	goto e
Q:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g != 0 {
		goto W
	}
	aX = 0
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	t = aA
	u = K
	goto u
X:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
Y:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= az {
		t = z
		u = J
		goto u
	}
	aA = z
	aB = az
	K = J
	goto t
s:
	if s < 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	by = m.G1
	bz = m.G35
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, by+102482, d)
	a = m.M
	goto d
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 2 {
		goto X
	}
	s = av
	goto s
Z:
	if s < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	aw = m.G1
	if s == 1 {
		goto aa
	}
	ax = 21592
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw + ax
	bC = m.G35
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aw+44210, d+16)
	a = m.M
	goto d
aa:
	ax = 102944
	goto ab
W:
	k = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		aX = 1
		goto o
	}
	bG = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bH = Fn11412(m, bG, 2)
	a = m.M
	if bH < 0 {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		v = g
		w = k
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		v = g
		w = k
		goto e
	}
	aI = g
	aJ = k
	aK = e
	goto v
L:
	a1 = 102944
	goto M
}
