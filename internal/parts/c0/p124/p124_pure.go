//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p123"
	"unsafe"
)

func Fn229(m *base.Module) int32 {
	a := m.M
	var S, b, g, T, u, U, V, v, l, w, x, W, y, h, z, X int32
	var Y, Z, A, n, B, aa, C, o, r, ab, ac, D, p, ad, s, ae int32
	var E, c, af, ag, ah, ai, aj, F, i, ak, al, G, am, H, j, I int32
	var an, ao, ap, J, d, aq, ar, as, at, au, K, q, av, t, aw, L int32
	var e, ax, ay, az, aA, aB, N, k, aC, aD, O, aE, P, f, aF, aG int32
	var aH, aI, aJ, Q, R int32
	var aK int64
	S = m.G0
	b = S - 32
	m.G0 = b
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	v = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	y = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	A = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	C = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	D = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	s = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	E = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	F = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = J
	if J == 0 {
		goto a
	}
	d = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	K = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = K
	if K == 0 {
		goto a
	}
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	t = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	N = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	P = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = P
	if P == 0 {
		goto a
	}
	f = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 32
	return R
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, af, b, ag, q, r, F, ah, ai, f, i, aj, ak, al, j, G int32
	var c, am, H, an, I, ao, k, ap, aq, ar, J, K, as, l, s, L int32
	var N, at, O, au, P, av, aw, g, Q, ax, R, ay, S, az, aA, n int32
	var d, t, u, v, e, w, T, U, aB, aC, x, aD, aE, aF, y, V int32
	var W, X, Y, Z, z, A, B, C, D, aa, ab, o, p, ac, ad, ae int32
	var h int32
	var aG int64
	_, _ = al, ar
	E = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ag = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == E {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124823, b)
	a = m.M
a:
	ae = m.G1
	Fn238(m, ae+107899, 103, ae+3037)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	s = 104
	L = 0
	if l != 0 {
		goto m
	}
	N = 0
	V = N
	W = N
n:
	X = 0
	z = X
	A = V
	B = X
	C = W
	D = s
g:
	Fn226(m, B)
	a = m.M
	Fn226(m, C)
	a = m.M
	Fn226(m, A)
	a = m.M
	Fn226(m, z)
	a = m.M
	aa = m.G1
	Fn238(m, aa+107899, D, aa+3037)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		h = L
		goto b
	}
	o = ab
	p = L
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		h = p
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto b
p:
	as = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	l = as
	goto f
q:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if I == 0 {
		goto p
	}
	ao = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	l = ao
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto c
e:
	ah = m.G1
	ai = Fn278(m, l3, l1+l2<<2, b+64, b+76, l2, q, ah+108023)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto q
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, i+124823, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto e
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	o = c
	p = y
	goto o
m:
	at = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if P == 0 {
		goto u
	}
	av = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	g = av
v:
	if g != 0 {
		goto w
	}
	Q = 0
	t = Q
	u = Q
	v = 105
i:
	z = 0
	A = t
	B = l
	C = u
	D = v
	goto g
u:
	aw = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	g = aw
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	e = m.Env.PyObject_Repr(m, d)
	a = m.M
	if e != 0 {
		goto y
	}
	w = 0
	z = d
	A = w
	B = w
	C = w
	D = s
	goto g
w:
	ax = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[28])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if S == 0 {
		goto z
	}
	az = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	n = az
A:
	if n != 0 {
		goto B
	}
	t = 0
	u = g
	v = 106
	goto i
z:
	aA = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	n = aA
	goto A
B:
	d = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if d != 0 {
		goto x
	}
	t = n
	u = g
	v = s
	goto i
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aB = m.G5
	aC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29])))
	if e == aB {
		goto C
	}
	aD = m.G5
	if x != aD {
		goto D
	}
C:
	aE = m.Env.PyNumber_Add(m, x, e)
	a = m.M
	y = aE
E:
	if y != 0 {
		goto t
	}
	V = e
	W = 0
	goto n
D:
	aF = m.Env.PyUnicode_Concat(m, x, e)
	a = m.M
	y = aF
	goto E
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, w, ad, n, o, x, p, y, q, ae, af, z, ag, A, ah int32
	var B, r, ai, g, aj, ak, al, h, C, D, i, E, s, t, F, am int32
	var G, an, H, d, c, u, I, v, ao, ap, e, J, aq, ar, K, L int32
	var N, O, P, f, as, Q, R, S, at, au, av, j, T, U, V, W int32
	var X, k, Y, Z, aa, ab, l int32
	var aw int64
	_, _, _ = al, as, av
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	aw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 63790
	as = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	Q = f + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto s
	}
	R = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto u
	}
	S = f + 30796
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, f+124823, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	V = m.G1
	Fn389(m, V+63771, 1128, V+2451)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		l = k
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		l = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = k
	goto f
b:
	X = m.G1
	Fn389(m, X+63771, 1135, X+2451)
	a = m.M
	k = 0
	goto j
