//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p120"
	"unsafe"
)

func Fn234(m *base.Module) int32 {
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
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn529(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+66911, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn393(m, ah+66647, 171, ah+1936)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+98279, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn415(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn393(m, U+66647, 172, U+1936)
	a = m.M
	f = 0
	goto f
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn529(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+66911, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn393(m, ah+66845, 198, ah+1936)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+98279, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn415(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn393(m, U+66845, 199, U+1936)
	a = m.M
	f = 0
	goto f
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn529(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+66911, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn393(m, ah+66882, 209, ah+1936)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+98279, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn415(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn393(m, U+66882, 210, U+1936)
	a = m.M
	f = 0
	goto f
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn529(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+66911, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn393(m, ah+66709, 236, ah+1936)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+98279, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn415(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn393(m, U+66709, 237, U+1936)
	a = m.M
	f = 0
	goto f
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, V, b, W, u, v, A, w, X, Y, g, n, Z, aa, ab, o int32
	var B, f, ac, C, ad, D, ae, p, af, ag, ah, E, F, ai, c, q int32
	var aj, ak, al, am, G, H, h, I, an, J, ao, K, ap, aq, d, ar int32
	var j, as, at, au, x, av, aw, ax, ay, az, aA, aB, aC, L, N, e int32
	var O, P, k, y, i, r, Q, R, s, t, S, T, U, l int32
	var aD int64
	_, _ = ab, ah
	z = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	W = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == z {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+98279, b)
	a = m.M
b:
	U = m.G1
	Fn393(m, U+88277, 855, U+1936)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
j:
	q = 0
	if c == q {
		r = q
		goto f
	}
	aj = m.G31
	if c == aj {
		goto k
	}
	ak = m.G30
	if c == ak {
		goto k
	}
	al = m.G5
	if c != al {
		goto q
	}
k:
	am = m.G31
	H = base.B2i32(c == am)
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto s
	}
	if 1073741823 < h {
		goto l
	}
	I = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto t
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	d = ap
u:
	if d != 0 {
		goto v
	}
	r = 0
f:
	Fn373(m, r)
	a = m.M
	Q = m.G1
	Fn393(m, Q+88277, 860, Q+1936)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		l = q
		goto c
	}
	s = R
	t = q
w:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		l = t
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
x:
	ai = m.Env.PyObject_GetAttr(m, f, C)
	a = m.M
	c = ai
	goto j
y:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	ac = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if D == 0 {
		goto x
	}
	ae = m.T0[D].(func(*base.Module, int32, int32) int32)(m, f, C)
	a = m.M
	c = ae
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	f = o
	goto g
i:
	w = 0
	X = m.G1
	Y = Fn529(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, X+88296, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < w {
		goto y
	}
	if l2 != 0 {
		f = g
		goto g
	}
	if g != 0 {
		f = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, n+98279, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= G {
		H = G
		goto r
	}
	r = c
	goto f
a:
	s = f
	t = i
	goto w
m:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = y
	goto a
v:
	ar = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	as = m.G5
	if j != as {
		goto B
	}
	at = m.G5
	au = m.G30
	if d != at {
		goto d
	}
	e = au
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		i = e
		goto a
	}
	y = e
	goto m
s:
	if 1073741823 < h {
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		y = c
		goto m
	}
	i = c
	goto a
t:
	aq = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	d = aq
	goto u
d:
	N = m.Env.PyObject_RichCompare(m, d, j, int32(3))
	a = m.M
	if N != 0 {
		e = N
		goto e
	}
	r = d
	goto f
B:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G35
	if x == av {
		goto d
	}
	aw = m.G36
	if x != aw {
		goto C
	}
	ax = m.G30
	if d == j {
		e = ax
		goto e
	}
	goto d
C:
	ay = m.G17
	if x != ay {
		goto d
	}
	az = m.G30
	if d == j {
		e = az
		goto e
	}
	aA = m.G31
	aB = m.G30
	aC = m.Env.PyUnicode_Equal(m, d, j)
	a = m.M
	if aC != 0 {
		goto D
	}
	L = aA
E:
	e = L
	goto e
D:
	L = aB
	goto E
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	aw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 52818
	as = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	Q = f + 5792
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
	S = f + 24710
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, f+98279, b)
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
	Fn393(m, V+52799, 1128, V+1936)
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
	Fn393(m, X+52799, 1135, X+1936)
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
	e = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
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
	af = Fn529(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ae+52818, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 52818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, g+98279, b+32)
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
	Q = f + 6863
	goto r
s:
	R = 1
	goto t
u:
	S = f + 98896
	goto v
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 15604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+98279, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn393(m, ac+15585, 2104, ac+1936)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 15604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+98279, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn704(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	y = 0
	aj = m.G1
	ak = Fn529(m, l3, F, b+64, y, b+80, l2, j, aj+15604, y)
	a = m.M
	if ak < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn529(m, l3, F, b+64, u, b+80, l2, j, ae+15604, u)
	a = m.M
	if af < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, g, n, ab, ac, ad, o int32
	var y, d, ae, z, af, A, ag, p, ah, ai, aj, B, C, ak, e, q int32
	var al, am, an, ao, D, E, F, G, H, I, J, ap, K, aq, L, ar int32
	var as, c, N, at, j, au, av, aw, v, ax, ay, az, aA, aB, aC, aD int32
	var aE, O, P, f, Q, R, k, r, S, T, h, i, U, V, W, l int32
	var aF int64
	_, _ = ad, aj
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == w {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 39225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+98279, b)
	a = m.M
a:
	W = m.G1
	Fn393(m, W+39206, 3228, W+1936)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
k:
	q = 0
	if e == q {
		r = q
		goto c
	}
	al = m.G31
	if e == al {
		goto l
	}
	am = m.G30
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto q
	}
l:
	ao = m.G31
	E = base.B2i32(e == ao)
r:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if E == 0 {
		goto s
	}
	H = m.G30
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		h = H
		i = d
		goto f
	}
	J = m.G30
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	h = J
	i = d
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		l = h
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto b
t:
	ak = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	e = ak
	goto k
u:
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	ae = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if A == 0 {
		goto t
	}
	ag = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	e = ag
	goto k
i:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto g
j:
	u = 0
	Z = m.G1
	aa = Fn529(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+39225, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
		goto u
	}
	if l2 != 0 {
		d = g
		goto g
	}
	if g != 0 {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 39225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+98279, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
c:
	Fn373(m, r)
	a = m.M
	S = m.G1
	Fn393(m, S+39206, 3230, S+1936)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		l = q
		goto b
	}
	h = q
	i = T
	goto f
q:
	D = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= D {
		E = D
		goto r
	}
	r = e
	goto c
s:
	ap = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if L == 0 {
		goto x
	}
	ar = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	c = ar
y:
	N = 0
	if c == N {
		r = N
		goto c
	}
	at = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	au = m.G5
	if j != au {
		goto z
	}
	av = m.G5
	aw = m.G31
	if c != av {
		goto d
	}
	f = aw
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	if k == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	h = f
	i = d
	goto f
x:
	as = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	c = as
	goto y
d:
	P = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if P != 0 {
		f = P
		goto e
	}
	r = c
	goto c
z:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G35
	if v == ax {
		goto d
	}
	ay = m.G36
	if v != ay {
		goto A
	}
	az = m.G31
	if c == j {
		f = az
		goto e
	}
	goto d
A:
	aA = m.G17
	if v != aA {
		goto d
	}
	aB = m.G31
	if c == j {
		f = aB
		goto e
	}
	aC = m.G30
	aD = m.G31
	aE = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	if aE != 0 {
		goto B
	}
	O = aC
C:
	f = O
	goto e
B:
	O = aD
	goto C
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ae, b, af, t, u, D, v, ag, ah, h, n, ai, aj, ak, o int32
	var E, i, al, F, am, G, an, p, ao, ap, aq, H, I, ar, e, q int32
	var J, as, w, at, j, K, L, x, au, av, aw, y, N, c, ax, ay int32
	var O, P, Q, az, r, z, R, d, aA, S, aB, aC, A, T, aD, aE int32
	var aF, aG, B, U, V, W, X, Y, Z, f, g, aa, k, s, ab, ac int32
	var ad, l int32
	var aH int64
	_, _ = ak, aq
	C = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	af = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == C {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 22159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+98279, b)
	a = m.M
b:
	ad = m.G1
	Fn393(m, ad+22140, 4127, ad+1936)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	q = 0
	if e == q {
		f = q
		g = q
		goto a
	}
	J = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, as, w, at)
	a = m.M
	if j == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		c = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	c = j
i:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G21
	if ax != ay {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto r
	}
	d = c
d:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if S == 0 {
		goto s
	}
	aB = m.G1
	aC = m.Env.Py_EnterRecursiveCall(m, aB+15237)
	a = m.M
	if aC == 0 {
		goto t
	}
	f = d
	g = 0
a:
	Fn373(m, e)
	a = m.M
	Fn373(m, g)
	a = m.M
	Fn373(m, f)
	a = m.M
	aa = m.G1
	Fn393(m, aa+22140, 4129, aa+1936)
	a = m.M
	k = q
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		l = k
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
v:
	ar = m.Env.PyObject_GetAttr(m, i, F)
	a = m.M
	e = ar
	goto h
w:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	al = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[37])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if G == 0 {
		goto v
	}
	an = m.T0[G].(func(*base.Module, int32, int32) int32)(m, i, F)
	a = m.M
	e = an
	goto h
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	i = o
	goto e
g:
	v = 0
	ag = m.G1
	ah = Fn529(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, ag+22159, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < v {
		goto w
	}
	if l2 != 0 {
		i = h
		goto e
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 22159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+98279, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	x = 0
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, L, av)
	a = m.M
	if aw == x {
		f = x
		g = x
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	y = 0
	N = Fn415(m, w)
	a = m.M
	if N == y {
		f = y
		g = y
		goto a
	}
	c = N
	goto i
j:
	if 1073741823 < z {
		d = r
		goto d
	}
	R = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = r
	goto d
q:
	Q = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if Q != 0 {
		goto A
	}
	f = 0
	g = c
	goto a
r:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	r = c
	z = P
	goto j
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	r = Q
	z = az
	goto j
k:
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	k = V
	goto u
s:
	B = 0
	U = m.Env.PyObject_Call(m, e, d, B)
	a = m.M
	if U == B {
		f = d
		g = B
		goto a
	}
	V = U
	goto k
t:
	A = 0
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e, d, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		V = T
		goto k
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD != 0 {
		f = d
		g = A
		goto a
	}
	aE = m.G1
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+46857)
	a = m.M
	f = d
	g = A
	goto a
}
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn2170(m *base.Module, l0 int32) {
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
	if an != al+1032 {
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
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+787972+u<<2)+uint32(_consts[40]))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2220(m *base.Module, l0 int32) {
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
	if an != al+1052 {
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
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+787972+u<<2)+uint32(_consts[42]))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+98279, b)
	a = m.M
a:
	Y = m.G1
	Fn1958(m, Y+52038, 252, Y+1003)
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
	Fn1958(m, V+52038, l, V+1003)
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
	v = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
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
	ac = Fn2256(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, ab+52174, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 52174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, h+98279, b+32)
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
	E = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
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
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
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
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto g
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == 0 {
		goto b
	}
	af = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, af+51482, c, af+1003)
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
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[49])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	P = 0
	j = Fn1968(m, i, N, O, P)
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
	V = Fn2298(m, l0, j, b+12)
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
	m.Env.PyErr_SetString(m, an, al+64609)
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
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[46])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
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
	E = Fn1978(m, o)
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
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, j, z, q, A, r, ae, af, s, ag, ah, ai, k int32
	var aj, ak, al, t, B, C, am, u, an, f, D, l, ao, ap, aq, E int32
	var ar, as, at, F, c, au, G, av, H, aw, ax, d, n, I, ay, az int32
	var v, w, J, K, L, N, O, g, e, P, x, Q, R, S, T, U int32
	var V, W, h, o, X, Y, p, Z, aa, ab, i int32
	var aA int64
	_, _ = al, aq
	y = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ad = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == y {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 65094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+98279, b)
	a = m.M
