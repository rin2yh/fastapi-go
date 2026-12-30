//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129"
	"unsafe"
)

func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, c, u, av, l, H, v, I, w, J, x, K, y, L int32
	var aw, ax, z, N, A, O, B, P, C, Q, n, ay, az, aA, aB, aC int32
	var R, S, D, T, E, aD, U, V, F, d, e, aE, aF, aG, aH, W int32
	var X, f, g, h, i, G, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var j, o, aI, aJ, aK, p, ai, aj, q, ak, al, r, am, an, s, ao int32
	var ap, aq, ar, as, k int32
	var at, aL, aM int64
	_, _ = aA, aK
	t = 0
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == t {
		k = t
		goto c
	}
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aL = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto d
	}
	if l == 0 {
		goto m
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104287, b)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = m.G1
	Fn269(m, as+73588, 123, as+2151)
	a = m.M
	k = t
c:
	m.G0 = b + 112
	return k
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104287, b+32)
	a = m.M
	goto d
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = Fn411(m, l0, f, g, h, i, c)
	a = m.M
	if f == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ag {
		k = G
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		k = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	goto c
r:
	R = 0
	S = (R - l2) & 3
	if S == R {
		F = l2
		goto x
	}
	D = b + 96 + l2<<2
	T = S
	E = l2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = E
		goto a
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		D = D + 4
		T = V
		E = U
		goto y
	}
	F = U
x:
	if uint32(l2+-1) < 3 {
		goto b
	}
	d = b + 96 + F<<2
	e = F
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aF != 0 {
		goto A
	}
	j = e + 1
	goto a
s:
	aB = m.G1
	aC = Fn401(m, l3, H, b+64, c, b+96, l2, l, aB+73820, 1)
	a = m.M
	if aC < 0 {
		goto d
	}
	goto r
m:
	if l2 != 4 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aw = m.G1
	ax = Fn401(m, l3, H, b+64, c, b+96, l2, l, aw+73820, 1)
	a = m.M
	if ax < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto r
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto o
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto p
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aH == 0 {
		goto w
	}
	W = 4
	X = e + W
	if X != W {
		d = d + 16
		e = X
		goto z
	}
	goto b
	goto b
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 72368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104287, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn868(m, an+72349, 432, an+2649)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 72368
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+96090, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1038(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 72368
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104287, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 72368
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+96090, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1009(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+72368)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G10
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 70770
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104287, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn868(m, an+70751, 681, an+2649)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 70770
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+96090, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1055(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 70770
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104287, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 70770
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+96090, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1009(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+70770)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G10
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 71477
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104287, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn868(m, an+71458, 826, an+2649)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 71477
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+96090, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1059(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 71477
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104287, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 71477
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+96090, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1009(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+71477)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G10
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, az, b, aA, x, y, K, z, aB, aC, n, r, aD, aE, aF, s int32
	var L, e, A, d, N, aG, aH, O, P, Q, t, aI, aJ, aK, R, S int32
	var T, u, aL, U, B, c, v, f, j, aM, aN, V, aO, C, W, D int32
	var X, E, Y, F, Z, aa, aP, aQ, aR, ab, ac, ad, ae, G, k, H int32
	var af, ag, ah, ai, aj, ak, aS, aT, aU, aV, g, aW, I, aX, aY, al int32
	var am, o, p, an, ao, h, i, ap, aq, ar, as, at, au, av, l, w int32
	var aw, ax, ay, q int32
	var aZ int64
	_, _ = aF, aK
	J = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aA = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == J {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 18896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104287, b)
	a = m.M
a:
	ay = m.G1
	Fn1817(m, ay+18776, 455, ay+1609)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = l
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
d:
	av = m.G1
	Fn1817(m, av+18776, 456, av+1609)
	a = m.M
	l = A
	goto c
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if h == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
h:
	f = 0
	j = B
n:
	if v != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G32
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM != aN {
		goto z
	}
	if V <= j {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aO+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		E = C
		Y = W
		goto o
	}
	F = C
p:
	k = F
	H = j + 1
A:
	if f == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto q
	}
	aS = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	g = aS
r:
	if g != 0 {
		goto B
	}
	o = k
	p = 0
s:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = c
		i = p
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = c
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = c
	i = p
	goto b
C:
	T = 0
	u = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if u != 0 {
		goto D
	}
	h = 0
	i = T
	goto b
E:
	if n == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
j:
	A = 0
	d = m.Env.PyList_New(m, A)
	a = m.M
	if d == A {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G32
	if N == aG {
		goto F
	}
	aH = m.G31
	if N != aH {
		goto C
	}
F:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		B = O
		c = e
		v = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	Q = 0
	B = Q
	c = e
	v = Q
	goto h
k:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	e = s
	goto j
l:
	z = 0
	aB = m.G1
	aC = Fn1956(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, aB+18896, z)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC < z {
		goto E
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 18896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104287, b+32)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
D:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if U == 0 {
		h = u
		i = T
		goto b
	}
	B = -1
	c = u
	v = U
	goto h
t:
	o = k
	p = g
	goto s
I:
	G = 0
	if f == G {
		h = c
		i = G
		goto b
	}
	o = f
	p = G
	goto s
f:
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
	if f != 0 {
		goto J
	}
	l = d
	goto c
y:
	Z = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if Z != 0 {
		k = Z
		H = j
		goto A
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto f
	}
	aP = m.G23
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn1842(m, aa, aQ)
	a = m.M
	if aR == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto p
z:
	if V <= j {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto p
	}
	E = D
	Y = X
	goto o
J:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ad <= 1073741823) {
		l = d
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto c
q:
	if ai == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aT != 0 {
		aU = Fn1821(m, e, k)
		a = m.M
		g = aU
		goto r
	}
K:
	aV = Fn1822(m, e, k)
	a = m.M
	g = aV
	goto r
B:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(aW <= I) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
		aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(aX+I<<2))) = g
		f = k
		j = H
		goto n
	}
	aY = m.Env.PyList_Append(m, d, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if aY == 0 {
		f = k
		j = H
		goto n
	}
	goto t
	goto t
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, F, aq, o, G, u, H, v, I, w, ar, as, x, J, y int32
	var K, p, at, au, av, z, aw, ax, L, A, B, N, ay, O, P, C int32
	var e, f, az, aA, aB, aC, Q, c, i, q, aD, d, R, D, aE, aF int32
	var j, S, T, E, aG, g, U, V, W, h, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, k, ag, ah, ai, aj, l, r, aH, aI, aJ, s, ak, al int32
	var t, am, an, ao, n int32
	var aK int64
	_, _ = av, aJ
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+104287, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ao = m.G1
	Fn1817(m, ao+89551, 473, ao+1609)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+104287, b+32)
	a = m.M
	goto b
u:
	l = e + 2
	goto a
v:
	l = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = m.G11
	d = Fn1810(m, aD, b+60, -2147483647, q)
	a = m.M
	if d == q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
w:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), D)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		h = D
		goto l
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = m.G11
	g = Fn1810(m, aG, b+60, -2147483647, E)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		h = E
		goto l
	}
	W = m.Env.PyObject_RichCompare(m, d, g, int32(2))
	a = m.M
	if W != 0 {
		goto x
	}
	h = g
l:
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
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ab = m.G1
	Fn1817(m, ab+89551, 474, ab+1609)
	a = m.M
	k = q