w:
	if 1073741823 < v {
		goto b
	}
	W = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto x
	}
	I = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	v = I
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	if e == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
y:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	K = m.Env.PyObject_VectorcallMethod(m, ar, b+64, int32(-2147483647), e)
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
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if K == 0 {
		goto b
	}
	k = K
	goto j
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto n
	case 1:
		goto z
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	q = 0
	ae = m.G1
	af = Fn526(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ae+63790, q)
	a = m.M
	if af < q {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z != 0 {
		r = z
		goto A
	}
	ag = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < A {
		goto B
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = A + 1
B:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	r = B
A:
	if l2 != 0 {
		d = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai != 0 {
		d = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 63790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, g+124823, b+32)
	a = m.M
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto h
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto i
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if s != 0 {
		d = s
		goto c
	}
	am = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < G {
		goto F
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = G + 1
F:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	d = H
	goto c
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	s = i
	goto n
q:
	Q = f + 7330
	goto r
s:
	R = 1
	goto t
u:
	S = f + 125401
	goto v
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 115295
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30796
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn389(m, ac+115276, 1202, ac+2451)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 115295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn640(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn526(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+115295, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 7330
	goto r
s:
	O = 2
	goto t
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30796
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn389(m, ac+42397, 1550, ac+2451)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn659(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn526(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+42416, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 7330
	goto r
s:
	O = 2
	goto t
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aa, b, ab, p, q, A, r, ac, ad, d, k, ae, af, ag, l int32
	var B, c, C, ah, s, ai, h, D, aj, n, ak, al, am, E, F, G int32
	var H, an, ao, ap, t, aq, i, u, I, J, K, L, v, w, N, x int32
	var ar, as, O, f, at, au, P, Q, R, S, T, y, U, V, g, W int32
	var e, o, X, Y, Z, j int32
	var av int64
	_, _ = ag, am
	z = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == z {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+124823, b)
	a = m.M
a:
	Z = m.G1
	Fn389(m, Z+94967, 3813, Z+2451)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = e
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		j = e
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = e
	goto c
b:
	W = m.G1
	Fn389(m, W+94967, g, W+2451)
	a = m.M
	e = 0
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto r
	}
	N = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	x = N
r:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	as = m.G17
	if ar != as {
		goto s
	}
	if 1073741823 < x {
		f = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	f = c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if P != 0 {
		e = P
		goto d
	}
	g = 3816
	goto b
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto t
	}
	e = c
	goto d
m:
	I = c + 4
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1073741823 < u {
		goto n
	}
	K = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if J == i {
		goto f
	}
	v = I
	goto e
u:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto o
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, H, ao)
	a = m.M
	if ap != 0 {
		goto v
	}
	g = 3814
	goto b
w:
	G = D + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	i = h
	u = G
	goto m
x:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	C = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D < 1073741824 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj == h {
		goto f
	}
	v = c + 4
	goto e
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto g
i:
	r = 0
	ac = m.G1
	ad = Fn526(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, ac+94986, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < r {
		goto x
	}
	if l2 != 0 {
		c = d
		goto g
	}
	if d != 0 {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
o:
	t = Fn411(m, s)
	a = m.M
	if t != 0 {
		goto A
	}
	g = 3814
	goto b
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
A:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	i = t
	u = aq
	goto m
n:
	if J != i {
		v = I
		goto e
	}
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	e = c
	goto d
B:
	y = 3816
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		g = y
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	goto b
s:
	O = m.Env.PyObject_Str(m, c)
	a = m.M
	if O == 0 {
		goto B
	}
	f = O
	goto j
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ay, k, b, az, aA, P, aB, aC, aD, l, Q, aE, aF, aG, R int32
	var S, w, x, n, T, U, y, aH, z, A, B, c, C, D, E, g int32
	var o, d, e, F, G, aI, H, V, p, W, X, Y, j, q, aJ, aK int32
	var Z, r, aL, aa, aM, I, ab, J, ac, ad, K, L, aN, ae, af, ag int32
	var aO, aP, aQ, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, ar, as int32
	var N, at, aR, au, t, av, aw, h, i, u, aS, ax, v, O int32
	_ = aG
	f = 0
	ay = m.G0
	k = ay - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto p
	case 1:
		goto q
	default:
		O = f
	}
i:
	m.G0 = k + 16
	return O
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn949(m, l0)
	a = m.M
	O = v
	goto i
a:
	Fn914(m, i)
	a = m.M
	Fn914(m, h)
	a = m.M
	u = 0
	Fn914(m, u)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aS == u {
		v = u
		goto b
	}
	ax = m.G1
	Fn1081(m)
	a = m.M
	Fn938(m, ax+33882, 138, ax+789)
	a = m.M
	v = u
	goto b
c:
	g = z
	o = A
	d = B
	e = C
	F = D
	G = E
d:
	switch o {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	af = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if af != 0 {
		ao = e
		ap = F
		aq = af
		goto j
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto e
	}
	aO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn960(m, ag, aP)
	a = m.M
	if aQ == 0 {
		h = d
		i = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	o = 0
	goto d
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if l2 == x {
		h = n
		i = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = T
	A = 1
	B = n
	c = w
	C = U
	D = y
	E = aH
	goto c
p:
	aA = m.G5
	if l2 == aA {
		goto u
	}
	P = 0
	if l2 == P {
		goto v
	}
	aB = m.G1
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+34698)
	a = m.M
v:
	h = P
	i = 0
	goto a
u:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = Q + 117654
		aE = m.G27
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, Q+11197, k)
		a = m.M
		R = 0
		h = R
		i = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
w:
	z = 0
	A = 0
	B = f
	c = l
	C = f
	D = f
	E = f
	goto c
t:
	z = T
	A = 2
	B = n
	c = w
	C = U
	D = y
	E = f
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	if s == 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		au = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = aR
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = au
	goto i
l:
	g = W
	o = 1
	d = j
	e = 0
	G = q
	goto d
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		v = al
		goto b
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	v = an
	goto b
z:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if ae == 0 {
		h = r
		i = c
		goto a
	}
	g = W
	o = 2
	d = r
	e = -1
	F = ae
	G = q
	goto d
s:
	aL = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != aL {
		goto A
	}
	if aa <= e {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aM+e<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab < 1073741824 {
		ad = ab
		K = I
		goto n
	}
	L = I
o:
	ao = e + 1
	ap = 0
	aq = L
	goto j
r:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI <= g {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+g<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	W = g + 1
	if p == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = m.G20
	if q == aJ {
		goto C
	}
	aK = m.G21
	if q != aK {
		goto D
	}
C:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	goto l
D:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto z
	}
	h = 0
	i = c
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	L = K
	goto o
A:
	if aa <= e {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e<<2+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		L = J
		goto o
	}
	ad = ac
	K = J
	goto n
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	Fn1374(m, Z+101369, 1214, Z+2848)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn1374(m, N+101369, 1215, N+2848)
	a = m.M
	g = 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn1500(m, l3, z, b+56, u, b+72, l2, j, ah+104311, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn1500(m, l3, z, b+56, r, b+72, l2, j, ac+104311, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+3668)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn1719(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn1654(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn1840(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn1671(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[43])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+3668)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G64
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+51505, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+125133, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G65
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[43])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+79260)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn1654(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn1671(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, c, b, au, av, aw, ax, ay, f, E, az, aA, aB, n, aC, aD int32
	var F, G, o, aE, H, p, w, I, J, aF, g, x, d, aG, K, aH int32
	var y, L, z, N, O, A, B, P, i, C, Q, R, aI, aJ, aK, j int32
	var S, T, U, V, W, X, q, Y, Z, r, aa, ab, aL, ac, e, ad int32
	var aM, ae, aN, af, aO, aP, aQ, ag, ah, ai, s, aj, ak, al, am, aR int32
	var aS, aT, aU, k, l, t, u, an, ao, h, ap, aq, aV, ar, as, v int32
	var D int32
	_, _ = aB, aU
	at = m.G0
	c = at - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch au {
	case 0:
		goto q
	case 1:
		goto r
	default:
		D = 0
	}
i:
	m.G0 = c + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1649(m, l0)
	a = m.M
	D = v
	goto i
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aV != 0 {
		goto s
	}
	v = 0
	goto b
c:
	if h == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		h = u
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
d:
	if k == 0 {
		h = l
		goto c
	}
	t = k
	u = l
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if r == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aL = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if e != 0 {
		goto t
	}
	al = aL + 62040
	am = 0
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	aR = m.G1
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, aR+77819, c+16)
	a = m.M
	k = q
	l = am
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		v = U
		goto b
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	v = W
	goto b
m:
	Q = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Q != 0 {
		X = P
		q = i
		Y = Q
		Z = C
		goto k
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		j = i
		goto e
	}
	aI = m.G22
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = Fn1673(m, R, aJ)
	a = m.M
	if aK != 0 {
		goto v
	}
	k = i
	l = 0
	goto d
g:
	aG = m.G20
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != aG {
		goto w
	}
	if K <= g {
		j = d
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aH+g<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		O = L
		A = y
		goto n
	}
	B = y
o:
	X = g + 1
	q = d
	Y = B
	Z = 0
	goto k
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if l2 == w {
		k = p
		l = w
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		P = I
		i = p
		C = J
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = I
	x = aF
	d = p
	goto g
q:
	av = m.G5
	if l2 == av {
		goto x
	}
	if l2 == 0 {
		goto a
	}
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+34698)
	a = m.M
	goto a
x:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = E + 117654
		az = m.G27
		aA = *(*int32)(unsafe.Add(a, uint32(az)))
		aB = m.Env.PyErr_Format(m, aA, E+11197, c)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = m.G20
	if n == aC {
		goto y
	}
	aD = m.G21
	if n != aD {
		goto z
	}
y:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		g = F
		x = n
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	g = F
	x = n
	d = f
	goto g
z:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if H != 0 {
		P = -1
		i = o
		C = H
		goto m
	}
	t = o
	u = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	B = A
	goto o
w:
	if K <= g {
		j = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		B = z
		goto o
	}
	O = N
	A = z
	goto n
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
t:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		ae = ac
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = aM
A:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af == 0 {
		al = aN + 93366
		am = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aO
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ag = m.Env.PyObject_VectorcallMethod(m, aQ, c+20, int32(-2147483645), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ag == 0 {
		k = q
		l = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = ag
	goto i
s:
	ar = 0
	Fn1822(m, ar)
	a = m.M
	as = m.G1
	Fn1638(m, as+33882, 154, as+1586)
	a = m.M
	v = ar
	goto b
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+3668)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[48])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn2463(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn2400(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn2891(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn2416(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+3668)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G64
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+51505, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+125133, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G65
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[47])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+79260)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn2400(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn2416(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, p, q, x, ad, ae, e, k, af, ag, ah, l, y int32
	var r, z, ai, s, aj, g, A, n, ak, al, am, B, C, D, an, ao int32
	var ap, E, d, aq, ar, t, u, F, G, H, I, f, J, h, K, L int32
	var c, N, O, P, Q, R, as, at, S, T, v, U, V, W, X, i int32
	var o, Y, Z, aa, j int32
	var au int64
	_, _ = ah, am
	w = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == w {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+124823, b)
	a = m.M
a:
	aa = m.G1
	Fn3449(m, aa+82764, 754, aa+1025)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		j = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
c:
	X = m.G1
	Fn3449(m, X+82764, 784, X+1025)
	a = m.M
	i = 0
	goto j
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = m.G43
	if aq == ar {
		goto o
	}
	f = 0
	J = b + 60
	h = d
	K = -2147483648
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn3439(m, h, J, K)
	a = m.M
	if f == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	S = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if S != 0 {
		i = S
		goto j
	}
	goto c
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn3452(m, s)
	a = m.M
	if E == 0 {
		goto c
	}
	d = E
	goto d
u:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, s, aj)
	a = m.M
	if g == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	d = g
	goto d
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	r = l
	goto g
i:
	ad = m.G1
	ae = Fn3645(m, l3, l1+l2<<2, b+56, b+52, l2, p, ad+82833)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto u
	}
	if l2 != 0 {
		r = e
		goto g
	}
	if e != 0 {
		r = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	f = u
	J = b + 56
	h = t
	K = 1
	goto p
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, p, q, x, ad, ae, e, k, af, ag, ah, l, y int32
	var r, z, ai, s, aj, g, A, n, ak, al, am, B, C, D, an, ao int32
	var ap, E, d, aq, ar, t, u, F, G, H, I, f, J, h, K, L int32
	var c, N, O, P, Q, R, as, at, S, T, v, U, V, W, X, i int32
	var o, Y, Z, aa, j int32
	var au int64
	_, _ = ah, am
	w = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == w {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+124823, b)
	a = m.M
a:
	aa = m.G1
	Fn3449(m, aa+82102, 787, aa+1025)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		j = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
c:
	X = m.G1
	Fn3449(m, X+82102, 806, X+1025)
	a = m.M
	i = 0
	goto j
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = m.G43
	if aq == ar {
		goto o
	}
	f = 0
	J = b + 60
	h = d
	K = -2147483648
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn3439(m, h, J, K)
	a = m.M
	if f == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	S = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if S != 0 {
		i = S
		goto j
	}
	goto c
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn3452(m, s)
	a = m.M
	if E == 0 {
		goto c
	}
	d = E
	goto d
u:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, s, aj)
	a = m.M
	if g == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	d = g
	goto d
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	r = l
	goto g
i:
	ad = m.G1
	ae = Fn3645(m, l3, l1+l2<<2, b+56, b+52, l2, p, ad+82171)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto u
	}
	if l2 != 0 {
		r = e
		goto g
	}
	if e != 0 {
		r = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	f = u
	J = b + 56
	h = t
	K = 1
	goto p
}
func Fn3969(m *base.Module) int32 {
	a := m.M
	var U, b, n, V, o, p, W, q, X, Y, r, Z, s, t, aa, u int32
	var g, ab, v, h, ac, ad, w, x, ae, y, c, af, ag, ah, ai, z int32
	var A, B, C, aj, D, E, ak, F, i, al, am, G, j, an, ao, H int32
	var d, ap, aq, ar, I, as, at, J, K, au, L, k, av, aw, N, e int32
	var ax, ay, az, O, l, aA, aB, P, f, aC, aD, aE, Q, R, aF, S int32
	var T int32
	var aG, aH int64
	U = m.G0
	b = U - 16
	m.G0 = b
	n = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = q
	if q == 0 {
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aG = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	v = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	z = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = I
	if I == 0 {
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = m.G1
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[88]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[90]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = O
	if O == 0 {
		goto a
	}
	l = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = P
	if P == 0 {
		goto a
	}
	f = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103]))) = S
	if S != 0 {
		T = 0
		goto b
	}
a:
	T = -1
b:
	m.G0 = b + 16
	return T
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, am, b, g, an, ao, z, ap, aq, ar, t, A, as, e, at, au int32
	var j, k, B, C, u, v, D, E, f, h, n, o, F, c, G, H int32
	var I, J, p, K, q, L, N, av, aw, ax, ay, O, P, Q, R, i int32
	var S, T, az, aA, l, U, V, W, X, Y, Z, w, aa, ab, r, ac int32
	var ad, s, x, ae, aB, af, ag, ah, ai, aj, d, aC, ak, aD, al int32
	y = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto p
	case 1:
		goto q
	default:
		al = y
	}
r:
	m.G0 = b + 16
	return al
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = aD
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4020(m, l0)
	a = m.M
	goto h
a:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aC == 0 {
		goto b
	}
	ak = m.G1
	Fn4235(m)
	a = m.M
	Fn4009(m, ak+35646, d, ak+2358)
	a = m.M
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		e = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = as
s:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = m.G43
	if at == au {
		goto t
	}
	f = 0
	h = e
	n = -2147483648
	o = b + 8
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn4001(m, h, o, n)
	a = m.M
	if f == F {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	p = 374
	if c == 0 {
		d = p
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	if q == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	av = m.G31
	if c == av {
		goto j
	}
	aw = m.G30
	if c == aw {
		goto j
	}
	ax = m.G5
	if c != ax {
		goto v
	}
j:
	ay = m.G31
	P = base.B2i32(c == ay)
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if P != 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
y:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+4, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	W = 375
	if l == 0 {
		d = W
		goto a
	}
	X = Fn4244(m, l0, l, b+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if X == 1 {
		goto n
	}
	if X != 0 {
		d = W
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
q:
	if l2 != 0 {
		goto c
	}
	d = 375
	goto a
p:
	ao = m.G5
	if l2 == ao {
		goto c
	}
	z = 363
	if l2 == 0 {
		d = z
		goto a
	}
	ap = m.G1
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+79133)
	a = m.M
	d = z
	goto a
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		af = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae + 1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = aB
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	if s == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
t:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
B:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
C:
	u = 1
	v = b + 4
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = k
		h = j
		n = u
		o = v
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		f = k
		h = j
		n = u
		o = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = k
	h = j
	n = u
	o = v
	goto d
v:
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < 0 {
		goto z
	}
	P = O
	goto w
	goto n
}
func Fn5108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, u, am, n, an, h, v, w, ao, ap, aq, x, c, y, ar int32
	var o, as, i, z, A, at, au, av, B, e, aw, ax, p, q, C, D int32
	var E, F, j, G, H, f, I, d, J, K, L, N, O, P, ay, az int32
	var k, Q, r, R, S, T, aA, aB, s, t, U, V, W, X, Y, l int32
	var g, Z, aC, aD, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	al = m.G0
	b = al - 16
	m.G0 = b
	u = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, am, n, an)
	a = m.M
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	c = h
f:
	y = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, o, as)
	a = m.M
	if i == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	e = i
g:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = m.G43
	if aw == ax {
		goto o
	}
	j = e
	G = b + 8
	H = -2147483648
	f = 0
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	d = Fn5030(m, j, G, H)
	a = m.M
	if f == I {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
q:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	k = m.Env.PyObject_VectorcallMethod(m, az, b+4, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto d
	}
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		S = r
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R
r:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if k == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G43
	if aA == aB {
		goto s
	}
	Y = b + 8
	l = c
	g = 0
	Z = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aa = Fn5030(m, l, Y, Z)
	a = m.M
	if g == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if aa == 0 {
		goto a
	}
	ak = aa
u:
	m.G0 = b + 16
	return ak
a:
	aj = m.G1
	Fn5005(m, aj+26413, 77, aj+2519)
	a = m.M
	ak = 0
	goto u
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto v
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, w, ap)
	a = m.M
	if aq == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	x = Fn5046(m, n)
	a = m.M
	if x == 0 {
		goto a
	}
	c = x
	goto f
b:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto w
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, A, au)
	a = m.M
	if av == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	B = Fn5046(m, o)
	a = m.M
	if B == 0 {
		goto b
	}
	e = B
	goto g
o:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
x:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
y:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = p
	G = b + 4
	H = 1
	f = q
	goto p
s:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
z:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
A:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Y = b + 4
	l = s
	g = t
	Z = 3
	goto t
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, p, W, q, g, X, Y, d, Z, s, aa, t, r, ab, ac int32
	var u, ad, ae, af, ag, v, ah, ai, aj, ak, w, al, am, an, c, ao int32
	var x, ap, y, aq, z, ar, A, h, as, at, au, B, C, i, D, E int32
	var j, F, G, k, H, I, J, e, av, K, aw, L, N, l, O, P int32
	var n, Q, R, ax, o, S, ay, T, az, aA, f int32
	var U, aB, aC int64
	_ = au
	V = m.G0
	b = V - 80
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	p = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	aB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q <= -1 {
		goto a
	}
	if q == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	g = 0
	X = m.G1
	Y = Fn6957(m, l3, l1+l2<<2, b+32, g, b+64, g, q, X+83077, g)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y < g {
		goto n
	}
	if d != 0 {
		r = d
		goto o
	}
	Z = m.G61
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto p
	}
	aa = m.G61
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
p:
	t = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	r = t
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab != 0 {
		goto q
	}
	ac = m.G61
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < u {
		goto r
	}
	ad = m.G61
	*(*int32)(unsafe.Add(a, uint32(ad))) = u + 1
r:
	ae = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		goto s
	}
	ag = m.G61
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < v {
		goto t
	}
	ah = m.G61
	*(*int32)(unsafe.Add(a, uint32(ah))) = v + 1
t:
	ai = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		e = r
		goto j
	}
	ak = m.G61
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < w {
		goto u
	}
	al = m.G61
	*(*int32)(unsafe.Add(a, uint32(al))) = w + 1
u:
	am = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	e = r
j:
	av = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < K {
		goto v
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = K + 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	ax = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		f = ax
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = m.G5
	if 1073741823 < S {
		f = ay
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	az = m.G5
	if T != 0 {
		f = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aA = m.G5
	f = aA
b:
	m.G0 = b + 80
	return f
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	J = m.G1
	Fn6820(m, J+83061, 276, J+1532)
	a = m.M
	f = 0
	goto b
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83077
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+124823, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	an = m.G61
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	if c < 1073741824 {
		goto w
	}
	ao = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
l:
	ap = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
x:
	aq = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
m:
	A = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	e = A
	goto j
y:
	z = m.G61
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if c == 1073741821 {
		goto m
	}
	ar = m.G61
	*(*int32)(unsafe.Add(a, uint32(ar))) = c + 4
	goto m
z:
	y = m.G61
	*(*int32)(unsafe.Add(a, uint32(y))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	if c < 1073741822 {
		goto y
	}
	goto x
w:
	x = m.G61
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if c != 1073741823 {
		goto z
	}
	goto l
	goto l
}
func Fn7282(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+4471 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[113])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 88 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[113]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+966500+u<<2+2424))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+3668)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn7151(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn7086(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn7333(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn7103(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+3668)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G64
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[116])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+51505, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+125133, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G65
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[114])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+79260)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn7086(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn7103(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, P, Q, p, R, S, T, q, U, j, V, g, r, s int32
	var W, X, Y, t, b, Z, u, aa, v, ab, ac, c, i, w, ad, ae int32
	var k, l, x, y, z, A, h, B, f, C, D, E, F, G, H, n int32
	var I, d, af, J, K, o, L int32
	var ag int64
	N = m.G0
	e = N - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if O != 0 {
		L = 0
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = m.G5
	if l2 == Q {
		goto j
	}
	p = 146
	if l2 == 0 {
		d = p
		goto a
	}
	R = m.G1
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+79133)
	a = m.M
	d = p
a:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if af != 0 {
		goto k
	}
	o = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	L = o
i:
	m.G0 = e + 16
	return L
j:
	q = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, U, j, V)
	a = m.M
	if g == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	b = g
d:
	Z = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if v == 0 {
		goto m
	}
	ab = m.T0[v].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	c = ab
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto o
	}
	if 1073741823 < i {
		goto e
	}
	w = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = m.G43
	if ad == ae {
		goto p
	}
	h = c
	B = e + 8
	f = 0
	C = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	D = Fn7060(m, h, B, C)
	a = m.M
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if D != 0 {
		o = D
		goto c
	}
	d = 147
	goto a
l:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto g
	}
	W = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_GivenExceptionMatches(m, s, X)
	a = m.M
	if Y != 0 {
		goto r
	}
	d = 147
	goto a
g:
	t = Fn7071(m, j)
	a = m.M
	if t != 0 {
		b = t
		goto d
	}
	d = 147
	goto a
r:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
m:
	ac = m.Env.PyObject_GetAttr(m, b, u)
	a = m.M
	c = ac
	goto n
o:
	n = 147
	if 1073741823 < i {
		d = n
		goto a
	}
	I = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
s:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	h = k
	B = e + 4
	f = l
	C = 3
	goto q
k:
	J = 0
	Fn7332(m, J)
	a = m.M
	K = m.G1
	Fn7068(m, K+91602, d, K+1506)
	a = m.M
	o = J
	goto c
}
func Fn7387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, am, b, v, w, c, an, s, t, x, y, z, ao, ap, d, A int32
	var B, C, D, E, F, G, H, j, I, g, J, k, K, aq, L, N int32
	var l, ar, n, as, at, au, O, P, av, Q, R, S, T, e, U, V int32
	var aw, u, ax, W, ay, o, X, Y, h, Z, aa, ab, ac, ad, ae, f int32
	var p, af, ag, ah, ai, q, az, aA, aB, aj, ak, al, i int32
	var aC int64
	_, _, _ = ar, au, aB
	r = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		i = r
		goto b
	}
	an = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ao = m.G1
	ap = Fn7321(m, l3, l1+l2<<2, b+64, b+76, z, s, ao+85085)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap < 0 {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	A = (1 - l2) & 7
	if A == 0 {
		F = l2
		goto s
	}
	B = l2
	C = A
t:
	if d == 0 {
		goto h
	}
	D = B + 1
	E = C + -1
	if E != 0 {
		B = D
		C = E
		goto t
	}
	F = D
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	G = F + -1
u:
	if d == 0 {
		goto h
	}
	H = G + 8
	if H != 0 {
		G = H
		goto u
	}
	g = d
d:
	J = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
	if K < 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aq != 88 {
		goto i
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122]))) = N
	l = *(*int32)(unsafe.Add(a, uint32(L+966500+N<<2)+2100))
	base.MemoryFill(m, l, int32(0), int32(88))
	ar = m.Env.PyObject_Init(m, l, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
v:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
x:
	aw = m.G2
	u = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	W = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	o = Fn7348(m, aw+4489, ax, e, W, W, ay)
	a = m.M
	if o == 0 {
		h = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = o
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		ad = e
		ae = o
		goto j
	}
	f = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		i = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
b:
	m.G0 = b + 80
	return i
l:
	w = l2
	goto m
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = m.G1
	Fn7068(m, al+85069, 394, al+1506)
	a = m.M
	i = r
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 85085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+124823, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn7068(m, Z+85069, 394, Z+1506)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		f = 0
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto c
	}
	ad = h
	ae = ac
	goto j
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)+152))
	Q = m.T0[av].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if Q != 0 {
		e = Q
		goto v
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		h = R
		goto e
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	h = T
	goto e
r:
	if d == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 85085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+124823, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	g = j
	goto d
p:
	z = l2
	goto q
}
func Fn7561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, v, am, p, an, i, w, x, ao, ap, aq, y, d, ar, as int32
	var q, r, z, A, B, C, j, D, E, f, F, c, G, H, I, J int32
	var K, L, at, au, g, N, O, P, av, s, aw, k, Q, R, ax, ay int32
	var az, S, e, aA, aB, t, u, T, U, V, W, l, X, h, Y, Z int32
	var aa, ab, ac, ad, ae, af, n, ag, ah, ai, aj, ak, o int32
	al = m.G0
	b = al - 16
	m.G0 = b
	v = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, am, p, an)
	a = m.M
	if i == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G43
	if ar == as {
		goto o
	}
	j = d
	D = b + 8
	E = -2147483648
	f = 0
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn7436(m, j, D, E)
	a = m.M
	if f == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
q:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = m.Env.PyObject_VectorcallMethod(m, au, b+4, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if g != 0 {
		goto r
	}
	ae = 95
s:
	af = m.G1
	Fn7445(m, af+52521, ae, af+2426)
	a = m.M
	n = 0
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if g == 0 {
		o = n
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		o = n
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = n
a:
	m.G0 = b + 16
	return o
c:
	ak = m.G1
	Fn7445(m, ak+52521, 94, ak+2426)
	a = m.M
	o = 0
	goto a
n:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto u
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, x, ap)
	a = m.M
	if aq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	y = Fn7448(m, p)
	a = m.M
	if y == 0 {
		goto c
	}
	d = y
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = q
	D = b + 4
	E = 1
	f = r
	goto p
r:
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, av, s, aw)
	a = m.M
	if k == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		e = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	e = k
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G43
	if aA == aB {
		goto y
	}
	l = e
	X = b + 8
	h = 0
	Y = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	Z = Fn7436(m, l, X, Y)
	a = m.M
	if h == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if Z != 0 {
		n = Z
		goto t
	}
l:
	ae = 96
	goto s
x:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto A
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, R, ay)
	a = m.M
	if az == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	S = Fn7448(m, s)
	a = m.M
	if S == 0 {
		goto l
	}
	e = S
	goto j
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
C:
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
	l = t
	X = b + 4
	h = u
	Y = 3
	goto z
}
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, r, s, x, af, ag, e, l, ah, ai, aj, n, y int32
	var h, z, ak, t, al, i, A, o, am, an, ao, B, C, D, ap, aq int32
	var ar, E, c, as, at, u, v, F, G, H, I, f, j, J, K, L int32
	var d, N, O, P, Q, au, R, av, S, aw, ax, T, p, U, V, W int32
	var X, Y, Z, g, q, aa, ab, ac, k int32
	var ay int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == w {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+124823, b)
	a = m.M