a:
	ab = m.G1
	Fn1958(m, ab+65060, 771, ab+1003)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		i = h
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = h
	goto c
b:
	W = m.G1
	Fn1958(m, W+65060, 778, W+1003)
	a = m.M
	h = 0
	goto i
d:
	au = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if H == 0 {
		goto p
	}
	aw = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aw
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < n {
		goto j
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = m.G43
	if ay == az {
		goto s
	}
	O = b + 60
	g = d
	e = 0
	P = -2147483648
t:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Q = Fn1968(m, g, O, P, x)
	a = m.M
	if e == x {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if Q == 0 {
		goto b
	}
	h = Q
	goto i
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ar = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, E, as)
	a = m.M
	if at == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn1978(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto d
f:
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, am, u, an)
	a = m.M
	if f == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto f
m:
	s = 0
	ag = m.G1
	ah = Fn2256(m, l3, z, b+56, s, b+52, l2, j, ag+65094, s)
	a = m.M
	if ah < s {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+98279, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = 0
	ae = m.G1
	af = Fn2256(m, l3, z, b+56, r, b+52, l2, j, ae+65094, r)
	a = m.M
	if r <= af {
		goto f
	}
	goto h
p:
	ax = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = ax
	goto q
r:
	if 1073741823 < n {
		goto b
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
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
	O = b + 56
	g = v
	e = w
	P = 1
	goto t
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto e
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == 0 {
		goto b
	}
	Z = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, Z+39592, c, Z+1003)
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
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57])))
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
	m.Env.PyErr_SetString(m, ag, ae+64609)
	a = m.M
	c = u
	goto a
u:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[56])))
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
	S = Fn2298(m, l0, k, b+44)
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
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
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
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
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
	H = Fn1978(m, s)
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
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, n, b, aB, aC, L, aD, aE, aF, e, N, aG, aH, aI, o, aJ int32
	var aK, O, P, p, aL, Q, q, R, S, T, aM, f, B, c, aN, U int32
	var aO, C, V, D, W, X, E, F, Y, i, G, Z, aa, aP, aQ, aR int32
	var j, ab, ac, ad, ae, af, ag, r, ah, ai, s, aj, ak, al, l, am int32
	var aS, aT, aU, aV, k, aW, aX, an, H, I, ao, aY, aZ, ap, aq, a0 int32
	var t, ar, as, at, au, u, v, w, x, y, z, av, aw, g, h, ax int32
	var ay, d, J, a1, az, A, K int32
	_ = aI
	aA = m.G0
	n = aA - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto q
	case 1:
		goto r
	default:
		K = 0
	}
i:
	m.G0 = n + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	K = A
	goto i
a:
	J = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == J {
		A = J
		goto b
	}
	az = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, az+29334, d, az+1003)
	a = m.M
	A = J
	goto b
c:
	if g == 0 {
		d = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		d = h
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto a
j:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		g = x
		h = y
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		g = x
		h = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = x
	h = y
	goto c
e:
	if w == 0 {
		g = u
		h = v
		goto c
	}
	x = u
	y = v
	z = w
	goto j
k:
	u = 0
	v = at
	w = au
	goto e
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if s == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	al = 1158
	l = m.G1
	am = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	k = Fn1963(m, l+651220, am, aS, b, aT, aU, aV)
	a = m.M
	if k == am {
		at = al
		au = r
		goto k
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[61])))
	an = 0
	H = m.Env.PyObject_CallObject(m, aX, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = H
	if H == an {
		u = k
		v = al
		w = r
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		ap = I
		aq = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = aZ
	aq = aY
s:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	a0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = a0 + 1075
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = k
	goto i
d:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		A = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	A = af
	goto b
n:
	Z = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z != 0 {
		ag = Y
		r = i
		ah = Z
		ai = G
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		j = i
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn2008(m, aa, aQ)
	a = m.M
	if aR != 0 {
		goto t
	}
	at = 1161
	au = i
	goto k
h:
	aN = m.G20
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aN {
		goto u
	}
	if U <= f {
		j = c
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aO+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V < 1073741824 {
		X = V
		E = C
		goto o
	}
	F = C
p:
	ag = f + 1
	r = c
	ah = F
	ai = 0
	goto l
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if l2 != 0 {
		goto v
	}
	u = R
	v = 1158
	w = q
	goto e
q:
	aC = m.G5
	if l2 == aC {
		goto w
	}
	L = 1158
	if l2 == 0 {
		d = L
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+30419)
	a = m.M
	d = L
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = N + 91938
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, N+11032, n)
		a = m.M
		d = 1161
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = m.G20
	if o == aJ {
		goto x
	}
	aK = m.G21
	if o != aK {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		B = o
		c = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	B = o
	c = e
	goto h
y:
	p = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if p == 0 {
		d = 1161
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if Q != 0 {
		Y = -1
		i = p
		G = Q
		goto n
	}
	x = 0
	y = 1161
	z = p
	goto j
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		i = q
		G = T
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = S
	B = aM
	c = q
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
	F = E
	goto p
u:
	if U <= f {
		j = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		F = D
		goto p
	}
	X = W
	E = D
	goto o
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+98279, b)
	a = m.M
a:
	ab = m.G1
	Fn2586(m, ab+59256, 176, ab+1061)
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
	Fn2586(m, X+59256, 177, X+1061)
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
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[65])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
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
	E = Fn2589(m, t)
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
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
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
	af = Fn2696(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+59390, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+98279, b+32)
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
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+98279, b)
	a = m.M
a:
	ab = m.G1
	Fn2586(m, ab+45889, 179, ab+1061)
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
	Fn2586(m, X+45889, 180, X+1061)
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
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[67])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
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
	E = Fn2589(m, t)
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
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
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
	af = Fn2696(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+46013, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+98279, b+32)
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
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[68])))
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
	ap = Fn3205(m, l3, l1+l2<<2, b+64, b+76, z, t, ao+77963)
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
	n = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70])))
	if K < 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != 16 {
		goto i
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70]))) = N
	h = *(*int32)(unsafe.Add(a, uint32(L+797476+N<<2)+1716))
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
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	p = Fn3207(m, ax, aw+1690, ay, e, az, aA, aB)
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
	Fn3033(m, ak+77691, 508, ak+1449)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	f = ad
	goto c
e:
	Y = m.G1
	Fn3033(m, Y+77691, 508, Y+1449)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+98279, b)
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
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+98279, b)
	a = m.M
a:
	ad = m.G1
	Fn3033(m, ad+52189, 607, ad+1449)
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
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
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
	K = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[80])))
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
	Fn2999(m, o)
	a = m.M
	Fn2999(m, p)
	a = m.M
	Y = m.G1
	Fn3033(m, Y+52189, q, Y+1449)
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
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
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
	ah = Fn3205(m, l3, l1+l2<<2, b+64, b+76, l2, s, ag+52211)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 52211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+98279, b+32)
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
	J = Fn3040(m, u)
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
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		r = w
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	r = aH
	h = c
	goto c