y:
	if i == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if c == 0 {
		n = k
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		n = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	goto d
o:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
A:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if ay == 0 {
		l = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto A
	}
	C = O
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = C
	f = b + 72 + C<<2
B:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		l = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aA != 0 {
		goto C
	}
	l = e + 1
	goto a
r:
	z = 0
	aw = m.G1
	ax = Fn1956(m, l3, G, b+56, z, b+72, l2, o, aw+90028, z)
	a = m.M
	if ax < z {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ar = m.G1
	as = Fn1956(m, l3, G, b+56, w, b+72, l2, o, ar+90028, w)
	a = m.M
	if as < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
C:
	aB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aB == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aC == 0 {
		goto v
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto B
	}
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	k = W
	goto y
}
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, k, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, l, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var f, g, aw, ax, ay, az, N, aA, c, e, O, aB, aC, d, P, Q int32
	var n, aD, aE, aF, aG, R, S, T, U, V, W, aH, aI, X, Y, Z int32
	var aa, ab, h, ac, o, ad, ae, p, af, ag, i, q, aJ, aK, aL, r int32
	var ah, ai, s, aj, ak, al, j int32
	var aM int64
	_, _ = as, aL
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50017
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104287, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	al = m.G1
	Fn1817(m, al+49988, 615, al+1609)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104287, b+32)
	a = m.M
	goto c
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
f:
	aA = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == e {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	n = 617
	if d == 0 {
		h = n
		goto b
	}
	aD = m.G9
	if d == aD {
		goto l
	}
	aE = m.G10
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto x
	}
l:
	aG = m.G9
	S = base.B2i32(d == aG)
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if S == 0 {
		goto z
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	if c != 0 {
		o = e
		goto h
	}
	p = e
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = p
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto e
n:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
D:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		i = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto D
	}
	B = K
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = B
	g = b + 72 + B<<2
E:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto F
	}
	i = f + 1
	goto a
q:
	y = 0
	at = m.G1
	au = Fn1956(m, l3, D, b+56, y, b+72, l2, k, at+50017, y)
	a = m.M
	if au < y {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn1956(m, l3, D, b+56, v, b+72, l2, k, ao+50017, v)
	a = m.M
	if ap < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto u
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto E
	}
	goto f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if e == 0 {
		j = o
		goto e
	}
	p = o
	goto B
b:
	ac = m.G1
	Fn1817(m, ac+49988, h, ac+1609)
	a = m.M
	o = 0
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto b
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if X != 0 {
		o = X
		goto h
	}
	h = 619
	goto b
x:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto K
	}
	S = R
	goto y
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, v, w, E, au, av, f, q, aw, ax, ay, r, F int32
	var c, az, aA, G, H, s, aB, aC, aD, I, J, K, aE, x, aF, l int32
	var L, N, aG, aH, aI, O, d, aJ, P, aK, Q, aL, aM, e, t, R int32
	var aN, aO, i, g, S, T, U, V, aP, W, y, aQ, X, Y, h, n int32
	var o, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var j, an, ao, z, ap, A, aR, B, C, u, aq, ar, k int32
	var aS int64
	_, _ = ay, aD
	D = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == D {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+104287, b)
	a = m.M
b:
	ar = m.G1
	Fn2089(m, ar+29914, 455, ar+1200)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
j:
	if 1073741823 < C {
		k = u
		goto c
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	if aq != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = u
	goto c
r:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aE, x, aF)
	a = m.M
	if l == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	d = l
k:
	aJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[19])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Q == 0 {
		goto t
	}
	aL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = aL
u:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto v
	}
	if 1073741823 < t {
		goto l
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G21
	if aN != aO {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aP = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	if W == 0 {
		goto z
	}
	Y = b + 56
	h = W
	n = i
	o = g
	Z = 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
B:
	p = m.Env.PyObject_Vectorcall(m, n, Y, Z, h)
	a = m.M
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if p == 0 {
		goto a
	}
	ah = 0
	Fn2126(m, p, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		z = p
		goto f
	}
a:
	ap = m.G1
	Fn2089(m, ap+29914, 464, ap+1200)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A != 0 {
		goto C
	}
	k = 0
	goto c
D:
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if aA == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		k = c
		goto c
	}
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	B = c
	C = H
	u = c
	goto j
h:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	au = m.G1
	av = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, v, au+29937)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < 0 {
		goto D
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 29937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+104287, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto G
	}
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	O = Fn2092(m, x)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto k
t:
	aM = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	e = aM
	goto u
f:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
d:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto a
	}
	z = j
	goto f
H:
	j = e
	goto d
v:
	if 1073741823 < t {
		goto a
	}
	am = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		z = d
		goto f
	}
	goto a
z:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak <= 1073741823 {
		goto I
	}
	j = i
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	if X == y {
		goto H
	}
	Y = b + 60
	h = X
	n = e
	o = y
	Z = -2147483648
	goto A
I:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = i
	goto d
C:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	C = aR
	u = 0
	goto j
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, c, ap, t, u, A, v, B, w, aq, ar, C, as, D, at int32
	var E, d, F, au, G, av, H, e, I, aw, J, ax, K, f, ay, x int32
	var az, y, aA, aB, aC, aD, g, aE, aF, aG, L, h, aH, aI, aJ, i int32
	var N, aK, aL, aM, aN, aO, j, O, P, k, Q, R, l, S, T, n int32
	var U, V, o, W, X, p, Y, Z, aa, aP, ab, aQ, q, ac, ad, r int32
	var ae, af, ag, ah, ai, aj, ak, al, am, aR, an, aS, aT, s int32
	var z, aU, aV, aW int64
	_, _, _, _ = aD, aG, aJ, aO
	ao = m.G0
	b = ao - 160
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	c = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 38142
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, g+104287, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2648(m, aa+38116, 2655, aa+2613)
	a = m.M
	s = 0
h:
	m.G0 = b + 160
	return s
u:
	aP = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ab {
		goto v
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab + 1
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = m.G5
	if 1073741823 < am {
		s = aR
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	aS = m.G5
	if an != 0 {
		s = aS
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aT = m.G5
	s = aT
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if i != 0 {
		goto u
	}
	N = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 38142
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, N+96090, b+48)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + 38142
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, h+104287, b+64)
	a = m.M
	goto a
l:
	if l2 != 2 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 38142
	aA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+96090, b)
	a = m.M
	goto a
m:
	w = 0
	aq = m.G1
	ar = Fn2754(m, l3, l1+l2<<2, b+96, w, b+128, l2, t, aq+38142, w)
	a = m.M
	if ar < w {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C != 0 {
		d = C
		goto w
	}
	as = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < D {
		goto x
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = D + 1
x:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	d = E
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		e = F
		goto y
	}
	au = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < G {
		goto z
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	e = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if I != 0 {
		f = I
		goto A
	}
	aw = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < J {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	f = K
A:
	if 2 <= uint32(l2) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ay == 0 {
		L = l2
		goto r
	}
	x = l2 + 1
	if x == 2 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+128+x<<2)))
	if az != 0 {
		goto k
	}
	L = x
	goto r
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	goto n
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, c, ao, t, u, y, v, ap, aq, z, ar, A, as, B, d int32
	var C, at, D, au, E, e, F, av, G, aw, H, f, I, ax, J, ay int32
	var K, g, az, h, L, aA, aB, aC, aD, aE, w, aF, aG, aH, aI, i int32
	var aJ, aK, aL, j, aM, aN, aO, k, N, O, l, P, Q, n, R, S int32
	var o, T, U, p, V, W, q, X, Y, Z, aP, aa, aQ, r, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, aR, am, aS, aT, s int32
	var x, aU, aV, aW int64
	_, _, _, _ = aE, aI, aL, aO
	an = m.G0
	b = an - 160
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	c = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	aU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, i+104287, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if q == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	Z = m.G1
	Fn2648(m, Z+38584, 2960, Z+2613)
	a = m.M
	s = 0
h:
	m.G0 = b + 160
	return s