a:
	ac = m.G1
	Fn8439(m, ac+102062, 41, ac+2142)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		k = g
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	Z = m.G1
	Fn8439(m, Z+102062, 42, Z+2142)
	a = m.M
	g = 0
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = m.G43
	if as == at {
		goto o
	}
	f = 0
	j = c
	J = b + 60
	K = -2147483648
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = Fn8437(m, j, J, K)
	a = m.M
	if f == L {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if d == 0 {
		goto b
	}
	au = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[133])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if S == 0 {
		goto q
	}
	aw = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, h, R, d)
	a = m.M
	T = aw
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if T < 0 {
		goto s
	}
	if 1073741823 < p {
		goto k
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto d
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto d
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ap = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn8441(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto e
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, t, al)
	a = m.M
	if i == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto g
i:
	af = m.G1
	ag = Fn8529(m, l3, l1+l2<<2, b+56, b+52, l2, r, af+104311)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto v
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124823, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = v
	j = u
	J = b + 56
	K = 1
	goto p
q:
	ax = m.Env.PyObject_SetAttr(m, h, R, d)
	a = m.M
	T = ax
	goto r
s:
	if 1073741823 < p {
		goto b
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G36
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G36
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+125184, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G41
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+125184, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G35
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn9406(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+5741 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+981428+u<<2)+uint32(_consts[135]))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, b int32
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if au == 0 {
		goto J
	}
	av = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, au, l2)
	a = m.M
	if av != 0 {
		b = av
		goto a
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aw == 0 {
		goto K
	}
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aw, l2)
	a = m.M
	if ax != 0 {
		b = ax
		goto a
	}
K:
	b = 0
a:
	return b
}
func Fn9456(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+5761 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+981428+u<<2)+uint32(_consts[137]))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Z, b, aa, o, p, t, q, ab, ac, e, h, ad, ae, af, i int32
	var u, c, ag, v, ah, w, ai, j, aj, ak, al, x, y, am, g, z int32
	var A, an, B, C, D, ao, E, ap, F, aq, ar, d, G, H, as, at int32
	var au, k, I, r, J, K, L, N, O, av, P, aw, Q, ax, ay, az int32
	var aA, R, S, T, U, l, V, f, W, X, Y, n int32
	var aB int64
	_, _ = af, al
	s = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	aa = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == s {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+124823, b)
	a = m.M
a:
	Y = m.G1
	Fn9193(m, Y+63016, 252, Y+967)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if g != 0 {
		goto n
	}
	l = 253
e:
	V = m.G1
	Fn9193(m, V+63016, l, V+967)
	a = m.M
	f = 0
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		n = f
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = f
	goto d
o:
	am = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	g = am
	goto i
p:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	ag = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if w == 0 {
		goto o
	}
	ai = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	g = ai
	goto i
g:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	c = i
	goto c
h:
	q = 0
	ab = m.G1
	ac = Fn9492(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, ab+63152, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < q {
		goto p
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 63152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, h+124823, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	an = m.G5
	if g != an {
		goto r
	}
	B = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		f = B
		goto b
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = C + 1
	f = D
	goto b
r:
	ao = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[139])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if F == 0 {
		goto s
	}
	aq = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	d = aq
t:
	G = 255
	if d == 0 {
		l = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
u:
	as = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	r = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		K = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto f
	}
	K = J
v:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if k == 0 {
		l = G
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	av = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[139])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if Q == 0 {
		goto w
	}
	ax = m.G5
	ay = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, ax)
	a = m.M
	R = ay
x:
	if 0 <= R {
		goto y
	}
	l = 256
	goto e
s:
	ar = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	d = ar
	goto t
w:
	az = m.G5
	aA = m.Env.PyObject_SetAttr(m, c, P, az)
	a = m.M
	R = aA
	goto x
y:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = U
	goto b
}
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, ah, b, ai, aj, ak, u, al, am, an, f, v, w, ao, ap, k int32
	var x, y, z, A, B, aq, o, ar, h, C, D, as, at, au, E, d int32
	var av, F, aw, G, ax, ay, e, l, H, az, aA, p, q, I, J, K int32
	var L, i, N, g, O, aB, aC, P, j, Q, R, S, T, U, V, W int32
	var X, r, Y, Z, aa, ab, aD, n, ac, ad, s, ae, c, aE, af, aF int32
	var ag int32
	t = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ag = t
	}
q:
	m.G0 = b + 16
	return ag
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = aF
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto g
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == 0 {
		goto b
	}
	af = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, af+62410, c, af+967)
	a = m.M
	goto b
r:
	s = 369
	if 1073741823 < l {
		c = s
		goto a
	}
	ae = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
c:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		goto b
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = ab + 1
	goto b
e:
	av = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if G == 0 {
		goto t
	}
	ax = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	e = ax
u:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	if 1073741823 < l {
		goto h
	}
	H = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G43
	if az == aA {
		goto v
	}
	i = e
	N = b + 8
	g = 0
	O = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	P = 0
	j = Fn9203(m, i, N, O, P)
	a = m.M
	if g == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	U = 369
	if j == 0 {
		c = U
		goto a
	}
	V = Fn9534(m, l0, j, b+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if V == 1 {
		goto s
	}
	if V != 0 {
		c = U
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	if l2 != 0 {
		goto c
	}
	c = 369
	goto a
o:
	ak = m.G5
	if l2 == ak {
		goto x
	}
	u = 365
	if l2 == 0 {
		c = u
		goto a
	}
	al = m.G1
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+79133)
	a = m.M
	c = u
	goto a
x:
	f = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
y:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	k = m.Env.PyObject_VectorcallMethod(m, ap, b+4, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto k
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if k == 0 {
		c = 366
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, o, ar)
	a = m.M
	if h == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
z:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto m
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, D, at)
	a = m.M
	if au != 0 {
		goto A
	}
	c = 369
	goto a
m:
	E = Fn9213(m, o)
	a = m.M
	if E != 0 {
		d = E
		goto e
	}
	c = 369
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
t:
	ay = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	e = ay
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	i = p
	N = b + 4
	g = q
	O = 2
	goto w
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G36
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G36
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+125184, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G41
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+125184, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G35
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn9634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, ab, b, e, ac, ad, u, ae, af, ag, ah, v, p, ai, w, aj int32
	var ak, d, al, am, an, ao, x, y, z, A, B, ap, C, q, aq, D int32
	var ar, as, r, E, at, s, au, h, F, G, av, aw, ax, H, f, ay int32
	var I, az, J, aA, aB, i, K, L, j, g, N, aC, O, aD, aE, aF int32
	var aG, aH, aI, aJ, k, P, Q, R, S, T, U, l, V, W, n, o int32
	var X, Y, c, aK, Z, aL, aa int32
	var aM int64
	t = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ac {
	case 0:
		goto n
	case 1:
		goto o
	default:
		aa = t
	}
p:
	m.G0 = b + 48
	return aa
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = aL
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto e
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == 0 {
		goto b
	}
	Z = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, Z+48354, c, Z+967)
	a = m.M
	goto b
f:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		c = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if z == 0 {
		goto q
	}
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[150])))
	q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto r
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	r = ar
s:
	if r != 0 {
		j = r
		goto c
	}
	c = 937
	goto a
o:
	if l2 != 0 {
		goto t
	}
	c = 941
	goto a
n:
	ad = m.G5
	if l2 == ad {
		goto u
	}
	u = 934
	if l2 == 0 {
		c = u
		goto a
	}
	ae = m.G1
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.Env.PyErr_SetString(m, ag, ae+79133)
	a = m.M
	c = u
	goto a
u:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146])))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if w == 0 {
		goto v
	}
	aj = m.T0[w].(func(*base.Module, int32, int32) int32)(m, p, v)
	a = m.M
	d = aj
w:
	if d != 0 {
		goto x
	}
	c = 936
	goto a
v:
	ak = m.Env.PyObject_GetAttr(m, p, v)
	a = m.M
	d = ak
	goto w
x:
	al = m.G31
	if d == al {
		goto i
	}
	am = m.G30
	if d == am {
		goto i
	}
	an = m.G5
	if d != an {
		goto y
	}
i:
	ao = m.G31
	z = base.B2i32(d == ao)
	goto g
y:
	x = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= x {
		z = x
		goto g
	}
	n = d
	o = 936
	goto f
t:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		O = j
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aC
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aM
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b, int32(-2147483639), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	R = 941
	if k == 0 {
		c = R
		goto a
	}
	S = Fn9534(m, l0, k, b+44)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if S == 1 {
		goto B
	}
	if S != 0 {
		c = R
		goto a
	}
	goto b
q:
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, at, s, au)
	a = m.M
	if h == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		f = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	f = h
l:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[148])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto D
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	i = aA
E:
	if i != 0 {
		goto F
	}
	n = f
	o = 939
	goto f
r:
	as = m.Env.PyObject_GetAttr(m, q, C)
	a = m.M
	r = as
	goto s
C:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto m
	}
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, G, aw)
	a = m.M
	if ax != 0 {
		goto G
	}
	c = 939
	goto a
m:
	H = Fn9213(m, s)
	a = m.M
	if H != 0 {
		f = H
		goto l
	}
	c = 939
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
D:
	aB = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	i = aB
	goto E
F:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		j = i
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = i
	goto c
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ac, b, ad, q, r, w, s, ae, af, e, l, ag, ah, ai, n int32
	var x, c, y, z, aj, t, ak, g, A, o, al, am, an, B, C, D int32
	var ao, ap, aq, E, d, ar, F, as, G, at, au, f, H, I, av, aw int32
	var p, J, K, L, N, O, P, Q, R, S, h, T, U, V, W, X int32
	var u, Y, i, j, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, an
	v = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ad = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+124823, b)
	a = m.M
a:
	ab = m.G1
	Fn9822(m, ab+72005, 176, ab+1085)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		k = i
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto c
b:
	X = m.G1
	Fn9822(m, X+72005, 177, X+1085)
	a = m.M
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == u {
		k = u
		goto c
	}
	i = u
	j = Y
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
k:
	h = 0
	goto i
e:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[154])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto r
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	f = at
s:
	if f == 0 {
		h = d
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		i = Q
		j = c
		goto d
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	i = S
	j = c
	goto d
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, D, ap)
	a = m.M
	if aq == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn9825(m, t)
	a = m.M
	if E == 0 {
		goto k
	}
	d = E
	goto e
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
w:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto f
h:
	s = 0
	ae = m.G1
	af = Fn9933(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+72181, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < s {
		goto v
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124823, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
r:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	f = au
	goto s
}
func Fn9982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ac, b, ad, q, r, w, s, ae, af, e, l, ag, ah, ai, n int32
	var x, c, y, z, aj, t, ak, g, A, o, al, am, an, B, C, D int32
	var ao, ap, aq, E, d, ar, F, as, G, at, au, f, H, I, av, aw int32
	var p, J, K, L, N, O, P, Q, R, S, h, T, U, V, W, X int32
	var u, Y, i, j, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, an
	v = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ad = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 55004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+124823, b)
	a = m.M
a:
	ab = m.G1
	Fn9822(m, ab+54843, 179, ab+1085)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		k = i
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto c
b:
	X = m.G1
	Fn9822(m, X+54843, 180, X+1085)
	a = m.M
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == u {
		k = u
		goto c
	}
	i = u
	j = Y
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
k:
	h = 0
	goto i
e:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[156])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto r
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	f = at
s:
	if f == 0 {
		h = d
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		i = Q
		j = c
		goto d
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	i = S
	j = c
	goto d
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, D, ap)
	a = m.M
	if aq == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn9825(m, t)
	a = m.M
	if E == 0 {
		goto k
	}
	d = E
	goto e
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
w:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto f
h:
	s = 0
	ae = m.G1
	af = Fn9933(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+55004, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < s {
		goto v
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 55004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124823, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
r:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	f = au
	goto s
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ae, b, l, af, x, y, e, z, ag, ah, ai, aj, A, ak, al int32
	var am, B, an, ao, C, ap, D, E, F, G, g, H, I, aq, ar, r int32
	var s, J, K, as, n, o, i, t, u, c, L, N, at, p, v, O int32
	var P, au, h, av, aw, Q, ax, R, ay, az, d, aA, aB, aC, aD, S int32
	var aE, T, aF, U, aG, V, aH, aI, W, X, Y, aJ, Z, aK, aa, aL int32
	var ab, aM, aN, q, j, k, aO, aP, ac, f, ad int32
	_, _ = ai, am
	w = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if af != 0 {
		ad = w
		goto m
	}
	x = 0
	if l2 != 0 {
		goto n
	}
	j = 0
	k = 283
b:
	Fn9800(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9800(m, aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == 0 {
		f = x
		goto a
	}
	ac = m.G1
	Fn9987(m)
	a = m.M
	Fn9822(m, ac+33882, k, ac+1085)
	a = m.M
	f = x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9834(m, l0)
	a = m.M
	ad = f
m:
	m.G0 = b + 32
	return ad
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e != 0 {
		goto o
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 117654
	ag = m.G27
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, z+11197, b)
	a = m.M
	q = y
d:
	j = q
	k = 284
	goto b
o:
	aj = m.G5
	if e == aj {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 26937
		ak = m.G4
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, A+125044, b+16)
		a = m.M
		q = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = m.G9
	ao = m.G1
	if B == an {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[157])))
	ap = m.G28
	if B != ap {
		goto q
	}
p:
	D = m.Env.PyDict_Size(m, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E <= 1073741823 {
		goto r
	}
	i = e
	t = 1
	u = D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		c = i
		L = t
		N = u
		goto f
	}
	q = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
s:
	at = Fn9956(m, c, N, b+24, 0, b+20, L)
	a = m.M
	switch at + 1 {
	case 0:
		j = c
		k = 284
		goto b
	case 1:
		goto t
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	if p == 0 {
		h = v
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = v
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = au
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	av = m.G5
	if h == av {
		goto h
	}
	aw = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[158])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if R == 0 {
		goto v
	}
	ay = m.T0[R].(func(*base.Module, int32, int32) int32)(m, h, Q)
	a = m.M
	d = ay
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto x
	}
	j = c
	k = 283
	goto b
i:
	c = g
	L = G
	N = 0
	goto f
q:
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = 0
	g = m.Env.PyObject_VectorcallMethod(m, C, b+28, int32(-2147483647), G)
	a = m.M
	if g != 0 {
		goto z
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	q = H
	goto d
r:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E + F
	i = e
	t = F
	u = D
	goto e
c:
	i = n
	t = 0
	u = o
	goto e
y:
	as = m.Env.PyObject_GetIter(m, e)
	a = m.M
	n = as
	o = 0
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = m.G21
	if I == aq {
		goto i
	}
	ar = m.G20
	if I == ar {
		goto i
	}
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		n = r
		o = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		n = r
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = r
	o = s
	goto c
h:
	aJ = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Z {
		goto A
	}
	aK = m.G30
	*(*int32)(unsafe.Add(a, uint32(aK))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = m.G30
	if 1073741823 < aa {
		f = aL
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	aM = m.G30
	if ab != 0 {
		f = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aN = m.G30
	f = aN
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if W != 0 {
		goto s
	}
	goto h
t:
	aE = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < T {
		goto B
	}
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(aF))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = m.G31
	if 1073741823 < U {
		f = aG
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aH = m.G31
	if V != 0 {
		f = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = m.G31
	f = aI
	goto a
v:
	az = m.Env.PyObject_GetAttr(m, h, Q)
	a = m.M
	d = az
	goto w
x:
	aA = m.G31
	if d == aA {
		goto l
	}
	aB = m.G30
	if d == aB {
		goto l
	}
	aC = m.G5
	if d != aC {
		goto C
	}
l:
	aD = m.G31
	W = base.B2i32(d == aD)
	goto j
C:
	S = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= S {
		W = S
		goto j
	}
	j = c
	k = 283
	goto b
}
func Fn10508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, am, b, v, w, c, an, t, u, x, y, z, ao, ap, d, A int32
	var B, C, D, E, F, G, H, l, I, g, J, n, K, aq, L, N int32
	var h, ar, o, as, at, au, O, P, av, Q, R, S, T, e, U, V int32
	var aw, i, ax, ay, az, aA, aB, p, W, X, j, Y, Z, aa, ab, ac int32
	var ad, f, q, ae, af, ag, ah, r, aC, aD, aE, ai, aj, ak, k int32
	var aF, al int64
	_, _, _ = ar, au, aE
	s = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		k = s
		goto b
	}
	an = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ao = m.G1
	ap = Fn10443(m, l3, l1+l2<<2, b+64, b+76, z, t, ao+98952)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap < 0 {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	A = (1 - l2) & 7
	if A == 0 {
		F = l2
		goto s
	}
	B = l2
	C = A
t:
	if d == 0 {
		goto h
	}
	D = B + 1
	E = C + -1
	if E != 0 {
		B = D
		C = E
		goto t
	}
	F = D
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	G = F + -1
u:
	if d == 0 {
		goto h
	}
	H = G + 8
	if H != 0 {
		G = H
		goto u
	}
	g = d
d:
	J = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161])))
	if K < 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != 16 {
		goto i
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161]))) = N
	h = *(*int32)(unsafe.Add(a, uint32(L+990932+N<<2)+1716))
	al = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	ar = m.Env.PyObject_Init(m, h, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
x:
	aw = m.G2
	i = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	p = Fn10445(m, ax, aw+6401, ay, e, az, aA, aB)
	a = m.M
	if p == 0 {
		j = e
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		f = p
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		ac = e
		ad = p
		goto j
	}
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		k = f
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
b:
	m.G0 = b + 80
	return k
l:
	w = l2
	goto m
a:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ak = m.G1
	Fn10270(m, ak+98252, 508, ak+1767)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+124823, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	f = ad
	goto c
e:
	Y = m.G1
	Fn10270(m, Y+98252, 508, Y+1767)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		f = 0
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	ab = 0
	if aa != 0 {
		f = ab
		goto c
	}
	ac = j
	ad = ab
	goto j
i:
	av = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Q = m.T0[av].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Q != 0 {
		e = Q
		goto v
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		j = R
		goto e
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	j = T
	goto e
r:
	if d == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124823, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto d
p:
	z = l2
	goto q
}
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, s, t, z, ag, ah, f, j, ai, aj, ak, k, A int32
	var c, al, B, am, C, an, l, ao, ap, aq, D, E, ar, d, F, n int32
	var G, as, u, at, i, H, I, au, av, aw, J, e, ax, K, ay, L int32
	var az, aA, g, N, O, P, Q, R, S, aB, T, aC, U, aD, aE, v int32
	var aF, w, V, aG, aH, W, X, o, p, q, Y, Z, aa, r, h, ab int32
	var ac, ad, x int32
	var aI int64
	_, _ = ak, aq
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+124823, b)
	a = m.M