v:
	aE = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	v = aE
	goto w
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn4528(m *base.Module) int32 {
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
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	s = Fn4539(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	t = Fn4539(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	u = Fn4539(m, b+36, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	v = Fn4539(m, b+32, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	aW = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aW
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	w = Fn4539(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	x = Fn4539(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	y = Fn4539(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	z = Fn4539(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	A = Fn4539(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	B = Fn4539(m, b+8, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))) = B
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
func Fn5093(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, g, K, L, N, O, P, Q, t, e, R, S, T int32
	var U, V, u, h, W, X, Y, Z, aa, ab, v, k, ac, ad, ae, af int32
	var ag, w, f, ah, ai, aj, ak, al, am, an, x, l, ao, ap, aq, ar int32
	var as, y, d, at, au, av, aw, ax, ay, az, aA, z, n, aB, aC, aD int32
	var aE, aF, A, i, aG, aH, aI, aJ, aK, aL, B, j, aM, aN, aO, aP int32
	var aQ, aR, C, o, aS, aT, aU, aV, aW, D, E, F, q, G, r, H int32
	var I, p int32
	var aX, aY int64
	J = m.G0
	b = J - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	g = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	t = Fn5107(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aX
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = base.I64_rotl(aY, int64(32))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	u = Fn5107(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	v = Fn5107(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	w = Fn5107(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	x = Fn5107(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	y = Fn5107(m, b+24, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	z = Fn5107(m, b+20, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	A = Fn5107(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	B = Fn5107(m, b+12, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	C = Fn5107(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	D = Fn5107(m, b+4, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 39144
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24710
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	J = c + 5792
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
	an = m.Env.PyErr_Format(m, am, c+98279, b)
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
	Fn5247(m, aa+39107, 177, aa+910)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+98279, b+32)
	a = m.M
	goto c
n:
	ap = m.G57
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn5295(m, aq)
	a = m.M
	L = m.G1
	Fn5247(m, L+39107, 187, L+910)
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
	ad = Fn5288(m, l3, l1+l2<<2, b+64, b+80, l2, q, ac+39144)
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
	J = c + 6863
	goto s
t:
	K = 2
	goto u
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+98279, b)
	a = m.M
a:
	ad = m.G1
	Fn5925(m, ad+80270, 132, ad+1863)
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
	Fn5925(m, aa+80270, 133, aa+1863)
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
	d = Fn5947(m, j, K, L)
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
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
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
	F = Fn5924(m, u)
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
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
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
	ah = Fn5967(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+81865, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+98279, b+32)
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
func Fn5995(m *base.Module) int32 {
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
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	p = Fn6000(m, b+28, b+32, J, K, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	q = Fn6000(m, b+24, b+32, S, T, U, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	aX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aX
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	r = Fn6000(m, b+20, b+32, ah, ai, aj, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	aY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = base.I64_rotl(aY, int64(32))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	s = Fn6000(m, b+16, b+32, ao, ap, aq, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	t = Fn6000(m, b+12, b+32, at, au, av, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a0
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	u = Fn6000(m, b+8, b+32, aH, aI, aJ, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	v = Fn6000(m, b+4, b+32, aS, aT, aU, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243]))) = v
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
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, an, b, E, F, u, v, G, w, H, x, I, ao, J, ap, K int32
	var aq, L, ar, N, y, O, f, P, z, as, g, at, au, av, h, Q int32
	var R, i, S, T, j, U, A, B, C, V, aw, W, ax, X, D, k int32
	var Y, l, n, ay, o, p, Z, aa, q, ab, ac, r, ad, ae, c, az int32
	var af, ag, ah, aA, aB, aC, s, ai, aj, t, ak, al, am, d int32
	var aD, aE int64
	_, _, _ = av, az, aC
	e = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == e {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 13557
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	af = c + 5792
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto s
	}
	ag = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto u
	}
	ah = c + 24710
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, c+98279, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	am = m.G1
	Fn6214(m, am+13532, 257, am+2050)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn6397(m, ay, l, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		d = o
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		d = o
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = o
	goto b
i:
	switch l2 + -1 {
	case 0:
		A = 0
		B = e
		goto m
	case 1:
		T = e
		goto n
	case 2:
		goto w
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	ao = m.G1
	J = 0
	ap = Fn6335(m, l3, l1+l2<<2, b+64, b+80, l2, u, ao+13557, J)
	a = m.M
	if ap < J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto x
	}
	aq = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < L {
		goto y
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = L + 1
y:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	y = N
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		z = O
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	z = f
z:
	if l2 != 0 {
		l = y
		n = z
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as != 0 {
		l = y
		n = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 13557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+98279, b+32)
	a = m.M
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		D = A
		goto F
	}
	aw = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < W {
		goto G
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = W + 1
G:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	D = X
F:
	if B != 0 {
		l = D
		n = B
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = D
	n = k
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	B = T
	goto m
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	T = i
	goto n
q:
	af = c + 6863
	goto r
s:
	ag = 1
	goto t
u:
	ah = c + 98896
	goto v
}
func Fn6431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aa, b, u, o, p, v, q, w, ab, x, ac, y, ad, z, ae int32
	var A, r, af, ag, B, ah, ai, aj, f, ak, al, am, g, C, D, h int32
	var E, s, t, F, an, G, ao, H, I, ap, J, aq, ar, d, as, K int32
	var at, i, L, N, O, P, au, j, Q, av, R, aw, ax, c, ay, S int32
	var T, U, az, aA, aB, k, V, W, l, X, Y, Z, e int32
	var aC, aD int64
	_, _, _ = am, ay, aB
	n = 0
	aa = m.G0
	b = aa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 40289
	ay = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	S = c + 5792
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto q
	}
	T = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto s
	}
	U = c + 24710
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, c+98279, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Z = m.G1
	Fn6214(m, Z+40225, 680, Z+2050)
	a = m.M
	e = 0
b:
	m.G0 = b + 96
	return e
f:
	as = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < K {
		goto u
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = K + 1
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	au = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		e = au
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	av = m.G5
	if 1073741823 < Q {
		e = av
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	aw = m.G5
	if R != 0 {
		e = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ax = m.G5
	e = ax
	goto b
h:
	switch l2 + -1 {
	case 0:
		s = n
		goto l
	case 1:
		goto v
	default:
		goto n
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	ab = m.G1
	x = 0
	ac = Fn6335(m, l3, l1+l2<<2, b+64, b+80, l2, o, ab+40289, x)
	a = m.M
	if ac < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y != 0 {
		r = y
		goto w
	}
	ad = m.G31
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < z {
		goto x
	}
	ae = m.G31
	*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
x:
	A = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	r = A
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		goto y
	}
	ag = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < B {
		goto z
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = B + 1
z:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
y:
	if l2 != 0 {
		d = r
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj != 0 {
		d = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 40289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, f+98279, b+32)
	a = m.M
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if s != 0 {
		I = s
		goto D
	}
	an = m.G31
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < G {
		goto E
	}
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(ao))) = G + 1
E:
	H = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
D:
	ap = m.G30
	J = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < J {
		goto F
	}
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(aq))) = J + 1
F:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	d = I
	goto f
v:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	s = h
	goto l
o:
	S = c + 6863
	goto p
q:
	T = 1
	goto r
s:
	U = c + 98896
	goto t
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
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
	m.Env.PyErr_SetString(m, Y, W+2995)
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
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[249])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn6896(m, l1, ad, 1)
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
	o = Fn6833(m, l1, Z, l2)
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
	Fn7096(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn6849(m, af, l2)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[248])))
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
	m.Env.PyErr_SetString(m, aR, aP+2995)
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
	ai = m.G67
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[250])))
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
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[250])))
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
	az = m.Env.PyErr_Format(m, ay, aw+42173, f+16)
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
	aF = m.Env.PyErr_Format(m, aE, aC+98628, f)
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
	aG = m.G68
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[248])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+64736)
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
	F = Fn6833(m, b, aS, l2)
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
	aX = Fn6849(m, aW, l2)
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
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[251])))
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
	aq = Fn7073(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ap+77963, A)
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
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253])))
	if L < 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ar != 16 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253]))) = O
	h = *(*int32)(unsafe.Add(a, uint32(N+825892+O<<2)+2500))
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
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	p = Fn7083(m, ay, ax+3890, az, e, aA, aB, aC)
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
	Fn6817(m, al+77943, 451, al+2180)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn6817(m, Z+77943, 451, Z+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+98279, b)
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
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = Fn7073(m, l3, l1+l2<<2, b+24, c, b+28, E, u, am+32804, 1)
	a = m.M
	if an < E {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = ao
s:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	if H < 1 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ap != 20 {
		goto h
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[259]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+825892+J<<2)+2536))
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
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	f = Fn6814(m, l+727648, 0, av, e, aw, ax, ay)
	a = m.M
	if f != 0 {
		goto x
	}
	w = e
	x = 553