r:
	aP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aa {
		goto s
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aa + 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = m.G5
	if 1073741823 < al {
		s = aR
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	aS = m.G5
	if am != 0 {
		s = aS
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aT = m.G5
	s = aT
	goto h
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, j+104287, b+48)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto q
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 38610
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+96090, b)
	a = m.M
	goto a
k:
	v = 0
	ap = m.G1
	aq = Fn2754(m, l3, l1+l2<<2, b+96, v, b+128, l2, t, ap+38610, v)
	a = m.M
	if aq < v {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z != 0 {
		d = z
		goto u
	}
	ar = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < A {
		goto v
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = A + 1
v:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	d = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C != 0 {
		e = C
		goto w
	}
	at = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < D {
		goto x
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = D + 1
x:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	e = E
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		f = F
		goto y
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto z
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	f = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if I != 0 {
		g = I
		goto A
	}
	ax = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < J {
		goto B
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	g = K
A:
	if l2 != 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az == 0 {
		goto t
	}
C:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if h != 0 {
		goto r
	}
	L = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, L+96090, b+80)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto k
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ak, b, r, s, t, z, u, al, am, A, an, B, ao, C, v int32
	var ap, aq, D, ar, as, at, au, E, av, aw, ax, ay, F, az, aA, aB int32
	var f, aC, aD, aE, g, G, H, w, I, aF, c, aG, J, K, aH, L int32
	var aI, aJ, N, x, aK, aL, O, d, aM, P, aN, h, Q, R, S, T int32
	var i, U, V, j, W, X, aO, k, Y, aP, Z, aQ, aR, l, aS, aT int32
	var aU, n, aa, ab, o, ac, ad, p, ae, af, q, ag, ah, ai, e int32
	var aj, aV, aW, aX int64
	_, _ = aE, aU
	y = 0
	ak = m.G0
	b = ak - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	r = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == y {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+104287, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = m.G1
	Fn2648(m, ai+38584, 2976, ai+2613)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
h:
	aM = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < P {
		goto r
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = P + 1
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		e = aO
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = m.G5
	if 1073741823 < Y {
		e = aP
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	aQ = m.G5
	if Z != 0 {
		e = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aR = m.G5
	e = aR
	goto b
l:
	if l2 != 1 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	aF = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c < 1073741824 {
		goto t
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
u:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	x = aH
v:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	if 1073741823 < x {
		goto o
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = x + 1
o:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	d = O
	goto h
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
m:
	u = 0
	al = m.G1
	am = Fn2754(m, l3, l1+l2<<2, b+64, u, b+96, l2, s, al+38610, u)
	a = m.M
	if am < u {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A != 0 {
		v = A
		goto w
	}
	an = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < B {
		goto x
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = B + 1
x:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	v = C
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		goto y
	}
	aq = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < D {
		goto z
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = D + 1
z:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		goto A
	}
	au = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = E + 1
B:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < F {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = F + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
C:
	if l2 != 0 {
		d = v
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB != 0 {
		d = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, f+104287, b+32)
	a = m.M
	goto c
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	goto m
F:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if c < 1073741822 {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	goto o
t:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if c != 1073741823 {
		goto F
	}
	goto u
G:
	aJ = m.G5
	N = c + 3
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	x = N
	goto v
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, at, b, au, u, v, y, av, aw, g, r, ax, ay, az, s, z int32
	var c, aA, d, A, aB, B, aC, C, aD, t, aE, aF, aG, D, E, aH int32
	var e, F, aI, G, aJ, H, aK, aL, f, I, J, aM, K, aN, L, aO int32
	var aP, h, aQ, N, aR, O, aS, aT, n, aU, aV, i, P, Q, R, S int32
	var T, U, V, W, X, Y, aW, Z, aa, aX, aY, aZ, a0, ab, ac, ad int32
	var j, k, ae, af, ag, ah, ai, aj, ak, al, am, an, l, ao, w, ap int32
	var o, p, aq, ar, as, q int32
	var a1 int64
	_, _, _ = az, aG, a0
	x = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	if l3 == x {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+104287, b+16)
	a = m.M
a:
	as = m.G1
	Fn3081(m, as+86688, 1045, as+843)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
i:
	F = 0
	if e != 0 {
		goto s
	}
	j = 0
	k = F
d:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ai = 1047
	if k == 0 {
		l = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		l = ai
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	al = 1047
	if ak != 0 {
		l = al
		goto b
	}
	am = al
	an = k
t:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	l = am
b:
	ao = m.G1
	Fn3081(m, ao+86688, l, ao+843)
	a = m.M
	w = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == w {
		q = w
		goto c
	}
	o = w
	p = ap
k:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		q = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	e = aH
	goto i
v:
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
f:
	aA = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
w:
	aB = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if C == 0 {
		goto u
	}
	aD = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	e = aD
	goto i
g:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto f
h:
	av = m.G1
	aw = Fn3189(m, l3, l1+l2<<2, b+80, b+76, l2, u, av+87816)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto v
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 104833
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+104287, b+48)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto h
s:
	aI = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if H == 0 {
		goto z
	}
	aK = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	f = aK
A:
	if f == 0 {
		j = e
		k = F
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if L == 0 {
		goto B
	}
	aO = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	h = aO
C:
	if h != 0 {
		goto D
	}
	j = 0
	k = f
	goto d
z:
	aL = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	f = aL
	goto A
B:
	aP = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	h = aP
	goto C
D:
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[38])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if O == 0 {
		goto E
	}
	aS = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	n = aS
F:
	if n != 0 {
		goto G
	}
	j = h
	k = f
	goto d
E:
	aT = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	n = aT
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aV, b+80, int32(-2147483644), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	X = 1046
	if i == 0 {
		l = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = m.G27
	if Y == aW {
		o = i
		p = c
		goto k
	}
	Z = m.G5
	if i == Z {
		o = Z
		p = c
		goto k
	}
	aa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, aa+21685, b)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		l = X
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	ad = 1046
	if ac != 0 {
		l = ad
		goto b
	}
	am = ad
	an = i
	goto t
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, d, e, F, az, aA, aB, G, H, aC, aD, k, x, I, J int32
	var K, aE, aF, aG, aH, aI, aJ, aK, aL, L, N, aM, l, O, y, u int32
	var P, Q, R, S, aN, aO, aP, T, n, aQ, U, o, aR, aS, c, i int32
	var V, aT, aU, aV, z, aW, W, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, p, j, X, a9, ba, bb, Y, q, Z, aa, bc, bd, A int32
	var B, ab, ac, ad, ae, C, r, af, ag, s, ah, ai, aj, ak, al, t int32
	var am, an, v, be, D, ao, bf, bg, ap, w, aq, ar, as, at, au, f int32
	var g, h, av, E int32
	var bh, bi, aw, ax int64
	var bj float64
	_, _, _ = aB, aP, aV
	ay = m.G0
	b = ay - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto m
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 7178
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, F+57119, b)
	a = m.M
	G = 0
	f = G
	g = 1926
	h = G
a:
	Fn3049(m, h)
	a = m.M
	Fn3049(m, f)
	a = m.M
	av = m.G1
	Fn3081(m, av+6642, g, av+843)
	a = m.M
	E = 0
g:
	m.G0 = b + 64
	return E
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = m.G28
	aD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[40])))
	if H != aC {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&1 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		y = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	y = k
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if u == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if R != 0 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 20993
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, S+57119, b+16)
	a = m.M
	T = 0
	f = T
	g = 1927
	h = T
	goto a
b:
	if l != 0 {
		y = l
		goto h
	}
	O = 0
	f = O
	g = 1926
	h = O
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		goto r
	}
	N = L
s:
	aM = m.Env.PyLong_FromLong(m, N+1)
	a = m.M
	l = aM
	goto b
n:
	aJ = m.G29
	if H != aJ {
		goto t
	}
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(bj, float64(1)))
	a = m.M
	l = aK
	goto b
o:
	J = x & 2
	K = int32(uint32(x) >> 3)
	if K == 1 {
		goto q
	}
	if K != 2 {
		goto u
	}
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aw = bh<<30 | bi
	if J != 0 {
		goto v
	}
	ax = aw
w:
	aE = m.Env.PyLong_FromLongLong(m, ax+1)
	a = m.M
	l = aE
	goto b
u:
	aF = m.G28
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	l = aI
	goto b
v:
	ax = 0 - aw
	goto w
t:
	aL = m.Env.PyNumber_InPlaceAdd(m, e, k)
	a = m.M
	l = aL
	goto b
r:
	N = 0 - L
	goto s
p:
	n = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = Fn3251(m, aQ, R)
	a = m.M
	if !(n <= U) {
		f = n
		g = 1927
		h = 0
		goto a
	}
	if U == 0 {
		goto x
	}
	o = 1928
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	c = Fn3063(m, aS)
	a = m.M
	if c == 0 {
		v = n
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if i != 0 {
		goto y
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 20993
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, V+57119, b+32)
	a = m.M
	f = n
	g = o
	h = c
	goto a
x:
	be = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		ap = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[41])))
	ap = bg
z:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	if w == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		E = as
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	E = au
	goto g
c:
	f = v
	g = o
	h = 0
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = m.G27
	if z != aW {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		j = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	p = aX
f:
	if p == 0 {
		f = n
		g = o
		h = c
		goto a
	}
	j = p
B:
	X = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = Fn3230(m, b+52, 3, bb+46, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if q != 0 {
		goto C
	}
	f = j
	g = o
	h = c
	goto a
A:
	aY = m.G28
	if z == aY {
		aZ = m.G28
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		p = a1
		goto f
	}
	a2 = m.G29
	if z == a2 {
		a3 = m.G29
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
		a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		p = a5
		goto f
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[43])))
	a8 = m.Env.PyObject_Format(m, i, a7)
	a = m.M
	p = a8
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G21
	if bc == bd {
		goto D
	}
	C = 0
	r = c
	af = b + 48
	ag = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	s = Fn3071(m, r, af, ag, 0)
	a = m.M
	Fn3049(m, C)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s != 0 {
		goto F
	}
	al = 0
	f = al
	g = o
	h = al
	goto a
D:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
H:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	C = B
	r = A
	af = b + 44
	ag = 2
	goto E
F:
	t = 0
	Fn3118(m, s, t, t)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		v = t
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		v = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = t
	goto c
}
func Fn3488(m *base.Module) int32 {
	a := m.M
	var I, b, r, d, j, J, K, L, N, O, P, Q, s, k, R, S int32
	var T, U, V, W, X, t, l, Y, Z, aa, ab, ac, u, c, ad, ae int32
	var af, ag, ah, ai, v, aj, ak, al, am, an, ao, ap, aq, ar, as, w int32
	var g, at, au, av, aw, ax, ay, az, aA, aB, aC, x, e, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, y, h, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, z, n, a1, a2, a3, a4, a5, A, i int32
	var a6, a7, a8, a9, ba, bb, bc, bd, B, f, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, C, D, E, p, F, q, G, H int32
	var o int32
	var bs int64
	I = m.G0
	b = I - 112
	m.G0 = b
	r = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = r
		goto b
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	s = Fn3503(m, b+44, b+48, O, P, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	t = Fn3503(m, b+40, b+48, V, W, X, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	u = Fn3503(m, b+36, b+48, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	w = Fn3503(m, b+32, b+48, aq, ar, as, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	x = Fn3503(m, b+28, b+48, aA, aB, aC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	y = Fn3503(m, b+24, b+48, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	z = Fn3503(m, b+20, b+48, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	A = Fn3503(m, b+16, b+48, a3, a4, a5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	B = Fn3503(m, b+12, b+48, bb, bc, bd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = B
	if B == 0 {
		goto a
	}
	f = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	C = Fn3503(m, b+8, b+48, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 112
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn3599(m *base.Module) int32 {
	a := m.M
	var ai, b, v, aj, w, d, ak, al, x, e, am, an, y, f, ao, ap int32
	var z, g, aq, ar, A, h, as, at, B, i, au, av, C, j, aw, ax int32
	var D, k, ay, az, E, F, G, H, l, aA, aB, I, n, aC, aD, J int32
	var o, aE, aF, K, L, N, O, P, aG, Q, p, aH, aI, R, q, aJ int32
	var aK, S, r, aL, aM, T, c, aN, aO, aP, aQ, U, s, aR, aS, V int32
	var aT, aU, W, aV, X, aW, Y, aX, t, aY, aZ, Z, aa, a0, ab, u int32
	var a1, a2, ac, ad, a3, ae, af, a4, ag, ah int32
	ai = m.G0
	b = ai - 16
	m.G0 = b
	v = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = w
	if w == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159]))) = T
	if T == 0 {
		goto a
	}
	c = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	U = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = U
	if U == 0 {
		goto a
	}
	s = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165]))) = V
	if V == 0 {
		goto a
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = m.G1
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[166]))) = W
	if W == 0 {
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[168]))) = Y
	if Y == 0 {
		goto a
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	t = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	ab = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[176]))) = ag
	if ag != 0 {
		ah = 0
		goto b
	}
a:
	ah = -1
b:
	m.G0 = b + 16
	return ah
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ap, b, aq, u, v, A, ar, as, e, k, at, au, av, l, B int32
	var c, f, aw, ax, ay, n, az, aA, aB, C, D, E, F, G, o, w int32
	var aC, aD, aE, H, I, aF, aG, d, J, K, L, N, O, aH, aI, p int32
	var P, x, Q, R, S, T, U, g, aJ, V, aK, W, aL, aM, X, Y int32
	var Z, h, aN, aa, aO, ab, aP, aQ, ac, ad, ae, af, ag, ah, q, r int32
	var ai, aj, s, ak, al, t, am, y, i, an, ao, j int32
	var aR int64
	_, _ = av, aB
	z = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+104287, b)
	a = m.M
a:
	al = m.G1
	Fn4053(m, al+75592, 284, al+1180)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		j = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto b
d:
	am = m.G1
	Fn4053(m, am+75592, t, am+1180)
	a = m.M
	y = 0
	if c == y {
		j = y
		goto b
	}
	i = y
	goto c
q:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	F = b + 68
	G = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	if w != aC {
		goto s
	}
	H = 24
t:
	I = *(*int32)(unsafe.Add(a, uint32(o+H)))
	if I == 0 {
		goto j
	}
	aF = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, F, -2147483646, 0)
	a = m.M
	d = aF
u:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	L = 285
	if d == 0 {
		t = L
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto f
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		R = x
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		t = L
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	g = m.Env.PySet_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto x
	}
	t = 286
	goto d
y:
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
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto q
	}
	aw = m.G1
	ax = m.G6
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+43478)
	a = m.M
	t = 285
	goto d
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	c = l
	goto e