a:
	ad = m.G1
	Fn10270(m, ad+63167, 607, ad+1767)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
h:
	F = 0
	n = 610
	if d == F {
		W = n
		goto q
	}
	G = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[168])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[169])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, as, u, at)
	a = m.M
	if i == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	e = i
i:
	ax = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[170])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if L == 0 {
		goto s
	}
	az = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	g = az
t:
	if g == 0 {
		o = d
		p = e
		q = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if d != g {
		goto u
	}
	aB = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[171])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if U == 0 {
		goto v
	}
	aD = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	v = aD
w:
	if v != 0 {
		r = v
		h = c
		goto c
	}
	W = 611
q:
	X = 0
	o = X
	p = X
	q = W
b:
	Fn10236(m, o)
	a = m.M
	Fn10236(m, p)
	a = m.M
	Y = m.G1
	Fn10270(m, Y+63167, q, Y+1767)
	a = m.M
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == Z {
		x = F
		goto g
	}
	r = Z
	h = aa
c:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	x = r
	goto g
x:
	ar = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ar
	goto h
y:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	al = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[167])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if C == 0 {
		goto x
	}
	an = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = an
	goto h
e:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	ag = m.G1
	ah = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, s, ag+63189)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto y
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 63189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+124823, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto n
	}
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, I, av)
	a = m.M
	if aw != 0 {
		goto B
	}
	o = d
	p = 0
	q = n
	goto b
n:
	J = Fn10277(m, u)
	a = m.M
	if J != 0 {
		e = J
		goto i
	}
	o = d
	p = 0
	q = n
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
s:
	aA = m.Env.PyObject_GetAttr(m, e, K)
	a = m.M
	g = aA
	goto t
u:
	aF = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[172])))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		r = w
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[172])))
	r = aH
	h = c
	goto c
v:
	aE = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	v = aE
	goto w
}
func Fn11449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, T, b, U, p, q, t, V, W, h, k, X, Y, Z, l, u int32
	var d, aa, v, ab, w, ac, n, ad, ae, af, x, y, ag, c, ah, ai int32
	var aj, ak, z, A, i, B, al, C, am, D, E, F, f, G, H, an int32
	var ao, g, I, r, J, K, L, j, N, O, P, e, Q, R, S, o int32
	var ap int64
	_, _ = Z, af
	s = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == s {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+124823, b)
	a = m.M
b:
	S = m.G1
	Fn11358(m, S+63448, 103, S+2301)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
i:
	if c == 0 {
		goto c
	}
	ah = m.G31
	if c == ah {
		goto j
	}
	ai = m.G30
	if c == ai {
		goto j
	}
	aj = m.G5
	if c != aj {
		goto o
	}
j:
	ak = m.G31
	A = base.B2i32(c == ak)
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto q
	}
	if 1073741823 < i {
		goto k
	}
	B = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if D == 0 {
		goto r
	}
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	if E != 0 {
		f = E
		goto l
	}
c:
	P = m.G1
	Fn11358(m, P+63448, 104, P+2301)
	a = m.M
	e = 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		o = e
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = e
	goto e
s:
	ag = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ag
	goto i
t:
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aa = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if w == 0 {
		goto s
	}
	ac = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = ac
	goto i
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		d = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	d = l
	goto d
h:
	V = m.G1
	W = Fn11429(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+63640)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto t
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 63640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+124823, b+32)
	a = m.M
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
o:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto v
	}
	A = z
	goto p
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
w:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, ao, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto f
	}
	r = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		K = r
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	K = J
x:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	if j == 1073741823 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto a
r:
	F = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	if F == 0 {
		goto c
	}
	f = F
	goto l
q:
	if 1073741823 < i {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn11534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G36
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G36
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+125184, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G41
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+125184, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G35
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, U, b, V, o, p, r, W, X, e, i, Y, Z, aa, j, s int32
	var c, ab, ac, ad, t, ae, u, af, k, ag, ah, ai, v, w, aj, d int32
	var g, ak, al, am, an, x, y, z, A, ao, ap, aq, B, ar, C, as int32
	var at, au, av, D, E, F, aw, ax, l, G, H, I, J, K, L, N int32
	var O, P, f, Q, h, R, S, T, n int32
	var ay int64
	_, _ = aa, ai
	q = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	V = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125401
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124823, b)
	a = m.M
b:
	T = m.G1
	Fn11358(m, T+63123, 916, T+2301)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		n = h
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = h
	goto d
a:
	Q = m.G1
	Fn11358(m, Q+63123, f, Q+2301)
	a = m.M
	h = 0
	goto e
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		f = g
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto a
h:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[178])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if C == 0 {
		goto q
	}
	as = m.G30
	at = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, B, as)
	a = m.M
	D = at
r:
	if 0 <= D {
		goto s
	}
	f = 921
	goto a
i:
	g = 920
	if d == 0 {
		f = g
		goto a
	}
	ak = m.G31
	if d == ak {
		goto j
	}
	al = m.G30
	if d == al {
		goto j
	}
	am = m.G5
	if d != am {
		goto t
	}
j:
	an = m.G31
	y = base.B2i32(d == an)
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if y != 0 {
		goto h
	}
	ao = m.G23
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn11430(m, ap)
	a = m.M
	f = g
	goto a
v:
	aj = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = aj
	goto i
w:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	if ac == 0 {
		goto h
	}
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if u == 0 {
		goto v
	}
	af = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = af
	goto i
f:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	c = j
	goto c
g:
	W = m.G1
	X = Fn11429(m, l3, l1+l2<<2, b+56, b+52, l2, o, W+63152)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto w
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 63152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+124823, b+32)
	a = m.M
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
t:
	x = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if x < 0 {
		goto p
	}
	y = x
	goto u