i:
	aa = m.G1
	Fn6817(m, aa+32778, x, aa+2180)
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
	Fn6817(m, W+32778, 551, W+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+98279, b)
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
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[251])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+98279, b)
	a = m.M
a:
	ad = m.G1
	Fn6817(m, ad+81213, 557, ad+2180)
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
	Fn6817(m, aa+81213, 558, aa+2180)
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
	d = Fn6815(m, j, K, L)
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
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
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
	F = Fn6820(m, u)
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
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[261])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263])))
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
	ah = Fn7073(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+81865, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+98279, b+32)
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
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = Fn7073(m, l3, l1+l2<<2, b+24, c, b+28, E, u, am+32907, 1)
	a = m.M
	if an < E {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = ao
s:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	if H < 1 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ap != 20 {
		goto h
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+825892+J<<2)+2608))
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
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	f = Fn6814(m, l+727696, 8, av, e, aw, ax, ay)
	a = m.M
	if f != 0 {
		goto x
	}
	w = e
	x = 705
i:
	aa = m.G1
	Fn6817(m, aa+32881, x, aa+2180)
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
	Fn6817(m, W+32881, 703, W+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+98279, b)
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
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[251])))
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
	ap = Fn7073(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ao+77963, A)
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
	l = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[270])))
	if L < 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq != 72 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[270]))) = O
	n = *(*int32)(unsafe.Add(a, uint32(N+825892+O<<2)+2788))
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
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	p = Fn7083(m, ax, aw+3895, ay, e, az, aA, aB)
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
	Fn6817(m, al+77907, 761, al+2180)
	a = m.M
	j = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn6817(m, Z+77907, 761, Z+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+98279, b)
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
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[251])))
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
	aq = Fn7073(m, l3, l1+l2<<2, b+64, 0, b+76, z, t, ap+77963, A)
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
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[273])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	if L < 1 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ar != 16 {
		goto i
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274]))) = O
	h = *(*int32)(unsafe.Add(a, uint32(N+825892+O<<2)+2860))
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
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	p = Fn7083(m, ay, ax+3897, az, e, aA, aB, aC)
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
	Fn6817(m, al+77623, 843, al+2180)
	a = m.M
	k = s
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = ae
	goto c
e:
	Z = m.G1
	Fn6817(m, Z+77623, 843, Z+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+98279, b)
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
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[277])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 42371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, v+98279, b)
	a = m.M
a:
	ai = m.G1
	Fn7320(m, ai+42363, 33, ai+2004)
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
	Fn7310(m, I)
	a = m.M
	Fn7310(m, H)
	a = m.M
	Fn7310(m, K)
	a = m.M
	Fn7310(m, G)
	a = m.M
	ab = m.G1
	Fn7320(m, ab+42363, J, ab+2004)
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[279])))
	i = Fn7369(m, aw)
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
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[280])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[278])))
	c = Fn7369(m, ar)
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
	am = Fn7360(m, l3, l1+l2<<2, b+64, b+76, l2, D, al+42371)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, t+98279, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[281])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[282])))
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
func Fn7635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, t, A, ai, u, aj, g, B, n, ak, al, am, C, D, E, an int32
	var ao, ap, F, c, aq, G, ar, H, as, at, d, o, I, au, av, v int32
	var w, J, K, L, N, h, f, O, P, aw, ax, Q, R, S, T, U int32
	var V, W, X, i, p, Y, Z, aa, j int32
	var ay int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+98279, b)
	a = m.M
a:
	aa = m.G1
	Fn7465(m, aa+56272, 340, aa+1473)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn7465(m, X+56272, 341, X+1473)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[286])))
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
	O = b + 68
	P = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	Q = 0
	R = Fn7449(m, h, O, P, Q)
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
	F = Fn7466(m, u)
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	t = l
	goto f