i:
	ar = m.G1
	as = Fn4093(m, l3, l1+l2<<2, b+64, b+60, l2, u, ar+80351)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
		goto y
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104287, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
j:
	aG = m.Env.PyObject_VectorcallDict(m, o, F, int32(-2147483646), int32(0))
	a = m.M
	d = aG
	goto u
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aD&8 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	H = aE
	goto t
x:
	aJ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[181])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if W == 0 {
		goto A
	}
	aL = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, g)
	a = m.M
	X = aL
B:
	if 0 <= X {
		goto C
	}
	q = 286
	r = g
D:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		s = q
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		s = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = q
g:
	ak = m.G1
	Fn4053(m, ak+75592, s, ak+1180)
	a = m.M
	i = 0
	goto c
A:
	aM = m.Env.PyObject_SetAttr(m, c, V, g)
	a = m.M
	X = aM
	goto B
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = m.Env.PySet_New(m, int32(0))
	a = m.M
	if h == 0 {
		s = 287
		goto g
	}
	aN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[182])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ab == 0 {
		goto E
	}
	aP = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, h)
	a = m.M
	ac = aP
F:
	if 0 <= ac {
		goto G
	}
	q = 287
	r = h
	goto D
E:
	aQ = m.Env.PyObject_SetAttr(m, c, aa, h)
	a = m.M
	ac = aQ
	goto F
G:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto c
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ar, b, as, z, A, E, at, au, f, o, av, aw, ax, p, F int32
	var e, G, q, H, ay, I, J, j, az, r, aA, aB, aC, K, L, aD int32
	var N, O, P, Q, R, d, S, k, s, t, u, v, aE, c, aF, T int32
	var w, U, V, W, X, Y, Z, aG, aH, aa, aI, aJ, aK, l, ab, B int32
	var ac, ad, aL, aM, ae, g, af, ag, aN, aO, x, ah, ai, y, aj, ak int32
	var al, C, am, h, i, an, ao, n int32
	var aP, ap, aq int64
	_, _, _, _ = ax, az, aC, aM
	D = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	as = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == D {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 40778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+104287, b)
	a = m.M