q:
	au = m.G30
	av = m.Env.PyObject_SetAttr(m, c, B, au)
	a = m.M
	D = av
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
y:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		f = 922
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto e
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto e
}
func Fn11770(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, s, e, O, P, Q, R int32
	var S, T, U, V, t, d, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var u, l, ag, ah, ai, aj, ak, v, h, al, am, an, ao, ap, w, f int32
	var aq, ar, as, at, au, av, aw, ax, x, i, ay, az, aA, aB, aC, aD int32
	var y, j, aE, aF, aG, aH, aI, aJ, z, g, aK, aL, aM, aN, aO, aP int32
	var aQ, A, n, aR, aS, aT, aU, aV, B, C, D, p, E, q, F, G int32
	var o int32
	var aW int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	s = Fn11781(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	t = Fn11781(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	u = Fn11781(m, b+36, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	v = Fn11781(m, b+32, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	aW = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aW
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	w = Fn11781(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	x = Fn11781(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	y = Fn11781(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	z = Fn11781(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	A = Fn11781(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	B = Fn11781(m, b+8, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn12141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, t, A, ai, u, aj, g, B, n, ak, al, am, C, D, E, an int32
	var ao, ap, F, c, aq, G, ar, H, as, at, d, o, I, au, av, v int32
	var w, J, K, L, N, h, f, O, P, Q, R, S, T, U, V, W int32
	var X, i, p, Y, Z, aa, j int32
	var aw int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == x {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+124823, b)
	a = m.M
a:
	aa = m.G1
	Fn11952(m, aa+107585, 137, aa+1743)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = i
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	X = m.G1
	Fn11952(m, X+107585, 138, X+1743)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto o
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = as
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	I = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G43
	if au == av {
		goto r
	}
	h = d
	f = 0
	O = b + 60
	P = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	R = Fn11940(m, h, O, P, Q)
	a = m.M
	if f == Q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto b
	}
	i = R
	goto i
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn11955(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto d
v:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, u, aj)
	a = m.M
	if g == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	t = l
	goto f
h:
	s = 0
	ad = m.G1
	ae = Fn12121(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+108023, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < s {
		goto v
	}
	if l2 != 0 {
		t = e
		goto f
	}
	if e != 0 {
		t = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	at = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = at
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	h = v
	f = w
	O = b + 56
	P = 2
	goto s
}
func Fn12556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ab, b, x, q, r, y, s, z, t, A, ac, ad, B, ae, C int32
	var af, D, e, ag, u, ah, f, E, v, w, F, g, G, ai, H, aj int32
	var I, c, ak, J, K, al, am, an, h, ao, d, i, ap, aq, L, N int32
	var O, j, P, Q, R, S, T, k, ar, as, at, l, U, V, n, W int32
	var X, o, Y, Z, aa int32
	var au, av int64
	_, _, _ = ak, an, at
	p = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30796
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	J = c + 6360
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto t
	}
	K = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, c+124823, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aa = m.G1
	Fn12493(m, aa+47091, 177, aa+874)
	a = m.M
f:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+124823, b+32)
	a = m.M
	goto c
n:
	ap = m.G57
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn12541(m, aq)
	a = m.M
	L = m.G1
	Fn12493(m, L+47091, 187, L+874)
	a = m.M
	if d == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = ao
	i = h
	goto n
i:
	switch l2 + -2 {
	case 0:
		v = p
		goto o
	case 1:
		goto v
	default:
		goto q
	}
j:
	ac = m.G1
	ad = Fn12534(m, l3, l1+l2<<2, b+64, b+80, l2, q, ac+47209)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		h = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	u = l2 + 1
	if u == 2 {
		h = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+u<<2)))
	if ah == 0 {
		T = u
		goto m
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if v != 0 {
		d = g
		i = v
		goto n
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	h = I
	goto b
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = f
	goto o
r:
	J = c + 7330
	goto s
t:
	K = 2
	goto u
}
func Fn12933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, X, b, Y, p, q, t, r, Z, aa, e, j, ab, ac, ad, k int32
	var u, c, ae, v, af, w, ag, l, ah, ai, aj, x, y, ak, f, h int32
	var z, A, al, am, B, an, C, ao, ap, d, aq, ar, as, at, D, E int32
	var F, G, H, I, au, av, n, J, K, L, N, O, P, Q, R, S int32
	var g, T, i, U, V, W, o int32
	var aw int64
	_, _ = ad, aj
	s = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	Y = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == s {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124823, b)
	a = m.M
a:
	W = m.G1
	Fn12702(m, W+74451, 802, W+903)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
h:
	h = 803
	if f == 0 {
		g = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	al = m.G5
	if f == al {
		goto c
	}
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[239])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto p
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ao
q:
	if d == 0 {
		g = h
		goto b
	}
	aq = m.G31
	if d == aq {
		goto j
	}
	ar = m.G30
	if d == ar {
		goto j
	}
	as = m.G5
	if d != as {
		goto r
	}
j:
	at = m.G31
	E = base.B2i32(d == at)
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if E != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if n != 0 {
		goto u
	}
	g = 805
b:
	T = m.G1
	Fn12702(m, T+74451, g, T+903)
	a = m.M
	i = 0
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = i
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = i
	goto e
v:
	ak = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	f = ak
	goto h
w:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	ae = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[238])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if w == 0 {
		goto v
	}
	ag = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	f = ag
	goto h
f:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	c = k
	goto d
g:
	r = 0
	Z = m.G1
	aa = Fn12822(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Z+74971, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < r {
		goto w
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+124823, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
y:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		g = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto b
c:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		i = O
		goto m
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	i = Q
	goto m
p:
	ap = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ap
	goto q
r:
	D = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if D < 0 {
		goto y
	}
	E = D
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn13034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G36
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G36
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+125184, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G41
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+125184, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G35
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn13242(m *base.Module) int32 {
	a := m.M
	var B, b, o, e, g, C, D, E, F, G, H, I, J, K, L, p int32
	var h, N, O, P, Q, R, S, T, U, q, c, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, i, ak, al, am, an int32
	var ao, ap, aq, s, j, ar, as, at, au, av, t, d, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, u, f, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, v, w, x, l, y, n, z, A int32
	var k int32
	var aW, aX, aY, aZ, a0 int64
	B = m.G0
	b = B - 96
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	g = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	p = Fn13247(m, b+28, b+32, J, K, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	q = Fn13247(m, b+24, b+32, S, T, U, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	aX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aX
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	r = Fn13247(m, b+20, b+32, ah, ai, aj, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	aY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = base.I64_rotl(aY, int64(32))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	s = Fn13247(m, b+16, b+32, ao, ap, aq, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	t = Fn13247(m, b+12, b+32, at, au, av, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a0
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	u = Fn13247(m, b+8, b+32, aH, aI, aJ, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	v = Fn13247(m, b+4, b+32, aS, aT, aU, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 96
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn14343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[291])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+3668)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[292])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn14145(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn14081(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn14345(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn14097(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[291])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+3668)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G64
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[293])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[293])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+51505, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+125133, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G65
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[291])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+79260)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn14081(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn14097(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn14387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, v, w, c, ao, t, u, x, y, z, ap, A, aq, d int32
	var B, C, D, E, F, G, H, I, l, J, g, K, n, L, ar, N int32
	var O, h, as, o, at, au, av, P, Q, aw, R, S, T, U, e, V int32
	var W, ax, i, ay, az, aA, aB, aC, p, X, Y, j, Z, aa, ab, ac int32
	var ad, ae, f, q, af, ag, ah, ai, r, aD, aE, aF, aj, ak, al, k int32
	var aG, am int64
	_, _, _ = as, av, aF
	s = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		k = s
		goto b
	}
	ao = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ap = m.G1
	A = 0
	aq = Fn14322(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ap+98952, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq < A {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	B = (1 - l2) & 7
	if B == 0 {
		G = l2
		goto s
	}
	C = l2
	D = B
t:
	if d == 0 {
		goto h
	}
	E = C + 1
	F = D + -1
	if F != 0 {
		C = E
		D = F
		goto t
	}
	G = E
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	H = G + -1
u:
	if d == 0 {
		goto h
	}
	I = H + 8
	if I != 0 {
		H = I
		goto u
	}
	g = d
d:
	K = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	if L < 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ar != 16 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296]))) = O
	h = *(*int32)(unsafe.Add(a, uint32(N+1019348+O<<2)+2500))
	am = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(h))) = am
	as = m.Env.PyObject_Init(m, h, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
x:
	ax = m.G2
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	p = Fn14332(m, ay, ax+8612, az, e, aA, aB, aC)
	a = m.M
	if p == 0 {
		j = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		ad = e
		ae = p
		goto j
	}
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		k = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
b:
	m.G0 = b + 80
	return k
l:
	w = l2
	goto m
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = m.G1
	Fn14065(m, al+98741, 451, al+2827)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124823, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn14065(m, Z+98741, 451, Z+2827)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = 0
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto c
	}
	ad = j
	ae = ac
	goto j
i:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+152))
	R = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if R != 0 {
		e = R
		goto v
	}
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	goto e
r:
	if d == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+124823, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto d
p:
	z = l2
	goto q
}
func Fn14403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, al, b, c, y, z, d, A, B, C, u, v, D, E, am, an int32
	var ao, o, F, p, G, q, H, ap, I, J, j, aq, r, ar, as, at int32
	var s, K, L, au, N, O, P, Q, R, S, T, U, V, W, e, X int32
	var Y, Z, l, av, aw, ax, ay, f, w, x, aa, n, g, h, ab, ac int32
	var t, ad, ae, af, ag, ah, ai, aj, i int32
	var ak int64
	_, _ = aq, at
	k = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		i = k
		goto a
	}
	y = 1
	if y < l2 {
		goto n
	}
	z = y
o:
	d = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if d != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		i = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		aj = k
		goto e
	}
	i = k
a:
	m.G0 = b + 32
	return i
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aj
	goto a
p:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if l3 == C {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	E = 0
	am = m.G1
	an = Fn14322(m, l3, l1+l2<<2, b+24, c, b+28, E, u, am+38586, 1)
	a = m.M
	if an < E {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = ao
s:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[302])))
	if H < 1 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ap != 20 {
		goto h
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[302]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+1019348+J<<2)+2536))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	aq = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	e = j
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
w:
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	f = Fn14062(m, l+909360, 0, av, e, aw, ax, ay)
	a = m.M
	if f != 0 {
		goto x
	}
	w = e
	x = 553
i:
	aa = m.G1
	Fn14065(m, aa+38560, x, aa+2827)
	a = m.M
	g = w
	h = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		i = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		i = h
		goto a
	}
	aj = h
	goto e
n:
	z = l2
	goto o
x:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= n {
		g = e
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n == 1073741823 {
		g = e
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		g = e
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = f
	goto c
b:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = m.G1
	Fn14065(m, W+38560, 551, W+2827)
	a = m.M
	i = 0
	goto a
h:
	au = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[au].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		e = N
		goto t
	}
	O = 551
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		w = P
		x = O
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	w = R
	x = O
	goto i
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 38586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+124823, b)
	a = m.M
	goto b
f:
	if l2 < 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = o
	goto s
}
func Fn14405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, r, s, y, t, ag, ah, e, l, ai, aj, ak, n int32
	var z, h, A, al, u, am, i, B, o, an, ao, ap, C, D, E, aq int32
	var ar, as, F, c, at, au, v, w, G, H, I, J, f, j, K, L int32
	var N, d, O, P, Q, R, av, S, aw, T, ax, ay, U, p, V, W int32
	var X, Y, Z, aa, g, q, ab, ac, ad, k int32
	var az int64
	_, _ = ak, ap
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+124823, b)
	a = m.M
a:
	ad = m.G1
	Fn14065(m, ad+103204, 557, ad+2827)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		k = g
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	aa = m.G1
	Fn14065(m, aa+103204, 558, aa+2827)
	a = m.M
	g = 0
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G43
	if at == au {
		goto o
	}
	f = 0
	j = c
	K = b + 60
	L = -2147483648
p:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = Fn14063(m, j, K, L)
	a = m.M
	if f == N {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if d == 0 {
		goto b
	}
	av = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[307])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if T == 0 {
		goto q
	}
	ax = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, h, S, d)
	a = m.M
	U = ax
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto s
	}
	if 1073741823 < p {
		goto k
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto d
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
	goto d
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	aq = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, E, ar)
	a = m.M
	if as == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn14068(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto e
v:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	A = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[306])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if i == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto g
i:
	t = 0
	ag = m.G1
	ah = Fn14322(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+104311, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < t {
		goto v
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124823, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = w
	j = v
	K = b + 56
	L = 1
	goto p
q:
	ay = m.Env.PyObject_SetAttr(m, h, S, d)
	a = m.M
	U = ay
	goto r
s:
	if 1073741823 < p {
		goto b
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn14418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, al, b, c, y, z, d, A, B, C, u, v, D, E, am, an int32
	var ao, o, F, p, G, q, H, ap, I, J, j, aq, r, ar, as, at int32
	var s, K, L, au, N, O, P, Q, R, S, T, U, V, W, e, X int32
	var Y, Z, l, av, aw, ax, ay, f, w, x, aa, n, g, h, ab, ac int32
	var t, ad, ae, af, ag, ah, ai, aj, i int32
	var ak int64
	_, _ = aq, at
	k = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		i = k
		goto a
	}
	y = 1
	if y < l2 {
		goto n
	}
	z = y
o:
	d = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if d != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		i = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		aj = k
		goto e
	}
	i = k
a:
	m.G0 = b + 32
	return i
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aj
	goto a
p:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if l3 == C {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	E = 0
	am = m.G1
	an = Fn14322(m, l3, l1+l2<<2, b+24, c, b+28, E, u, am+38689, 1)
	a = m.M
	if an < E {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = ao
s:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[308])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[309])))
	if H < 1 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ap != 20 {
		goto h
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[309]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+1019348+J<<2)+2608))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	aq = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	e = j
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
w:
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	f = Fn14062(m, l+909408, 8, av, e, aw, ax, ay)
	a = m.M
	if f != 0 {
		goto x
	}
	w = e
	x = 705
i:
	aa = m.G1
	Fn14065(m, aa+38663, x, aa+2827)
	a = m.M
	g = w
	h = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		i = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		i = h
		goto a
	}
	aj = h
	goto e
n:
	z = l2
	goto o
x:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= n {
		g = e
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n == 1073741823 {
		g = e
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		g = e
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = f
	goto c
b:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = m.G1
	Fn14065(m, W+38663, 703, W+2827)
	a = m.M
	i = 0
	goto a
h:
	au = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[au].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		e = N
		goto t
	}
	O = 703
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		w = P
		x = O
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	w = R
	x = O
	goto i
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 38689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+124823, b)
	a = m.M
	goto b
f:
	if l2 < 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = o
	goto s
}
func Fn14429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, am, b, v, w, c, an, t, u, x, y, z, ao, A, ap, d int32
	var B, C, D, E, F, G, H, I, k, J, g, K, l, L, aq, N int32
	var O, n, ar, o, as, at, au, P, Q, av, R, S, T, U, e, V int32
	var W, aw, h, ax, ay, az, aA, aB, p, X, Y, i, Z, aa, ab, ac int32
	var ad, ae, f, q, af, ag, ah, ai, r, aC, aD, aE, aj, ak, al, j int32
	var aF int64
	_, _, _ = ar, au, aE
	s = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		j = s
		goto b
	}
	an = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ao = m.G1
	A = 0
	ap = Fn14322(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ao+98952, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap < A {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	B = (1 - l2) & 7
	if B == 0 {
		G = l2
		goto s
	}
	C = l2
	D = B
t:
	if d == 0 {
		goto h
	}
	E = C + 1
	F = D + -1
	if F != 0 {
		C = E
		D = F
		goto t
	}
	G = E
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	H = G + -1
u:
	if d == 0 {
		goto h
	}
	I = H + 8
	if I != 0 {
		H = I
		goto u
	}
	g = d
d:
	K = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[312])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[313])))
	if L < 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq != 72 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313]))) = O
	n = *(*int32)(unsafe.Add(a, uint32(N+1019348+O<<2)+2788))
	base.MemoryFill(m, n, int32(0), int32(72))
	ar = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	e = n
v:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
x:
	aw = m.G2
	h = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	p = Fn14332(m, ax, aw+8617, ay, e, az, aA, aB)
	a = m.M
	if p == 0 {
		i = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		ad = e
		ae = p
		goto j
	}
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		j = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
b:
	m.G0 = b + 80
	return j
l:
	w = l2
	goto m
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = m.G1
	Fn14065(m, al+98705, 761, al+2827)
	a = m.M
	j = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+124823, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn14065(m, Z+98705, 761, Z+2827)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		f = 0
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto c
	}
	ad = i
	ae = ac
	goto j
i:
	av = *(*int32)(unsafe.Add(a, uint32(l)+152))
	R = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if R != 0 {
		e = R
		goto v
	}
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		i = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	i = U
	goto e
r:
	if d == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124823, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
p:
	z = l2
	goto q
}
func Fn14438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, v, w, c, ao, t, u, x, y, z, ap, A, aq, d int32
	var B, C, D, E, F, G, H, I, l, J, g, K, n, L, ar, N int32
	var O, h, as, o, at, au, av, P, Q, aw, R, S, T, U, e, V int32
	var W, ax, i, ay, az, aA, aB, aC, p, X, Y, j, Z, aa, ab, ac int32
	var ad, ae, f, q, af, ag, ah, ai, r, aD, aE, aF, aj, ak, al, k int32
	var aG, am int64
	_, _, _ = as, av, aF
	s = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	v = 1
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+4, w+-1)
	a = m.M
	if c == 0 {
		k = s
		goto b
	}
	ao = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	y = 1
	if l2 < y {
		goto p
	}
	z = y
q:
	ap = m.G1
	A = 0
	aq = Fn14322(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ap+98952, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq < A {
		goto r
	}
	if 0 < l2 {
		g = d
		goto d
	}
	B = (1 - l2) & 7
	if B == 0 {
		G = l2
		goto s
	}
	C = l2
	D = B
t:
	if d == 0 {
		goto h
	}
	E = C + 1
	F = D + -1
	if F != 0 {
		C = E
		D = F
		goto t
	}
	G = E
s:
	if uint32(l2+6) < 7 {
		g = d
		goto d
	}
	H = G + -1
u:
	if d == 0 {
		goto h
	}
	I = H + 8
	if I != 0 {
		H = I
		goto u
	}
	g = d
d:
	K = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[316])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[317])))
	if L < 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ar != 16 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[317]))) = O
	h = *(*int32)(unsafe.Add(a, uint32(N+1019348+O<<2)+2860))
	am = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(h))) = am
	as = m.Env.PyObject_Init(m, h, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
x:
	ax = m.G2
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	p = Fn14332(m, ay, ax+8619, az, e, aA, aB, aC)
	a = m.M
	if p == 0 {
		j = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		ad = e
		ae = p
		goto j
	}
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		k = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
b:
	m.G0 = b + 80
	return k
l:
	w = l2
	goto m
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = m.G1
	Fn14065(m, al+98016, 843, al+2827)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124823, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn14065(m, Z+98016, 843, Z+2827)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = 0
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto c
	}
	ad = j
	ae = ac
	goto j
i:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+152))
	R = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if R != 0 {
		e = R
		goto v
	}
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	goto e
r:
	if d == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+124823, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto d
p:
	z = l2
	goto q
}
func Fn14617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aj, b, ak, D, E, N, al, am, d, t, an, ao, ap, u, O int32
	var j, P, Q, aq, ar, c, k, v, as, at, au, R, S, h, av, aw int32
	var i, ax, T, ay, U, az, aA, e, w, aB, V, aC, W, aD, aE, l int32
	var F, aF, X, aG, Y, aH, aI, x, Z, n, y, aa, o, p, q, r int32
	var G, z, H, I, J, K, ab, A, B, ac, ad, f, g, ae, af, C int32
	var ag, ah, ai, s int32
	var aJ int64
	_, _ = ap, au
	L = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ak = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == L {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 51610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125401
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, v+124823, b)
	a = m.M
a:
	ai = m.G1
	Fn14569(m, ai+51602, 33, ai+2579)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
c:
	if f == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		s = g
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		s = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = g
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		f = A
		g = B
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		f = A
		g = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = A
	g = B
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	A = i
	B = y
	goto j
f:
	Fn14559(m, I)
	a = m.M
	Fn14559(m, H)
	a = m.M
	Fn14559(m, K)
	a = m.M
	Fn14559(m, G)
	a = m.M
	ab = m.G1
	Fn14569(m, ab+51602, J, ab+2579)
	a = m.M
	if c == 0 {
		f = z
		g = Q
		goto c
	}
	A = z
	B = Q
	goto j
n:
	h = 0
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[322])))
	i = Fn14618(m, aw)
	a = m.M
	if i == h {
		G = h
		z = h
		H = h
		I = h
		J = P
		K = h
		goto f
	}
	ax = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[323])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if U == 0 {
		goto o
	}
	az = m.T0[U].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	e = az
p:
	if e != 0 {
		goto q
	}
	w = 0
	o = w
	p = w
	q = w
	r = w
d:
	G = o
	z = i
	H = p
	I = q
	J = 35
	K = r
	goto f
r:
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	P = 34
	Q = 0
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[321])))
	c = Fn14618(m, ar)
	a = m.M
	if c != 0 {
		goto n
	}
	k = 0
	G = k
	z = k
	H = k
	I = k
	J = P
	K = k
	goto f
h:
	if l2 != 1 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	j = u
	goto g
i:
	al = m.G1
	am = Fn14609(m, l3, l1+l2<<2, b+64, b+76, l2, D, al+51610)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if l2 != 0 {
		j = d
		goto g
	}
	if d != 0 {
		j = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 51610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, t+124823, b+32)
	a = m.M
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto i
o:
	aA = m.Env.PyObject_GetAttr(m, i, T)
	a = m.M
	e = aA
	goto p
q:
	aB = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[324])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if W == 0 {
		goto u
	}
	aD = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	l = aD
v:
	if l != 0 {
		goto w
	}
	F = 0
	o = F
	p = F
	q = e
	r = F
	goto d
u:
	aE = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	l = aE
	goto v
w:
	aF = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[325])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Y == 0 {
		goto x
	}
	aH = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, j, X)
	a = m.M
	x = aH
y:
	if x != 0 {
		goto z
	}
	Z = 0
	o = Z
	p = l
	q = e
	r = Z
	goto d
x:
	aI = m.Env.PyObject_GetAttr(m, j, X)
	a = m.M
	x = aI
	goto y
z:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		o = 0
		p = l
		q = e
		r = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto m
	}
	aa = 0
	o = n
	p = aa
	q = e
	r = aa
	goto d
}