h:
	s = 0
	ad = m.G1
	ae = Fn7598(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, ad+56276, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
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
	O = b + 64
	P = 3
	goto s
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+98279, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn7465(m, ac+64892, 482, ac+1473)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+98279, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn7651(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	y = 0
	aj = m.G1
	ak = Fn7598(m, l3, F, b+64, y, b+80, l2, j, aj+64906, y)
	a = m.M
	if ak < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn7598(m, l3, F, b+64, u, b+80, l2, j, ae+64906, u)
	a = m.M
	if af < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, n, aw, o, F, c, g, G, ax, ay, az, H, aA, aB, I, J int32
	var K, p, L, aC, N, b, q, t, f, aD, aE, O, aF, u, P, v int32
	var Q, R, w, x, S, T, aG, aH, aI, U, V, y, W, r, X, Y int32
	var Z, aJ, z, aK, k, aa, ab, aL, aM, aN, ac, d, A, ad, ae, af int32
	var ag, aO, aP, aQ, aR, e, ah, ai, aS, B, aT, aU, aj, ak, s, C int32
	var D, h, i, j, al, am, an, ao, ap, aq, ar, as, E, aV, at, l int32
	var au int32
	_ = az
	av = m.G0
	n = av - 16
	m.G0 = n
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aw != 0 {
		au = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
	c = m.Env.PyList_New(m, F)
	a = m.M
	if c == F {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g != 0 {
		goto u
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 91938
	ax = m.G27
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, G+11032, n)
	a = m.M
	s = 0
d:
	C = s
	D = 0
h:
	h = 0
	i = C
	j = D
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	E = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aV == E {
		l = E
		goto b
	}
	at = m.G1
	Fn7908(m)
	a = m.M
	Fn7806(m, at+29334, 90, at+1614)
	a = m.M
	l = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7818(m, l0)
	a = m.M
	au = l
t:
	m.G0 = n + 16
	return au
u:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = m.G20
	if H == aA {
		goto v
	}
	aB = m.G21
	if H != aB {
		goto w
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I <= 1073741823 {
		goto x
	}
	b = g
	q = 0
	t = 0
k:
	f = t
l:
	if q != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = m.G20
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aD != aE {
		goto z
	}
	if O <= f {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P < 1073741824 {
		R = P
		w = u
		goto m
	}
	x = u
n:
	y = f + 1
	W = x
A:
	r = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	if r == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Z = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[290])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, z, aK)
	a = m.M
	if k == 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	d = k
o:
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	if af == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto p
	}
	aO = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	e = aO
q:
	if e != 0 {
		goto C
	}
	h = d
	i = b
	j = 0
	goto i
w:
	K = 0
	p = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if p != 0 {
		goto D
	}
	C = 0
	D = K
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	J = 0
	b = g
	q = J
	t = J
	goto k
D:
	L = 0
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if N == L {
		h = L
		i = p
		j = K
		goto i
	}
	b = p
	q = N
	t = -1
	goto k
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		l = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = c
	goto b
y:
	S = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		y = f
		W = S
		goto A
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto c
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn7829(m, T, aH)
	a = m.M
	if aI == 0 {
		s = b
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
	x = w
	goto n
z:
	if O <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		x = v
		goto n
	}
	R = Q
	w = v
	goto m
B:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto E
	}
	aL = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, ab, aM)
	a = m.M
	if aN == 0 {
		s = b
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ac = Fn7809(m, z)
	a = m.M
	if ac == 0 {
		s = b
		goto d
	}
	d = ac
	goto o
p:
	if ae == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aP != 0 {
		aQ = Fn7899(m, d, A)
		a = m.M
		e = aQ
		goto q
	}
F:
	aR = Fn7900(m, d, A)
	a = m.M
	e = aR
	goto q
C:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(aS <= B) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
		aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(aT+B<<2))) = e
		f = y
		goto l
	}
	aU = m.Env.PyList_Append(m, c, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if aU == 0 {
		f = y
		goto l
	}
	C = b
	D = e
	goto h
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, l, b, aF, aG, y, aH, aI, aJ, f, O, aK, aL, aM, n, aN int32
	var aO, P, Q, z, o, R, aP, S, p, A, T, U, aQ, g, B, d int32
	var aR, V, aS, C, W, D, X, Y, E, F, Z, i, G, aa, ab, aT int32
	var aU, aV, ac, ad, h, ae, q, af, ag, ah, aW, H, aX, k, ai, aj int32
	var aY, aZ, a0, ak, c, I, al, am, an, ao, a1, a2, a3, a4, e, ap int32
	var aq, ar, as, at, au, r, av, aw, j, ax, ay, az, aA, aB, s, J int32
	var K, t, aC, u, v, w, L, a5, aD, x, N int32
	_ = aM
	aE = m.G0
	l = aE - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto u
	case 1:
		goto v
	default:
		N = 0
	}
j:
	m.G0 = l + 16
	return N
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7818(m, l0)
	a = m.M
	N = x
	goto j
b:
	Fn7785(m, w)
	a = m.M
	Fn7785(m, u)
	a = m.M
	Fn7785(m, v)
	a = m.M
	L = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == L {
		x = L
		goto a
	}
	aD = m.G1
	Fn7908(m)
	a = m.M
	Fn7806(m, aD+29334, 93, aD+1614)
	a = m.M
	x = L
	goto a
c:
	aC = 0
	u = aC
	v = t
	w = aC
	goto b
f:
	u = 0
	v = J
	w = K
	goto b
d:
	J = 0
	K = s
	goto f
e:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		x = az
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	x = aB
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	if q == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ah = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[290])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[291])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	c = k
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	an = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if an == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto n
	}
	a1 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = a1
o:
	if e != 0 {
		goto y
	}
	u = c
	v = 0
	w = h
	goto b