a:
	R = m.G1
	Fn4200(m, R+40705, 315, R+784)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		n = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
i:
	Fn4179(m, aj)
	a = m.M
	Fn4179(m, ak)
	a = m.M
	al = m.G1
	Fn4200(m, al+40705, 317, al+784)
	a = m.M
	C = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == C {
		n = C
		goto b
	}
	h = am
	i = C
	goto c
j:
	aj = c
	ak = 0
	goto i
d:
	aj = 0
	ak = y
	goto i
u:
	aL = m.G5
	aM = Fn4220(m, c, aL, b+64)
	a = m.M
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ae)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g == ae {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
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
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[191])))
	x = m.Env.PyUnicode_Join(m, aO, g)
	a = m.M
	if x == 0 {
		y = g
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		h = e
		i = x
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		h = e
		i = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = x
	goto c
e:
	ab = m.G1
	Fn4200(m, ab+25379, 317, ab+784)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		y = B
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		y = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = B
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
v:
	k = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	c = m.Env.X_PyObject_GC_New(m, aE)
	a = m.M
	if c == 0 {
		l = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aF = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 2233
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
w:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(w)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	if t == w {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	if u == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	if s == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if v == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = X + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aH)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if aG == aa {
		goto u
	}
	aI = m.G1
	aJ = m.G22
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+46668)
	a = m.M
	goto j
r:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		d = N
		goto l
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		l = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	l = Q
	goto e
x:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	if H < 1 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ay != 16 {
		goto r
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+911732+J<<2)+996))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	az = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto l
g:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto f
h:
	at = m.G1
	au = Fn4280(m, l3, l1+l2<<2, b+64, b+76, l2, z, at+40778)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 40778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104287, b+32)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto h
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, X, c, Y, t, u, E, Z, aa, h, p, ab, ac, ad, q, F int32
	var b, G, ae, j, af, ag, r, ah, ai, aj, H, I, v, ak, al, am int32
	var an, e, ao, ap, aq, ar, as, w, J, K, x, at, k, au, av, y int32
	var aw, ax, ay, az, f, aA, aB, aC, aD, aE, z, L, N, A, aF, l int32
	var aG, aH, B, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, C, O, P int32
	var d, Q, R, aR, aS, n, S, T, i, s, U, V, W, o int32
	var aT int64
	_, _ = ad, aj
	D = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	Y = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aT
	if l3 == D {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 96930
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 104833
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, r+104287, c)
	a = m.M
b:
	W = m.G1
	Fn4645(m, W+96875, 21, W+2242)
	a = m.M
	o = 0
d:
	m.G0 = c + 80
	return o
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if s == 0 {
		o = i
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		o = i
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = i
	goto d
c:
	Fn4632(m, b)
	a = m.M
	T = m.G1
	Fn4645(m, T+96875, 21, T+2242)
	a = m.M
	i = 0
	goto h
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	aR = m.G10
	aS = m.G9
	if d != 0 {
		goto w
	}
	n = aR
x:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		i = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	i = n
	goto h
m:
	if x != 0 {
		d = x
		goto a
	}
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[194])))
	au = m.G5
	if k != au {
		goto y
	}
	av = m.G5
	if b != av {
		goto e
	}
	d = 1
	goto a
f:
	e = m.Env.PyObject_RichCompare(m, b, j, int32(2))
	a = m.M
	if e == 0 {
		goto c
	}
	ao = m.G9
	if e == ao {
		goto n
	}
	ap = m.G10
	if e == ap {
		goto n
	}
	aq = m.G5
	if e != aq {
		goto z
	}
n:
	ar = m.G9
	w = base.B2i32(e == ar)
A:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if w < 0 {
		goto c
	}
	x = w
	goto m
B:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = m.G29
	if v == ak {
		goto f
	}
	al = m.G28
	if v != al {
		goto C
	}
	if b != j {
		goto f
	}
	d = 1
	goto a
D:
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
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
E:
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	af = m.G5
	if j != af {
		goto B
	}
	ag = m.G5
	if b != ag {
		goto f
	}
	d = 1
	goto a
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto i
k:
	Z = m.G1
	aa = Fn4730(m, l3, l1+l2<<2, c+64, c+76, l2, t, Z+96930)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa < 0 {
		goto D
	}
	if l2 != 0 {
		b = h
		goto i
	}
	if h != 0 {
		b = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 96930
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 104833
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, p+104287, c+32)
	a = m.M
	goto b
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	goto k
C:
	am = m.G27
	if v != am {
		goto f
	}
	if b == j {
		d = 1
		goto a
	}
	an = m.Env.PyUnicode_Equal(m, b, j)
	a = m.M
	x = base.B2i32(an != 0)
	goto m
z:
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	w = as
	goto A
p:
	if A != 0 {
		d = A
		goto a
	}
	aF = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[195])))
	aG = m.G5
	if l != aG {
		goto H
	}
	aH = m.G5
	if b != aH {
		goto g
	}
	d = 1
	goto a
e:
	f = m.Env.PyObject_RichCompare(m, b, k, int32(2))
	a = m.M
	if f == 0 {
		goto c
	}
	aA = m.G9
	if f == aA {
		goto q
	}
	aB = m.G10
	if f == aB {
		goto q
	}
	aC = m.G5
	if f != aC {
		goto I
	}
q:
	aD = m.G9
	z = base.B2i32(f == aD)
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto r
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if z < 0 {
		goto c
	}
	A = z
	goto p
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G29
	if y == aw {
		goto e
	}
	ax = m.G28
	if y != ax {
		goto K
	}
	if b != k {
		goto e
	}
	d = 1
	goto a
K:
	ay = m.G27
	if y != ay {
		goto e
	}
	if b == k {
		d = 1
		goto a
	}
	az = m.Env.PyUnicode_Equal(m, b, k)
	a = m.M
	A = base.B2i32(az != 0)
	goto p
I:
	aE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	z = aE
	goto J
g:
	g = m.Env.PyObject_RichCompare(m, b, l, int32(2))
	a = m.M
	if g == 0 {
		goto c
	}
	aM = m.G9
	if g == aM {
		goto s
	}
	aN = m.G10
	if g == aN {
		goto s
	}
	aO = m.G5
	if g != aO {
		goto L
	}
s:
	aP = m.G9
	C = base.B2i32(g == aP)
M:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto t
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if C < 0 {
		goto c
	}
	d = C
	goto a
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G29
	if B == aI {
		goto g
	}
	aJ = m.G28
	if B != aJ {
		goto N
	}
	if b != l {
		goto g
	}
	d = 1
	goto a
N:
	aK = m.G27
	if B != aK {
		goto g
	}
	if b == l {
		d = 1
		goto a
	}
	aL = m.Env.PyUnicode_Equal(m, b, l)
	a = m.M
	d = base.B2i32(aL != 0)
	goto a
L:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	C = aQ
	goto M
w:
	n = aS
	goto x
}
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, H, aq, j, I, u, J, v, K, ar, as, w, L, x, N int32
	var k, at, au, av, aw, ax, O, y, z, P, ay, Q, R, A, f, g int32
	var az, aA, aB, aC, S, d, B, T, C, aD, aE, U, V, aF, l, D int32
	var W, c, aG, aH, X, aI, aJ, Y, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, Z, aa, aU, aV, aW, aX, ab, ac, n, E, ad, ae, aY, o int32
	var F, G, af, e, p, ag, ah, q, ai, aj, h, r, aZ, a0, a1, s int32
	var ak, al, t, am, an, ao, i int32
	var a2 int64
	_, _ = av, a1
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104287, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ao = m.G1
	Fn5798(m, ao+46983, 26, ao+1149)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+104287, b+32)
	a = m.M
	goto b
t:
	h = f + 2
	goto a
u:
	h = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		C = B
		goto v
	}
	T = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = T
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G27
	if aD != aE {
		goto w
	}
	if C <= 1073741823 {
		goto x
	}
	c = d
g:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[198])))
	if aH == 0 {
		goto h
	}
	X = 28
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[199])))
	Y = m.Env.PySequence_Contains(m, c, aJ)
	a = m.M
	if Y < 0 {
		n = X
		goto i
	}
	if Y == 0 {
		goto y
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[200])))
	aM = m.G40
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn5844(m, aN, aL)
	a = m.M
	n = X
i:
	E = c
	ad = n
z:
	ae = m.G1
	Fn5798(m, ae+46983, ad, ae+1149)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	o = 0
	F = E
	G = aY
A:
	if 1073741823 < G {
		e = o
		goto j
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	if af != 0 {
		e = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = e
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		i = e
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		A = l2
		goto B
	}
	y = l2
	z = b + 72 + l2<<2
	P = O
C:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if ay == 0 {
		h = y
		goto a
	}
	Q = y + 1
	R = P + -1
	if R != 0 {
		y = Q
		z = z + 4
		P = R
		goto C
	}
	A = Q
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
D:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		h = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA != 0 {
		goto E
	}
	h = f + 1
	goto a
q:
	aw = m.G1
	ax = Fn5843(m, l3, I, b+56, b+72, l2, j, aw+47106)
	a = m.M
	if ax < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ar = m.G1
	as = Fn5843(m, l3, I, b+56, b+72, l2, j, ar+47106)
	a = m.M
	if as < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto m
E:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aB == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aC == 0 {
		goto u
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto D
	}
	goto e
o:
	if 1073741823 < D {
		c = l
		goto g
	}
	W = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto g
w:
	V = m.Env.PyObject_Str(m, d)
	a = m.M
	if V != 0 {
		goto J
	}
	E = d
	ad = 27
	goto z
x:
	U = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	l = d
	D = U
	goto o
J:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	l = V
	D = aF
	goto o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		e = c
		goto j
	}
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	o = c
	F = c
	G = ac
	goto A
y:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[198])))
	if aP == 0 {
		goto h
	}
	aQ = m.G9
	if c == aQ {
		goto p
	}
	aR = m.G10
	if c == aR {
		goto p
	}
	aS = m.G5
	if c != aS {
		goto K
	}
p:
	aT = m.G9
	aa = base.B2i32(c == aT)
L:
	if aa != 0 {
		goto h
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[201])))
	aW = m.G40
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	Fn5844(m, aX, aV)
	a = m.M
	n = 29
	goto i
K:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto L
	}
	n = 29
	goto i
}
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, ax, b, c, A, B, e, C, D, E, ay, r, s, F, t, G int32
	var H, I, az, aA, J, u, v, K, aB, L, N, w, h, i, aC, aD int32
	var aE, aF, O, x, P, y, Q, n, aG, aH, aI, aJ, R, j, d, aK int32
	var S, aL, aM, T, U, aN, V, aO, W, aP, aQ, X, aR, Y, aS, Z int32
	var aT, aU, aa, ab, ac, ad, z, ae, k, af, ag, ah, ai, aj, ak, al int32
	var am, an, l, o, aV, aW, aX, p, ao, ap, q, aq, ar, as, at, au int32
	var av, aw, f int32
	var aY int64
	_, _ = aI, aX
	g = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		f = g
		goto a
	}
	A = 2
	if A < l2 {
		goto p
	}
	B = A
q:
	e = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if e != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		f = g
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		an = g
		goto h
	}
	f = g
a:
	m.G0 = b + 80
	return f
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aw = m.G1
	Fn6430(m, aw+79122, 22, aw+2892)
	a = m.M
	f = g
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aV = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, o+104287, b+32)
	a = m.M
	goto f
s:
	l = i + 2
	goto c
t:
	l = i + 3
	goto c
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = an
	goto a
r:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
u:
	H = 2
	if l2 < H {
		goto y
	}
	I = H
z:
	az = m.G1
	aA = Fn6477(m, l3, l1+l2<<2, b+56, c, b+72, I, r, az+80351, 1)
	a = m.M
	if aA < 0 {
		goto f
	}
	if 1 < l2 {
		goto d
	}
	J = (2 - l2) & 3
	if J == 0 {
		w = l2
		goto A
	}
	u = b + 72 + l2<<2
	v = l2
	K = J
B:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		l = v
		goto c
	}
	L = v + 1
	N = K + -1
	if N != 0 {
		u = u + 4
		v = L
		K = N
		goto B
	}
	w = L
A:
	if uint32(l2+1) < 3 {
		goto d
	}
	h = b + 72 + w<<2
	i = w
C:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		l = i
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto D
	}
	l = i + 1
	goto c
p:
	B = l2
	goto q
d:
	aJ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[204])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if S == 0 {
		goto E
	}
	aL = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, j)
	a = m.M
	T = aL
F:
	U = 0
	if U <= T {
		goto G
	}
	z = 23
l:
	ae = m.G1
	Fn6430(m, ae+79122, z, ae+2892)
	a = m.M
	k = U
m:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if j == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		f = k
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		f = k
		goto a
	}
	an = k
	goto h
k:
	if l2 < 2 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
y:
	I = l2
	goto z
D:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto t
	}
	O = i + 4
	if O != 2 {
		h = h + 16
		i = O
		goto C
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+104287, b)
	a = m.M
	goto b
E:
	aM = m.Env.PyObject_SetAttr(m, d, R, j)
	a = m.M
	T = aM
	goto F
G:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[205])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if W == 0 {
		goto K
	}
	aP = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, V, e)
	a = m.M
	X = aP
L:
	if 0 <= X {
		goto M
	}
	z = 24
	goto l
K:
	aQ = m.Env.PyObject_SetAttr(m, d, V, e)
	a = m.M
	X = aQ
	goto L
M:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[206])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Z == 0 {
		goto N
	}
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, c)
	a = m.M
	aa = aT
O:
	if 0 <= aa {
		goto P
	}
	z = 25
	goto l
N:
	aU = m.Env.PyObject_SetAttr(m, d, Y, c)
	a = m.M
	aa = aU
	goto O
P:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto m
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
	goto m
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, at, b, au, u, v, E, w, av, aw, h, l, ax, ay, az, n int32
	var F, i, aA, G, aB, H, aC, o, aD, aE, aF, I, J, aG, d, K int32
	var L, N, aH, aI, O, e, P, x, Q, R, S, aJ, T, aK, y, aL int32
	var j, U, V, aM, aN, aO, W, f, aP, aQ, X, aR, c, aS, Y, aT int32
	var aU, Z, aV, aW, aX, aY, aa, ab, ac, ad, ae, af, ag, ah, ai, z int32
	var aj, ak, al, am, an, p, q, ao, r, A, aZ, B, C, s, ap, g int32
	var t, aq, ar, as, k int32
	var a0 int64
	_, _ = az, aF
	D = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	au = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7801
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104287, b)
	a = m.M
a:
	as = m.G1
	Fn7816(m, as+7767, 162, as+1028)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
l:
	K = 165
	if d != 0 {
		goto u
	}
	p = 0
	q = K
e:
	ao = m.G1
	Fn7816(m, ao+7767, q, ao+1028)
	a = m.M
	r = p
	A = 0
v:
	if r == 0 {
		g = A
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	B = r
	C = aZ
	s = A
w:
	if 1073741823 < C {
		g = s
		goto c
	}
	ap = C + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		g = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	g = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		k = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = g
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto b
x:
	aG = m.Env.PyObject_GetAttr(m, i, G)
	a = m.M
	d = aG
	goto l
y:
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[208])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if H == 0 {
		goto x
	}
	aC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, i, G)
	a = m.M
	d = aC
	goto l
j:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	i = n
	goto f