p:
	aa = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aa != 0 {
		ac = Z
		ad = aa
		h = i
		ae = G
		goto l
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		j = i
		goto e
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn7829(m, ab, aU)
	a = m.M
	if aV != 0 {
		goto w
	}
	s = i
	goto d
h:
	aR = m.G20
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != aR {
		goto z
	}
	if V <= g {
		j = d
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aS+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		Y = W
		E = C
		goto q
	}
	F = C
r:
	ac = g + 1
	ad = F
	h = d
	ae = 0
	goto l
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l2 == A {
		J = A
		K = p
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		Z = T
		i = p
		G = U
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = T
	B = aQ
	d = p
	goto h
u:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	y = 0
	if l2 == y {
		t = y
		goto c
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+30419)
	a = m.M
	t = y
	goto c
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = O + 91938
		aK = m.G27
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, O+11032, l)
		a = m.M
		t = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = m.G20
	if n == aN {
		goto B
	}
	aO = m.G21
	if n != aO {
		goto C
	}
B:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		g = P
		B = n
		d = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	g = P
	B = n
	d = f
	goto h
C:
	z = 0
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == z {
		t = z
		goto c
	}
	R = 0
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if S == R {
		u = R
		v = z
		w = o
		goto b
	}
	Z = -1
	i = o
	G = S
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto r
z:
	if V <= g {
		j = d
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto r
	}
	Y = X
	E = D
	goto q
x:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto D
	}
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, aj, aZ)
	a = m.M
	if a0 == 0 {
		s = h
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ak = Fn7809(m, H)
	a = m.M
	if ak == 0 {
		s = h
		goto d
	}
	c = ak
	goto m
n:
	if am == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a2 != 0 {
		a3 = Fn7899(m, c, I)
		a = m.M
		e = a3
		goto o
	}
E:
	a4 = Fn7900(m, c, I)
	a = m.M
	e = a4
	goto o
y:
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
	ar = m.Env.PyObject_Size(m, e)
	a = m.M
	if ar == -1 {
		J = e
		K = h
		goto f
	}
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
	au = m.Env.PyLong_FromSsize_t(m, ar)
	a = m.M
	if au == 0 {
		s = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = au
	goto j
}
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+98679, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+98679, c+16)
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
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, r, s, z, ah, ai, f, l, aj, ak, al, n, A int32
	var g, am, B, an, C, ao, o, ap, aq, ar, D, E, as, c, h, at int32
	var F, au, G, av, aw, H, I, ax, t, J, e, K, L, ay, N, az int32
	var O, aA, aB, d, P, Q, aC, R, aD, S, aE, aF, T, U, aG, u int32
	var V, W, X, Y, Z, aH, aI, aJ, v, w, x, i, j, aa, ab, p int32
	var q, ac, ad, ae, k int32
	var aK int64
	_, _ = al, ar
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == y {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+98279, b)
	a = m.M
a:
	ae = m.G1
	Fn8378(m, ae+58394, 205, ae+1789)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	h = 0
	if c == h {
		i = h
		j = h
		goto c
	}
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[294])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if G == 0 {
		goto q
	}
	av = m.G1
	aw = m.Env.Py_EnterRecursiveCall(m, av+15237)
	a = m.M
	if aw != 0 {
		v = c
		goto h
	}
	H = 0
	I = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, F, H)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I != 0 {
		e = I
		goto i
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		i = c
		j = H
		goto c
	}
	Z = c
r:
	aH = m.G1
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+46857)
	a = m.M
	v = Z
h:
	w = v
	x = 0
j:
	i = w
	j = x
c:
	Fn8364(m, i)
	a = m.M
	Fn8364(m, j)
	a = m.M
	aa = m.G1
	Fn8378(m, aa+58394, 212, aa+1789)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		k = h
		goto b
	}
	p = ab
	q = h
s:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		k = q
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto b
t:
	as = m.Env.PyObject_GetAttr(m, g, B)
	a = m.M
	c = as
	goto g
u:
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
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto t
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, g, B)
	a = m.M
	c = ao
	goto g
e:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
f:
	ah = m.G1
	ai = Fn8419(m, l3, l1+l2<<2, b+64, b+76, l2, r, ah+58411)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto u
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+98279, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[293])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == 0 {
		goto x
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aA
y:
	if d != 0 {
		goto z
	}
	i = 0
	j = e
	goto c
q:
	t = 0
	J = m.Env.PyObject_Call(m, c, F, t)
	a = m.M
	if J == t {
		w = c
		x = t
		goto j
	}
	e = J
	goto i
x:
	aB = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aB
	goto y
z:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[295])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	if S == 0 {
		goto A
	}
	aE = m.G1
	aF = m.Env.Py_EnterRecursiveCall(m, aE+15237)
	a = m.M
	if aF != 0 {
		v = d
		goto h
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		W = U
		goto m
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		Z = d
		goto r
	}
	i = d
	j = T
	goto c
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	p = g
	q = W
	goto s
A:
	u = 0
	V = m.Env.PyObject_Call(m, d, R, u)
	a = m.M
	if V == u {
		w = d
		x = u
		goto j
	}
	W = V
	goto m
}
func Fn8939(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, T, U, z, V, W, X, Y, p, A, Z, aa, q, B, r, ab int32
	var c, ac, ad, ae, af, ag, j, C, D, ah, ai, aj, E, ak, al, k int32
	var s, F, G, H, I, J, g, l, t, am, an, ao, u, ap, v, aq int32
	var K, ar, w, L, x, as, d, at, au, av, aw, ax, n, N, O, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, P, aI, aJ, aK, aL, aM, aN int32
	var aO, Q, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, o, R, S int32
	var b, aZ, a0, a1, y int32
	var a2, a3, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G35
	if f != T {
		goto h
	}
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = m.G35
	if z != V {
		goto i
	}
	W = m.G5
	a2 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	a3 = *(*float64)(unsafe.Add(a, uint32(W)+8))
	if base.F64_eq(a2, a3) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(y != 0)
b:
	return 0
j:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	y = a0 - a1
	goto d
a:
	return b
c:
	aT = m.G5
	e = m.Env.PyObject_RichCompare(m, l0, aT, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	ah = m.G36
	if f != ah {
		goto l
	}
	ai = m.G5
	if l0 == ai {
		goto b
	}
	aj = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = m.G36
	if E != ak {
		goto m
	}
	al = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if k != s {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	X = m.G36
	if z != X {
		goto c
	}
	Y = m.G5
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 15 < uint32(p) {
		goto q
	}
	A = 1
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(aa*(A-p&3))) != 0 {
		goto b
	}
	b = A
	goto a
q:
	q = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = q
		goto a
	}
	B = p & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	r = 1
	if uint32(r) < uint32(B) {
		b = r
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = r
		goto a
	}
s:
	ab = m.G5
	c = m.Env.PyObject_RichCompare(m, l0, ab, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if B == 0 {
		b = q
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = q
		goto a
	}
	goto s
t:
	ac = m.G31
	if c == ac {
		goto e
	}
	ad = m.G30
	if c == ad {
		goto e
	}
	ae = m.G5
	if c != ae {
		goto u
	}
e:
	af = m.G31
	j = base.B2i32(c == af)
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		b = j
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ag
	goto v
l:
	ay = m.G17
	if f != ay {
		goto w
	}
	az = m.G5
	if l0 == az {
		goto b
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = m.G17
	if aB != aC {
		goto c
	}
	aD = m.G5
	aE = m.Env.PyUnicode_Equal(m, l0, aD)
	a = m.M
	return base.B2i32(aE == 0)
m:
	ap = m.G35
	if E != ap {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = m.G5
	i = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	if 15 < uint32(v) {
		goto x
	}
	K = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ar*(K-v&3))) != 0 {
		b = K
		goto a
	}
	goto b
n:
	F = 3
	G = k & F
	if G != s&F {
		return 1
	}
	H = 1
	I = 3
	J = int32(uint32(k) >> (uint(I) % 32))
	if base.B2i32(J-int32(uint32(s)>>(uint(I)%32)) != 0)&base.B2i32(G != H) != 0 {
		b = H
		goto a
	}
	g = J
	goto o
p:
	if g == 1 {
		goto j
	}
	l = g<<2 + 8
	t = g
y:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+l)))
	u = an - ao
	if uint32(t) < 2 {
		y = u
		goto d
	}
	if u == 0 {
		l = l + -4
		t = t + -1
		goto y
	}
	y = u
	goto d