k:
	w = 0
	av = m.G1
	aw = Fn8002(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, av+7801, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < w {
		goto y
	}
	if l2 != 0 {
		i = h
		goto f
	}
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+104287, b+32)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
u:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
B:
	N = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	e = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		R = x
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
C:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		p = O
		q = K
		goto e
	}
	aJ = m.G5
	if e == aJ {
		goto D
	}
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[211])))
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if j == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		f = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	f = j
m:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = m.G31
	if aP != aQ {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		c = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	c = e
n:
	if c == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if Y == 0 {
		goto G
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+11065)
	a = m.M
	if aU != 0 {
		goto d
	}
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, f, c, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		ac = Z
		goto o
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto d
	}
	aW = m.G1
	aX = m.G19
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+43629)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	p = e
	q = 167
	goto e
q:
	p = e
	q = 167
	goto e
i:
	r = e
	A = ac
	goto v
D:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto c
	}
	z = m.G5
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	B = z
	C = aj
	s = z
	goto w
E:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto H
	}
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, V, aN)
	a = m.M
	if aO == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	W = Fn7832(m, y)
	a = m.M
	if W == 0 {
		goto q
	}
	f = W
	goto m
F:
	aR = m.Env.PySequence_Tuple(m, e)
	a = m.M
	c = aR
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto i
G:
	aa = 0
	ab = m.Env.PyObject_Call(m, f, c, aa)
	a = m.M
	if ab == aa {
		goto d
	}
	ac = ab
	goto o
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var f, g, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, G int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn7816(m, at+55452, 348, at+1028)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+104287, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[216])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 28 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[216]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+939252+W<<2)+1924))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	p = Fn8036(m, aM, aL+4324, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto x
	}
	D = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = D
	g = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn8002(m, l3, I, b+56, A, b+72, l2, l, aB+55479, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn8002(m, l3, I, b+56, x, b+72, l2, l, aw+55479, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn7816(m, af+55452, 348, af+1028)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, t, u, D, v, aw, ax, e, o, ay, az, aA, p int32
	var E, w, F, G, aB, x, aC, h, H, q, aD, aE, aF, I, J, K int32
	var aG, aH, aI, L, c, r, N, aJ, aK, aL, O, aM, d, aN, aO, y int32
	var z, P, Q, R, S, T, f, i, U, V, j, W, X, Y, Z, aP int32
	var aQ, A, B, aa, ab, ac, ad, ae, g, k, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, l, s, ar, as, at, n int32
	var aR int64
	_, _, _ = aA, aF, aL
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	av = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	if l3 == C {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 32516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+104287, b+16)
	a = m.M
a:
	at = m.G1
	Fn8478(m, at+32370, 579, at+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		n = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		n = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
b:
	aq = m.G1
	Fn8478(m, aq+32370, 581, aq+2303)
	a = m.M
	l = 0
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r != 0 {
		goto r
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 31065
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, N+57119, b)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto u
	}
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, K, aH)
	a = m.M
	if aI == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	L = Fn8485(m, x)
	a = m.M
	if L == 0 {
		goto b
	}
	c = L
	goto d
v:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if h == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	c = h
	goto d
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	w = p
	goto e
i:
	v = 0
	aw = m.G1
	ax = Fn8676(m, l3, l1+l2<<2, b+72, v, b+68, l2, t, aw+32516, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < v {
		goto v
	}
	if l2 != 0 {
		w = e
		goto e
	}
	if e != 0 {
		w = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 32516
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b+48)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d = aM
y:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G21
	if aN == aO {
		goto z
	}
	T = b + 76
	f = 0
	i = d
	U = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	V = 0
	j = Fn8476(m, i, T, U, V)
	a = m.M
	if f == V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G21
	if aP == aQ {
		goto B
	}
	ae = -2147483647
	g = 0
	k = c
	af = b + 76
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ag = 0
	ah = Fn8476(m, k, af, ae, ag)
	a = m.M
	if g == ag {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if ah != 0 {
		l = ah
		goto j
	}
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = b + 72
	f = z
	i = y
	U = 2
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
F:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ae = 2
	g = B
	k = A
	af = b + 72
	goto C
}
func Fn9631(m *base.Module) int32 {
	a := m.M
	var ac, b, u, ad, v, l, ae, w, n, af, ag, x, y, ah, z, A int32
	var ai, B, c, aj, ak, al, am, an, C, h, ao, ap, aq, D, o, ar int32
	var as, E, i, at, au, av, F, d, aw, ax, ay, az, G, H, I, j int32
	var aA, aB, aC, J, K, aD, L, aE, aF, N, p, O, q, aG, P, Q int32
	var R, aH, S, T, U, aI, e, r, aJ, aK, V, f, s, aL, aM, W int32
	var g, k, aN, aO, aP, X, t, Y, Z, aa, ab int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	u = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aQ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aQ
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	C = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[257]))) = L
	if L == 0 {
		goto a
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = m.G1
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[258]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	O = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[268]))) = U
	if U == 0 {
		goto a
	}
	aI = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	V = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271]))) = V
	if V == 0 {
		goto a
	}
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	s = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	W = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272]))) = W
	if W == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	X = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Y = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[277]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[279]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 32
	return ab
}
func Fn10361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[280])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[281])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[282])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[280])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[280]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[281]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[281])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[283])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[281])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[281]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[284])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[285])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[286])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[284])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[284]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[285]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[285])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[287])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[284]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[285])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[285])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[285]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn10613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[289])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[290])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[288])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[288]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[289]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[289])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[291])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[289])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[289]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[292])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[293])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[294])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[292])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[292]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[293]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[293])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[295])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[295]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[293])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[293]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn11017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[296])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[297])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[298])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[296])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[296]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[297]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[297])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[299])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[299]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[296]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[297])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[297])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[297]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn11275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[300])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[301])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[302])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[300])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[300]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[301]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[301])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[303])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[303]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[300]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[301])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[301])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[301]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[304])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[305])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[306])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[304])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[304]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[305]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[305])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[307])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[307]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[304]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[305])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[305])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[305]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, q, r, x, s, am, an, e, l, ao, ap, aq, n int32
	var y, c, f, ar, as, at, o, au, av, aw, z, A, B, C, D, p int32
	var t, ax, ay, az, E, F, aA, aB, d, G, H, I, J, aC, aD, j int32
	var K, u, L, N, O, P, Q, aE, aF, g, R, S, aG, aH, T, U int32
	var V, W, aI, aJ, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah int32
	var v, i, ai, aj, k int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+104287, b)
	a = m.M
a:
	ag = m.G1
	Fn11364(m, ag+93890, 68, ag+2380)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		k = i
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = i
	goto c
e:
	ah = m.G1
	Fn11364(m, ah+93890, 69, ah+2380)
	a = m.M
	v = 0
	if c == v {
		k = v
		goto c
	}
	i = v
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	C = b + 68
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[309])))
	t = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[310])))
	if t != ax {
		goto s
	}
	E = 24
t:
	F = *(*int32)(unsafe.Add(a, uint32(p+E)))
	if F == 0 {
		goto j
	}
	aA = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, C, -2147483646, 0)
	a = m.M
	d = aA
u:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if d == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aD, b+64, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto f
	}
	u = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		N = u
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto f
	}
	N = L
w:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto y
	}
	aa = 70
z:
	ab = m.G1
	Fn11364(m, ab+93890, aa, ab+2380)
	a = m.M
	h = 0
g:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		i = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		i = h
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto b
A:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto q
	}
	ar = m.G1
	as = m.G6
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+43478)
	a = m.M
	goto e
h:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto d
i:
	s = 0
	am = m.G1
	an = Fn11492(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, am+93909, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < s {
		goto A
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+104287, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
j:
	aB = m.Env.PyObject_VectorcallDict(m, p, C, int32(-2147483646), int32(0))
	a = m.M
	d = aB
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+28))
	E = az
	goto t
y:
	aG = m.G5
	if j == aG {
		goto C
	}
	aH = m.G5
	if g != aH {
		goto D
	}
C:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto g
D:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X != 0 {
		h = X
		goto g
	}
	aa = 73
	goto z
}
func Fn11626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[314])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[315])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[316])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[314])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[314]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[315]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[315])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[317])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[317]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[314]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[315])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[315])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[315]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[318])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[319])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[320])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[318])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[318]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[319]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[319])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[321])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[318]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[319])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[319])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[319]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[322])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[323])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[324])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[322])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[322]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[323]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[323])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[325])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[323])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[323]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[326])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[327])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[328])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[326])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[326]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[327]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[327])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[329])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[329]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[326]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[327])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[327])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[327]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[330])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[331])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[332])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[330])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[330]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[331]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[331])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[333])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[333]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[331])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[331]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[334])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[335])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[336])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[334])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[334]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[335]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[335])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[337])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[337]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[335])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[335]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, e, aI, aJ, aK, aL, aM, F, G, aN, aO, aP, r, aQ, H int32
	var I, J, y, aR, d, z, K, L, aS, aT, aU, s, N, O, P, aV int32
	var A, aW, k, Q, R, aX, aY, aZ, S, f, a0, T, a1, U, a2, a3 int32
	var c, V, W, a4, g, X, a5, a6, a7, Y, Z, aa, ab, a8, a9, ac int32
	var l, ad, ae, ba, bb, B, C, af, ag, ah, ai, j, aj, n, ak, bc int32
	var bd, al, am, an, ao, ap, aq, ar, t, as, at, au, av, aw, ax, ay int32
	var az, o, p, q, u, v, w, aA, aB, h, i, aC, aD, aE, aF, D int32
	var be, aG, x, E int32
	_, _ = aP, a7
	aH = m.G0
	b = aH - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto v
	case 1:
		goto w
	default:
		E = 0
	}
j:
	m.G0 = b + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12468(m, l0)
	a = m.M
	E = x
	goto j
a:
	D = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == D {
		x = D
		goto b
	}
	aG = m.G1
	Fn12576(m)
	a = m.M
	Fn12457(m, aG+26603, 81, aG+1960)
	a = m.M
	x = D
	goto b
c:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		h = u
		i = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		h = u
		i = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
	i = w
	goto c
d:
	if p == 0 {
		h = o
		i = q
		goto c
	}
	u = o
	v = p
	w = q
	goto k
e:
	az = 0
	o = az
	p = d
	q = az
	goto d
l:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		x = aw
		goto b
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	x = ay
	goto b
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
y:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
z:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	ac = 0
	l = m.Env.PyObject_VectorcallMethod(m, a9, b+20, int32(-2147483646), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if l == 0 {
		o = ac
		p = d
		q = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G21
	if ba == bb {
		goto A
	}
	j = 0
	aj = b + 24
	n = c
	ak = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	al = Fn12464(m, n, aj, ak)
	a = m.M
	if j == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if al == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = al
	goto j
q:
	o = 0
	p = Y
	q = Z
	goto d
r:
	K = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if K != 0 {
		goto C
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto l
	}
	aS = m.G23
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn12479(m, L, aT)
	a = m.M
	if aU != 0 {
		goto x
	}
	goto e
w:
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	if l2 == y {
		Y = J
		Z = y
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = J
	z = aR
	goto r
v:
	aJ = m.G5
	if l2 == aJ {
		goto D
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+27013)
	a = m.M
	goto a
D:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = G + 97487
		aN = m.G38
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, G+7505, b)
		a = m.M
		goto a
	}
	r = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if r == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if H != 0 {
		d = r
		z = H
		goto r
	}
	I = 0
	u = I
	v = r
	w = I
	goto k
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	if s == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[336])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[338])))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, A, aW)
	a = m.M
	if k == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		f = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	f = k
s:
	a0 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[342])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if U == 0 {
		goto F
	}
	a2 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = a2
G:
	if c != 0 {
		goto H
	}
	o = f
	p = d
	q = 0
	goto d
E:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, R, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn12482(m, A)
	a = m.M
	if S == 0 {
		goto e
	}
	f = S
	goto s
F:
	a3 = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = a3
	goto G
H:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if g != 0 {
		goto y
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 45519
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, X+57119, b+16)
	a = m.M
	Y = d
	Z = c
	goto q
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
K:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	j = C
	aj = b + 20
	n = B
	ak = 3
	goto B
}
func Fn12602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[343])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[344])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[345])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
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
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[343])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[343]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[344]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[344])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[346])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[343]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[344])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[344]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn12706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, g, c, aM, aN, aO, aP, aQ, k, N, aR, aS, aT, O, aU, aV int32
	var P, Q, o, aW, R, S, T, v, aX, aY, b, l, w, h, aZ, a0 int32
	var U, a1, x, V, y, W, z, X, A, Y, Z, a2, a3, a4, aa, ab int32
	var ac, ad, ae, af, B, p, ag, ah, ai, a5, C, a6, n, aj, ak, a7 int32
	var a8, a9, al, f, ba, am, bb, an, bc, bd, d, ao, ap, aq, be, bf int32
	var bg, e, ar, D, as, at, au, bh, bi, bj, bk, av, aw, ax, ay, az int32
	var E, aA, bl, aB, q, aC, aD, F, G, H, I, J, r, s, t, aE int32
	var aF, i, j, aG, aH, aI, aJ, K, bm, aK, u, L int32
	_ = aT
	aL = m.G0
	g = aL - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		L = 0
	}
l:
	m.G0 = g + 16
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12614(m, l0)
	a = m.M
	L = u
	goto l
a:
	K = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == K {
		u = K
		goto b
	}
	aK = m.G1
	Fn12701(m)
	a = m.M
	Fn12602(m, aK+26603, 67, aK+2276)
	a = m.M
	u = K
	goto b
c:
	if i == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		i = r
		j = t
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		i = r
		j = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = r
	j = t
	goto c
n:
	if I == 0 {
		i = H
		j = J
		goto c
	}
	r = H
	s = I
	t = J
	goto m
g:
	H = 0
	I = F
	J = G
	goto n
h:
	h = w
x:
	if l != 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G32
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aZ != a0 {
		goto z
	}
	if U <= h {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(a1+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V < 1073741824 {
		z = x
		X = V
		goto o
	}
	A = x
p:
	af = A
	B = h + 1
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if p == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ai = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[345])))
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[347])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		f = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	f = n
q:
	ba = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[348])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if an == 0 {
		goto C
	}
	bc = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	d = bc
D:
	if d == 0 {
		F = b
		G = f
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bg, g+8, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto j
	}
	D = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		at = D
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto j
	}
	at = as
F:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e == 0 {
		goto e
	}
	bh = m.G9
	if e == bh {
		goto s
	}
	bi = m.G10
	if e == bi {
		goto s
	}
	bj = m.G5
	if e != bj {
		goto G
	}
s:
	bk = m.G9
	ax = base.B2i32(e == bk)
H:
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
	if ax != 0 {
		h = B
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		aB = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bl
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = aB
	goto l
w:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		F = T
		G = v
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = T
	l = aX
	w = aY
	goto h
v:
	aN = m.G5
	if l2 == aN {
		goto J
	}
	if l2 == 0 {
		goto a
	}
	aO = m.G1
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+27013)
	a = m.M
	goto a
J:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 97487
		aR = m.G38
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, N+7505, g)
		a = m.M
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = m.G32
	if O == aU {
		goto K
	}
	aV = m.G31
	if O != aV {
		goto L
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		Q = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	Q = 0
M:
	b = k
	l = Q
	w = 0
	goto h
L:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if R != 0 {
		b = o
		l = R
		w = -1
		goto h
	}
	S = 0
	r = S
	s = o
	t = S
	goto m
e:
	F = b
	G = 0
	goto g
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		u = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	u = ae
	goto b
y:
	Y = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		af = Y
		B = h
		goto A
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto d
	}
	a2 = m.G23
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn12625(m, Z, a3)
	a = m.M
	if a4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	A = z
	goto p
z:
	if U <= h {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		A = y
		goto p
	}
	z = y
	X = W
	goto o
B:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto N
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ak, a8)
	a = m.M
	if a9 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	al = Fn12609(m, C)
	a = m.M
	if al == 0 {
		goto e
	}
	f = al
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	d = bd
	goto D
G:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw < av {
		H = e
		I = b
		J = av
		goto n
	}
	ax = aw
	goto H
}