x:
	w = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = w
		goto a
	}
	L = v & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	x = 1
	if uint32(x) < uint32(L) {
		b = x
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = x
		goto a
	}
A:
	as = m.G5
	d = m.Env.PyObject_RichCompare(m, l0, as, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if L == 0 {
		b = w
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = w
		goto a
	}
	goto A
B:
	at = m.G31
	if d == at {
		goto f
	}
	au = m.G30
	if d == au {
		goto f
	}
	av = m.G5
	if d != av {
		goto C
	}
f:
	aw = m.G31
	n = base.B2i32(d == aw)
D:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		b = n
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return n
C:
	ax = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = ax
	goto D
w:
	aF = m.G37
	if f != aF {
		goto E
	}
	aG = m.G5
	if l0 == aG {
		goto b
	}
	aH = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = m.G37
	if P != aI {
		goto F
	}
	aJ = Fn8940(m, l0)
	a = m.M
	return aJ
E:
	aM = m.G38
	if f != aM {
		goto c
	}
	aN = m.G5
	if l0 == aN {
		goto b
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = m.G38
	if Q != aP {
		goto G
	}
	aQ = Fn8942(m, l0)
	a = m.M
	return aQ
F:
	aK = m.G38
	if P != aK {
		goto c
	}
	aL = Fn8941(m, l0)
	a = m.M
	return aL
G:
	aR = m.G37
	if Q != aR {
		goto c
	}
	aS = Fn8943(m, l0)
	a = m.M
	return aS
k:
	aU = m.G31
	if e == aU {
		goto g
	}
	aV = m.G30
	if e == aV {
		goto g
	}
	aW = m.G5
	if e != aW {
		goto H
	}
g:
	aX = m.G31
	o = base.B2i32(e == aX)
I:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = o
	goto a
H:
	aY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aY
	goto I
}
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var g, B, n, C, al, D, E, o, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, h, q, r, s, t, ar, c, as, O int32
	var u, P, Q, R, S, T, U, i, V, W, X, Y, Z, aa, e, v int32
	var ab, ac, j int32
	var at, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+98279, b)
	a = m.M
a:
	L = m.G1
	Fn9098(m, L+43613, 218, L+1671)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	V = m.G1
	Fn9098(m, V+43613, 218, V+1671)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		e = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	Y = 0
	if X != 0 {
		e = Y
		goto b
	}
	Z = i
	aa = Y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 5158
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		e = c
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		Z = d
		aa = c
		goto h
	}
	e = c
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		i = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	i = K
	goto d
s:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	B = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[297])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[298])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 104 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[298]))) = E
	o = *(*int32)(unsafe.Add(a, uint32(D+847252+E<<2)+1176))
	base.MemoryFill(m, o, int32(0), int32(104))
	am = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto i
f:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	ag = m.G1
	ah = Fn9184(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+43641)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+98279, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn9973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, b, W, p, q, u, r, X, Y, g, k, Z, aa, ab, l int32
	var v, d, w, x, ac, ad, e, y, z, ae, A, B, C, n, af, ag int32
	var ah, D, E, ai, F, aj, G, ak, al, c, am, j, an, ao, ap, s int32
	var aq, ar, as, at, au, av, aw, ax, H, I, J, K, L, N, h, O int32
	var P, f, Q, R, i, S, T, U, o int32
	var ay int64
	_, _ = ab, ah
	t = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	W = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == t {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 11235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+98279, b)
	a = m.M
a:
	U = m.G1
	Fn9771(m, U+11212, 1017, U+2156)
	a = m.M
	o = 0
h:
	m.G0 = b + 64
	return o
d:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		o = i
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		o = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = i
	goto h
b:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		i = f
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = f
	goto d
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		f = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = h
	goto b
e:
	N = m.G1
	Fn9771(m, N+11212, 1019, N+2156)
	a = m.M
	f = 0
	goto b
f:
	J = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if J != 0 {
		h = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	I = m.G1
	Fn9771(m, I+11212, 1018, I+2156)
	a = m.M
	i = 0
	goto d
o:
	ai = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[307])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if G == 0 {
		goto p
	}
	ak = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = ak
q:
	if c == 0 {
		goto e
	}
	am = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[308])))
	an = m.G5
	if j != an {
		goto r
	}
	ao = m.G5
	ap = m.G31
	if c != ao {
		goto f
	}
	h = ap
	goto c
s:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
t:
	x = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ad, b+56, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto n
	}
	ae = m.G5
	if e != ae {
		goto o
	}
	A = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		f = A
		goto b
	}
	C = m.G30
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	f = C
	goto b
i:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = l
	goto g
j:
	r = 0
	X = m.G1
	Y = Fn9873(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, X+11235, r)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < r {
		goto s
	}
	if l2 != 0 {
		d = g
		goto g
	}
	if g != 0 {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+98279, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto j
p:
	al = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = al
	goto q
r:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G35
	if s == aq {
		goto f
	}
	ar = m.G36
	if s != ar {
		goto v
	}
	as = m.G31
	if c == j {
		h = as
		goto c
	}
	goto f
v:
	at = m.G17
	if s != at {
		goto f
	}
	au = m.G31
	if c == j {
		h = au
		goto c
	}
	av = m.G30
	aw = m.G31
	ax = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	if ax != 0 {
		goto w
	}
	H = av
x:
	h = H
	goto c
w:
	H = aw
	goto x
}
