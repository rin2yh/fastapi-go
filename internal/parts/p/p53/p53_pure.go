//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p52"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, i, o, E, e, F, G, H, I, J, f, p, K, q int32
	var c, L, N, O, P, r, Q, R, S, T, s, U, t, g, V, W int32
	var X, Y, Z, u, v, w, h, j, aa, ab, x, ac, d, ad, y, ae int32
	var k, z, af, ag, l, ah, A, n, B int32
	var ai, aj, ak, al, am int64
	C = m.G0
	b = C - 96
	m.G0 = b
	D = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))) = i + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	if E == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	if l0 != 0 {
		goto e
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	if H == 2 {
		goto g
	}
	Fn187(m, b+95)
	a = m.M
g:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if G == J {
		goto h
	}
	f = b + 56
	p = 0
	K = m.G0
	q = 48
	c = K - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	m.G0 = c + q
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = N
	v = O
	w = P
j:
	if w != 1 {
		goto k
	}
	h = u
	j = v
l:
	if j != 0 {
		goto m
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	k = -1
a:
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = af + -1
	m.G0 = b + 96
	return k
n:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G0
	l = ag - 16
	m.G0 = l
	if i != -1 {
		goto o
	}
	ah = m.G2
	A = 8
	n = m.G1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ah+A)<<32 | base.I64_extend_i32_u(n+525876)
	Fn217(m, n+3861, l+A, n+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k = 0
	goto a
k:
	x = m.G1
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 205295
	ad = m.G2
	y = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(ad+y)<<32 | base.I64_extend_i32_u(d)
	ae = m.G1
	Fn217(m, ae+3861, d+y, x+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = m.G3
	if r == Q {
		goto b
	}
	R = m.G3
	S = m.Env.PyType_IsSubtype(m, r, R)
	a = m.M
	if S != 0 {
		goto b
	}
	T = m.G3
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < s {
		goto q
	}
	U = m.G3
	*(*int32)(unsafe.Add(a, uint32(U))) = s + 1
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
r:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto n
	}
	V = m.G3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	W = m.G1
	h = W + 526564
	j = g
	goto l
f:
	Fn189(m, b+56)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.T0[l1].(func(*base.Module, int32, int32))(m, b+8, b+4)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if am != 1 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = X
	v = Y
	w = Z
	goto j
m:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, j, aa, ab)
	a = m.M
	k = -1
	goto a
o:
	B = m.G1
	Fn217(m, B+205496, 125, B+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, q, E, F, r, e, c, f, h, s, t, G, H, I, u int32
	var J, v, w, K, L, i, x, N, j, n, O, k, o, P, y, p int32
	var Q, z, R, A, B, S, T, U, g, l, C, d int32
	D = m.G0
	b = D - 16
	m.G0 = b
	if l3&1 != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l2
	c = q
	f = 0
e:
	h = e + 1
	if -1 < base.I32_extend8_s(c) {
		goto f
	}
	s = c & 255
	if s == 128 {
		goto g
	}
	if s != 192 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	t = l3 + f<<3
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, b)
	a = m.M
	if I == 0 {
		goto i
	}
	d = 1
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(uint32(l3)>>1))
	a = m.M
	d = F
	goto a
j:
	d = 0
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 0 {
		e = g
		c = C
		f = l
		goto e
	}
	goto j
h:
	if c&1 == 0 {
		i = h
		x = 1610612768
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+1))
	i = e + 5
	x = L
k:
	if c&2 != 0 {
		goto l
	}
	j = i
	n = 0
m:
	if c&4 != 0 {
		goto n
	}
	k = j
	o = 0
o:
	if c&8 != 0 {
		goto p
	}
	y = k
	p = f
q:
	if c&16 == 0 {
		z = n
		goto r
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3+n&65535<<3)+4)))
	z = Q
r:
	if c&32 == 0 {
		A = o
		goto s
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l3+o&65535<<3)+4)))
	A = R
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = l3 + p<<3
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, b)
	a = m.M
	if U == 0 {
		goto t
	}
	d = 1
	goto a
i:
	g = h
	l = f + 1
	goto b
g:
	v = e + 3
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	K = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, w)
	a = m.M
	if K != 0 {
		goto u
	}
	g = v + w
	l = f
	goto b
f:
	u = c & 255
	J = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, u)
	a = m.M
	if J == 0 {
		g = h + u
		l = f
		goto b
	}
	d = 1
	goto a
u:
	d = 1
	goto a
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = i + 2
	n = N
	goto m
n:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	k = j + 2
	o = O
	goto o
p:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = k + 2
	p = P
	goto q
t:
	g = y
	l = p + 1
	goto b
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, L, al, N, h, v, O, l, n, am, an, P, f, o, Q int32
	var ao, g, w, R, S, ap, T, U, x, y, aq, ar, as, at, au, av int32
	var z, V, aw, ax, W, A, B, X, Y, Z, aa, ab, i, ac, C, d int32
	var p, q, r, ad, ay, az, D, aA, aB, E, ae, af, aC, s, F, ag int32
	var aD, G, aE, H, aF, I, j, t, aG, ah, k, aH, u, ai, aj, aI int32
	var aJ, aK, aL, J int32
	var e, c, aM, K, aN, aO, aP, aQ, aR, aS, aT int64
	ak = m.G0
	b = ak - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	i = b + 36
	if l3 == 0 {
		goto f
	}
	ac = l3 + -7
	if uint32(l3) < uint32(ac) {
		goto m
	}
	C = ac
n:
	d = 0
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+d))))
	q = base.I32_extend8_s(p)
	if q < 0 {
		goto p
	}
	if ((l2+3)&-4-l2-d)&3 != 0 {
		goto q
	}
	if uint32(C) <= uint32(d) {
		j = d
		goto g
	}
	r = d
r:
	ad = l2 + r
	ay = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if (ay|az)&-2139062144 != 0 {
		j = r
		goto g
	}
	D = r + 8
	if uint32(D) < uint32(C) {
		r = D
		goto r
	}
	j = D
g:
	if uint32(l3) <= uint32(j) {
		k = j
		goto b
	}
	t = j
s:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l2+t))))
	if aG < 0 {
		k = t
		goto b
	}
	ah = t + 1
	if l3 != ah {
		t = ah
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH != 0 {
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
v:
	J = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 96
	return
u:
	u = b | 4
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ai = base.I32_wrap_i64(K)
	if K&4294967296 == 0 {
		goto w
	}
	aj = ai + base.I32_wrap_i64(int64(uint64(K)>>40))&255
x:
	Fn463(m, b+56, l2, l3, ai, aj)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI != 1 {
		goto y
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	aR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aT
	aL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
	J = 1
	goto h
l:
	if l3 != 0 {
		goto A
	}
	L = 0
	Z = L
	aa = 1
	ab = L
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	J = 0
	goto h
k:
	Fn460(m, l0+4, l2, l3)
	a = m.M
	goto v
A:
	al = m.G2
	N = 0
	h = N
	v = l2
	O = l3
	l = 1
	n = N
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(al+48)<<32 | base.I64_extend_i32_u(b+32)
	am = m.G1
	Fn214(m, b+56, am+43173, b+48)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(f) <= uint32(n-h) {
		goto D
	}
	o = b + 36
	Q = 1
	ao = m.G0
	g = ao - 16
	m.G0 = g
	w = f + h
	if uint32(f) <= uint32(w) {
		goto E
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Z = X
	aa = A
	ab = B
	goto B
i:
	if an == 0 {
		goto G
	}
	m.Env.Free(m, P)
	a = m.M
G:
	X = W + f
	Y = O + -1
	if Y != 0 {
		h = X
		v = v + 1
		O = Y
		l = A
		n = B
		goto C
	}
	goto F
j:
	if f == 0 {
		goto H
	}
	base.MemoryCopy(m, V+z, P, f)
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = z
	A = aw
	B = ax
	goto i
D:
	if f == 0 {
		W = h
		A = l
		B = n
		goto i
	}
	z = h
	V = l
	goto j
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = av
	V = au
	goto j
E:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = 8
	U = S << 1
	if uint32(w) < uint32(U) {
		goto J
	}
	x = w
K:
	if uint32(x) < uint32(T) {
		goto L
	}
	y = x
M:
	Fn259(m, g+4, S, ap, y, Q, Q)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	x = U
	goto K
L:
	y = T
	goto M
N:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = at
	m.G0 = g + 16
	goto I
m:
	C = 0
	goto n
b:
	if uint32(k) < uint32(l3) {
		d = k
		goto o
	}
	goto f
q:
	k = d + 1
	goto b
p:
	e = 1103806595072
	aA = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+76402+p))))
	switch aB + -2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		c = e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto t
d:
	k = I + 1
	goto b
c:
	H = d + 2
	if uint32(l3) <= uint32(H) {
		c = 0
		goto a
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(l2+H))))
	if aF <= -65 {
		I = H
		goto d
	}
	c = 2203318222848
	goto a
R:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l2+af))))
	switch p + -240 {
	case 0:
		goto S
	default:
	case 4:
		goto T
	}
	if 2 < uint32((q+15)&255) {
		c = e
		goto a
	}
	if F < -64 {
		goto e
	}
	c = e
	goto a
U:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2+ae))))
	switch p + -224 {
	case 0:
		goto V
	default:
	case 13:
		goto W
	}
	if uint32((q+31)&255) < 12 {
		goto X
	}
	if q&-2 != -18 {
		c = e
		goto a
	}
	if s < -64 {
		goto c
	}
	c = e
	goto a
Y:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l2+E))))
	if -65 < aC {
		c = e
		goto a
	}
	I = E
	goto d
Q:
	af = d + 1
	if uint32(af) < uint32(l3) {
		goto R
	}
	c = 0
	goto a
P:
	ae = d + 1
	if uint32(ae) < uint32(l3) {
		goto U
	}
	c = 0
	goto a
O:
	E = d + 1
	if uint32(E) < uint32(l3) {
		goto Y
	}
	c = 0
	goto a
W:
	if -97 < s {
		c = e
		goto a
	}
	goto c
V:
	if s&-32 == -96 {
		goto c
	}
	c = e
	goto a
X:
	if s < -64 {
		goto c
	}
	c = e
	goto a
e:
	ag = d + 2
	if uint32(ag) < uint32(l3) {
		goto Z
	}
	c = 0
	goto a
T:
	if -113 < F {
		c = e
		goto a
	}
	goto e
S:
	if uint32((F+112)&255) < 48 {
		goto e
	}
	c = e
	goto a
Z:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l2+ag))))
	if !(aD <= -65) {
		c = 2203318222848
		goto a
	}
	G = d + 3
	if uint32(l3) <= uint32(G) {
		c = 0
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(l2+G))))
	if aE < -64 {
		I = G
		goto d
	}
	c = 3302829850624
	goto a
w:
	aj = l3
	goto x
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn437(m, b, aJ)
	a = m.M
	goto z
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, i, n, E, F, G, H, I, o, J, K, L, N, O int32
	var p, q, P, Q, r, R, s, t, u, g, f, d, S, T, v, U int32
	var e, V, w, W, h, j, x, X, Y, k, Z, y, l, z, A, aa int32
	var c, ab int32
	var ac, ad, ae, af, ag, B int64
	C = m.G0
	b = C - 128
	m.G0 = b
	D = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = i + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if E == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	F = m.G1
	Fn232(m, b+88, F+497576, l1, l2, b+12, 1)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ac != 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = I
	f = H
	d = G
a:
	if g != 1 {
		goto f
	}
	if f != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	j = 0
b:
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = X + -1
	m.G0 = b + 128
	return j
h:
	A = m.G1
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 202413
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G0
	k = Y - 16
	m.G0 = k
	if i != -1 {
		goto i
	}
	Z = m.G2
	y = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(Z+y)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+y, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	j = h
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto h
	}
	Fn434(m, b+88, o)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 0 {
		ad = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
		K = m.G1
		Fn265(m, b+24, K+480026, 7, b+56)
		a = m.M
		L = *(*int32)(unsafe.Add(a, uint32(b)+48))
		N = *(*int32)(unsafe.Add(a, uint32(b)+44))
		O = *(*int32)(unsafe.Add(a, uint32(b)+40))
		g = O
		f = N
		d = L
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = B
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = m.G9
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn222(m, b+88, Q, l0)
	a = m.M
	r = base.I32_wrap_i64(B)
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		g = u
		f = t
		d = s
		goto a
	}
	m.Env.Free(m, q)
	a = m.M
	g = u
	f = t
	d = s
	goto a
f:
	v = m.G1
	U = m.G0
	e = U - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 205295
	V = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(V+w)<<32 | base.I64_extend_i32_u(e)
	W = m.G1
	Fn217(m, W+3861, e+w, v+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn190(m, f, S, T)
	a = m.M
	j = 0
	goto b
i:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn448(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, k, E, F, G, H, I, p, e, q, r, g, J int32
	var K, L, N, O, h, s, P, t, c, Q, R, l, u, v, S, f int32
	var T, w, U, V, W, i, x, y, j, n, o, X, d, z, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, A int64
	B = m.G0
	b = B - 144
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if D&32 != 0 {
		j = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 60672
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if E != 2 {
		goto b
	}
	F = m.G1
	p = F + 604904
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
d:
	r = m.Env.PyObject_IsInstance(m, l0, e)
	a = m.M
	if -1 < r {
		goto e
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto f
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	if L == 2 {
		goto g
	}
	Fn187(m, b+143)
	a = m.M
g:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if K == O {
		goto h
	}
	h = b + 104
	s = 0
	P = m.G0
	t = 48
	c = P - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Q)
	Fn3039(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	m.G0 = c + t
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u != 0 {
		goto k
	}
	m.Env.PyErr_SetRaisedException(m, l)
	a = m.M
l:
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	i = 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		j = i
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		j = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
a:
	m.G0 = b + 144
	return j
h:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	n = m.G1
	o = 8
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 475994
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 492800
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + o
	z = m.G2
	A = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(z+28)<<(uint(A)%64) | base.I64_extend_i32_u(d+o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(z+o)<<(uint(A)%64) | base.I64_extend_i32_u(d)
	Y = m.G1
	Fn217(m, Y+3518, d+16, n+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G1
	Fn449(m, b+56, G+604900, b+8)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = I
	goto c
e:
	i = base.B2i32(r == 1)
	goto m
f:
	Fn189(m, b+104)
	a = m.M
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn190(m, u, V, W)
	a = m.M
	goto l
j:
	v = m.G1
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 205295
	T = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(T+w)<<32 | base.I64_extend_i32_u(f)
	U = m.G1
	Fn217(m, U+3861, f+w, v+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, H, l, e, I, J, n, K, f, L, c, N, o, p, i, q int32
	var O, g, r, P, d, h, s, Q, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, R, b, S, j, T int32
	k = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l
f:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if J != I+57 {
		goto g
	}
	n = e
h:
	K = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if f != 0 {
		goto i
	}
	o = 0
	p = K + 57
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		g = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	d = P
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0]))) = H
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if r != 0 {
		e = r
		goto f
	}
	goto e
c:
	O = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = O
	goto b
m:
	if c == 0 {
		goto e
	}
	q = c
	goto c
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if N&2 != 0 {
		goto m
	}
	o = base.B2i32(c == 0)
	p = c
	goto j
i:
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == L+57 {
		n = f
		goto h
	}
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if u == 0 {
		goto p
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if w == 0 {
		goto q
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if y == 0 {
		goto r
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if A == 0 {
		goto s
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if C == 0 {
		goto t
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if E == 0 {
		goto u
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if G != 0 {
		goto v
	}
	b = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = S + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if h == d {
		goto w
	}
	s = h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = s
	if h != d {
		d = h
		goto k
	}
	goto o
w:
	s = d + 1
	goto x
v:
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	b = R
	goto a
}
func Fn526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, g, D, s, i, t, h, u, E, F, n, v, w, o, c int32
	var G, j, d, b, e, k, H, I, J, K, x, L, N, y, O, f int32
	var P, p, z, l, Q, R, A, S, T int32
	var B, C int64
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r {
	case 0:
		goto d
	default:
	case 2:
		d = r
		b = q
		e = q
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto e
	}
	d = 1
	b = 0
	e = 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k == 0 {
		goto b
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	if 0 < I {
		goto f
	}
	J = m.G1
	K = m.G1
	Fn217(m, K+206209, 145, J+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = -1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O != y {
		goto g
	}
	z = y
	C = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l == 0 {
		goto c
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if R <= 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	return
j:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G1
	N = m.G1
	Fn217(m, N+206209, 145, L+494144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	d = o
	b = 0
	e = 1
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = g << 2
	i = m.Env.Malloc(m, s)
	a = m.M
	if i == 0 {
		goto l
	}
	t = 1
	h = 0
	u = g
n:
	if g<<2 == h {
		d = t
		b = g
		e = i
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if F <= 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(D+h)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i+h))) = n
	w = u + -1
	if w != 0 {
		h = h + 4
		u = w
		goto n
	}
	d = t
	b = g
	e = i
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = m.Env.Malloc(m, c)
	a = m.M
	if j == 0 {
		goto j
	}
	if c == 0 {
		d = o
		b = c
		e = j
		goto a
	}
	base.MemoryCopy(m, j, G, c)
	d = o
	b = c
	e = j
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	goto b
i:
	S = m.G1
	T = m.G1
	Fn217(m, T+206209, 145, S+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 0 {
		goto q
	}
	B = 1
r:
	z = f
	C = base.I64_extend_i32_u(f)<<32 | B
	goto h
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = m.Env.Malloc(m, f)
	a = m.M
	if p == 0 {
		goto p
	}
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, p, P, f)
s:
	B = base.I64_extend_i32_u(p)
	goto r
}
func Fn554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, A, i, f, B, C, D, E, F, g, q, G, r, c int32
	var H, I, J, K, e, L, N, O, s, P, Q, t, u, j, k, R int32
	var S, l, v, T, U, w, x, n, o, V, W, p, h, d int32
	var X, Y, Z, aa, ab, ac, ad, ae int64
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 2 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.Env.PyObject_CallOneArg(m, A, l1)
	a = m.M
	if i != 0 {
		d = i
		goto a
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto e
	}
	Fn187(m, b+95)
	a = m.M
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto f
	}
	g = b + 16
	q = 0
	G = m.G0
	r = 48
	c = G - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	m.G0 = c + r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	h = b + 16
	ab = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn440(m, b+48)
	a = m.M
	d = i
a:
	m.G0 = b + 96
	return d
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, b+16)
	a = m.M
	goto g
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&32 != 0 {
		goto h
	}
	K = m.G14
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e {
		goto b
	}
	L = m.G14
	*(*int32)(unsafe.Add(a, uint32(L))) = e + 1
	if e == 1073741823 {
		goto b
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	if e != 0 {
		goto b
	}
	O = m.G14
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < 2 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = P
	u = Q
j:
	j = t * 24
	k = u
k:
	if j != 0 {
		goto l
	}
	d = 0
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v) < 2 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = T
	x = U
n:
	n = w * 24
	o = x
o:
	if n != 0 {
		goto p
	}
	d = 0
	goto a
i:
	t = s
	u = l0 + 4
	goto j
l:
	Fn611(m, b+48, k, l1)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R != 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = S
r:
	if l == 0 {
		j = j + -24
		k = k + 24
		goto k
	}
	d = l
	goto a
q:
	Fn612(m, b+48)
	a = m.M
	l = 0
	goto r
m:
	w = v
	x = l0 + 4
	goto n
p:
	Fn613(m, b+48, o, l1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if V != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = W
t:
	if p == 0 {
		n = n + -24
		o = o + 24
		goto o
	}
	d = p
	goto a
s:
	Fn612(m, b+48)
	a = m.M
	p = 0
	goto t
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, b, aT, ay, az, ah, aA, aB, aC, at, aD, ai, aE, au, aU, aV int32
	var aW, aF, av int32
	var aX, aG, aY, aZ, aw, aH, aI, a0, a1, a2, a3, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, a4, a5, a6, d, z, A, B int64
	var C, D, E, F, a7, a8, e, l, a9, aJ, ba, f, G, H, I, J int64
	var K, L, N, aK, bb, g, n, aL, aM, bc, h, O, P, Q, R, S int64
	var T, U, bd, i, o, aN, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aO, ax, aP, aQ, as, aR int64
	aS = m.G0
	b = aS - 32
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT != 0 {
		goto d
	}
	av = 0
b:
	m.G0 = b + 32
	return av
d:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	aw = (aG + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto e
	}
	if 1 < uint32(l2) {
		goto f
	}
	aH = 0
	if l2 != 1 {
		aj = aH
		ak = aH
		goto a
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aI
	ak = aI
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(a4+aw)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aO = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aO)
	aE = 0
g:
	ax = *(*int64)(unsafe.Add(a, uint32(aD+ai)))
	aP = ax ^ int64(uint64(aO)>>25)&127*72340172838076673
	aQ = (aP ^ -1) & (aP + -72340172838076673) & -9187201950435737472
	if aQ == 0 {
		goto h
	}
	as = aQ
i:
	au = aD - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at<<4
	aU = *(*int32)(unsafe.Add(a, uint32(au+-8)))
	if l2 != aU {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(au+-12)))
	aW = m.Env.Memcmp(m, l1, aV, l2)
	a = m.M
	if aW == 0 {
		goto k
	}
j:
	aR = (as + -1) & as
	if aR != 0 {
		as = aR
		goto i
	}
h:
	if ax&(ax<<1)&-9187201950435737472 == 0 {
		goto l
	}
	av = 0
	goto b
e:
	if 16 < uint32(l2) {
		goto m
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = a5 ^ a6
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = a7 ^ a8
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(a9+aw)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
f:
	ay = l1 + l2
	if !(3 < uint32(l2)) {
		a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+-1))))
		a1 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a1
		ak = a0
		goto a
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(ay+-4))))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = a3
	ak = a2
	goto a
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	az = l1 + l2 + -16
	ba = *(*int64)(unsafe.Add(a, uint32(az)))
	f = aJ ^ ba
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(az)+8))
	g = aK ^ bb
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aA = l2
	aM = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aL+aw)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
n:
	bc = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aJ ^ bc
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bd = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aK ^ bd
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aN = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aM+aL)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aB = 16
	aC = aA + -16
	if uint32(aB) < uint32(aC) {
		ah = ah + aB
		aA = aC
		aM = aN
		goto n
	}
	r = aN
	goto c
k:
	av = au + -4
	goto b
l:
	aF = aE + 8
	ai = (ai + aF) & at
	aE = aF
	goto g
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var t, b, u, v, w, x, c, d, y, z, h, A, B, C, i, D int32
	var E, F, G, H, e, f, j, k, l, n, o, p, q, r int32
	var I, J, K, L, N, O, P, Q, s, R, S, T, U, V, g int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn545(m, b+8, u, v, l2, l4)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 1 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
a:
	m.G0 = b + 48
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = m.G15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z&base.B2i32(y == h) != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = c
	C = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = d
	i = 8
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	Fn452(m, b+i, D+i, l3, l4)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 1 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	g = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	e = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = C
	f = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = B
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l7)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn579(m, b+8, F, G, H)
	a = m.M
	s = 1
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if R == s {
		S = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
		U = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
		V = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
		g = s
		goto f
	}
	g = 0
	goto f
}
func Fn592(m *base.Module, l0 int32) {
	a := m.M
	var c, b, h, t, d, i, j, k, u, v, w, x, S, y, e, l int32
	var n, o, z, A, B, C, D, f, p, q, E, F, G, H, I, J int32
	var K, L, g, r, s, N, O, P, Q, R int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b == h {
	} else {
		if 16 < uint32(c) {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			y = b
			e = S + b<<3
			for {
				l = y + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l
				n = *(*int32)(unsafe.Add(a, uint32(e+4)))
				o = *(*int32)(unsafe.Add(a, uint32(e)))
				z = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < z {
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = A
					if A != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, o)
						a = m.M
					}
				}
				B = *(*int32)(unsafe.Add(a, uint32(n)))
				if 1073741823 < B {
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(n))) = C
					if C != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, n)
						a = m.M
					}
				}
				if h != l {
					y = l
					e = e + 8
					continue
				}
				break
				break
			}
		} else {
			t = b
			d = b<<3 + l0 + 8
			for {
				i = t + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+136)) = i
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				k = *(*int32)(unsafe.Add(a, uint32(d+-4)))
				u = *(*int32)(unsafe.Add(a, uint32(k)))
				if 1073741823 < u {
				} else {
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(k))) = v
					if v != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, k)
						a = m.M
					}
				}
				w = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = x
					if x != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, j)
						a = m.M
					}
				}
				if h != i {
					t = i
					d = d + 8
					continue
				}
				break
				break
			}
		}
	}
	if 16 < uint32(c) {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if K == 0 {
		} else {
			L = K
			g = J
			for {
				r = *(*int32)(unsafe.Add(a, uint32(g+4)))
				s = *(*int32)(unsafe.Add(a, uint32(g)))
				N = *(*int32)(unsafe.Add(a, uint32(s)))
				if 1073741823 < N {
				} else {
					O = N + -1
					*(*int32)(unsafe.Add(a, uint32(s))) = O
					if O != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, s)
						a = m.M
					}
				}
				P = *(*int32)(unsafe.Add(a, uint32(r)))
				if 1073741823 < P {
				} else {
					Q = P + -1
					*(*int32)(unsafe.Add(a, uint32(r))) = Q
					if Q != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, r)
						a = m.M
					}
				}
				R = L + -1
				if R != 0 {
					L = R
					g = g + 8
					continue
				}
				break
				break
			}
		}
		m.Env.Free(m, J)
		a = m.M
	} else {
		if c == 0 {
		} else {
			D = c
			f = l0 + 8
			for {
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				q = *(*int32)(unsafe.Add(a, uint32(f+-4)))
				E = *(*int32)(unsafe.Add(a, uint32(q)))
				if 1073741823 < E {
				} else {
					F = E + -1
					*(*int32)(unsafe.Add(a, uint32(q))) = F
					if F != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, q)
						a = m.M
					}
				}
				G = *(*int32)(unsafe.Add(a, uint32(p)))
				if 1073741823 < G {
				} else {
					H = G + -1
					*(*int32)(unsafe.Add(a, uint32(p))) = H
					if H != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, p)
						a = m.M
					}
				}
				I = D + -1
				if I != 0 {
					D = I
					f = f + 8
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, d, e, w, x, y, z, A, f, h, B, i, c int32
	var C, g, j, D, E, F, k, l, G, H, I, J, K, n, o, L int32
	var N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, p, q, r, s int64
	t = m.G0
	b = t - 176
	m.G0 = b
	if l2&1 == 0 {
		goto e
	}
	u = m.G15
	if l1 == u {
		goto f
	}
e:
	if l1 == l3 {
		goto g
	}
	if l4 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = m.Env.PyObject_CallOneArg(m, v, l1)
	a = m.M
	if d != 0 {
		goto h
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto i
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if y == 2 {
		goto j
	}
	Fn187(m, b+175)
	a = m.M
j:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if x == A {
		goto k
	}
	f = b + 136
	h = 0
	B = m.G0
	i = 48
	c = B - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(h)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(C)
	Fn3039(m, c+36, c+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.G0 = c + i
l:
	g = b + 136
	S = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
m:
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
b:
	m.G0 = b + 176
	return
n:
	N = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(N)
	goto b
d:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	if 0 < K {
		goto o
	}
	Fn224(m, d)
	a = m.M
c:
	if j == 0 {
		goto n
	}
	goto m
a:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(I)
	goto b
g:
	H = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(H)
	goto b
k:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
	goto b
h:
	Fn314(m, b+88, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if j != 1 {
		goto p
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	goto d
i:
	Fn189(m, b+136)
	a = m.M
	goto l
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if D != 0 {
		goto d
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if !(0 < F) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, j, A, d, k, h, e, B, C, D, E, F, f int32
	var l, G, n, c, H, g, i, o, p, q, I, J, K, r, s, t int32
	var u, L, N, O, P, Q, R, S, T, U, V, W, v int32
	var X, Y, Z, aa, ab, ac, ad, ae, w int64
	x = m.G0
	b = x - 112
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	A = m.G15
	if j == A {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
d:
	h = m.Env.PyType_GetQualName(m, d)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	if i != 0 {
		goto b
	}
	Fn426(m, b+64, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == -2 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = q
	s = I
	t = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	u = m.G2
	w = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(u+73)<<(uint(w)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(u+47)<<(uint(w)%64) | base.I64_extend_i32_u(b+52)
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn306(m, N, O, L+33790, b+64)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 1 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, R)
	a = m.M
h:
	Fn440(m, b+8)
	a = m.M
	v = P
i:
	m.G0 = b + 112
	return v
j:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(S+73)<<32 | base.I64_extend_i32_u(b+4)
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = Fn306(m, U, V, T+33830, b+64)
	a = m.M
	v = W
	goto i
e:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto k
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto l
	}
	Fn187(m, b+111)
	a = m.M
l:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto j
	}
	f = b + 72
	l = 0
	G = m.G0
	n = 48
	c = G - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(l)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	m.G0 = c + n
m:
	g = b + 72
	ab = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	i = 1
	goto f
k:
	Fn189(m, b+72)
	a = m.M
	goto m
b:
	K = m.G1
	r = -1
	s = 29
	t = K + 206471
	goto g
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, t, u, v, j, c, d, I, w, J, k, e, f, l, n, x int32
	var g, y, h, i, o, z, A, K, L, p, q, N, r, B, O, P int32
	var C, Q, R, S, s, D, T, U, V, W, E, F, X, Y, Z, b int32
	var G int64
	if l1 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l5 + 1
	c = H
	d = 45
e:
	if c&8388608 != 0 {
		goto f
	}
	e = 0
	f = j
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(l) <= uint32(f) {
		goto h
	}
	if c&16777216 != 0 {
		goto i
	}
	n = l - f
	x = 0
	switch int32(uint32(c)>>29) & 3 {
	default:
		g = x
	case 1, 3:
		goto j
	case 2:
		goto k
	}
b:
	y = c & 2097151
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = x
l:
	z = 65535
	if uint32(g&z) <= uint32(o&z) {
		goto m
	}
	A = 1
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	if L == 0 {
		o = o + A
		goto l
	}
	b = A
a:
	return b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = t & 2097152
	if u != 0 {
		goto n
	}
	v = -1
o:
	j = int32(uint32(u)>>21) + l5
	c = t
	d = v
	goto e
n:
	v = 43
	goto o
f:
	if l3 != 0 {
		goto p
	}
	k = 0
c:
	e = l2
	f = k + j
	goto g
p:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	w = base.B2i32(-65 < I)
	if l3 == 1 {
		k = w
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	k = w + base.B2i32(-65 < J)
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = Fn2775(m, E, F, d, e, l3)
	a = m.M
	if X != 0 {
		b = 1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, E, l4, l5)
	a = m.M
	b = Z
	goto a
q:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, p, l4, l5)
	a = m.M
	if W != 0 {
		b = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	return 0
m:
	C = 1
	Q = Fn2775(m, i, h, d, e, l3)
	a = m.M
	if Q != 0 {
		b = C
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, i, l4, l5)
	a = m.M
	if S != 0 {
		b = C
		goto a
	}
	s = 0
r:
	if uint32(s&65535) < uint32((n-g)&65535) {
		goto s
	}
	return 0
i:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(G)&-1612709888 | 536870960
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn2775(m, p, q, d, e, l3)
	a = m.M
	if N != 0 {
		b = 1
		goto a
	}
	r = 0
t:
	if uint32((l-f)&65535) <= uint32(r&65535) {
		goto q
	}
	B = 1
	O = *(*int32)(unsafe.Add(a, uint32(q)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, p, 48)
	a = m.M
	if P == 0 {
		r = r + B
		goto t
	}
	b = B
	goto a
k:
	g = int32(uint32(n&65534) >> 1)
	goto b
j:
	g = n
	goto b
s:
	D = 1
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	if U == 0 {
		s = s + D
		goto r
	}
	b = D
	goto a
}
func Fn897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, s, g, i, t, u, v, j, w, x, k, y, z, A int32
	var B, l, C, D, E, F, G, H, I, J, c, e, n, o, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, p, h int32
	var aa, ab, ac, ad, ae, q int32
	var af, ag, ah, ai int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				J = Fn858(m, g, l1)
				a = m.M
				c = J
			} else {
				x = m.G1
				k = 1
				y = *(*int32)(unsafe.Add(a, uint32(l1)))
				z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					af = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = af
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn858(m, g, b+16)
					a = m.M
					if D != 0 {
						c = l
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			n = f<<2 + -4
			o = c
			for {
				if o&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn858(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn858(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					e = e + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		q = ae
	}
	m.G0 = b + 32
	return q
}
func Fn903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, G, H, ah, i, I, ai, aj, ak, J, j, K, k, L, l int32
	var N, n, O, P, o, Q, f, al, am, an, ao, ap, aq, R, S, T int32
	var ar, as, at, au, av, U, g, aw, d, p, V, ax, ay, q, r, az int32
	var aA, s, W, aB, aC, aD, t, u, aE, aF, v, X, aG, aH, w, aI int32
	var aJ, aK, aL, aM, aN, e, x, Y, aO, aP, y, z, aQ, aR, A, Z int32
	var aS, aT, aU, B, C, aV, aW, D, aa, aX, aY, E, c, ab, ac, aZ int32
	var a0, a1, a2, a3, ad int32
	var a4, F, a5, ae, af, h, a6 int64
	ag = m.G0
	b = ag - 48
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ah = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	I = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	J = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+76401, I)
	a = m.M
	if H == 0 {
		ac = J
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(i)))
	j = i
	K = H
	k = i + 8
	L = J
	F = (a4 ^ -1) & -9187201950435737472
	l = 0
f:
	if F != 0 {
		o = j
		Q = k
		h = F
		goto g
	}
	N = j
	n = k
h:
	O = n + 8
	P = N + -32
	a5 = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = -9187201950435737472
	af = a5 & ae
	if af == ae {
		N = P
		n = O
		goto h
	}
	o = P
	Q = O
	h = af ^ -9187201950435737472
g:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o - int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(f)%32))&60 + -4
	if L&f != 0 {
		c = f
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if al&128 != 0 {
		goto i
	}
	if l&1 == 0 {
		goto b
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+208740, 2)
	a = m.M
	if aq == 0 {
		goto b
	}
	c = 1
a:
	ab = K + -1
	if ab != 0 {
		j = o
		K = ab
		k = Q
		L = c
		F = (h + -1) & h
		l = f
		goto f
	}
	ac = c
e:
	if ac != 0 {
		ad = I
		goto j
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a0, aZ+208778, 1)
	a = m.M
	ad = a3
j:
	m.G0 = b + 48
	return ad
b:
	aN = m.G0
	e = aN - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y&33554432 != 0 {
		goto k
	}
	if Y&67108864 != 0 {
		goto l
	}
	aO = Fn524(m, x, l1)
	a = m.M
	E = aO
c:
	m.G0 = e + 16
	c = E
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&1 != 0 {
		goto m
	}
	T = 1
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, S, ar+209068, T)
	a = m.M
	if at != 0 {
		c = T
		goto a
	}
m:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 521948
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	U = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + U
	g = b + 32
	aw = m.G0
	d = aw - U
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V&33554432 != 0 {
		goto n
	}
	if V&67108864 != 0 {
		goto o
	}
	ax = Fn524(m, p, g)
	a = m.M
	w = ax
d:
	m.G0 = d + 16
	if w != 0 {
		c = 1
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aI+75299, 2)
	a = m.M
	c = aM
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	t = 9
	u = aD
p:
	aE = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+86023+u&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+t+-2))) = uint8(aF)
	v = t + -1
	X = int32(uint32(u) >> 4)
	if X != 0 {
		t = v
		u = X
		goto p
	}
	aG = m.G1
	aH = Fn789(m, g, 1, aG+476457, 2, d+8+v+-1, 9-v)
	a = m.M
	w = aH
	goto d
n:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 9
	r = ay
q:
	az = m.G1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+477204+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+q+-2))) = uint8(aA)
	s = q + -1
	W = int32(uint32(r) >> 4)
	if W != 0 {
		q = s
		r = W
		goto q
	}
	aB = m.G1
	aC = Fn789(m, g, 1, aB+476457, 2, d+8+s+-1, 9-s)
	a = m.M
	w = aC
	goto d
l:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	B = 9
	C = aU
r:
	aV = m.G1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+86023+C&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+B+-2))) = uint8(aW)
	D = B + -1
	aa = int32(uint32(C) >> 4)
	if aa != 0 {
		B = D
		C = aa
		goto r
	}
	aX = m.G1
	aY = Fn789(m, l1, 1, aX+476457, 2, e+8+D+-1, 9-D)
	a = m.M
	E = aY
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 9
	z = aP
s:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+477204+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(aR)
	A = y + -1
	Z = int32(uint32(z) >> 4)
	if Z != 0 {
		y = A
		z = Z
		goto s
	}
	aS = m.G1
	aT = Fn789(m, l1, 1, aS+476457, 2, e+8+A+-1, 9-A)
	a = m.M
	E = aT
	goto c
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, E, F, aj, h, G, ak, al, am, H, i, I, j, J, k int32
	var K, l, L, N, n, O, o, an, ao, ap, aq, ar, as, P, Q, R int32
	var at, au, av, aw, ax, S, f, ay, d, T, U, az, p, aA, aB, q int32
	var aC, aD, r, aE, aF, s, aG, aH, t, aI, aJ, aK, aL, aM, aN, e int32
	var V, W, aO, u, aP, aQ, v, aR, aS, w, aT, aU, x, aV, aW, y int32
	var c, X, Y, aX, aY, aZ, a0, a1, Z int32
	var a2, z, a3, aa, ab, g, a4, ac, a5, A, ad, B, ae, af, a6, C int64
	var ag, D, ah int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	aj = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	G = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+76401, G)
	a = m.M
	if F == 0 {
		Y = H
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(h)))
	i = h
	I = F
	j = h + 8
	J = H
	z = (a2 ^ -1) & -9187201950435737472
	k = 0
f:
	if z != 0 {
		n = i
		O = j
		g = z
		goto g
	}
	K = i
	l = j
h:
	L = l + 8
	N = K + -64
	a3 = *(*int64)(unsafe.Add(a, uint32(l)))
	aa = -9187201950435737472
	ab = a3 & aa
	if ab == aa {
		K = N
		l = L
		goto h
	}
	n = N
	O = L
	g = ab ^ -9187201950435737472
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n - base.I32_wrap_i64(base.I64_ctz(g))&120 + -8
	o = 1
	if J&o != 0 {
		c = o
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if an&128 != 0 {
		goto i
	}
	if k&1 == 0 {
		goto b
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+208740, 2)
	a = m.M
	if as == 0 {
		goto b
	}
	c = 1
a:
	X = I + -1
	if X != 0 {
		i = n
		I = X
		j = O
		J = c
		z = (g + -1) & g
		k = o
		goto f
	}
	Y = c
e:
	if Y != 0 {
		Z = G
		goto j
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, aX+208778, 1)
	a = m.M
	Z = a1
j:
	m.G0 = b + 48
	return Z
b:
	aN = m.G0
	e = aN - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W&33554432 != 0 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(V)))
	if W&67108864 != 0 {
		goto l
	}
	aO = Fn913(m, af, l1)
	a = m.M
	y = aO
c:
	m.G0 = e + 16
	c = y
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&1 != 0 {
		goto m
	}
	R = 1
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(P)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, Q, at+209068, R)
	a = m.M
	if av != 0 {
		c = R
		goto a
	}
m:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 521948
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	S = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + S
	f = b + 32
	ay = m.G0
	d = ay - S
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U&33554432 != 0 {
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(T)))
	if U&67108864 != 0 {
		goto o
	}
	az = Fn913(m, ac, f)
	a = m.M
	t = az
d:
	m.G0 = d + 16
	if t != 0 {
		c = 1
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aI+75299, 2)
	a = m.M
	c = aM
	goto a
o:
	r = 17
	B = ac
p:
	aE = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+86023+base.I32_wrap_i64(B)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+r+-2))) = uint8(aF)
	s = r + -1
	ae = int64(uint64(B) >> 4)
	if ae != 0 {
		r = s
		B = ae
		goto p
	}
	aG = m.G1
	aH = Fn789(m, f, 1, aG+476457, 2, d+s+-1, 17-s)
	a = m.M
	t = aH
	goto d
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(T)))
	p = 17
	A = a5
q:
	aA = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+477204+base.I32_wrap_i64(A)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+p+-2))) = uint8(aB)
	q = p + -1
	ad = int64(uint64(A) >> 4)
	if ad != 0 {
		p = q
		A = ad
		goto q
	}
	aC = m.G1
	aD = Fn789(m, f, 1, aC+476457, 2, d+q+-1, 17-q)
	a = m.M
	t = aD
	goto d
l:
	w = 17
	D = af
r:
	aT = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+86023+base.I32_wrap_i64(D)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+w+-2))) = uint8(aU)
	x = w + -1
	ah = int64(uint64(D) >> 4)
	if ah != 0 {
		w = x
		D = ah
		goto r
	}
	aV = m.G1
	aW = Fn789(m, l1, 1, aV+476457, 2, e+x+-1, 17-x)
	a = m.M
	y = aW
	goto c
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(V)))
	u = 17
	C = a6
s:
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+477204+base.I32_wrap_i64(C)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(aQ)
	v = u + -1
	ag = int64(uint64(C) >> 4)
	if ag != 0 {
		u = v
		C = ag
		goto s
	}
	aR = m.G1
	aS = Fn789(m, l1, 1, aR+476457, 2, e+v+-1, 17-v)
	a = m.M
	y = aS
	goto c
}
func Fn919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, n, J, K, L, o, p, e, f, g, q, r, h, s int32
	var i, t, u, j, v, k, w, N, x, y, z, O, P, Q, R, S int32
	var A, B, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, C, D, ah, ai, aj, ak, al, E int32
	var am, l, an, F, G, d, ao int64
	H = m.G0
	b = H - 32
	m.G0 = b
	I = m.G1
	n = 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+76401, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		D = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	f = e
	g = e + 8
	q = o
	r = p
	l = (am ^ -1) & -9187201950435737472
	h = 0
c:
	if l != 0 {
		j = f
		v = g
		d = l
		goto d
	}
	s = f
	i = g
e:
	t = i + 8
	u = s + -128
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	F = -9187201950435737472
	G = an & F
	if G == F {
		s = u
		i = t
		goto e
	}
	j = u
	v = t
	d = G ^ -9187201950435737472
d:
	k = 1
	if q&k != 0 {
		c = k
		goto a
	}
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240 + -16
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&128 != 0 {
		goto f
	}
	if h&1 != 0 {
		goto g
	}
h:
	ag = Fn920(m, w, l1)
	a = m.M
	c = ag
a:
	C = r + -1
	if C != 0 {
		f = j
		g = v
		q = c
		r = C
		l = (d + -1) & d
		h = k
		goto c
	}
	D = c
b:
	if D != 0 {
		E = n
		goto i
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+208778, 1)
	a = m.M
	E = al
i:
	m.G0 = b + 32
	return E
g:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+208740, 2)
	a = m.M
	if af != 0 {
		c = 1
		goto a
	}
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&1 != 0 {
		A = x
		B = y
		goto j
	}
	z = 1
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, y, O+209068, z)
	a = m.M
	if Q != 0 {
		c = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = R
	B = S
j:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 521948
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	V = Fn920(m, w, b+16)
	a = m.M
	if V != 0 {
		c = 1
		goto a
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
	a = m.M
	c = aa
	goto a
}
func Fn942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, F, G, ai, i, H, aj, ak, al, I, j, J, k, K, l int32
	var L, n, N, O, o, P, p, f, am, an, ao, ap, aq, ar, Q, R int32
	var S, as, at, au, av, aw, T, g, ax, d, U, V, ay, az, q, r int32
	var aA, aB, s, W, aC, aD, t, u, aE, aF, v, X, aG, aH, w, aI int32
	var aJ, aK, aL, aM, aN, e, Y, Z, aO, aP, x, y, aQ, aR, z, aa int32
	var aS, aT, A, B, aU, aV, C, ab, aW, aX, D, c, ac, ad, aY, aZ int32
	var a0, a1, a2, ae int32
	var a3, E, a4, af, ag, h, a5 int64
	ah = m.G0
	b = ah - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ai = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	I = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+76401, H)
	a = m.M
	if G == 0 {
		ad = I
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(i)))
	j = i
	J = G
	k = i + 8
	K = I
	E = (a3 ^ -1) & -9187201950435737472
	l = 0
f:
	if E != 0 {
		o = j
		P = k
		h = E
		goto g
	}
	L = j
	n = k
h:
	N = n + 8
	O = L + -32
	a4 = *(*int64)(unsafe.Add(a, uint32(n)))
	af = -9187201950435737472
	ag = a4 & af
	if ag == af {
		L = O
		n = N
		goto h
	}
	o = O
	P = N
	h = ag ^ -9187201950435737472
g:
	p = 1
	if K&p != 0 {
		c = p
		goto a
	}
	f = o - int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>1)&60 + -4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto i
	}
	if l&1 == 0 {
		goto b
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208740, 2)
	a = m.M
	if ar == 0 {
		goto b
	}
	c = 1
a:
	ac = J + -1
	if ac != 0 {
		j = o
		J = ac
		k = P
		K = c
		E = (h + -1) & h
		l = p
		goto f
	}
	ad = c
e:
	if ad != 0 {
		ae = H
		goto j
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+208778, 1)
	a = m.M
	ae = a2
j:
	m.G0 = b + 32
	return ae
b:
	aN = m.G0
	e = aN - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y&33554432 != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y&67108864 != 0 {
		goto l
	}
	aO = Fn944(m, Z, l1)
	a = m.M
	D = aO
c:
	m.G0 = e + 16
	c = D
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&1 != 0 {
		goto m
	}
	S = 1
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, R, as+209068, S)
	a = m.M
	if au != 0 {
		c = S
		goto a
	}
m:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + 521948
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	T = 16
	g = b + T
	ax = m.G0
	d = ax - T
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U&33554432 != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if U&67108864 != 0 {
		goto o
	}
	ay = Fn944(m, V, g)
	a = m.M
	w = ay
d:
	m.G0 = d + 16
	if w != 0 {
		c = 1
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aI+75299, 2)
	a = m.M
	c = aM
	goto a
o:
	t = V
	u = 9
p:
	aE = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+86023+t&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+u+-2))) = uint8(aF)
	v = u + -1
	X = int32(uint32(t) >> 4)
	if X != 0 {
		t = X
		u = v
		goto p
	}
	aG = m.G1
	aH = Fn789(m, g, 1, aG+476457, 2, d+8+v+-1, 9-v)
	a = m.M
	w = aH
	goto d
n:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 9
	r = az
q:
	aA = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+477204+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+q+-2))) = uint8(aB)
	s = q + -1
	W = int32(uint32(r) >> 4)
	if W != 0 {
		q = s
		r = W
		goto q
	}
	aC = m.G1
	aD = Fn789(m, g, 1, aC+476457, 2, d+8+s+-1, 9-s)
	a = m.M
	w = aD
	goto d
l:
	A = Z
	B = 9
r:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+86023+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+B+-2))) = uint8(aV)
	C = B + -1
	ab = int32(uint32(A) >> 4)
	if ab != 0 {
		A = ab
		B = C
		goto r
	}
	aW = m.G1
	aX = Fn789(m, l1, 1, aW+476457, 2, e+8+C+-1, 9-C)
	a = m.M
	D = aX
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	x = 9
	y = aP
s:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+477204+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(aR)
	z = x + -1
	aa = int32(uint32(y) >> 4)
	if aa != 0 {
		x = z
		y = aa
		goto s
	}
	aS = m.G1
	aT = Fn789(m, l1, 1, aS+476457, 2, e+8+z+-1, 9-z)
	a = m.M
	D = aT
	goto c
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, i, c, r, f, s, t, u, v, w, j, x, y int32
	var z, A, B, h, C, D, E, F, G, H, I, k, J, e, K, L int32
	var N, O, P, Q, R, l, S, g, T, U, V, W, X, Y, Z, aa int32
	var ab, n, d, ac int32
	var ad, ae, af, ag int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p != 0 {
		d = 1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if q != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if r&128 != 0 {
		goto e
	}
	f = 1
	if i&f == 0 {
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+208740, 2)
	a = m.M
	if w == 0 {
		goto b
	}
	d = f
a:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	m.G0 = b + 32
	return l0
c:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(l)
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(S)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if T&128 != 0 {
		goto f
	}
	U = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	if U != 0 {
		d = l
		goto a
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(n)
	d = n
	goto a
b:
	L = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	if L != 0 {
		d = f
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+209496, 2)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	goto c
d:
	k = m.G1
	J = m.G0
	e = J - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 141
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k + 75351
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k + 521884
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = 1
	if i&j != 0 {
		goto h
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+209068, 1)
	a = m.M
	if B != 0 {
		d = j
		goto a
	}
h:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 7
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	D = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l1, b+16)
	a = m.M
	if D != 0 {
		d = h
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+209496, 2)
	a = m.M
	if I != 0 {
		d = h
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 7
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 521948
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	W = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if W != 0 {
		goto i
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+75299, 2)
	a = m.M
	if ab == 0 {
		goto g
	}
i:
	d = 1
	goto a
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, B, i, n, C, D, E, F, G, o, H, I, J, K, L int32
	var p, N, O, P, q, r, s, Q, R, h, f, d, S, T, t, U int32
	var e, V, u, W, g, X, j, v, Y, Z, k, aa, w, l, x, y int32
	var ab, c, ac int32
	var ad, ae, af, ag, ah, z, ai, aj int64
	A = m.G0
	b = A - 128
	m.G0 = b
	B = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = i + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if C == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	D = m.G1
	Fn232(m, b+88, D+496880, l1, l2, b+12, 1)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ad != 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = G
	f = F
	d = E
a:
	if h != 1 {
		goto f
	}
	if f != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	j = 0
b:
	v = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0]))) = Y + -1
	m.G0 = b + 128
	return j
h:
	y = m.G1
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 202413
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G0
	k = Z - 16
	m.G0 = k
	if i != -1 {
		goto i
	}
	aa = m.G2
	w = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aa+w)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+w, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 0
	j = g
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto h
	}
	Fn434(m, b+88, o)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		ae = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
		I = m.G1
		Fn265(m, b+24, I+480026, 7, b+56)
		a = m.M
		J = *(*int32)(unsafe.Add(a, uint32(b)+48))
		K = *(*int32)(unsafe.Add(a, uint32(b)+44))
		L = *(*int32)(unsafe.Add(a, uint32(b)+40))
		h = L
		f = K
		d = J
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	z = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	N = m.G36
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn222(m, b+88, O, l0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 1 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		h = s
		f = r
		d = q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.Env.Free(m, R)
	a = m.M
	h = s
	f = r
	d = q
	goto a
f:
	t = m.G1
	U = m.G0
	e = U - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 205295
	V = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(V+u)<<32 | base.I64_extend_i32_u(e)
	W = m.G1
	Fn217(m, W+3861, e+u, t+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn190(m, f, S, T)
	a = m.M
	j = 0
	goto b
i:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn987(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, i, p, D, E, e, f, q, F, G, H, I, d, J int32
	var g, j, r, k, s, K, L, t, N, O, h, P, Q, u, v, R int32
	var S, l, T, w, n, x, U, o, V, c, y, z, W int32
	var X, Y, A int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if i <= -1 {
		goto b
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = i + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[1]))))
	if D == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = E
d:
	if e == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == e {
		goto f
	}
	q = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	if f != e {
		e = f
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F == -1 {
		goto h
	}
	G = m.G1
	Fn988(m, b+4, l0+36, G+52614, 0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = H
	k = I
i:
	s = m.Env.PyUnicode_FromStringAndSize(m, k, r)
	a = m.M
	if s == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K == 0 {
		goto k
	}
	m.Env.Free(m, k)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = L + -1
	u = s
l:
	v = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0]))) = R + -1
	m.G0 = b + 64
	return u
m:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	y = m.G2
	A = 32
	z = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(A)%64) | base.I64_extend_i32_u(c+z)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+z)<<(uint(A)%64) | base.I64_extend_i32_u(c)
	W = m.G1
	Fn217(m, W+3518, c+16, o+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	U = m.G1
	Fn167(m, U+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G0
	l = S - 16
	m.G0 = l
	if i != -1 {
		goto p
	}
	T = m.G2
	w = 8
	n = m.G1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(T+w)<<32 | base.I64_extend_i32_u(n+525876)
	Fn217(m, n+3861, l+w, n+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	N = Fn439(m, b+44, t+206518, 24)
	a = m.M
	if N != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	Q = m.G2
	Fn190(m, h, 12, Q+59)
	a = m.M
	u = 0
	goto l
f:
	q = e + 1
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if d != 0 {
		goto q
	}
	j = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	r = d
	k = j
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	g = m.Env.Malloc(m, d)
	a = m.M
	if g == 0 {
		goto o
	}
	if d == 0 {
		j = g
		goto a
	}
	base.MemoryCopy(m, g, J, d)
	j = g
	goto a
p:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn989(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, g, k, A, B, d, e, l, C, D, n, E, F, o int32
	var G, p, H, I, q, J, K, f, L, N, r, s, O, P, h, Q int32
	var t, i, u, R, j, S, c, v, w, T int32
	var U, V, x int64
	y = m.G0
	b = y - 64
	m.G0 = b
	z = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if A == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = B
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	if e != d {
		d = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C == -1 {
		goto g
	}
	D = m.G1
	Fn988(m, b+4, l0+36, D+52614, 0)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyUnicode_FromStringAndSize(m, o, G)
	a = m.M
	if p == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H == 0 {
		goto j
	}
	m.Env.Free(m, o)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I + -1
	r = p
k:
	s = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = O + -1
	m.G0 = b + 64
	return r
l:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = m.G1
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = m.G1
	Fn167(m, R+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = m.G0
	h = P - 16
	m.G0 = h
	if g != -1 {
		goto n
	}
	Q = m.G2
	t = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(Q+t)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+t, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	J = Fn439(m, b+40, q+206518, 24)
	a = m.M
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	U = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	N = m.G2
	Fn190(m, f, 12, N+59)
	a = m.M
	r = 0
	goto k
e:
	l = d + 1
	goto f
g:
	n = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + n
	E = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(E+94)<<32 | base.I64_extend_i32_u(b+28)
	F = m.G1
	Fn214(m, b+4, F+32825, b+n)
	a = m.M
	goto h
n:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, i, o, F, G, e, f, H, p, I, q, J, r, K int32
	var L, g, N, O, s, P, Q, t, R, S, T, U, V, j, h, u int32
	var W, d, X, v, Y, Z, aa, w, x, ab, ac, k, ad, y, l, z int32
	var n, ae, c, A, B, af int32
	var ag, ah, C int64
	D = m.G0
	b = D - 96
	m.G0 = b
	E = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if i <= -1 {
		goto e
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))) = i + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	if F == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = G
g:
	if e == -1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = base.B2i32(f == e)
	if f == e {
		goto i
	}
	p = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p
	if H == 0 {
		e = f
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I != -1 {
		goto k
	}
	q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if q != 0 {
		t = q
		goto a
	}
	J = m.G1
	Fn167(m, J+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = m.G1
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	A = m.G2
	C = 32
	B = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(A+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+B)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(A+B)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	af = m.G1
	Fn217(m, af+3518, c+16, n+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G0
	k = ac - 16
	m.G0 = k
	if i != -1 {
		goto n
	}
	ad = m.G2
	y = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ad+y)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+y, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = ab + -1
	m.G0 = b + 96
	return w
c:
	w = 0
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, j, Z, aa)
	a = m.M
	goto c
p:
	u = m.G1
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 205295
	X = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(X+v)<<32 | base.I64_extend_i32_u(d)
	Y = m.G1
	Fn217(m, Y+3861, d+v, u+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j != 0 {
		goto o
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S + -1
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if T != 1 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = V
	h = U
	goto d
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = R + -1
	w = t
	goto b
k:
	s = 0
	Fn1029(m, b+8, l0+36, s, s, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Q
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	K = Fn439(m, b+76, r+206518, 24)
	a = m.M
	if K != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	O = m.G1
	j = g
	h = O + 526220
	goto d
i:
	p = e + 1
	goto j
n:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, c, d, i, j, k, y, l, z, A, B, n, C, D, E, e int32
	var F, f, G, H, I, J, K, g, o, L, p, b, N, q, r, h int32
	var s, t, u, v, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, w int64
	var ac float64
	x = m.G0
	c = x - 96
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < 0 {
		goto h
	}
	j = 1
i:
	switch j {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k = m.Env.PyLong_FromLongLong(m, P)
	a = m.M
	if k != 0 {
		e = k
		goto b
	}
	y = m.G1
	Fn167(m, y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = m.G1
	Fn167(m, O+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 96
	return
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	goto c
f:
	h = c + 56
	Y = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	w = 1
	goto d
n:
	Fn189(m, c+56)
	a = m.M
	goto f
o:
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto c
	}
	goto a
b:
	F = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < F {
		w = 0
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto n
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	if I == 2 {
		goto p
	}
	Fn187(m, c+95)
	a = m.M
p:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	if H == K {
		goto m
	}
	g = c + 56
	o = 0
	L = m.G0
	p = 48
	b = L - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = T
	m.G0 = b + p
	goto f
j:
	Fn459(m, c+8, l4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = E
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	n = m.Env.PyUnicode_FromStringAndSize(m, A, B)
	a = m.M
	if n != 0 {
		e = n
		goto b
	}
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	l = m.Env.PyFloat_FromDouble(m, ac)
	a = m.M
	if l != 0 {
		e = l
		goto b
	}
	z = m.G1
	Fn167(m, z+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = i ^ -2147483648
	goto i
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, e, u, v, w, i, f, x, g, d, y, z, A, j, B int32
	var C, h, k, D, E, F, l, G, H, c, n, o, p, q, r, s int32
	var I, J, K, L, N, O, P, Q, R, S, T int64
	t = m.G0
	b = t - 144
	m.G0 = b
	e = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = I
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if u != 2 {
		goto b
	}
	i = e + 504380
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+8, f, i)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 1 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 144
	return
b:
	v = m.G1
	w = Fn272(m, v+504376, b+128)
	a = m.M
	i = w
	goto c
d:
	g = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = O
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if y != 2 {
		goto e
	}
	j = g + 504412
f:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn973(m, b+48, f, B)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if C == 0 {
		goto g
	}
	c = b + 48
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	z = m.G1
	A = Fn272(m, z+504408, b+8)
	a = m.M
	j = A
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if k == 2 {
		goto j
	}
	p = k
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(p)
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if r == 2 {
		goto l
	}
	s = r
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(s)
	goto a
g:
	h = m.G1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	P = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if D != 2 {
		goto n
	}
	l = h + 504396
o:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn973(m, b+88, f, G)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if H == 0 {
		goto i
	}
	c = b + 88
	goto h
n:
	E = m.G1
	F = Fn272(m, E+504392, b+8)
	a = m.M
	l = F
	goto o
j:
	p = 0
	goto k
l:
	s = q
	goto m
}
func Fn1051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, n, A, B, C, p, q, D, e, g, E, F, G, H, I int32
	var o, h, r, J, c, K, L, s, i, f, j, N, O, P, Q, R int32
	var k, t, S, u, d, T, v, w, x, y, l int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak int64
	z = m.G0
	b = z - 128
	m.G0 = b
	n = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = U
	A = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if A != 2 {
		goto c
	}
	p = n + 503244
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	e = m.Env.PyObject_GetAttr(m, q, D)
	a = m.M
	if e != 0 {
		goto e
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto f
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	if G == 2 {
		goto g
	}
	Fn187(m, b+127)
	a = m.M
g:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	if F == I {
		goto h
	}
	o = 48
	h = b + o
	r = 0
	J = m.G0
	c = J - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(K)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	m.G0 = c + o
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = L
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = b + 48
	Z = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	f = m.Env.PyObject_Repr(m, s)
	a = m.M
	if f != 0 {
		goto j
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if P == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if O == R {
		goto m
	}
	k = b + 88
	t = 0
	S = m.G0
	u = 48
	d = S - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(t)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(T)
	Fn3039(m, d+36, d+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ag
	m.G0 = d + u
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 88
	ah = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
a:
	Fn440(m, b)
	a = m.M
b:
	m.G0 = b + 128
	return
c:
	B = m.G1
	C = Fn272(m, B+503240, b)
	a = m.M
	p = C
	goto d
m:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+88)
	a = m.M
	goto n
j:
	Fn434(m, l0, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	Fn434(m, l0, e)
	a = m.M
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
f:
	Fn189(m, b+48)
	a = m.M
	s = q
	goto i
}
func Fn1185(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, i, o, F, G, e, f, H, p, q, I, J, r, K int32
	var s, L, t, N, O, g, P, Q, R, S, T, U, j, h, u, V int32
	var d, W, v, X, Y, Z, w, x, aa, ab, k, ac, y, l, z, n int32
	var ad, c, A, B, ae, af int32
	var ag, ah, C int64
	D = m.G0
	b = D - 96
	m.G0 = b
	E = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))) = i + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	if F == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = G
e:
	if e == -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = base.B2i32(f == e)
	if f == e {
		goto g
	}
	p = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	if H == 0 {
		e = f
		goto e
	}
	q = 8
	Fn1186(m, b+q, l0+q)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = m.Env.PyUnicode_FromStringAndSize(m, r, K)
	a = m.M
	if s == 0 {
		goto j
	}
	if J == 0 {
		goto k
	}
	m.Env.Free(m, r)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L + -1
	w = s
l:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = aa + -1
	m.G0 = b + 96
	return w
j:
	af = m.G1
	Fn167(m, af+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = m.G1
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	A = m.G2
	C = 32
	B = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(A+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+B)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(A+B)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	ae = m.G1
	Fn217(m, ae+3518, c+16, n+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G0
	k = ab - 16
	m.G0 = k
	if i != -1 {
		goto o
	}
	ac = m.G2
	y = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ac+y)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+y, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = 0
	goto l
p:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, j, Y, Z)
	a = m.M
	goto a
q:
	u = m.G1
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 205295
	W = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(W+v)<<32 | base.I64_extend_i32_u(d)
	X = m.G1
	Fn217(m, X+3861, d+v, u+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if j != 0 {
		goto p
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 1 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = U
	h = T
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	N = Fn439(m, b+76, t+206518, 24)
	a = m.M
	if N != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	Q = m.G1
	j = g
	h = Q + 526220
	goto b
g:
	p = e + 1
	goto h
o:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1187(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, i, o, F, G, e, f, H, p, q, I, J, r, K int32
	var s, L, t, N, O, g, P, Q, R, S, T, U, j, h, u, V int32
	var d, W, v, X, Y, Z, w, x, aa, ab, k, ac, y, l, z, n int32
	var ad, c, A, B, ae, af int32
	var ag, ah, C int64
	D = m.G0
	b = D - 96
	m.G0 = b
	E = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))) = i + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	if F == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = G
e:
	if e == -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = base.B2i32(f == e)
	if f == e {
		goto g
	}
	p = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	if H == 0 {
		e = f
		goto e
	}
	q = 8
	Fn1186(m, b+q, l0+q)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = m.Env.PyUnicode_FromStringAndSize(m, r, K)
	a = m.M
	if s == 0 {
		goto j
	}
	if J == 0 {
		goto k
	}
	m.Env.Free(m, r)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L + -1
	w = s
l:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = aa + -1
	m.G0 = b + 96
	return w
j:
	af = m.G1
	Fn167(m, af+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = m.G1
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	A = m.G2
	C = 32
	B = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(A+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+B)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(A+B)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	ae = m.G1
	Fn217(m, ae+3518, c+16, n+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G0
	k = ab - 16
	m.G0 = k
	if i != -1 {
		goto o
	}
	ac = m.G2
	y = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ac+y)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+y, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = 0
	goto l
p:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, j, Y, Z)
	a = m.M
	goto a
q:
	u = m.G1
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 205295
	W = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(W+v)<<32 | base.I64_extend_i32_u(d)
	X = m.G1
	Fn217(m, X+3861, d+v, u+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if j != 0 {
		goto p
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 1 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = U
	h = T
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	N = Fn439(m, b+76, t+206518, 24)
	a = m.M
	if N != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	Q = m.G1
	j = g
	h = Q + 526220
	goto b
g:
	p = e + 1
	goto h
o:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, p, C, e, D, q, k, f, r, s, c, t, d, u, E int32
	var l, F, G, n, v, H, I, J, K, g, h, i, j, w, x, L int32
	var N, o, y, O, P, Q, R int32
	var z, A, S, T, U, V, W int64
	B = m.G0
	b = B - 48
	m.G0 = b
	Fn1290(m, b+8, l1)
	a = m.M
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C != p {
		goto b
	}
	x = p
	A = 0
c:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if N <= 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	m.G0 = b + 48
	return
d:
	Q = m.G1
	R = m.G1
	Fn217(m, R+206209, 145, Q+518628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G1
	P = m.G1
	Fn217(m, P+206209, 145, O+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 8, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e != 0 {
		goto i
	}
	z = 8
j:
	x = e
	A = base.I64_extend_i32_u(e)<<32 | z
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	q = e << 4
	k = m.Env.Malloc(m, q)
	a = m.M
	if k == 0 {
		goto h
	}
	f = 0
	r = e
	s = 0
k:
	if e<<4 == f {
		goto l
	}
	c = D + f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if d != 0 {
		goto o
	}
	u = 0
	g = u
	h = 1
	i = u
a:
	j = k + f
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j+12))) = i
	*(*int32)(unsafe.Add(a, uint32(j+8))) = h
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	w = r + -1
	if w != 0 {
		f = f + 16
		r = w
		s = g
		goto k
	}
l:
	z = base.I64_extend_i32_u(k)
	goto j
n:
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = s
	h = K
	i = J
	goto a
m:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if G <= 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
p:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = n
	h = H
	i = I
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = m.Env.Malloc(m, d)
	a = m.M
	if l == 0 {
		goto g
	}
	if d == 0 {
		goto q
	}
	base.MemoryCopy(m, l, E, d)
q:
	g = d
	h = l
	i = d
	goto a
}
func Fn1330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, e, B, C, D, E, f, F, G, H, I, J int32
	var g, n, K, o, c, L, h, i, j, N, O, P, Q, R, k, p int32
	var S, q, d, T, l, r, s int32
	var U, V, W, X, t, Y, Z, aa, ab, ac, ad, ae, af, u, v, ag int64
	var ah, ai, aj, ak, al, am, an, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if z&1 != 0 {
		goto g
	}
	A = m.G30
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e {
		goto b
	}
	B = m.G30
	*(*int32)(unsafe.Add(a, uint32(B))) = e + 1
	if e == 1073741823 {
		goto b
	}
	C = m.G30
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	if e != 0 {
		goto b
	}
	D = m.G30
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b:
	Fn457(m, b, l1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 0 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 48
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.Env.PyLong_AsUnsignedLongLong(m, i)
	a = m.M
	if v != -1 {
		goto c
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if P == 2 {
		goto i
	}
	Fn187(m, b+47)
	a = m.M
i:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if O != R {
		goto j
	}
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = m.Env.PyLong_AsUnsignedLongLong(m, l1)
	a = m.M
	if t != -1 {
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	if H == 2 {
		goto k
	}
	Fn187(m, b+47)
	a = m.M
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if G != J {
		goto l
	}
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto a
l:
	g = b + 8
	n = 0
	K = m.G0
	o = 48
	c = K - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ab
	m.G0 = c + o
	h = b + 8
	ac = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	u = 1
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = 0
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	k = b + 8
	p = 0
	S = m.G0
	q = 48
	d = S - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(p)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(T)
	Fn3039(m, d+36, d+47)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aj
	m.G0 = d + q
	l = b + 8
	ak = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	w = 1
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = 0
	goto f
}
func Fn1413(m *base.Module, l0 int32) {
	a := m.M
	var k, l, i, G, b, d, H, n, o, c, I, J, p, q, r, s int32
	var K, t, u, v, j, L, e, f, N, w, x, y, z, g, A, O int32
	var h, P, Q, B, C, D, R, E, F, S int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
	} else {
		i = 0
		for {
			G = m.G1
			b = k + i*80
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
			if 0 < H {
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = o
					if o != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
					}
				}
			} else {
				Fn224(m, d)
				a = m.M
			}
			c = *(*int32)(unsafe.Add(a, uint32(b)+72))
			if c == 0 {
			} else {
				I = m.G1
				J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
				if 0 < J {
					p = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(b)+68))
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
			if s != 1 {
			} else {
				Fn1374(m, b+68)
				a = m.M
			}
			K = *(*int32)(unsafe.Add(a, uint32(b)))
			if K == 2 {
			} else {
				Fn510(m, b+32)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+28))
				if 1 < uint32(t) {
					u = *(*int32)(unsafe.Add(a, uint32(b)+8))
					v = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if v == 0 {
					} else {
						j = 0
						for {
							L = m.G1
							e = u + j*24
							f = *(*int32)(unsafe.Add(a, uint32(e)+12))
							N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
							if 0 < N {
								w = *(*int32)(unsafe.Add(a, uint32(f)))
								if 1073741823 < w {
								} else {
									x = w + -1
									*(*int32)(unsafe.Add(a, uint32(f))) = x
									if x != 0 {
									} else {
										m.Env.X_Py_Dealloc(m, f)
										a = m.M
									}
								}
							} else {
								Fn224(m, f)
								a = m.M
							}
							y = *(*int32)(unsafe.Add(a, uint32(e)+4))
							z = *(*int32)(unsafe.Add(a, uint32(e)+8))
							if z == 0 {
							} else {
								g = y
								A = z
								for {
									O = *(*int32)(unsafe.Add(a, uint32(g)))
									if O != 0 {
									} else {
										h = *(*int32)(unsafe.Add(a, uint32(g+4)))
										P = m.G1
										Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
										if 0 < Q {
											B = *(*int32)(unsafe.Add(a, uint32(h)))
											if 1073741823 < B {
											} else {
												C = B + -1
												*(*int32)(unsafe.Add(a, uint32(h))) = C
												if C != 0 {
												} else {
													m.Env.X_Py_Dealloc(m, h)
													a = m.M
												}
											}
										} else {
											Fn224(m, h)
											a = m.M
										}
									}
									D = A + -1
									if D != 0 {
										g = g + 16
										A = D
										continue
									}
									break
									break
								}
							}
							R = *(*int32)(unsafe.Add(a, uint32(e)))
							if R == 0 {
							} else {
								m.Env.Free(m, y)
								a = m.M
							}
							E = j + 1
							if E != v {
								j = E
								continue
							}
							break
							break
						}
					}
					m.Env.Free(m, u)
					a = m.M
				} else {
					if t == 0 {
					} else {
						Fn510(m, b+4)
						a = m.M
					}
				}
			}
			F = i + 1
			if F != l {
				i = F
				continue
			}
			break
			break
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
	} else {
		m.Env.Free(m, k)
		a = m.M
	}
	return
}
func Fn1420(m *base.Module, l0 int32) {
	a := m.M
	var H, I, J, K, l, n, o, b, p, q, L, N, r, O, d, s int32
	var e, t, f, g, h, u, v, w, x, i, y, z, A, B, P, Q int32
	var C, D, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var j, E, af int32
	var ag, k, ah, F, G, c int64
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if H == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		m.Env.Free(m, I)
		a = m.M
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if J == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		m.Env.Free(m, K)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if n == 0 {
	} else {
		o = n
		b = l
		for {
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
			if q != 1 {
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(b)))
				N = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1416(m, L, N)
				a = m.M
			}
			r = o + -1
			if r != 0 {
				o = r
				b = b + 8
				continue
			}
			break
			break
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if O == 0 {
	} else {
		m.Env.Free(m, l)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if s == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			ag = *(*int64)(unsafe.Add(a, uint32(e)))
			t = s
			f = e + 8
			g = e
			k = (ag ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					x = f
					i = g
					c = k
				} else {
					h = f
					u = g
					for {
						v = h + 8
						w = u + -96
						ah = *(*int64)(unsafe.Add(a, uint32(h)))
						F = -9187201950435737472
						G = ah & F
						if G == F {
							h = v
							u = w
							continue
						}
						break
						break
					}
					x = v
					i = w
					c = G ^ -9187201950435737472
				}
				y = i + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12
				z = y + -12
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = *(*int32)(unsafe.Add(a, uint32(A)))
				*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
				if B != 1 {
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(z)))
					Q = *(*int32)(unsafe.Add(a, uint32(y+-8)))
					Fn1416(m, P, Q)
					a = m.M
				}
				C = t + -1
				if C != 0 {
					t = C
					f = x
					g = i
					k = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		D = d * 12 & -8
		if D+d == -25 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, R-D+-16)
			a = m.M
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if S == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		m.Env.Free(m, T)
		a = m.M
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if U == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		m.Env.Free(m, V)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if W == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		m.Env.Free(m, X)
		a = m.M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Y == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		m.Env.Free(m, Z)
		a = m.M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aa == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		m.Env.Free(m, ab)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ac == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		m.Env.Free(m, ad)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ae != 1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = E + -1
		if E != 1 {
		} else {
			af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			Fn1416(m, j, af)
			a = m.M
		}
	}
	return
}
func Fn1524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, s, g, i, t, u, v, j, w, x, k, y, z, A int32
	var B, l, C, D, E, F, G, H, I, J, c, e, n, o, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, p, h int32
	var aa, ab, ac, ad, ae, q int32
	var af, ag, ah, ai int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				J = Fn1432(m, g, l1)
				a = m.M
				c = J
			} else {
				x = m.G1
				k = 1
				y = *(*int32)(unsafe.Add(a, uint32(l1)))
				z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					af = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = af
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn1432(m, g, b+16)
					a = m.M
					if D != 0 {
						c = l
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			n = f<<2 + -4
			o = c
			for {
				if o&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn1432(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn1432(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					e = e + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		q = ae
	}
	m.G0 = b + 32
	return q
}
func Fn1567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, L, b, f, D, h, N, O, i, P, Q, R, S, T, j, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d, k, E int32
	var ai, aj, l, n, ak, al, o, F, am, an, ao, p, q, ap, aq, r int32
	var G, ar, as, s, t, at, H, g, au, e, u, I, av, aw, v, w int32
	var ax, ay, x, J, az, aA, aB, y, z, aC, aD, A, K, aE, aF, B int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, c int32
	var aQ, aR, aS int64
	C = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	N = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if N == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto f
	}
	i = 1
	P = m.G1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, P+75301, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = Fn924(m, b+8, l1)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ab&128 != 0 {
		goto h
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+208740, 2)
	a = m.M
	if ag == 0 {
		goto i
	}
	c = 1
	goto a
f:
	S = m.G1
	T = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, S+75302, 2)
	a = m.M
	if T != 0 {
		c = 1
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 521948
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	V = Fn924(m, b+8, b+32)
	a = m.M
	if V != 0 {
		c = j
		goto a
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
	a = m.M
	if aa != 0 {
		c = j
		goto a
	}
	goto g
b:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, aL+209296, 1)
	a = m.M
	c = aP
	goto a
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 521948
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	au = m.G0
	e = au - H
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto j
	}
	if I&67108864 != 0 {
		goto k
	}
	av = Fn524(m, u, g)
	a = m.M
	B = av
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+75299, 2)
	a = m.M
	if aK != 0 {
		c = t
		goto a
	}
	goto b
i:
	ah = m.G0
	d = ah - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto l
	}
	if E&67108864 != 0 {
		goto m
	}
	ai = Fn524(m, k, l1)
	a = m.M
	s = ai
d:
	m.G0 = d + 16
	if s == 0 {
		goto b
	}
	c = 1
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ao
n:
	ap = m.G1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+86023+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(aq)
	r = p + -1
	G = int32(uint32(q) >> 4)
	if G != 0 {
		p = r
		q = G
		goto n
	}
	ar = m.G1
	as = Fn789(m, l1, 1, ar+476457, 2, d+8+r+-1, 9-r)
	a = m.M
	s = as
	goto d
l:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = aj
o:
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+477204+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(al)
	o = l + -1
	F = int32(uint32(n) >> 4)
	if F != 0 {
		l = o
		n = F
		goto o
	}
	am = m.G1
	an = Fn789(m, l1, 1, am+476457, 2, d+8+o+-1, 9-o)
	a = m.M
	s = an
	goto d
k:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = aB
p:
	aC = m.G1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+86023+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(aD)
	A = y + -1
	K = int32(uint32(z) >> 4)
	if K != 0 {
		y = A
		z = K
		goto p
	}
	aE = m.G1
	aF = Fn789(m, g, 1, aE+476457, 2, e+8+A+-1, 9-A)
	a = m.M
	B = aF
	goto c
j:
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = aw
q:
	ax = m.G1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+477204+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(ay)
	x = v + -1
	J = int32(uint32(w) >> 4)
	if J != 0 {
		v = x
		w = J
		goto q
	}
	az = m.G1
	aA = Fn789(m, g, 1, az+476457, 2, e+8+x+-1, 9-x)
	a = m.M
	B = aA
	goto c
}
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, f, t, g, i, u, v, w, j, x, y, k, z, A, B int32
	var C, l, D, E, F, G, H, I, J, K, c, n, e, o, p, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, q int32
	var h, ab, ac, ad, ae, af, r int32
	var ag, ah, ai, aj int64
	s = m.G0
	b = s - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				K = Fn1604(m, g, l1)
				a = m.M
				c = K
			} else {
				y = m.G1
				k = 1
				z = *(*int32)(unsafe.Add(a, uint32(l1)))
				A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+209068, k)
				a = m.M
				if C != 0 {
					c = k
				} else {
					ag = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = ag
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn1604(m, g, b+16)
					a = m.M
					if E != 0 {
						c = l
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			n = 12
			e = g + n
			o = f*n + -12
			p = c
			for {
				if p&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn1604(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ai = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ai
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn1604(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -12
				if q != 0 {
					e = e + 12
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		r = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		r = af
	}
	m.G0 = b + 32
	return r
}
func Fn1607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, b, L, aB, d, h, l, i, N, O, aC, P, Q, n, R, S int32
	var T, U, V, aD, aE, W, o, f, X, aF, Y, Z, aa, aG, p, q int32
	var ab, aH, aI, r, ac, aJ, aK, s, t, aL, aM, u, ad, ae, aN, aO int32
	var aP, v, w, aQ, aR, x, af, ag, aS, aT, aU, aV, aW, aX, aY, y int32
	var ah, aZ, e, j, z, k, ai, aj, a0, ak, al, A, am, an, ao, ap int32
	var aq, a1, a2, ar, B, g, as, a3, at, au, av, a4, C, D, aw, a5 int32
	var a6, E, ax, a7, a8, F, G, a9, ba, H, ay, bb, bc, bd, I, J int32
	var be, bf, K, az, bg, bh, c int32
	aA = m.G0
	b = aA - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto c
	}
	if L&67108864 != 0 {
		goto d
	}
	aB = m.G0
	d = aB - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 1000 {
		o = 10
		f = h
		goto e
	}
	l = 10
	i = h
f:
	N = d + 6 + l
	O = -4
	aC = m.G1
	P = aC + 489912
	Q = 10000
	n = base.I32_div_u_s(i, Q)
	R = i - n*Q
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	V = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(P+U<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P+(R-U*T)&S<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aE)
	W = l + O
	if 9999999 < uint32(i) {
		l = W
		i = n
		goto f
	}
	o = W
	f = n
e:
	if 9 < uint32(f) {
		goto g
	}
	p = f
	q = o
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		r = q
		goto j
	}
i:
	ab = q + -1
	aH = m.G1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+489912+p<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ab))) = uint8(aI)
	r = ab
j:
	ac = 1
	aJ = Fn789(m, l1, ac, ac, 0, d+6+r, 10-r)
	a = m.M
	m.G0 = d + 16
	if aJ == 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+475987, 2)
	a = m.M
	if aY == 0 {
		goto k
	}
	c = 1
	goto a
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = aP
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+86023+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+v+-2))) = uint8(aR)
	x = v + -1
	af = int32(uint32(w) >> 4)
	if af != 0 {
		v = x
		w = af
		goto l
	}
	ag = 1
	aS = m.G1
	aT = Fn789(m, l1, ag, aS+476457, 2, b+8+x+-1, 9-x)
	a = m.M
	if aT != 0 {
		c = ag
		goto a
	}
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = aK
m:
	aL = m.G1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+477204+t&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(aM)
	u = s + -1
	ad = int32(uint32(t) >> 4)
	if ad != 0 {
		s = u
		t = ad
		goto m
	}
	ae = 1
	aN = m.G1
	aO = Fn789(m, l1, ae, aN+476457, 2, b+8+u+-1, 9-u)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ae
	goto a
g:
	X = o + -2
	aF = m.G1
	Y = 65535
	Z = 100
	aa = base.I32_div_u_s(f&Y, Z)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+489912+(f-aa*Z)&Y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+X))) = uint16(aG)
	p = aa
	q = X
	goto h
k:
	y = l0 + 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah&33554432 != 0 {
		goto n
	}
	if ah&67108864 != 0 {
		goto o
	}
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < 1000 {
		B = 10
		g = j
		goto p
	}
	z = 10
	k = j
q:
	ai = e + 6 + z
	aj = -4
	a0 = m.G1
	ak = a0 + 489912
	al = 10000
	A = base.I32_div_u_s(k, al)
	am = k - A*al
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	aq = 1
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+ap<<(uint(aq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aj))) = uint16(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+(am-ap*ao)&an<<(uint(aq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ai+-2))) = uint16(a2)
	ar = z + aj
	if 9999999 < uint32(k) {
		z = ar
		k = A
		goto q
	}
	B = ar
	g = A
p:
	if 9 < uint32(g) {
		goto r
	}
	C = g
	D = B
s:
	if j == 0 {
		goto t
	}
	if C == 0 {
		E = D
		goto u
	}
t:
	aw = D + -1
	a5 = m.G1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+489912+C<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aw))) = uint8(a6)
	E = aw
u:
	ax = 1
	a7 = Fn789(m, l1, ax, ax, 0, e+6+E, 10-E)
	a = m.M
	m.G0 = e + 16
	c = a7
	goto a
o:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 9
	J = bd
v:
	be = m.G1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+86023+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+I+-2))) = uint8(bf)
	K = I + -1
	az = int32(uint32(J) >> 4)
	if az != 0 {
		I = K
		J = az
		goto v
	}
	bg = m.G1
	bh = Fn789(m, l1, 1, bg+476457, 2, b+8+K+-1, 9-K)
	a = m.M
	c = bh
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	F = 9
	G = a8
w:
	a9 = m.G1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+477204+G&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+F+-2))) = uint8(ba)
	H = F + -1
	ay = int32(uint32(G) >> 4)
	if ay != 0 {
		F = H
		G = ay
		goto w
	}
	bb = m.G1
	bc = Fn789(m, l1, 1, bb+476457, 2, b+8+H+-1, 9-H)
	a = m.M
	c = bc
	goto a
r:
	as = B + -2
	a3 = m.G1
	at = 65535
	au = 100
	av = base.I32_div_u_s(g&at, au)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+489912+(g-av*au)&at<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+as))) = uint16(a4)
	C = av
	D = as
	goto s
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, c, t, u, v, g, w, h, x, d, y, z, A, e, B int32
	var C, i, D, j, k, E, F, G, H, l, I, n, o, J, K int32
	var L, N, O, P, Q, f, p, q, r int64
	s = m.G0
	b = s - 176
	m.G0 = b
	c = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = L
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if t != 2 {
		goto c
	}
	g = c + 502540
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn973(m, b+128, w, h)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if x != 1 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
f:
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 176
	return
c:
	u = m.G1
	v = Fn272(m, u+502536, b+128)
	a = m.M
	g = v
	goto d
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		e = d
		goto b
	}
	if d&255 != 2 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+88, y, h)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if z != 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	e = A
b:
	if e&1 != 0 {
		goto g
	}
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[17]))))
	if C == 3 {
		goto h
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i + 500168
	Fn1058(m, i+500172, b+128)
	a = m.M
h:
	D = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if !(k < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		E = m.G1
		F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[15]))))
	if H == 3 {
		goto j
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l + 500176
	Fn1058(m, l+500180, b+128)
	a = m.M
j:
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	goto a
}
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, c, t, u, v, g, w, h, x, d, y, z, A, e, B int32
	var C, i, D, j, k, E, F, G, H, l, I, n, o, J, K int32
	var L, N, O, P, Q, f, p, q, r int64
	s = m.G0
	b = s - 176
	m.G0 = b
	c = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = L
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if t != 2 {
		goto c
	}
	g = c + 502540
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn973(m, b+128, w, h)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if x != 1 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
f:
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 176
	return
c:
	u = m.G1
	v = Fn272(m, u+502536, b+128)
	a = m.M
	g = v
	goto d
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		e = d
		goto b
	}
	if d&255 != 2 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+88, y, h)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if z != 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	e = A
b:
	if e&1 != 0 {
		goto g
	}
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[21]))))
	if C == 3 {
		goto h
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i + 500264
	Fn1058(m, i+500268, b+128)
	a = m.M
h:
	D = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if !(k < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		E = m.G1
		F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[19]))))
	if H == 3 {
		goto j
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l + 500272
	Fn1058(m, l+500276, b+128)
	a = m.M
j:
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	goto a
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, i, v, w, x, j, y, z, k, l, d, A, n, o, f int32
	var B, C, D, E, F, g, p, G, q, c, H, h, e, I, r, s int32
	var t int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	u = m.G0
	b = u - 96
	m.G0 = b
	i = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = J
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 95
	if v != 2 {
		goto d
	}
	j = i + 503340
e:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, z, y, b+8)
	a = m.M
	if l < k {
		goto f
	}
	if l == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn1428(m, b+8, b, l2, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		goto b
	}
a:
	m.G0 = b + 96
	return
d:
	w = m.G1
	x = Fn272(m, w+503336, b+8)
	a = m.M
	j = x
	goto e
i:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 42 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + -1
	if r != 1 {
		goto c
	}
	Fn1374(m, b+4)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
f:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto k
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto l
	}
	Fn187(m, b+95)
	a = m.M
l:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto i
	}
	g = b + 56
	p = 0
	G = m.G0
	q = 48
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	m.G0 = c + q
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 56
	T = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	goto a
k:
	Fn189(m, b+56)
	a = m.M
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto c
}
func Fn1735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, g, l, n, o, p, E, e, q, d, F, G, H, r, h int32
	var I, J, K, L, N, i, s, O, t, b, P, Q, u, v, j, R int32
	var f, k, w, S, T, U, x, y, V, z, A, W, X, B, C int32
	var Y, Z, aa, ab, ac, ad, ae, af int64
	D = m.G0
	c = D - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(l) < uint32(o) {
		goto c
	}
	p = o
d:
	if uint32(g) < uint32(p) {
		goto e
	}
	B = 0
	C = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = c + 64
	return
g:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	if r != 0 {
		goto i
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto j
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	if K == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	if J == N {
		goto g
	}
	i = c + 24
	s = 0
	O = m.G0
	t = 48
	b = O - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn3039(m, b+36, b+47)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.G0 = b + t
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	j = c + 28
	ac = *(*int64)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto n
	}
	m.T0[w].(func(*base.Module, int32))(m, k)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S == 0 {
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = af
	V = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	z = c + 12
	A = 0
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	C = X
	goto f
c:
	p = l
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	z = c + 8
	A = e
	goto o
j:
	Fn189(m, c+24)
	a = m.M
	goto l
m:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	if !(0 < U) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, c, R, o, S, i, T, U, V, W, X, p, Y, j, Z, aa int32
	var ab, ac, k, f, e, C, v, d, q, r, s, D, ad, ae, w, af int32
	var ag, x, E, F, ah, t, y, G, ai, z, aj, A, ak, B, l, u int32
	var al, H, n, am, g, I, J int32
	var an, ao, ap, aq, ar, as, h, b, at, K, L, N, O, P, au int64
	Q = m.G0
	c = Q - 64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if o&268435456 != 0 {
		goto k
	}
	S = m.G6
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i {
		p = o
		goto e
	}
	T = m.G6
	*(*int32)(unsafe.Add(a, uint32(T))) = i + 1
	if i == 1073741823 {
		p = o
		goto e
	}
	U = m.G6
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	if i != 0 {
		p = o
		goto e
	}
	V = m.G6
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	p = X
e:
	if p&134217728 != 0 {
		goto l
	}
	Y = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= j {
		goto f
	}
	Z = m.G25
	*(*int32)(unsafe.Add(a, uint32(Z))) = j + 1
	if j == 1073741823 {
		goto f
	}
	aa = m.G25
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	if j != 0 {
		goto f
	}
	ab = m.G25
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	Fn981(m, l2)
	a = m.M
b:
	m.G0 = c + 64
	return
l:
	k = c + 4
	f = l1 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto i
	}
	C = e + -7
	if uint32(e) < uint32(C) {
		goto m
	}
	v = C
n:
	d = 0
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	r = base.I32_extend8_s(q)
	if r < 0 {
		goto p
	}
	if ((l1+19)&-4-f-d)&3 != 0 {
		goto q
	}
	if uint32(v) <= uint32(d) {
		l = d
		goto j
	}
	s = d
r:
	D = f + s
	ad = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if (ad|ae)&-2139062144 != 0 {
		l = s
		goto j
	}
	w = s + 8
	if uint32(w) < uint32(v) {
		s = w
		goto r
	}
	l = w
j:
	if uint32(e) <= uint32(l) {
		n = l
		goto c
	}
	u = l
s:
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+u))))
	if al < 0 {
		n = u
		goto c
	}
	H = u + 1
	if e != H {
		u = H
		goto s
	}
i:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != 1 {
		goto u
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	J = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
k:
	Fn1265(m, c+16, l1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ac != -1 {
		an = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		Fn981(m, l2)
		a = m.M
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn981(m, l2)
	a = m.M
	goto b
m:
	v = 0
	goto n
c:
	if uint32(n) < uint32(e) {
		d = n
		goto o
	}
	goto i
q:
	n = d + 1
	goto c
p:
	h = 1103806595072
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+76402+q))))
	switch ag + -2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		b = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = b | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto t
g:
	n = B + 1
	goto c
d:
	A = d + 2
	if uint32(e) <= uint32(A) {
		b = 0
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if ak <= -65 {
		B = A
		goto g
	}
	b = 2203318222848
	goto a
A:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	switch q + -240 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
	if 2 < uint32((r+15)&255) {
		b = h
		goto a
	}
	if y < -64 {
		goto h
	}
	b = h
	goto a
D:
	t = int32(*(*int8)(unsafe.Add(a, uint32(f+E))))
	switch q + -224 {
	case 0:
		goto E
	default:
	case 13:
		goto F
	}
	if uint32((r+31)&255) < 12 {
		goto G
	}
	if r&-2 != -18 {
		b = h
		goto a
	}
	if t < -64 {
		goto d
	}
	b = h
	goto a
H:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < ah {
		b = h
		goto a
	}
	B = x
	goto g
z:
	F = d + 1
	if uint32(F) < uint32(e) {
		goto A
	}
	b = 0
	goto a
y:
	E = d + 1
	if uint32(E) < uint32(e) {
		goto D
	}
	b = 0
	goto a
x:
	x = d + 1
	if uint32(x) < uint32(e) {
		goto H
	}
	b = 0
	goto a
F:
	if -97 < t {
		b = h
		goto a
	}
	goto d
E:
	if t&-32 == -96 {
		goto d
	}
	b = h
	goto a
G:
	if t < -64 {
		goto d
	}
	b = h
	goto a
h:
	G = d + 2
	if uint32(G) < uint32(e) {
		goto I
	}
	b = 0
	goto a
C:
	if -113 < y {
		b = h
		goto a
	}
	goto h
B:
	if uint32((y+112)&255) < 48 {
		goto h
	}
	b = h
	goto a
I:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(f+G))))
	if !(ai <= -65) {
		b = 2203318222848
		goto a
	}
	z = d + 3
	if uint32(e) <= uint32(z) {
		b = 0
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if aj < -64 {
		B = z
		goto g
	}
	b = 3302829850624
	goto a
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn981(m, l2)
	a = m.M
	goto b
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1843(m *base.Module, l0 int32) {
	a := m.M
	var E, b, e, n, F, f, g, k, h, t, o, d, u, G, H, I int32
	var j, v, J, p, w, q, x, l, y, K, i, L, z, N, A, B int32
	var r, s, O, c, C, P int32
	var D int64
	E = m.G0
	b = E - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n
	g = F
	k = base.I32_clz(n)
	h = e
f:
	t = 32 - k
	o = int32(1) << (uint(t) % 32)
	if uint32(o) < uint32(f) {
		goto g
	}
	if f == 0 {
		goto h
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(f) {
		goto i
	}
	d = int32(12) << (uint(t) % 32)
	if uint32(e) < 2 {
		goto j
	}
	if uint32(h) <= 178956970 {
		goto k
	}
i:
	u = m.G1
	Fn217(m, u+202154, 35, u+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 12
	r = m.G1
	s = 8
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + s
	C = m.G2
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(C+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+s)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(C+s)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	P = m.G1
	Fn217(m, P+3518, c+16, r+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if 178956971 <= uint32(h) {
		goto l
	}
	m.Env.Free(m, g)
	a = m.M
	goto b
g:
	A = m.G1
	Fn217(m, A+202760, 65, A+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = m.G1
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 202154
	L = m.G2
	z = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(L+z)<<32 | base.I64_extend_i32_u(i)
	N = m.G1
	Fn217(m, N+3861, i+z, y+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	g = l0 + 4
	k = base.I32_clz(e)
	h = 1
	goto f
h:
	if 2 <= uint32(e) {
		goto m
	}
	goto b
a:
	Fn2748(m, d, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
k:
	if 2 < uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = m.Env.Posix_memalign(m, b+8, int32(4), d)
	a = m.M
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto a
	}
	w = h * 12
	if uint32(w) < uint32(d) {
		goto o
	}
	q = d
p:
	if q == 0 {
		goto q
	}
	base.MemoryCopy(m, p, g, q)
q:
	m.Env.Free(m, g)
	a = m.M
	l = p
	goto c
j:
	if 2 < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	G = m.Env.Posix_memalign(m, b+8, int32(4), d)
	a = m.M
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = H
s:
	if j == 0 {
		goto a
	}
	v = f * 12
	if v == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, g, v)
	l = j
	goto c
r:
	I = m.Env.Malloc(m, d)
	a = m.M
	j = I
	goto s
n:
	x = m.Env.Realloc(m, g, d)
	a = m.M
	if x == 0 {
		goto a
	}
	l = x
	goto c
o:
	q = w
	goto p
}
func Fn1870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, g, n, o, e, p, d, c, h, i, j, u, v, f int32
	var k, w, l, x, q, r, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	s = m.G0
	b = s - 144
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == o {
		r = g
	} else {
		e = b + 32
		p = b + 132
		d = g
		c = n
		for {
			h = c + 72
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
			i = *(*int32)(unsafe.Add(a, uint32(c+56)))
			z = *(*int64)(unsafe.Add(a, uint32(c)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
			A = *(*int64)(unsafe.Add(a, uint32(c)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
			B = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
			C = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
			D = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
			E = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
			F = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
			*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
			j = c + 60
			G = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(p))) = G
			u = *(*int32)(unsafe.Add(a, uint32(c+68)))
			*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
			v = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if v != -2147483594 {
				P = *(*int64)(unsafe.Add(a, uint32(c)+48))
				*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
				Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
				R = *(*int64)(unsafe.Add(a, uint32(c)+32))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
				S = *(*int64)(unsafe.Add(a, uint32(c)+24))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
				T = *(*int64)(unsafe.Add(a, uint32(c)+16))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
				U = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
				V = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
				W = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(b))) = W
				w = *(*int32)(unsafe.Add(a, uint32(j)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
				l = i
			} else {
				f = m.G1
				H = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
				*(*int64)(unsafe.Add(a, uint32(e))) = H
				I = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
				J = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
				*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
				K = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
				*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
				L = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
				*(*int64)(unsafe.Add(a, uint32(e)+32)) = L
				N = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
				O = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
				Fn981(m, b+88)
				a = m.M
				k = -1
				if i == k {
					l = k
				} else {
					Fn982(m, b+128)
					a = m.M
					l = k
				}
			}
			X = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(d)+48)) = X
			Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
			Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = Z
			aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
			ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
			ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
			ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = ad
			*(*int32)(unsafe.Add(a, uint32(d+56))) = l
			ae = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(d+60))) = ae
			x = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(d+68))) = x
			q = d + 72
			if h != o {
				d = q
				c = h
				continue
			}
			break
			break
		}
		r = q
	}
	Fn1886(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	y = base.I32_div_u_s(r-g, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	Fn1887(m, l1)
	a = m.M
	m.G0 = b + 144
	return
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, h, i, j, z, A, k, B, l, d, f, c, n, o, e int32
	var p, q, r, C, g int32
	var D, E, F, G, H, s, t, u, v, w int64
	var I, x float64
	y = m.G0
	b = y - 48
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if h == 2 {
		goto e
	}
	i = h
f:
	Fn2009(m, b, l3, i&1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == -1 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*float64)(unsafe.Add(a, uint32(b)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	m.G0 = b + 48
	return
e:
	i = l1
	goto f
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch B {
	default:
	case 1:
		goto h
	case 2:
		l = k
		goto c
	}
d:
	x = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2&1 == 0 {
		goto i
	}
	if f&1 != 0 {
		g = d
		goto b
	}
j:
	r = m.Env.PyFloat_FromDouble(m, x)
	a = m.M
	if r != 0 {
		g = r
		goto b
	}
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(l)
	goto d
h:
	if k&255 != 0 {
		goto d
	}
	l = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
i:
	if f&1 != 0 {
		goto k
	}
	if uint64(base.I64_reinterpret_f64(x)<<1) < 18437736874454810624 {
		goto j
	}
l:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	o = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	e = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
k:
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(G<<1) <= 18437736874454810623 {
		g = d
		goto b
	}
	goto l
m:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, e, B, n, o, p, q, C, r, h, D, E, F, G, H int32
	var i, s, I, t, c, J, j, K, u, g, f, L, k, l, d, v int32
	var w, x, y, z int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y int64
	A = m.G0
	b = A - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if n < 0 {
		goto d
	}
	o = m.G35
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		g = o
		goto b
	}
	q = m.G35
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	g = q
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto e
	}
	l = 1
c:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
g:
	w = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483563
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if n < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = m.Env.PyObject_IsSubclass(m, e, C)
	a = m.M
	if -1 < r {
		goto i
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto j
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	if F == 2 {
		goto k
	}
	Fn187(m, b+95)
	a = m.M
k:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if E == H {
		goto l
	}
	i = b + 56
	s = 0
	I = m.G0
	t = 48
	c = I - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	Fn3039(m, c+36, c+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	m.G0 = c + t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 56
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Y
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	goto a
l:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if r != 1 {
		g = l2
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
j:
	Fn189(m, b+56)
	a = m.M
	goto m
e:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.Env.Malloc(m, f)
	a = m.M
	if k == 0 {
		goto h
	}
	if f == 0 {
		l = k
		goto c
	}
	base.MemoryCopy(m, k, L, f)
	l = k
	goto c
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, c, f, d, g, p, q, r, e, h int32
	var s, t, u, v, i, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1891(m, l0, n+8, l2, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == -1 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	if base.I32_wrap_i64(i) != 3 {
		goto c
	}
	Fn2080(m, b+88, l1, 0, b, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f == -1 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Fn1261(m, b+8)
	a = m.M
a:
	m.G0 = b + 128
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn1261(m, b+48)
	a = m.M
	goto a
f:
	Fn2080(m, b+88, l1, 0, b, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == -1 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn1261(m, b+48)
	a = m.M
	goto a
h:
	q = m.G1
	r = m.G1
	Fn296(m, r+76355, 43, q+494240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	switch p {
	default:
		goto a
	case 1:
		goto e
	case 2:
		goto f
	}
b:
	Fn2080(m, b+88, l1, 0, b, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g == -1 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto a
d:
	if c == 0 {
		goto a
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
i:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
g:
	if e == 0 {
		goto a
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn1966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, f, C, D, p, U, E, V, F, c, q, G, r, s, W int32
	var X, Y, t, H, Z, aa, ab, g, u, v, w, ac, h, i, ad, d int32
	var I, ae, J, x, af, ag, ah, ai, aj, y, j, z, ak, K, L, k int32
	var al, A, N, am, an, ao, l, n, ap, e, O, aq, P, B, ar, as int32
	var at, au, Q, av, o, R, aw, ax, ay, az int32
	var aA, S, aB int64
	T = m.G0
	b = T - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 134217727 {
		goto d
	}
	C = f + 1
	D = C << 4
	p = m.Env.Malloc(m, D)
	a = m.M
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if f != 0 {
		goto f
	}
	U = m.G1
	L = U + 604876
	k = 0
g:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != ao {
		goto a
	}
	l = 4
	n = b + l
	ap = m.G0
	e = ap - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = O << 1
	if uint32(l) < uint32(P) {
		goto j
	}
	B = l
k:
	Fn259(m, e+l, O, aq, B, 8, 16)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != 1 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G1
	az = m.G1
	Fn217(m, az+206209, 145, ay+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = m.G1
	ax = m.G1
	Fn217(m, ax+206209, 145, aw+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 8, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G1
	Fn217(m, R+202154, 35, R+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = f << 4
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = 0
	c = E + V + -16
	q = F
	G = p
	r = F
	s = 0
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	switch W {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	if Y <= 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = t
	u = Z
	v = aa
	w = 1
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != ac {
		y = G
		goto c
	}
	h = 4
	i = b + h
	ad = m.G0
	d = ad - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = I << 1
	if uint32(h) < uint32(J) {
		goto r
	}
	x = h
s:
	Fn259(m, d+h, I, ae, x, 8, 16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af != 1 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = ak + 604876
	k = z
	goto g
p:
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(c+4))))
	S = 0 - aA
	g = s
	u = base.I32_wrap_i64(S)
	v = base.I32_wrap_i64(int64(uint64(S) >> 32))
	w = 2
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g = s
	u = ab
	v = 0
	w = 2
	goto b
c:
	j = y + r
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j+12))) = v
	*(*int32)(unsafe.Add(a, uint32(j+8))) = u
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	z = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	ak = m.G1
	K = r + 16
	if E != K {
		c = c + -16
		q = z
		G = y
		r = K
		s = g
		goto n
	}
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aj
	goto c
r:
	x = J
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	m.G0 = d + 16
	goto v
a:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + Q
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = av + k<<4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	m.G0 = b + 16
	return
j:
	B = P
	goto k
l:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = au
	m.G0 = e + 16
	goto a
}
func Fn1976(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, t, u, d, v, e, k, h, w, o, f, x int32
	var K, L, N, j, y, O, p, z, q, A, l, B, P, i, Q, C int32
	var R, D, E, F, r, s, S, c, G, T int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(g) < 5 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	v = l0 + 4
	e = J
	k = base.I32_clz(n)
	h = g
f:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(d) {
		goto g
	}
	if uint32(d) < 4 {
		goto h
	}
	if o == h {
		goto b
	}
	if 67108863 < uint32(d) {
		goto i
	}
	f = int32(24) << (uint(w) % 32)
	if uint32(g) < 5 {
		goto j
	}
	if uint32(h) <= 89478485 {
		goto k
	}
i:
	x = m.G1
	Fn217(m, x+202154, 35, x+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 24
	r = m.G1
	s = 8
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + s
	G = m.G2
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(G+28)<<(uint(H)%64) | base.I64_extend_i32_u(c+s)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(G+s)<<(uint(H)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, r+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = d * 24
	if F == E {
		goto n
	}
	base.MemoryCopy(m, v, e, F)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	if 89478486 <= uint32(h) {
		goto l
	}
	m.Env.Free(m, e)
	a = m.M
	goto b
g:
	D = m.G1
	Fn217(m, D+202760, 65, D+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = m.G1
	P = m.G0
	i = P - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 202154
	Q = m.G2
	C = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(Q+C)<<32 | base.I64_extend_i32_u(i)
	R = m.G1
	Fn217(m, R+3861, i+C, B+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 4
	u = l0 + t
	d = g
	v = u
	e = u
	k = base.I32_clz(g)
	h = t
	goto f
h:
	if 5 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, f, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
k:
	if 3 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = m.Env.Posix_memalign(m, b+8, int32(4), f)
	a = m.M
	if O != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto a
	}
	z = h * 24
	if uint32(z) < uint32(f) {
		goto p
	}
	q = f
q:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, p, e, q)
r:
	m.Env.Free(m, e)
	a = m.M
	l = p
	goto c
j:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	K = m.Env.Posix_memalign(m, b+8, int32(4), f)
	a = m.M
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
t:
	if j == 0 {
		goto a
	}
	y = d * 24
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, e, y)
	l = j
	goto c
s:
	N = m.Env.Malloc(m, f)
	a = m.M
	j = N
	goto t
o:
	A = m.Env.Realloc(m, e, f)
	a = m.M
	if A == 0 {
		goto a
	}
	l = A
	goto c
p:
	q = z
	goto q
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, j, x, i, y, z, A, k, e, l, d, f, B, C, D int32
	var E, F, g, n, G, o, c, H, p, q, I, h, J, K, r, s int32
	var t, L, u, v int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	w = m.G0
	b = w - 112
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 2 {
		goto e
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
a:
	m.G0 = b + 112
	return
e:
	i = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if y != 2 {
		goto f
	}
	k = i + 499384
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	d = m.Env.PyObject_VectorcallMethod(m, e, b+52, int32(-2147483647), int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto i
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto j
	}
	Fn187(m, b+111)
	a = m.M
j:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto k
	}
	g = b + 72
	n = 0
	G = m.G0
	o = 48
	c = G - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = R
	m.G0 = c + o
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d != 0 {
		goto l
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	h = b + 72
	S = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	goto a
f:
	z = m.G1
	A = Fn272(m, z+499380, b+52)
	a = m.M
	k = A
	goto g
k:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn189(m, b+72)
	a = m.M
	goto b
l:
	Fn314(m, b+8, d)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 1 {
		goto m
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
d:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, o, f, B, C, p, g, h, D, E, F, q, i, d, G int32
	var H, I, r, s, e, l, J, n, j, K, L, N, O, P, k, t int32
	var Q, u, c, R, S, v, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	A = m.G0
	b = A - 96
	m.G0 = b
	o = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))))
	if B != 3 {
		goto e
	}
	q = o + 510728
f:
	i = l2 + 4
	d = b + 16
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = m.G8
	Fn222(m, b+48, H, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if I != 1 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	Fn2217(m, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ad = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	z = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 96
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	z = 0
	goto h
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if n != 0 {
		goto i
	}
	goto b
j:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+16)
	a = m.M
	goto a
l:
	S = m.G1
	Fn225(m, b+56, S+41797, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G0
	p = 16
	g = C - p
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h + 510752
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h + 510672
	D = m.G2
	Fn196(m, b+48, h+510688, D+309, h+41797, 14, g+4)
	a = m.M
	m.G0 = g + p
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if E != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = F
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	X = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	n = m.Env.PyObject_Vectorcall(m, l1, b+52, int32(-2147483646), l)
	a = m.M
	if n != 0 {
		goto a
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if N == 2 {
		goto m
	}
	Fn187(m, b+95)
	a = m.M
m:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	if L == P {
		goto j
	}
	k = b + 16
	t = 0
	Q = m.G0
	u = 48
	c = Q - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	Fn3039(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ac
	m.G0 = c + u
	goto a
	goto a
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, d, l, n, o, e, A, g, j, f, B, h, k, i int32
	var C, D, p, c, q, r, s, E, F int32
	var G, t, u, v, w, x int64
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == -1 {
		goto d
	}
	Fn1290(m, b+8, l1)
	a = m.M
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	s = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = b + 96
	return
h:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = m.G1
	F = m.G1
	Fn217(m, F+206209, 145, E+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		j = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = m.Env.Malloc(m, e)
	a = m.M
	if g == 0 {
		goto k
	}
	if e == 0 {
		j = g
		goto a
	}
	base.MemoryCopy(m, g, A, e)
	j = g
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		k = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = m.Env.Malloc(m, f)
	a = m.M
	if h == 0 {
		goto j
	}
	if f == 0 {
		k = h
		goto b
	}
	base.MemoryCopy(m, h, B, f)
	k = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i == 0 {
		goto c
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if D <= 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
c:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 1
l:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483588
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = c
	goto g
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aa, b, ab, ac, v, ad, ae, af, ag, w, x, ah, ai, y, k, z int32
	var A, aj, e, B, ak, C, D, p, q, al, am, an, ao, ap, E, F int32
	var G, aq, r, ar, d, H, I, as, at, au, J, av, aw, ax, K, l int32
	var L, N, ay, f, O, az, P, Q, s, t, aA, aB, aC, aD, aE, R int32
	var S, T, aF, U, V, aG, aH, c, aI, aJ, j, u, g, aK, aL, W int32
	var n, o, i, h, aM, aN, X, Y, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, Z, aY, aZ int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 2 {
		goto i
	}
	v = l1
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if ad != 0 {
		goto b
	}
	if l3 == 0 {
		goto k
	}
	ae = Fn2119(m, l1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = Fn2112(m, ae, af, ag)
	a = m.M
	x = 255
	if w&x == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	ah = Fn2095(m, w, b+16)
	a = m.M
	if ah != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
c:
	m.G0 = b + 32
	return
b:
	if l4&1 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au == 2 {
		goto m
	}
	J = l1
n:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J)+28)))
	if av != 0 {
		goto d
	}
	aw = Fn2119(m, l1)
	a = m.M
	ax = Fn2113(m, aw, l5)
	a = m.M
	if ax == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	K = 16
	l = b + K
	L = 10
	N = 1
	ay = m.G0
	f = ay - K
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = 8
	Q = O << 1
	if uint32(L) < uint32(Q) {
		goto o
	}
	s = L
p:
	if uint32(s) < uint32(P) {
		goto q
	}
	t = s
r:
	Fn259(m, f+4, O, az, t, N, N)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 1 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = ab + 8
	goto j
l:
	r = m.G1
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	H = m.G2
	Z = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(H+28)<<(uint(Z)%64) | base.I64_extend_i32_u(d+I)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(H+I)<<(uint(Z)%64) | base.I64_extend_i32_u(d)
	as = m.G1
	Fn217(m, as+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	y = 16
	k = b + y
	z = 10
	A = 1
	aj = m.G0
	e = aj - y
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = 8
	D = B << 1
	if uint32(z) < uint32(D) {
		goto t
	}
	p = z
u:
	if uint32(p) < uint32(C) {
		goto v
	}
	q = p
w:
	Fn259(m, e+4, B, ak, q, A, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != 1 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aW
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = ap + E
	G = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(F))) = aX
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
t:
	p = D
	goto u
v:
	q = C
	goto w
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	m.G0 = e + 16
	goto y
d:
	if l6 == 0 {
		goto e
	}
	U = 8
	V = b + U
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 2 {
		goto z
	}
	c = l1
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 1 {
		goto B
	}
	W = c + 4
C:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(i) < uint32(h) {
		goto a
	}
	if uint32(n) < uint32(i) {
		goto a
	}
	if h == n {
		goto h
	}
	if h == 0 {
		goto D
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(o+h))))
	if aM <= -65 {
		goto a
	}
D:
	if i == n {
		goto h
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if aN <= -65 {
		goto a
	}
h:
	X = i - h
	Y = o + h
E:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch aP {
	case 0:
		goto f
	case 1:
		goto F
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	J = at + 8
	goto n
G:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aY
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = aE + R
	T = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(S))) = aZ
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
o:
	s = Q
	goto p
q:
	t = P
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aD
	m.G0 = f + 16
	goto G
z:
	c = aG + U
	goto A
a:
	aO = m.G1
	Fn258(m, o, n, h, i, aO+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		W = c + 12
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(j) {
		goto H
	}
	if j == g {
		goto g
	}
I:
	aL = m.G1
	Fn258(m, u, j, g, j, aL+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = j - g
	Y = u + g
	goto E
H:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(u+g))))
	if aK < -64 {
		goto I
	}
	goto g
f:
	aS = Fn2119(m, l1)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn2114(m, aS, aT, aU)
	a = m.M
	goto e
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR != 47 {
		goto e
	}
	goto f
	goto f
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aa, b, ab, ac, v, ad, ae, af, ag, w, x, ah, ai, y, k, z int32
	var A, aj, e, B, ak, C, D, p, q, al, am, an, ao, ap, E, F int32
	var G, aq, r, ar, d, H, I, as, at, au, J, av, aw, ax, K, l int32
	var L, N, ay, f, O, az, P, Q, s, t, aA, aB, aC, aD, aE, R int32
	var S, T, aF, U, V, aG, aH, c, aI, aJ, j, u, g, aK, aL, W int32
	var n, o, i, h, aM, aN, X, Y, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, Z, aY, aZ int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 2 {
		goto i
	}
	v = l1
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if ad != 0 {
		goto b
	}
	if l3 == 0 {
		goto k
	}
	ae = Fn2111(m, l1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = Fn2112(m, ae, af, ag)
	a = m.M
	x = 255
	if w&x == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	ah = Fn2095(m, w, b+16)
	a = m.M
	if ah != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
c:
	m.G0 = b + 32
	return
b:
	if l4&1 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au == 2 {
		goto m
	}
	J = l1
n:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J)+28)))
	if av != 0 {
		goto d
	}
	aw = Fn2111(m, l1)
	a = m.M
	ax = Fn2113(m, aw, l5)
	a = m.M
	if ax == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	K = 16
	l = b + K
	L = 10
	N = 1
	ay = m.G0
	f = ay - K
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = 8
	Q = O << 1
	if uint32(L) < uint32(Q) {
		goto o
	}
	s = L
p:
	if uint32(s) < uint32(P) {
		goto q
	}
	t = s
r:
	Fn259(m, f+4, O, az, t, N, N)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 1 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = ab + 8
	goto j
l:
	r = m.G1
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	H = m.G2
	Z = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(H+28)<<(uint(Z)%64) | base.I64_extend_i32_u(d+I)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(H+I)<<(uint(Z)%64) | base.I64_extend_i32_u(d)
	as = m.G1
	Fn217(m, as+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	y = 16
	k = b + y
	z = 10
	A = 1
	aj = m.G0
	e = aj - y
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = 8
	D = B << 1
	if uint32(z) < uint32(D) {
		goto t
	}
	p = z
u:
	if uint32(p) < uint32(C) {
		goto v
	}
	q = p
w:
	Fn259(m, e+4, B, ak, q, A, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != 1 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aW
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = ap + E
	G = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(F))) = aX
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
t:
	p = D
	goto u
v:
	q = C
	goto w
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	m.G0 = e + 16
	goto y
d:
	if l6 == 0 {
		goto e
	}
	U = 8
	V = b + U
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 2 {
		goto z
	}
	c = l1
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 1 {
		goto B
	}
	W = c + 4
C:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(i) < uint32(h) {
		goto a
	}
	if uint32(n) < uint32(i) {
		goto a
	}
	if h == n {
		goto h
	}
	if h == 0 {
		goto D
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(o+h))))
	if aM <= -65 {
		goto a
	}
D:
	if i == n {
		goto h
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if aN <= -65 {
		goto a
	}
h:
	X = i - h
	Y = o + h
E:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch aP {
	case 0:
		goto f
	case 1:
		goto F
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	J = at + 8
	goto n
G:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aY
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = aE + R
	T = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(S))) = aZ
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
o:
	s = Q
	goto p
q:
	t = P
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aD
	m.G0 = f + 16
	goto G
z:
	c = aG + U
	goto A
a:
	aO = m.G1
	Fn258(m, o, n, h, i, aO+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		W = c + 12
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(j) {
		goto H
	}
	if j == g {
		goto g
	}
I:
	aL = m.G1
	Fn258(m, u, j, g, j, aL+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = j - g
	Y = u + g
	goto E
H:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(u+g))))
	if aK < -64 {
		goto I
	}
	goto g
f:
	aS = Fn2111(m, l1)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn2114(m, aS, aT, aU)
	a = m.M
	goto e
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR != 47 {
		goto e
	}
	goto f
	goto f
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, j, k, v, w, x, y, z, f, A, B, C, D, E, g int32
	var F, c, l, n, G, h, H, d, o, p, I, i, q, r, e int32
	var J, K, L, N, s, t, O, P, Q, R, S int64
	var T float64
	u = m.G0
	b = u - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 0 {
		goto c
	}
	k = 3
d:
	switch k + -2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
a:
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto i
	}
	q = 72
	r = b + q
	Fn2183(m, r, l1)
	a = m.M
	Fn2184(m, b, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	e = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	base.MemoryCopy(m, i, b, q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 96
	return
i:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	o = m.G2
	t = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(o+28)<<(uint(t)%64) | base.I64_extend_i32_u(d+p)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(o+p)<<(uint(t)%64) | base.I64_extend_i32_u(d)
	I = m.G1
	Fn217(m, I+3518, d+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = m.G1
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	l = m.G2
	s = 32
	n = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l+28)<<(uint(s)%64) | base.I64_extend_i32_u(c+n)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(l+n)<<(uint(s)%64) | base.I64_extend_i32_u(c)
	G = m.G1
	Fn217(m, G+3518, c+16, g+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
g:
	if l2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	T = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	B = Fn809(m, b, T, f, f)
	a = m.M
	if B != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(D)
	goto b
f:
	if l2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	x = Fn759(m, l1, b)
	a = m.M
	if x != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	K = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	goto b
e:
	if l2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn799(m, l0+4, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(v)
	goto b
c:
	k = j ^ -2147483648
	goto d
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var p, b, f, i, j, c, g, k, l, d, h, n, o, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	p = m.G0
	b = p - 96
	m.G0 = b
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto b
	}
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto c
	}
	i = b + 80
	Fn2183(m, i, l1)
	a = m.M
	j = b + 8
	Fn2184(m, j, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	c = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	base.MemoryCopy(m, f, j, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 96
	return
d:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if base.F64_ne(base.F64_sub(l2, base.F64_trunc(l2)), float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_trunc_sat_f64_s(l2)
		goto a
	}
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto d
	}
	n = b + 80
	Fn2183(m, n, l1)
	a = m.M
	o = b + 8
	Fn2184(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	e = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	base.MemoryCopy(m, h, o, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto e
	}
	k = b + 80
	Fn2183(m, k, l1)
	a = m.M
	l = b + 8
	Fn2184(m, l, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	d = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	base.MemoryCopy(m, g, l, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, b, aT, ay, az, ah, aA, aB, aC, at, aD, ai, aE, au, aU, aV int32
	var aW, aF, av int32
	var aX, aG, aY, aZ, aw, aH, aI, a0, a1, a2, a3, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, a4, a5, a6, d, z, A, B int64
	var C, D, E, F, a7, a8, e, l, a9, aJ, ba, f, G, H, I, J int64
	var K, L, N, aK, bb, g, n, aL, aM, bc, h, O, P, Q, R, S int64
	var T, U, bd, i, o, aN, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aO, ax, aP, aQ, as, aR int64
	aS = m.G0
	b = aS - 32
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT != 0 {
		goto d
	}
	av = 0
b:
	m.G0 = b + 32
	return av
d:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	aw = (aG + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto e
	}
	if 1 < uint32(l2) {
		goto f
	}
	aH = 0
	if l2 != 1 {
		aj = aH
		ak = aH
		goto a
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aI
	ak = aI
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(a4+aw)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aO = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aO)
	aE = 0
g:
	ax = *(*int64)(unsafe.Add(a, uint32(aD+ai)))
	aP = ax ^ int64(uint64(aO)>>25)&127*72340172838076673
	aQ = (aP ^ -1) & (aP + -72340172838076673) & -9187201950435737472
	if aQ == 0 {
		goto h
	}
	as = aQ
i:
	au = aD - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at<<4
	aU = *(*int32)(unsafe.Add(a, uint32(au+-8)))
	if l2 != aU {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(au+-12)))
	aW = m.Env.Memcmp(m, l1, aV, l2)
	a = m.M
	if aW == 0 {
		goto k
	}
j:
	aR = (as + -1) & as
	if aR != 0 {
		as = aR
		goto i
	}
h:
	if ax&(ax<<1)&-9187201950435737472 == 0 {
		goto l
	}
	av = 0
	goto b
e:
	if 16 < uint32(l2) {
		goto m
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = a5 ^ a6
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = a7 ^ a8
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(a9+aw)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
f:
	ay = l1 + l2
	if !(3 < uint32(l2)) {
		a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+-1))))
		a1 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a1
		ak = a0
		goto a
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(ay+-4))))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = a3
	ak = a2
	goto a
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	az = l1 + l2 + -16
	ba = *(*int64)(unsafe.Add(a, uint32(az)))
	f = aJ ^ ba
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(az)+8))
	g = aK ^ bb
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aA = l2
	aM = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aL+aw)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
n:
	bc = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aJ ^ bc
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bd = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aK ^ bd
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aN = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aM+aL)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aB = 16
	aC = aA + -16
	if uint32(aB) < uint32(aC) {
		ah = ah + aB
		aA = aC
		aM = aN
		goto n
	}
	r = aN
	goto c
k:
	av = au + -4
	goto b
l:
	aF = aE + 8
	ai = (ai + aF) & at
	aE = aF
	goto g
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, g, j, e, c, h, k, f, d, i, l int32
	var n, o, p, q, r, s, t, u, v, w int64
	if l1 == 2 {
		goto e
	}
	if l3&1 == 0 {
		goto f
	}
	if l1 != 1 {
		goto a
	}
	if l2 != l4 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
h:
	Fn194(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto i
	}
	if l6 == 0 {
		l = 1
		goto b
	}
	i = m.Env.Malloc(m, l6)
	a = m.M
	if i == 0 {
		goto h
	}
	if l6 == 0 {
		l = i
		goto b
	}
	base.MemoryCopy(m, i, l5, l6)
	l = i
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 2147483728
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
f:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto k
	}
	if l6 == 0 {
		k = 1
		goto c
	}
	h = m.Env.Malloc(m, l6)
	a = m.M
	if h == 0 {
		goto j
	}
	if l6 == 0 {
		k = h
		goto c
	}
	base.MemoryCopy(m, h, l5, l6)
	k = h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	f = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	return
e:
	if l3 != 1 {
		goto a
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto m
	}
	if l6 == 0 {
		j = 1
		goto d
	}
	g = m.Env.Malloc(m, l6)
	a = m.M
	if g == 0 {
		goto l
	}
	if l6 == 0 {
		j = g
		goto d
	}
	base.MemoryCopy(m, g, l5, l6)
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	e = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	return
}
func Fn2361(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, j, k, c, l, n, d, e, t, u, v, f, o, g, p int32
	var h, w, x, q, y, z, i, A, B, C, D, E int32
	var r, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z int64
	s = m.G0
	b = s - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = m.G2
	n = 8
	r = 32
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 56
	o = b + n | 4
	g = j
b:
	p = 8
	h = g + p
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(l+134)<<(uint(r)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+n)<<(uint(r)%64) | F
	w = m.G1
	Fn214(m, b+84, w+424, b+96)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Fn2359(m, b+p, q, y, v, u, z)
	a = m.M
	if x == 0 {
		goto c
	}
	m.Env.Free(m, q)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == -1 {
		goto e
	}
	Fn1261(m, c)
	a = m.M
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
f:
	m.G0 = b + 176
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto f
d:
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	P = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	if i != -1 {
		goto g
	}
	if h != k {
		g = h
		goto b
	}
	goto a
	goto a
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, j, l, C, f, g, K, ak, al, L, h, am, an, ao, n, ap int32
	var b, aq, ar, as, at, au, av, aw, o, D, E, N, ax, ay, O, i int32
	var az, aA, P, Q, d, e, R, S, F, T, U, G, H, p, V, W int32
	var aB, q, aC, c, aD, aE, aF, aG, aH, aI, aJ, I, aK, J, X, aL int32
	var r, Y, aM, Z, s, t, u, v, w, x, y, z int32
	var aa, ab, ac, A, ad, ae, aN, af, aO, ag, B, ah, ai, aP, aj int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if uint32(j) <= uint32(k) {
		Q = 0
		goto b
	}
	l = int32(uint32(k) >> 6)
	if uint32(l6) <= uint32(l) {
		goto h
	}
	C = l5 + l<<3
	aa = *(*int64)(unsafe.Add(a, uint32(C)))
	ab = int64(1) << (uint(base.I64_extend_i32_u(k)) % 64)
	if aa&ab == 0 {
		P = l
		ag = aa
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if uint32(f) < uint32(g) {
		goto d
	}
	if uint32(l4) < uint32(f) {
		goto d
	}
	if f == g {
		goto e
	}
	K = (f - g) << 2
	if K == 0 {
		goto e
	}
	base.MemoryFill(m, l3+g<<2, int32(0), K)
e:
	o = k
i:
	D = int32(uint32(o) >> 6)
	if uint32(l6) <= uint32(D) {
		goto j
	}
	E = l5 + D<<3
	aN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aN & base.I64_rotl(int64(-2), base.I64_extend_i32_u(o))
	N = o + 1
	if j == N {
		goto k
	}
	o = N
	goto i
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if uint32(d) < uint32(e) {
		goto f
	}
	if uint32(l4) < uint32(d) {
		goto f
	}
	R = 2
	if d == e {
		H = d
		p = Q
		goto l
	}
	S = 2
	F = l3 + e<<(uint(S)%32)
	T = (d - e) << (uint(S) % 32)
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = l2
	U = F + 4
	G = T + -4
	if G != 0 {
		F = U
		T = G
		goto m
	}
	H = U
	p = G
l:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < 0 {
		goto n
	}
	W = 3
o:
	switch W + -6 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		s = l3
		t = l4
		u = l5
		v = e
		w = H
		x = j
		y = p
		z = R
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return
c:
	*(*int64)(unsafe.Add(a, uint32(C))) = ag | ab
	Q = P
	goto b
d:
	ao = m.G1
	n = ao + 495828
	ap = m.G0
	b = ap - 32
	m.G0 = b
	if uint32(l4) < uint32(g) {
		goto r
	}
	if uint32(l4) < uint32(f) {
		goto s
	}
	aq = m.G2
	A = base.I64_extend_i32_u(aq+32) << 32
	if uint32(g) <= uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	ar = m.G1
	Fn217(m, ar+1206, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = m.G1
	al = m.G0
	L = 32
	h = al - L
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	am = m.G2
	ac = base.I64_extend_i32_u(am+L) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac | base.I64_extend_i32_u(h+12)
	an = m.G1
	Fn217(m, an+1375, h+16, ak+495796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	aw = m.G1
	Fn217(m, aw+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	au = m.G2
	ae = base.I64_extend_i32_u(au+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	av = m.G1
	Fn217(m, av+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	as = m.G2
	ad = base.I64_extend_i32_u(as+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	at = m.G1
	Fn217(m, at+1824, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aO = *(*int64)(unsafe.Add(a, uint32(C)))
	P = E
	ag = aO
	goto c
j:
	ax = m.G1
	ay = m.G0
	O = 32
	i = ay - O
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	az = m.G2
	af = base.I64_extend_i32_u(az+O) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = af | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = af | base.I64_extend_i32_u(i+12)
	aA = m.G1
	Fn217(m, aA+1375, i+16, ax+495812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = l3
	t = l4
	u = l5
	v = e
	w = H
	x = j
	y = Z
	z = R
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Y = 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aP = *(*int64)(unsafe.Add(a, uint32(r)))
	aj = (aP ^ -1) & -9187201950435737472
	s = r + aM + Y
	t = r + 8
	u = base.I32_wrap_i64(aj)
	v = l2 + 4
	w = r
	x = base.I32_wrap_i64(int64(uint64(aj) >> 32))
	y = I
	z = Y
	goto a
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aK == 0 {
		Z = p
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(J)+16))
	s = l3
	t = l4
	u = X + aL<<5
	v = X
	w = J
	x = j
	y = p
	z = 0
	goto a
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if I != 0 {
		goto u
	}
	Z = I
	goto g
f:
	aB = m.G1
	q = aB + 495844
	aC = m.G0
	c = aC - 32
	m.G0 = c
	if uint32(l4) < uint32(e) {
		goto v
	}
	if uint32(l4) < uint32(d) {
		goto w
	}
	aD = m.G2
	B = base.I64_extend_i32_u(aD+32) << 32
	if uint32(e) <= uint32(d) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	aE = m.G1
	Fn217(m, aE+1206, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = V ^ -2147483648
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	aJ = m.G1
	Fn217(m, aJ+1881, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	aH = m.G2
	ai = base.I64_extend_i32_u(aH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai | base.I64_extend_i32_u(c+8)
	aI = m.G1
	Fn217(m, aI+1881, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	aF = m.G2
	ah = base.I64_extend_i32_u(aF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	aG = m.G1
	Fn217(m, aG+1824, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2383(m *base.Module, l0 int32) {
	a := m.M
	var H, b, t, e, n, I, f, g, k, h, u, o, d, v, w, J int32
	var K, L, j, x, y, N, p, z, q, A, l, B, O, i, P, C int32
	var Q, D, E, r, s, R, c, F, S int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	t = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(e) < 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	f = I
	g = n
	k = base.I32_clz(n)
	h = e
f:
	u = 32 - k
	o = int32(1) << (uint(u) % 32)
	if uint32(o) < uint32(g) {
		goto g
	}
	if g == 0 {
		goto h
	}
	if o == h {
		goto b
	}
	if 33554431 < uint32(g) {
		goto i
	}
	d = int32(48) << (uint(u) % 32)
	if uint32(e) < 2 {
		goto j
	}
	if uint32(h) <= 44739242 {
		goto k
	}
i:
	v = m.G1
	Fn217(m, v+202154, 35, v+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 48
	r = m.G1
	s = 8
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + s
	F = m.G2
	G = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(F+28)<<(uint(G)%64) | base.I64_extend_i32_u(c+s)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(F+s)<<(uint(G)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, r+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if 44739243 <= uint32(h) {
		goto l
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
g:
	D = m.G1
	Fn217(m, D+202760, 65, D+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = m.G1
	O = m.G0
	i = O - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 202154
	P = m.G2
	C = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(P+C)<<32 | base.I64_extend_i32_u(i)
	Q = m.G1
	Fn217(m, Q+3861, i+C, B+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = t
	g = e
	k = base.I32_clz(e)
	h = 1
	goto f
h:
	if 2 <= uint32(e) {
		goto m
	}
	goto b
a:
	Fn2748(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
k:
	if 4 < uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	y = 8
	N = m.Env.Posix_memalign(m, b+y, y, d)
	a = m.M
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto a
	}
	z = h * 48
	if uint32(z) < uint32(d) {
		goto o
	}
	q = d
p:
	if q == 0 {
		goto q
	}
	base.MemoryCopy(m, p, f, q)
q:
	m.Env.Free(m, f)
	a = m.M
	l = p
	goto c
j:
	if 4 < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	w = 8
	J = m.Env.Posix_memalign(m, b+w, w, d)
	a = m.M
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
s:
	if j == 0 {
		goto a
	}
	x = g * 48
	if x == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, x)
	l = j
	goto c
r:
	L = m.Env.Malloc(m, d)
	a = m.M
	j = L
	goto s
n:
	A = m.Env.Realloc(m, f, d)
	a = m.M
	if A == 0 {
		goto a
	}
	l = A
	goto c
o:
	q = z
	goto p
}
func Fn2534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, c, f, g, e, v, w, x, y, d, h, i, z, A int32
	var B, j, k, l, n, o, C, D, E, F, G, H, p, q, r, s int64
	var t, I int64
	u = m.G0
	b = u - 128
	m.G0 = b
	if l1 != 1 {
		goto b
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	e = m.G1
	j = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 128
	return
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1265(m, b, l2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != -1 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1266(m, b+40, l3, w, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == -1 {
		goto f
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	i = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	I = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = I
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn2554(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, d, j, D, E, F, k, l, n, G, o, H, p, I int32
	var J, K, L, N, O, q, P, e, f, r, s, Q, c, R, t, S int32
	var T, U, g, u, V, W, h, X, v, i, w, Y int32
	var Z, x, y, z, aa, A, ab, ac int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if d <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = d + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if D == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = l0 + 60
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != 0 {
		goto d
	}
	n = 0
e:
	Fn1009(m, b+88, E, F, n)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G != 0 {
		goto f
	}
	o = l0 + 36
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	Z = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	p = m.G2
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(p+124)<<(uint(x)%64) | base.I64_extend_i32_u(b+60)
	y = base.I64_extend_i32_u(p+33) << (uint(x) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y | base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y | base.I64_extend_i32_u(b+48)
	I = m.G1
	Fn214(m, b+8|4, I+30601, b+64)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, q, P)
	a = m.M
	if e == 0 {
		goto j
	}
	if O == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, q)
	a = m.M
	g = e
a:
	u = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = V + -1
	m.G0 = b + 128
	return g
j:
	Y = m.G1
	Fn167(m, Y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = m.G0
	h = W - 16
	m.G0 = h
	if d != -1 {
		goto k
	}
	X = m.G2
	v = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(X+v)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+v, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = k
	goto e
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	if base.I32_wrap_i64(A) != 1 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r != 0 {
		goto m
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
n:
	g = 0
	goto a
g:
	J = m.G2
	z = base.I64_extend_i32_u(J+33) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z | base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z | base.I64_extend_i32_u(b+48)
	K = m.G1
	Fn214(m, b+8|4, K+30387, b+64)
	a = m.M
	goto h
m:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	U = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, r, T, U)
	a = m.M
	goto n
l:
	s = m.G1
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 205295
	R = m.G2
	t = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(R+t)<<32 | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3861, c+t, s+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = m.G1
	Fn217(m, w+205496, 125, w+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2565(m *base.Module, l0 int32) int32 {
	a := m.M
	var cO, b, cP, ae, aH, cQ, c, g, h, cR, E, x, cS, F, q, G int32
	var y, aI, H, aJ, af, ag, I, aK, r, J, cT, d, i, j, cU, K int32
	var z, cV, L, s, N, A, aL, O, aM, ah, ai, P, aN, t, Q, aO int32
	var cW, f, cX, cY, B, aj, k, cZ, c0, aP, R, S, u, l, c1, c2 int32
	var aQ, aR, c3, c4, c5, c6, ak, e, n, o, c7, T, C, c8, U, v int32
	var V, D, aS, W, aT, al, am, X, aU, w, Y, aV, c9, aW, aX, aY int32
	var da, an, db, aZ, ao, a0 int32
	var Z, dc, ap, dd, aq, de, a1, df, ar, dg, dh, a2, a3, a4, di, a5 int64
	var a6, a7, a8, a9, ba, dj, dk, dl, dm, as, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, dn, at, do, au, dp, br int64
	var dq, av, dr, aw, ds, bs, dt, ax, du, dv, bt, bu, bv, dw, bw, bx int64
	var by, bz, bA, bB, dx, dy, dz, dA, ay, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dB, az, dC, aA, dD, bS, dE int64
	var aB, dF, aC, dG, bT, dH, aD, dI, dJ, bU, bV, bW, dK, bX, bY, bZ int64
	var b0, b1, b2, dL, dM, dN, dO, aE, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, dP, aF, dQ, aG, dR, cj, dS, ck int64
	var dT, dU, dV, dW, cl, cm, aa, cn, co, ab, cp, p, cq, cr, ac, cs int64
	var ct, cu, cv, ad, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN int64
	_, _, _ = cS, cV, c8
	cO = m.G0
	b = cO - 80
	m.G0 = b
	cP = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[0])))
	if ae <= -1 {
		goto e
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0]))) = ae + 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[1]))))
	if cQ == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	c = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cR + h
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E != 0 {
		goto g
	}
	y = 0
h:
	aI = h - y
	H = aI & 7
	aJ = aI & -8
	if uint32(aJ) <= uint32(y) {
		I = y
		goto i
	}
	dj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dm = *(*int64)(unsafe.Add(a, uint32(c)))
	af = y
	as = dk
	bb = dj
	bc = dl
	bd = dm
j:
	be = *(*int64)(unsafe.Add(a, uint32(g+af)))
	bf = bc ^ be
	bg = bb + bf
	bh = as + bd
	bi = base.I64_rotl(as, int64(13)) ^ bh
	bj = bg + bi
	bk = bj ^ base.I64_rotl(bi, int64(17))
	bl = bg ^ base.I64_rotl(bf, int64(16))
	bm = 32
	bn = bl + base.I64_rotl(bh, bm)
	bo = base.I64_rotl(bl, int64(21)) ^ bn
	bp = base.I64_rotl(bj, bm)
	bq = bn ^ be
	ag = af + 8
	if uint32(ag) < uint32(aJ) {
		af = ag
		as = bk
		bb = bp
		bc = bo
		bd = bq
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	I = ag
i:
	aK = 4
	if uint32(aK) <= uint32(H) {
		goto k
	}
	r = 0
	at = 0
l:
	if uint32(H) <= uint32(r|1) {
		J = r
		au = at
		goto m
	}
	do = int64(*(*uint16)(unsafe.Add(a, uint32(g+I+r))))
	J = r | 2
	au = do<<(uint(base.I64_extend_i32_u(r<<3))%64) | at
m:
	if uint32(H) <= uint32(J) {
		br = au
		goto n
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(g+(J+I)))))
	br = dp<<(uint(base.I64_extend_i32_u(J<<3))%64) | au
n:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
o:
	cT = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cT)
	d = b + 8
	i = b + 79
	j = 1
	cU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cU + j
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if K != 0 {
		goto p
	}
	A = 0
q:
	aL = j - A
	O = aL & 7
	aM = aL & -8
	if uint32(aM) <= uint32(A) {
		P = A
		goto r
	}
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dA = *(*int64)(unsafe.Add(a, uint32(d)))
	ah = A
	ay = dy
	bC = dx
	bD = dz
	bE = dA
s:
	bF = *(*int64)(unsafe.Add(a, uint32(i+ah)))
	bG = bD ^ bF
	bH = bC + bG
	bI = ay + bE
	bJ = base.I64_rotl(ay, int64(13)) ^ bI
	bK = bH + bJ
	bL = bK ^ base.I64_rotl(bJ, int64(17))
	bM = bH ^ base.I64_rotl(bG, int64(16))
	bN = 32
	bO = bM + base.I64_rotl(bI, bN)
	bP = base.I64_rotl(bM, int64(21)) ^ bO
	bQ = base.I64_rotl(bK, bN)
	bR = bO ^ bF
	ai = ah + 8
	if uint32(ai) < uint32(aM) {
		ah = ai
		ay = bL
		bC = bQ
		bD = bP
		bE = bR
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(d))) = bR
	P = ai
r:
	aN = 4
	if uint32(aN) <= uint32(O) {
		goto t
	}
	t = 0
	az = 0
u:
	if uint32(O) <= uint32(t|1) {
		Q = t
		aA = az
		goto v
	}
	dC = int64(*(*uint16)(unsafe.Add(a, uint32(i+P+t))))
	Q = t | 2
	aA = dC<<(uint(base.I64_extend_i32_u(t<<3))%64) | az
v:
	if uint32(O) <= uint32(Q) {
		bS = aA
		goto w
	}
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(i+(Q+P)))))
	bS = dD<<(uint(base.I64_extend_i32_u(Q<<3))%64) | aA
w:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = O
x:
	aO = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if cW != 1 {
		ak = aO
		goto c
	}
	f = l0 + 8
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if cX != 1 {
		goto y
	}
	aP = l0 + 12
z:
	R = *(*int32)(unsafe.Add(a, uint32(f)+24))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(u) < uint32(l) {
		goto a
	}
	if uint32(R) < uint32(u) {
		goto a
	}
	if l == R {
		goto d
	}
	if l == 0 {
		goto A
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(S+l))))
	if c1 <= -65 {
		goto a
	}
A:
	if u == R {
		goto d
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(S+u))))
	if c2 <= -65 {
		goto a
	}
d:
	aQ = u - l
	aR = S + l
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c4 != 1 {
		ak = aO
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	ak = base.B2i32(c6 == 47)
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ak)
	e = b + 8
	n = b + 79
	o = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c7 + o
	T = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if T != 0 {
		goto C
	}
	D = 0
D:
	aS = o - D
	W = aS & 7
	aT = aS & -8
	if uint32(aT) <= uint32(D) {
		X = D
		goto E
	}
	dL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dO = *(*int64)(unsafe.Add(a, uint32(e)))
	al = D
	aE = dM
	b3 = dL
	b4 = dN
	b5 = dO
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(n+al)))
	b7 = b4 ^ b6
	b8 = b3 + b7
	b9 = aE + b5
	ca = base.I64_rotl(aE, int64(13)) ^ b9
	cb = b8 + ca
	cc = cb ^ base.I64_rotl(ca, int64(17))
	cd = b8 ^ base.I64_rotl(b7, int64(16))
	ce = 32
	cf = cd + base.I64_rotl(b9, ce)
	cg = base.I64_rotl(cd, int64(21)) ^ cf
	ch = base.I64_rotl(cb, ce)
	ci = cf ^ b6
	am = al + 8
	if uint32(am) < uint32(aT) {
		al = am
		aE = cc
		b3 = ch
		b4 = cg
		b5 = ci
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(e))) = ci
	X = am
E:
	aU = 4
	if uint32(aU) <= uint32(W) {
		goto G
	}
	w = 0
	aF = 0
H:
	if uint32(W) <= uint32(w|1) {
		Y = w
		aG = aF
		goto I
	}
	dQ = int64(*(*uint16)(unsafe.Add(a, uint32(n+X+w))))
	Y = w | 2
	aG = dQ<<(uint(base.I64_extend_i32_u(w<<3))%64) | aF
I:
	if uint32(W) <= uint32(Y) {
		cj = aG
		goto J
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(n+(Y+X)))))
	cj = dR<<(uint(base.I64_extend_i32_u(Y<<3))%64) | aG
J:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = W
K:
	aV = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0]))) = c9 + -1
	dS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	dU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 80
	cl = dU | dT<<56
	cm = dV ^ cl
	aa = 16
	cn = cm + dW
	co = base.I64_rotl(cm, aa) ^ cn
	ab = 21
	cp = ck + dS
	p = 32
	cq = co + base.I64_rotl(cp, p)
	cr = base.I64_rotl(co, ab) ^ cq
	ac = 13
	cs = base.I64_rotl(ck, ac) ^ cp
	ct = cn + cs
	cu = cr + (base.I64_rotl(ct, p) ^ 255)
	cv = base.I64_rotl(cr, aa) ^ cu
	ad = 17
	cw = ct ^ base.I64_rotl(cs, ad)
	cx = cq ^ cl + cw
	cy = cv + base.I64_rotl(cx, p)
	cz = base.I64_rotl(cv, ab) ^ cy
	cA = cx ^ base.I64_rotl(cw, ac)
	cB = cA + cu
	cC = cz + base.I64_rotl(cB, p)
	cD = base.I64_rotl(cz, aa) ^ cC
	cE = cB ^ base.I64_rotl(cA, ad)
	cF = cE + cy
	cG = cD + base.I64_rotl(cF, p)
	cH = base.I64_rotl(cD, ab) ^ cG
	cI = base.I64_rotl(cE, ac) ^ cF
	cJ = cI + cC
	cK = cH + base.I64_rotl(cJ, p)
	cL = base.I64_rotl(cI, ad) ^ cJ
	cM = base.I64_rotl(cL, ac) ^ (cL + cG)
	cN = cM + cK
	aW = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cH, aa)^cK, ab) ^ base.I64_rotl(cM, ad) ^ int64(uint64(cN)>>(uint(p)%64)) ^ cN)
	aX = -2
	if uint32(aW) < uint32(aX) {
		goto L
	}
	aY = aX
M:
	return aY
e:
	da = m.G0
	an = da - 16
	m.G0 = an
	if ae != -1 {
		goto N
	}
	db = m.G2
	aZ = 8
	ao = m.G1
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = base.I64_extend_i32_u(db+aZ)<<32 | base.I64_extend_i32_u(ao+525876)
	Fn217(m, ao+3861, an+aZ, ao+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 8 - E
	cS = base.B2i32(uint32(h) < uint32(x))
	if uint32(h) < uint32(x) {
		goto O
	}
	F = x
P:
	if 4 <= uint32(F) {
		goto Q
	}
	q = 0
	ap = 0
R:
	if uint32(F) <= uint32(q|1) {
		G = q
		aq = ap
		goto S
	}
	dd = int64(*(*uint16)(unsafe.Add(a, uint32(g+q))))
	G = q | 2
	aq = dd<<(uint(base.I64_extend_i32_u(q<<3))%64) | ap
S:
	if uint32(F) <= uint32(G) {
		a1 = aq
		goto T
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(g+G))))
	a1 = de<<(uint(base.I64_extend_i32_u(G<<3))%64) | aq
T:
	df = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ar = df | a1<<(uint(base.I64_extend_i32_u(E<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	if uint32(h) < uint32(x) {
		goto U
	}
	dg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a2 = dh ^ ar
	a3 = dg + a2
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	di = *(*int64)(unsafe.Add(a, uint32(c)))
	a5 = a4 + di
	a6 = base.I64_rotl(a4, int64(13)) ^ a5
	a7 = a3 + a6
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 ^ base.I64_rotl(a6, int64(17))
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(a7, a8)
	a9 = a3 ^ base.I64_rotl(a2, int64(16))
	ba = a9 + base.I64_rotl(a5, a8)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(a9, int64(21)) ^ ba
	*(*int64)(unsafe.Add(a, uint32(c))) = ba ^ ar
	y = x
	goto h
Q:
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	q = 4
	ap = dc
	goto R
O:
	F = h
	goto P
U:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E + h
	goto o
k:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(g+I))))
	r = aK
	at = dn
	goto l
p:
	z = 8 - K
	cV = base.B2i32(uint32(j) < uint32(z))
	if uint32(j) < uint32(z) {
		goto V
	}
	L = z
W:
	if 4 <= uint32(L) {
		goto X
	}
	s = 0
	av = 0
Y:
	if uint32(L) <= uint32(s|1) {
		N = s
		aw = av
		goto Z
	}
	dr = int64(*(*uint16)(unsafe.Add(a, uint32(i+s))))
	N = s | 2
	aw = dr<<(uint(base.I64_extend_i32_u(s<<3))%64) | av
Z:
	if uint32(L) <= uint32(N) {
		bs = aw
		goto aa
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(i+N))))
	bs = ds<<(uint(base.I64_extend_i32_u(N<<3))%64) | aw
aa:
	dt = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ax = dt | bs<<(uint(base.I64_extend_i32_u(K<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ax
	if uint32(j) < uint32(z) {
		goto ab
	}
	du = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bt = dv ^ ax
	bu = du + bt
	bv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dw = *(*int64)(unsafe.Add(a, uint32(d)))
	bw = bv + dw
	bx = base.I64_rotl(bv, int64(13)) ^ bw
	by = bu + bx
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by ^ base.I64_rotl(bx, int64(17))
	bz = 32
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_rotl(by, bz)
	bA = bu ^ base.I64_rotl(bt, int64(16))
	bB = bA + base.I64_rotl(bw, bz)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(bA, int64(21)) ^ bB
	*(*int64)(unsafe.Add(a, uint32(d))) = bB ^ ax
	A = z
	goto q
X:
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	s = 4
	av = dq
	goto Y
V:
	L = j
	goto W
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K + j
	goto x
t:
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(i+P))))
	t = aN
	az = dB
	goto u
a:
	c3 = m.G1
	Fn258(m, S, R, l, u, c3+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY != 0 {
		aP = l0 + 20
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if k == 0 {
		goto b
	}
	if uint32(k) < uint32(B) {
		goto ac
	}
	if B == k {
		goto b
	}
ad:
	c0 = m.G1
	Fn258(m, aj, B, k, B, c0+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = B - k
	aR = aj + k
	goto B
ac:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(aj+k))))
	if cZ < -64 {
		goto ad
	}
	goto b
C:
	C = 8 - T
	c8 = base.B2i32(uint32(o) < uint32(C))
	if uint32(o) < uint32(C) {
		goto ae
	}
	U = C
af:
	if 4 <= uint32(U) {
		goto ag
	}
	v = 0
	aB = 0
ah:
	if uint32(U) <= uint32(v|1) {
		V = v
		aC = aB
		goto ai
	}
	dF = int64(*(*uint16)(unsafe.Add(a, uint32(n+v))))
	V = v | 2
	aC = dF<<(uint(base.I64_extend_i32_u(v<<3))%64) | aB
ai:
	if uint32(U) <= uint32(V) {
		bT = aC
		goto aj
	}
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(n+V))))
	bT = dG<<(uint(base.I64_extend_i32_u(V<<3))%64) | aC
aj:
	dH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aD = dH | bT<<(uint(base.I64_extend_i32_u(T<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aD
	if uint32(o) < uint32(C) {
		goto ak
	}
	dI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bU = dJ ^ aD
	bV = dI + bU
	bW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dK = *(*int64)(unsafe.Add(a, uint32(e)))
	bX = bW + dK
	bY = base.I64_rotl(bW, int64(13)) ^ bX
	bZ = bV + bY
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bZ ^ base.I64_rotl(bY, int64(17))
	b0 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_rotl(bZ, b0)
	b1 = bV ^ base.I64_rotl(bU, int64(16))
	b2 = b1 + base.I64_rotl(bX, b0)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_rotl(b1, int64(21)) ^ b2
	*(*int64)(unsafe.Add(a, uint32(e))) = b2 ^ aD
	D = C
	goto D
ag:
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	v = 4
	aB = dE
	goto ah
ae:
	U = o
	goto af
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = T + o
	goto K
G:
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(n+X))))
	w = aU
	aF = dP
	goto H
L:
	aY = aW
	goto M
N:
	a0 = m.G1
	Fn217(m, a0+205496, 125, a0+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, R, r, B, S, T, j, k, g, d, U, s, V, C, t int32
	var D, W, X, Y, u, E, l, Z, b, v, h, w, aa, F, ab, G int32
	var H, I, x, ac, ad, J, ae, af, ag, n, o, i, e, ah, ai, aj int32
	var f, p, y, z, K, ak, A, al, L, N, O, q, P, am int32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	if r <= -1 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0]))) = r + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[1]))))
	if S == 0 {
		goto n
	}
	Fn186(m)
	a = m.M
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	switch T {
	default:
	case 1:
		goto o
	case 2, 3:
		goto g
	}
h:
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		q = L
		goto b
	}
	O = m.G15
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	q = O
b:
	P = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0]))) = am + -1
	m.G0 = c + 16
	return q
p:
	al = m.G1
	Fn167(m, al+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if z == -1 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = m.Env.PyUnicode_FromStringAndSize(m, K, ak)
	a = m.M
	if A == 0 {
		goto p
	}
	if z == 0 {
		q = A
		goto b
	}
	m.Env.Free(m, K)
	a = m.M
	q = A
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(i) < uint32(e) {
		goto c
	}
	if uint32(n) < uint32(i) {
		goto c
	}
	if e == n {
		goto d
	}
	if e == 0 {
		goto r
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if ah <= -65 {
		goto c
	}
r:
	if i == n {
		goto d
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if -65 < ai {
		goto d
	}
c:
	aj = m.G1
	Fn2785(m, o, n, e, i, aj+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = l0 + 8
	E = k + d
	l = g - d
	Z = m.G0
	b = Z - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if h == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(h) < uint32(w) {
		goto s
	}
	if h == w {
		goto f
	}
t:
	ae = m.G1
	Fn258(m, v, w, 0, h, ae+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Y = m.G1
	Fn2785(m, k, j, d, g, Y+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if g == j {
		goto e
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(k+g))))
	if -65 < X {
		goto e
	}
	goto a
u:
	W = int32(*(*int8)(unsafe.Add(a, uint32(k+d))))
	if W <= -65 {
		goto a
	}
	goto j
m:
	U = m.G0
	s = U - 16
	m.G0 = s
	if r != -1 {
		goto v
	}
	V = m.G2
	C = 8
	t = m.G1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(V+C)<<32 | base.I64_extend_i32_u(t+525876)
	Fn217(m, t+3861, s+C, t+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(g) < uint32(d) {
		goto a
	}
	if uint32(j) < uint32(g) {
		goto a
	}
	if d == j {
		goto e
	}
	if d != 0 {
		goto u
	}
	goto j
v:
	D = m.G1
	Fn217(m, D+205496, 125, D+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2575(m, c+4, E, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ag
	goto i
x:
	if J != 0 {
		goto w
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if af != 0 {
		goto g
	}
	goto h
f:
	F = 0
	ab = Fn779(m, v, h)
	a = m.M
	if ab == F {
		J = F
		goto y
	}
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(G)
	I = 46
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
k:
	Fn996(m, b, b+8)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ac) < 4 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if ad != 757952120 {
		goto k
	}
z:
	J = base.B2i32(x != 0)
y:
	m.G0 = b + 48
	goto x
s:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(v+h))))
	if aa < -64 {
		goto t
	}
	goto f
d:
	f = i - e
	if f != 0 {
		goto A
	}
	y = 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = f
	goto i
A:
	p = m.Env.Malloc(m, f)
	a = m.M
	if p == 0 {
		goto q
	}
	if f == 0 {
		y = p
		goto l
	}
	base.MemoryCopy(m, p, o+e, f)
	y = p
	goto l
}
func Fn2626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, n, G, H, o, d, g, I, J, K, p, L, N, O, P int32
	var q, Q, r, h, R, S, s, t, u, T, U, v, V, W, X, i int32
	var Y, w, Z, aa, x, j, y, z, ab, ac, k, ad, l, ae, f, af int32
	var A, ag, ah, B, c, ai, aj, C, ak, e, al, D, am int32
	var E int64
	_ = ac
	F = m.G0
	b = F - 48
	m.G0 = b
	n = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))))
	if G != 3 {
		goto c
	}
	p = n + 509092
d:
	if l1 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == L {
		goto f
	}
e:
	N = m.Env.PyType_GenericAlloc(m, l0, l1)
	a = m.M
	k = N
a:
	m.G0 = b + 48
	return k
g:
	C = m.G1
	ak = m.G0
	e = ak - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 205355
	al = m.G2
	D = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(al+D)<<32 | base.I64_extend_i32_u(e)
	am = m.G1
	Fn217(m, am+3861, e+D, C+526012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = m.G1
	ah = m.G0
	B = 32
	c = ah - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	ai = m.G2
	E = base.I64_extend_i32_u(ai+B) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E | base.I64_extend_i32_u(c+12)
	aj = m.G1
	Fn217(m, aj+1375, c+16, ag+525996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = m.G1
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l + 39091
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 47
	af = m.G1
	A = af + 595224
	Fn784(m, 0, f+8, A, f+12, A, l+474870, 65, l+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G1
	Fn225(m, b+8, ad+41751, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G0
	o = 16
	d = H - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 511480
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g + 509036
	I = m.G2
	Fn196(m, b, g+509052, I+1, g+41751, 10, d+4)
	a = m.M
	m.G0 = d + o
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = K
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 100
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	if P == 2 {
		goto k
	}
	Fn2627(m, b)
	a = m.M
k:
	q = m.G1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))) = uint8(r)
	if Q != r {
		goto b
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = 0
	S = m.Env.PyEval_SaveThread(m)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	if s == t {
		goto i
	}
	m.Env.PyEval_RestoreThread(m, S)
	a = m.M
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[1]))))
	if T == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	if v == 0 {
		V = m.G1
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[72]))) = uint8(W)
		X = m.Env.PyType_GenericAlloc(m, l0, l1)
		a = m.M
		k = X
		goto a
	}
	i = v + -1
	Y = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	if uint32(w) <= uint32(i) {
		goto h
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	x = aa + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if j == y {
		goto g
	}
	z = m.G1
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[72]))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73]))) = i
	ac = m.Env.PyObject_Init(m, j, l0)
	a = m.M
	k = j
	goto a
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, c, C, D, aw, N, E, o, O, P, Q int32
	var R, p, S, F, G, q, H, T, r, s, ax, U, V, t, u, ay int32
	var v, I, W, w, J, X, K, L, Y, az, Z, aA, aa, aB, ab, aC int32
	var aD, aE, ac, d, aF, aG, aH, aI, ad, e, aJ, aK, aL, aM, ae, f int32
	var aN, aO, aP, aQ, af, g, aR, aS, aT, aU, ag, h, aV, aW, aX, aY int32
	var ah, i, aZ, a0, a1, a2, ai, j, a3, a4, a5, a6, aj, k, a7, a8 int32
	var a9, ba, ak, l, bb, bc, bd, be, al, n, bf, bg int32
	var am, an, ao, ap, aq, ar, as, at, au, av int64
	_, _, _, _ = aw, ax, ay, az
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(b) <= uint32(x) {
		aD = m.G1
		aE = m.G0
		ac = 32
		d = aE - ac
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
		aF = m.G2
		am = base.I64_extend_i32_u(aF+ac) << 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = am | base.I64_extend_i32_u(d+8)
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = am | base.I64_extend_i32_u(d+12)
		aG = m.G1
		Fn217(m, aG+1375, d+16, aD+518980)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		if uint32(b) <= uint32(y) {
			aH = m.G1
			aI = m.G0
			ad = 32
			e = aI - ad
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
			aJ = m.G2
			an = base.I64_extend_i32_u(aJ+ad) << 32
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+8)
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+12)
			aK = m.G1
			Fn217(m, aK+1375, e+16, aH+518996)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(b) <= uint32(z) {
				aL = m.G1
				aM = m.G0
				ae = 32
				f = aM - ae
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
				aN = m.G2
				ao = base.I64_extend_i32_u(aN+ae) << 32
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = ao | base.I64_extend_i32_u(f+8)
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = ao | base.I64_extend_i32_u(f+12)
				aO = m.G1
				Fn217(m, aO+1375, f+16, aL+518980)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if uint32(b) <= uint32(A) {
					aP = m.G1
					aQ = m.G0
					af = 32
					g = aQ - af
					m.G0 = g
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
					aR = m.G2
					ap = base.I64_extend_i32_u(aR+af) << 32
					*(*int64)(unsafe.Add(a, uint32(g)+24)) = ap | base.I64_extend_i32_u(g+8)
					*(*int64)(unsafe.Add(a, uint32(g)+16)) = ap | base.I64_extend_i32_u(g+12)
					aS = m.G1
					Fn217(m, aS+1375, g+16, aP+518996)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					B = 12
					c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
					C = *(*int32)(unsafe.Add(a, uint32(c+A*B)+8))
					D = *(*int32)(unsafe.Add(a, uint32(c+z*B)+8))
					aw = base.B2i32(uint32(C) < uint32(D))
					if uint32(C) < uint32(D) {
						N = B
					} else {
						N = 8
					}
					E = l0 + N
					o = *(*int32)(unsafe.Add(a, uint32(E)))
					if uint32(b) <= uint32(o) {
						aT = m.G1
						aU = m.G0
						ag = 32
						h = aU - ag
						m.G0 = h
						*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
						*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
						aV = m.G2
						aq = base.I64_extend_i32_u(aV+ag) << 32
						*(*int64)(unsafe.Add(a, uint32(h)+24)) = aq | base.I64_extend_i32_u(h+8)
						*(*int64)(unsafe.Add(a, uint32(h)+16)) = aq | base.I64_extend_i32_u(h+12)
						aW = m.G1
						Fn217(m, aW+1375, h+16, aT+518980)
						a = m.M
						base.Wasm_trap_unreachable()
						for {
						}
					} else {
						O = 12
						P = *(*int32)(unsafe.Add(a, uint32(c+y*O)+8))
						Q = *(*int32)(unsafe.Add(a, uint32(c+x*O)+8))
						R = l0 + base.B2i32(uint32(P) < uint32(Q))<<2
						p = *(*int32)(unsafe.Add(a, uint32(R)))
						if uint32(b) <= uint32(p) {
							aX = m.G1
							aY = m.G0
							ah = 32
							i = aY - ah
							m.G0 = i
							*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
							*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
							aZ = m.G2
							ar = base.I64_extend_i32_u(aZ+ah) << 32
							*(*int64)(unsafe.Add(a, uint32(i)+24)) = ar | base.I64_extend_i32_u(i+8)
							*(*int64)(unsafe.Add(a, uint32(i)+16)) = ar | base.I64_extend_i32_u(i+12)
							a0 = m.G1
							Fn217(m, a0+1375, i+16, aX+518996)
							a = m.M
							base.Wasm_trap_unreachable()
							for {
							}
						} else {
							if uint32(C) < uint32(D) {
								S = 8
							} else {
								S = 12
							}
							F = l0 + S
							G = *(*int32)(unsafe.Add(a, uint32(F)))
							if uint32(b) <= uint32(G) {
								a1 = m.G1
								a2 = m.G0
								ai = 32
								j = a2 - ai
								m.G0 = j
								*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
								*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
								a3 = m.G2
								as = base.I64_extend_i32_u(a3+ai) << 32
								*(*int64)(unsafe.Add(a, uint32(j)+24)) = as | base.I64_extend_i32_u(j+8)
								*(*int64)(unsafe.Add(a, uint32(j)+16)) = as | base.I64_extend_i32_u(j+12)
								a4 = m.G1
								Fn217(m, a4+1375, j+16, a1+518980)
								a = m.M
								base.Wasm_trap_unreachable()
								for {
								}
							} else {
								q = l0 + base.B2i32(uint32(Q) <= uint32(P))<<2
								H = *(*int32)(unsafe.Add(a, uint32(q)))
								if uint32(b) <= uint32(H) {
									a5 = m.G1
									a6 = m.G0
									aj = 32
									k = a6 - aj
									m.G0 = k
									*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
									*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
									a7 = m.G2
									at = base.I64_extend_i32_u(a7+aj) << 32
									*(*int64)(unsafe.Add(a, uint32(k)+24)) = at | base.I64_extend_i32_u(k+8)
									*(*int64)(unsafe.Add(a, uint32(k)+16)) = at | base.I64_extend_i32_u(k+12)
									a8 = m.G1
									Fn217(m, a8+1375, k+16, a5+518996)
									a = m.M
									base.Wasm_trap_unreachable()
									for {
									}
								} else {
									T = 12
									r = *(*int32)(unsafe.Add(a, uint32(c+p*T)+8))
									s = *(*int32)(unsafe.Add(a, uint32(c+o*T)+8))
									ax = base.B2i32(uint32(r) < uint32(s))
									if uint32(r) < uint32(s) {
										U = q
									} else {
										U = E
									}
									V = 12
									t = *(*int32)(unsafe.Add(a, uint32(c+H*V)+8))
									u = *(*int32)(unsafe.Add(a, uint32(c+G*V)+8))
									ay = base.B2i32(uint32(t) < uint32(u))
									if uint32(t) < uint32(u) {
										v = F
									} else {
										v = U
									}
									I = *(*int32)(unsafe.Add(a, uint32(v)))
									if uint32(b) <= uint32(I) {
										a9 = m.G1
										ba = m.G0
										ak = 32
										l = ba - ak
										m.G0 = l
										*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
										*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
										bb = m.G2
										au = base.I64_extend_i32_u(bb+ak) << 32
										*(*int64)(unsafe.Add(a, uint32(l)+24)) = au | base.I64_extend_i32_u(l+8)
										*(*int64)(unsafe.Add(a, uint32(l)+16)) = au | base.I64_extend_i32_u(l+12)
										bc = m.G1
										Fn217(m, bc+1375, l+16, a9+518980)
										a = m.M
										base.Wasm_trap_unreachable()
										for {
										}
									} else {
										if uint32(t) < uint32(u) {
											W = E
										} else {
											W = q
										}
										if uint32(r) < uint32(s) {
											w = R
										} else {
											w = W
										}
										J = *(*int32)(unsafe.Add(a, uint32(w)))
										if uint32(b) <= uint32(J) {
											bd = m.G1
											be = m.G0
											al = 32
											n = be - al
											m.G0 = n
											*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
											*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
											bf = m.G2
											av = base.I64_extend_i32_u(bf+al) << 32
											*(*int64)(unsafe.Add(a, uint32(n)+24)) = av | base.I64_extend_i32_u(n+8)
											*(*int64)(unsafe.Add(a, uint32(n)+16)) = av | base.I64_extend_i32_u(n+12)
											bg = m.G1
											Fn217(m, bg+1375, n+16, bd+518996)
											a = m.M
											base.Wasm_trap_unreachable()
											for {
											}
										} else {
											X = 12
											K = *(*int32)(unsafe.Add(a, uint32(c+I*X)+8))
											L = *(*int32)(unsafe.Add(a, uint32(c+J*X)+8))
											if uint32(r) < uint32(s) {
												Y = o
											} else {
												Y = p
											}
											*(*int32)(unsafe.Add(a, uint32(l1))) = Y
											az = base.B2i32(uint32(L) < uint32(K))
											if uint32(L) < uint32(K) {
												Z = v
											} else {
												Z = w
											}
											aA = *(*int32)(unsafe.Add(a, uint32(Z)))
											*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA
											if uint32(L) < uint32(K) {
												aa = w
											} else {
												aa = v
											}
											aB = *(*int32)(unsafe.Add(a, uint32(aa)))
											*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
											if uint32(t) < uint32(u) {
												ab = q
											} else {
												ab = F
											}
											aC = *(*int32)(unsafe.Add(a, uint32(ab)))
											*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aC
											return
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func Fn2688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, l, e, n, g, z, A, j, B, C, h, f, o, p int32
	var q, D, E, F, G, H, I, k, d, r, s, t, i, u, J, K int32
	var L, N, O, P, v, w, Q, R, c int32
	var S int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = m.G1
	l = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, y+69368, 6)
	a = m.M
	if z != 0 {
		c = l
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if A&128 != 0 {
		goto b
	}
	j = 1
	B = m.G1
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, B+75301, j)
	a = m.M
	if C != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 44
	h = m.G2
	f = m.G1
	o = 8
	p = 11
	q = 28
	D = Fn900(m, l1, f+209453, o, f+208788, o, l0+24, h+327, f+210498, 9, l0, h+328, f+210507, p, l0+q, h+329, f+208865, p, b+q, h+113)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = G
	w = E
c:
	Q = m.G1
	R = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, w, Q+209296, 1)
	a = m.M
	c = R
a:
	m.G0 = b + 48
	return c
b:
	H = m.G1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, H+75302, 2)
	a = m.M
	if I != 0 {
		c = l
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	r = 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + r
	s = 28
	t = 8
	i = m.G2
	u = 11
	J = Fn900(m, b+s, d+209453, t, d+208788, t, l0+24, i+327, d+210498, 9, l0, i+328, d+210507, u, l0+s, i+329, d+208865, u, b+r, i+113)
	a = m.M
	if J != 0 {
		c = k
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+75299, 2)
	a = m.M
	if P != 0 {
		c = k
		goto a
	}
	v = g
	w = e
	goto c
}
func Fn2696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, N, b, f, D, h, O, P, i, Q, R, S, d, j, E, T int32
	var U, k, l, V, W, n, F, X, Y, Z, o, p, aa, ab, q, G int32
	var ac, ad, r, ae, af, s, ag, H, g, ah, e, t, I, ai, aj, u int32
	var v, ak, al, w, J, am, an, ao, x, y, ap, aq, z, K, ar, as int32
	var A, at, au, av, aw, ax, L, ay, az, aA, aB, aC, aD, aE, B, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c int32
	var aR, aS, aT int64
	C = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if O == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto f
	}
	i = 1
	Q = m.G1
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, Q+75301, i)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto g
	}
	if E&67108864 != 0 {
		goto h
	}
	T = Fn524(m, j, l1)
	a = m.M
	r = T
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
i:
	L = l0 + 4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ay&128 != 0 {
		goto j
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, az+208740, 2)
	a = m.M
	if aD == 0 {
		goto k
	}
	c = 1
	goto a
f:
	ae = m.G1
	af = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ae+75302, 2)
	a = m.M
	if af == 0 {
		goto l
	}
	c = 1
	goto a
h:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = Z
m:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86023+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(ab)
	q = o + -1
	G = int32(uint32(p) >> 4)
	if G != 0 {
		o = q
		p = G
		goto m
	}
	ac = m.G1
	ad = Fn789(m, l1, 1, ac+476457, 2, d+8+q+-1, 9-q)
	a = m.M
	r = ad
	goto b
g:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = U
n:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+477204+l&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(W)
	n = k + -1
	F = int32(uint32(l) >> 4)
	if F != 0 {
		k = n
		l = F
		goto n
	}
	X = m.G1
	Y = Fn789(m, l1, 1, X+476457, 2, d+8+n+-1, 9-n)
	a = m.M
	r = Y
	goto b
l:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 521948
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	ah = m.G0
	e = ah - H
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto o
	}
	if I&67108864 != 0 {
		goto p
	}
	ai = Fn524(m, t, g)
	a = m.M
	A = ai
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+75299, 2)
	a = m.M
	if ax != 0 {
		c = s
		goto a
	}
	goto i
p:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = ao
q:
	ap = m.G1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+86023+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(aq)
	z = x + -1
	K = int32(uint32(y) >> 4)
	if K != 0 {
		x = z
		y = K
		goto q
	}
	ar = m.G1
	as = Fn789(m, g, 1, ar+476457, 2, e+8+z+-1, 9-z)
	a = m.M
	A = as
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = aj
r:
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+477204+v&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(al)
	w = u + -1
	J = int32(uint32(v) >> 4)
	if J != 0 {
		u = w
		v = J
		goto r
	}
	am = m.G1
	an = Fn789(m, g, 1, am+476457, 2, e+8+w+-1, 9-w)
	a = m.M
	A = an
	goto c
d:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, aM+209296, 1)
	a = m.M
	c = aQ
	goto a
j:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 521948
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aG = Fn2697(m, L, b+32)
	a = m.M
	if aG != 0 {
		c = B
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH+75299, 2)
	a = m.M
	if aL != 0 {
		c = B
		goto a
	}
	goto d
k:
	aE = Fn2697(m, L, l1)
	a = m.M
	if aE == 0 {
		goto d
	}
	c = 1
	goto a
}
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, b, y, B, n, k, c, e, C, D, bg, bh, bi, aB, bj, bk int32
	var aC, E, bl, aD, W, X, bm, aE, bn, Y, bo, aF, bp, Z, bq, aG int32
	var br, q, g, h, aa, p, bs, aH, F, ab, G, bt, r, ac, aI, aJ int32
	var bu, aK, ad, aL, ae, bv, bw, bx, by, bz, bA, bB, af, H, I, ag int32
	var ah, ai, J, K, aM, bC, s, aj, aN, aO, bD, aP, ak, aQ, al, bE int32
	var bF, bG, bH, bI, bJ, am, an, aR, aS, bK, bL, aT, x, L, z, N int32
	var o, l, d, f, O, P, bM, bN, bO, aU, bP, bQ, aV, Q, bR, aW int32
	var ao, ap, bS, aX, bT, aq, bU, aY, bV, ar, bW, aZ, bX, t, i, j int32
	var a0, bY, u, bZ, R, b0, v, as, a1, a2, b1, a3, at, a4, au, b2 int32
	var b3, b4, b5, b6, b7, S, T, av, U, A, b8, V, a5, b9, w, aw int32
	var a6, a7, ca, a8, ax, a9, ay, cb, cc, cd, ce, cf, cg, az, aA, ba int32
	var bb, ch, ci, bc, cj, bd, be int32
	var ck, cl int64
	bf = m.G0
	b = bf - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	y = b + 20
	B = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if n == 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	c = 0
s:
	e = c + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	D = base.I32_extend8_s(C)
	if D <= -1 {
		goto t
	}
	q = e
e:
	if uint32(q) < uint32(n) {
		c = q
		goto s
	}
	g = q
	h = q
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n - h
	*(*int32)(unsafe.Add(a, uint32(B))) = k + h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h - g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k + g
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bs == 0 {
		bd = p
		be = aa
		goto k
	}
	if l2 != 0 {
		goto w
	}
	F = 1
x:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	if uint32(p) <= uint32(l2) {
		goto y
	}
	G = b + 36
	bt = m.G0
	r = bt - 16
	m.G0 = r
	ac = p + 0
	if uint32(p) <= uint32(ac) {
		goto z
	}
	aI = 0
	Fn257(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto u
t:
	bg = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+76402+C))))
	switch bh + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		g = c
		h = e
		goto a
	}
c:
	Z = c + 2
	bq = m.G1
	if uint32(Z) < uint32(n) {
		goto D
	}
	aG = bq + 39091
E:
	br = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if -64 <= br {
		g = c
		h = Z
		goto a
	}
	q = c + 3
	goto e
f:
	X = c + 2
	bm = m.G1
	if uint32(X) < uint32(n) {
		goto F
	}
	aE = bm + 39091
G:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -65 < bn {
		g = c
		h = X
		goto a
	}
	Y = c + 3
	bo = m.G1
	if uint32(Y) < uint32(n) {
		goto H
	}
	aF = bo + 39091
I:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if -65 < bp {
		g = c
		h = Y
		goto a
	}
	q = c + 4
	goto e
J:
	if -113 < W {
		g = c
		h = e
		goto a
	}
	goto f
K:
	if 48 <= uint32((W+112)&255) {
		g = c
		h = e
		goto a
	}
	goto f
L:
	if 2 < uint32((D+15)&255) {
		g = c
		h = e
		goto a
	}
	if -64 <= W {
		g = c
		h = e
		goto a
	}
	goto f
M:
	if uint32((D+31)&255) < 12 {
		goto N
	}
	if D&-2 != -18 {
		g = c
		h = e
		goto a
	}
	if -64 <= E {
		g = c
		h = e
		goto a
	}
	goto c
O:
	if -97 < E {
		g = c
		h = e
		goto a
	}
	goto c
P:
	if E&-32 != -96 {
		g = c
		h = e
		goto a
	}
	goto c
C:
	bl = m.G1
	if uint32(e) < uint32(n) {
		goto Q
	}
	aD = bl + 39091
R:
	W = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	switch C + -240 {
	case 0:
		goto K
	default:
		goto L
	case 4:
		goto J
	}
B:
	bk = m.G1
	if uint32(e) < uint32(n) {
		goto S
	}
	aC = bk + 39091
T:
	E = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	switch C + -224 {
	case 0:
		goto P
	default:
		goto M
	case 13:
		goto O
	}
A:
	bi = m.G1
	if uint32(e) < uint32(n) {
		goto U
	}
	aB = bi + 39091
V:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if -64 <= bj {
		g = c
		h = e
		goto a
	}
	q = c + 2
	goto e
U:
	aB = k + e
	goto V
S:
	aC = k + e
	goto T
Q:
	aD = k + e
	goto R
N:
	if -64 <= E {
		g = c
		h = e
		goto a
	}
	goto c
F:
	aE = k + X
	goto G
H:
	aF = k + Y
	goto I
D:
	aG = k + Z
	goto E
l:
	m.G0 = b + 48
	return
W:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto l
v:
	bd = 0
	be = 1
	goto k
w:
	aH = m.Env.Malloc(m, l2)
	a = m.M
	if aH == 0 {
		goto W
	}
	F = aH
	goto x
g:
	J = ai + p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if 2 < uint32(ag-J) {
		am = J
		an = ah
		goto m
	}
	K = b + 36
	aM = 3
	bC = m.G0
	s = bC - 16
	m.G0 = s
	aj = aM + J
	if uint32(aM) <= uint32(aj) {
		goto X
	}
	aN = 0
	Fn257(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if p == 0 {
		ag = af
		ah = H
		ai = I
		goto g
	}
	base.MemoryCopy(m, H+I, aa, p)
	ag = af
	ah = H
	ai = I
	goto g
y:
	if p == 0 {
		ag = l2
		ah = F
		ai = ab
		goto g
	}
	af = l2
	H = F
	I = ab
	goto n
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = bz
	H = bA
	I = bB
	goto n
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	bu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = aJ << 1
	if uint32(ac) < uint32(aK) {
		goto Z
	}
	ad = ac
aa:
	aL = 8
	if uint32(aL) < uint32(ad) {
		goto ab
	}
	ae = aL
ac:
	Fn2750(m, r+4, aJ, bu, ae)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bv != 1 {
		goto ad
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ad = aK
	goto aa
ab:
	ae = ad
	goto ac
ad:
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = by
	m.G0 = r + 16
	goto Y
m:
	aR = an + am
	aS = m.G1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(bK)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+uint32(_consts[77]))))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(bL)
	aT = am + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	ck = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ck
	x = aT
	L = an
o:
	z = b + 20
	N = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if o == 0 {
		goto ae
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	d = 0
af:
	f = d + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	P = base.I32_extend8_s(O)
	if P <= -1 {
		goto ag
	}
	t = f
h:
	if uint32(t) < uint32(o) {
		d = t
		goto af
	}
	i = t
	j = t
b:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = o - j
	*(*int32)(unsafe.Add(a, uint32(N))) = l + j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j - i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l + i
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto ai
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(u) <= uint32(bZ-x) {
		goto aj
	}
	R = b + 36
	b0 = m.G0
	v = b0 - 16
	m.G0 = v
	as = u + x
	if uint32(u) <= uint32(as) {
		goto ak
	}
	a1 = 0
	Fn257(m, a1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = bJ
	an = bI
	goto m
X:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aP = aO << 1
	if uint32(aj) < uint32(aP) {
		goto am
	}
	ak = aj
an:
	aQ = 8
	if uint32(aQ) < uint32(ak) {
		goto ao
	}
	al = aQ
ap:
	Fn2750(m, s+4, aO, bD, al)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bE != 1 {
		goto aq
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, bF, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ak = aP
	goto an
ao:
	al = ak
	goto ap
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bH
	m.G0 = s + 16
	goto al
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cj
	cl = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto ah
ag:
	bM = m.G1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+76402+O))))
	switch bN + -2 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
		i = d
		j = f
		goto b
	}
d:
	ar = d + 2
	bW = m.G1
	if uint32(ar) < uint32(o) {
		goto au
	}
	aZ = bW + 39091
av:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if -64 <= bX {
		i = d
		j = ar
		goto b
	}
	t = d + 3
	goto h
i:
	ap = d + 2
	bS = m.G1
	if uint32(ap) < uint32(o) {
		goto aw
	}
	aX = bS + 39091
ax:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if -65 < bT {
		i = d
		j = ap
		goto b
	}
	aq = d + 3
	bU = m.G1
	if uint32(aq) < uint32(o) {
		goto ay
	}
	aY = bU + 39091
az:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if -65 < bV {
		i = d
		j = aq
		goto b
	}
	t = d + 4
	goto h
aA:
	if -113 < ao {
		i = d
		j = f
		goto b
	}
	goto i
aB:
	if 48 <= uint32((ao+112)&255) {
		i = d
		j = f
		goto b
	}
	goto i
aC:
	if 2 < uint32((P+15)&255) {
		i = d
		j = f
		goto b
	}
	if -64 <= ao {
		i = d
		j = f
		goto b
	}
	goto i
aD:
	if uint32((P+31)&255) < 12 {
		goto aE
	}
	if P&-2 != -18 {
		i = d
		j = f
		goto b
	}
	if -64 <= Q {
		i = d
		j = f
		goto b
	}
	goto d
aF:
	if -97 < Q {
		i = d
		j = f
		goto b
	}
	goto d
aG:
	if Q&-32 != -96 {
		i = d
		j = f
		goto b
	}
	goto d
at:
	bR = m.G1
	if uint32(f) < uint32(o) {
		goto aH
	}
	aW = bR + 39091
aI:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	switch O + -240 {
	case 0:
		goto aB
	default:
		goto aC
	case 4:
		goto aA
	}
as:
	bQ = m.G1
	if uint32(f) < uint32(o) {
		goto aJ
	}
	aV = bQ + 39091
aK:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	switch O + -224 {
	case 0:
		goto aG
	default:
		goto aD
	case 13:
		goto aF
	}
ar:
	bO = m.G1
	if uint32(f) < uint32(o) {
		goto aL
	}
	aU = bO + 39091
aM:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -64 <= bP {
		i = d
		j = f
		goto b
	}
	t = d + 2
	goto h
aL:
	aU = l + f
	goto aM
aJ:
	aV = l + f
	goto aK
aH:
	aW = l + f
	goto aI
aE:
	if -64 <= Q {
		i = d
		j = f
		goto b
	}
	goto d
aw:
	aX = l + ap
	goto ax
ay:
	aY = l + aq
	goto az
au:
	aZ = l + ar
	goto av
j:
	A = av + u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if bY == 0 {
		x = A
		L = U
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 2 < uint32(b8-A) {
		az = A
		aA = U
		goto p
	}
	V = b + 36
	a5 = 3
	b9 = m.G0
	w = b9 - 16
	m.G0 = w
	aw = a5 + A
	if uint32(a5) <= uint32(aw) {
		goto aN
	}
	a6 = 0
	Fn257(m, a6, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if u == 0 {
		av = S
		U = T
		goto j
	}
	base.MemoryCopy(m, T+S, a0, u)
	av = S
	U = T
	goto j
aj:
	if u == 0 {
		av = x
		U = L
		goto j
	}
	S = x
	T = L
	goto q
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = b7
	T = b6
	goto q
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = a2 << 1
	if uint32(as) < uint32(a3) {
		goto aP
	}
	at = as
aQ:
	a4 = 8
	if uint32(a4) < uint32(at) {
		goto aR
	}
	au = a4
aS:
	Fn2750(m, v+4, a2, b1, au)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b2 != 1 {
		goto aT
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	at = a3
	goto aQ
aR:
	au = at
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b5
	m.G0 = v + 16
	goto aO
p:
	ba = aA + az
	bb = m.G1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(ba)+2)) = uint8(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+uint32(_consts[77]))))
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(ci)
	bc = az + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	x = bc
	L = aA
	goto o
aU:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = cg
	aA = cf
	goto p
aN:
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a8 = a7 << 1
	if uint32(aw) < uint32(a8) {
		goto aV
	}
	ax = aw
aW:
	a9 = 8
	if uint32(a9) < uint32(ax) {
		goto aX
	}
	ay = a9
aY:
	Fn2750(m, w+4, a7, ca, ay)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cb != 1 {
		goto aZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ax = a8
	goto aW
aX:
	ay = ax
	goto aY
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ce
	m.G0 = w + 16
	goto aU
}
func Fn2782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, Q, t, u, v, w, x, R, h, f, y, S, z, A, B, C int32
	var T, U, D, b, V, W, c, E, g, i, X, Y, Z, F, d, aa int32
	var ab, j, ac, ad, ae, p, G, q, k, l, af, ag, ah, H, e, ai int32
	var aj int32
	var I, J, ak, r, s, K, L, n, N, O, P int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto a
	}
	Q = m.G1
	t = l1 & 63
	u = Q + 82672 + t<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	w = 2047
	x = v & w
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	h = int32(uint32(v) >> 11)
	f = -1308
e:
	if x-R&w+f == -1308 {
		c = h
		goto b
	}
	y = x + f
	if y == 0 {
		c = h
		goto b
	}
	S = m.G1
	if 0-o+f == -1308 {
		goto f
	}
	if f == -540 {
		goto g
	}
	z = 1308
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8+f+z))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S+82802+y+z))))
	if A == B&255 {
		f = f + 1
		goto e
	}
	c = h - base.B2i32(uint32(A) < uint32(B&255))
b:
	E = l0 + 7
	g = o
	J = 0
h:
	i = g + -1
	if 769 <= uint32(g) {
		goto i
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	r = ak<<(uint(base.I64_extend_i32_u(t))%64) + J
	s = base.I64_div_u_s(r, int64(10))
	K = r + s*-10
	if uint32(i+c) < 768 {
		goto j
	}
	if K == 0 {
		goto c
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(X)
c:
	if i != 0 {
		g = i
		J = s
		goto h
	}
	if uint64(r) < 10 {
		goto k
	}
	j = c + 7
	n = s
l:
	N = base.I64_div_u_s(n, int64(10))
	O = n + N*-10
	if uint32(j+-8) < 768 {
		goto m
	}
	if O == 0 {
		goto d
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(ac)
d:
	if 10 <= uint64(n) {
		j = j + -1
		n = N
		goto l
	}
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad + c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ae + c
	G = 768
	if uint32(p) < uint32(G) {
		goto n
	}
	q = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if p == 0 {
		goto a
	}
	k = q
p:
	l = k + -1
	if 768 < uint32(k) {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+7))))
	if af == 0 {
		goto r
	}
a:
	return
g:
	C = 768
	T = m.G1
	U = m.G0
	D = 32
	b = U - D
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	V = m.G2
	I = base.I64_extend_i32_u(V+D) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+12)
	W = m.G1
	Fn217(m, W+1375, b+16, T+522384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = h + -1
	goto b
j:
	*(*uint8)(unsafe.Add(a, uint32(E+c+g))) = uint8(K)
	goto c
i:
	Y = m.G1
	Z = m.G0
	F = 32
	d = Z - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	aa = m.G2
	L = base.I64_extend_i32_u(aa+F) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L | base.I64_extend_i32_u(d+12)
	ab = m.G1
	Fn217(m, ab+1375, d+16, Y+521988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(O)
	goto d
n:
	q = p
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l != 0 {
		k = l
		goto p
	}
	goto a
q:
	ag = m.G1
	ah = m.G0
	H = 32
	e = ah - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	ai = m.G2
	P = base.I64_extend_i32_u(ai+H) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P | base.I64_extend_i32_u(e+12)
	aj = m.G1
	Fn217(m, aj+1375, e+16, ag+521972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, h, f, z, A, B, Y, Z, C, c, aa, ab, D, E, b, ac int32
	var F, G, H, I, J, i, ad, ae, K, d, af, ag, L, r, j, N int32
	var ah, o, s, k, O, ai, aj, ak, P, e, al, am, an int32
	var g, t, ao, p, ap, u, Q, l, R, v, n, S, T, w, U, aq int64
	var ar, V, x, y, W, X int64
	q = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.I64_extend_i32_u(l1 & 63)
	f = -768
	t = 0
f:
	z = 0 - h + f
	if z == -768 {
		l = t
		goto c
	}
	if f == 0 {
		goto g
	}
	A = l0 + f
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(A+776))))
	p = t*10 + ao
	if int64(uint64(p)>>(uint(g)%64)) != 0 {
		goto h
	}
	if z == -769 {
		l = p
		goto c
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(A+777))))
	u = p*10 + ap
	if int64(uint64(u)>>(uint(g)%64)) == 0 {
		f = f + 2
		t = u
		goto f
	}
	n = u
	b = f + 770
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ac - b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	if F < -2047 {
		goto i
	}
	S = -1
	T = S<<(uint(g)%64) ^ S
	if uint32(h) <= uint32(b) {
		r = 0
		x = n
		goto d
	}
	G = 0
	H = 768
	I = H - b
	if uint32(H) < uint32(I) {
		goto j
	}
	J = I
k:
	w = n
	i = G
l:
	if J != i {
		goto m
	}
	ad = m.G1
	ae = m.G0
	K = 32
	d = ae - K
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + i
	af = m.G2
	U = base.I64_extend_i32_u(af+K) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+12)
	ag = m.G1
	Fn217(m, ag+1375, d+16, ad+522020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if l == 0 {
		goto a
	}
	if int64(uint64(l)>>(uint(g)%64)) == 0 {
		goto n
	}
	n = l
	b = h
	goto b
h:
	n = p
	b = f + 769
	goto b
g:
	B = 768
	Y = m.G1
	Z = m.G0
	C = 32
	c = Z - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	aa = m.G2
	Q = base.I64_extend_i32_u(aa+C) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q | base.I64_extend_i32_u(c+12)
	ab = m.G1
	Fn217(m, ab+1375, c+16, Y+522004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = l
	D = h
o:
	E = D + 1
	v = R * 10
	if int64(uint64(v)>>(uint(g)%64)) == 0 {
		R = v
		D = E
		goto o
	}
	n = v
	b = E
	goto b
i:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	if x == 0 {
		s = r
		goto p
	}
	j = r
	y = x
q:
	W = y & T * 10
	N = base.I32_wrap_i64(int64(uint64(y) >> (uint(g) % 64)))
	if uint32(j) < 768 {
		goto r
	}
	if N&255 == 0 {
		o = j
		goto e
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(ah)
	o = j
e:
	if base.B2i32(W == 0) == 0 {
		j = o
		y = W
		goto q
	}
	s = o
p:
	k = s
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto a
	}
	O = k + -1
	if 768 < uint32(s) {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+7))))
	if ai == 0 {
		k = O
		goto s
	}
	goto a
j:
	J = G
	goto k
u:
	r = h - b
	x = V
	goto d
m:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(q+b+i))))
	ar = int64(uint64(w) >> (uint(g) % 64))
	*(*uint8)(unsafe.Add(a, uint32(q+i))) = uint8(ar)
	V = aq + w&T*10
	L = i + 1
	if b-h+L != 0 {
		w = V
		i = L
		goto l
	}
	goto u
r:
	*(*uint8)(unsafe.Add(a, uint32(q+j))) = uint8(N)
	o = j + 1
	goto e
v:
	aj = m.G1
	ak = m.G0
	P = 32
	e = ak - P
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	al = m.G2
	X = base.I64_extend_i32_u(al+P) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X | base.I64_extend_i32_u(e+12)
	am = m.G1
	Fn217(m, am+1375, e+16, aj+521972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto v
}
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, b, L, aB, d, h, l, i, N, O, aC, P, Q, n, R, S int32
	var T, U, V, aD, aE, W, o, f, X, aF, Y, Z, aa, aG, p, q int32
	var ab, aH, aI, r, ac, aJ, aK, s, t, aL, aM, u, ad, ae, aN, aO int32
	var aP, v, w, aQ, aR, x, af, ag, aS, aT, aU, aV, aW, aX, aY, y int32
	var ah, aZ, e, j, z, k, ai, aj, a0, ak, al, A, am, an, ao, ap int32
	var aq, a1, a2, ar, B, g, as, a3, at, au, av, a4, C, D, aw, a5 int32
	var a6, E, ax, a7, a8, F, G, a9, ba, H, ay, bb, bc, bd, I, J int32
	var be, bf, K, az, bg, bh, c int32
	aA = m.G0
	b = aA - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto c
	}
	if L&67108864 != 0 {
		goto d
	}
	aB = m.G0
	d = aB - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 1000 {
		o = 10
		f = h
		goto e
	}
	l = 10
	i = h
f:
	N = d + 6 + l
	O = -4
	aC = m.G1
	P = aC + 489912
	Q = 10000
	n = base.I32_div_u_s(i, Q)
	R = i - n*Q
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	V = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(P+U<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P+(R-U*T)&S<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aE)
	W = l + O
	if 9999999 < uint32(i) {
		l = W
		i = n
		goto f
	}
	o = W
	f = n
e:
	if 9 < uint32(f) {
		goto g
	}
	p = f
	q = o
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		r = q
		goto j
	}
i:
	ab = q + -1
	aH = m.G1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+489912+p<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ab))) = uint8(aI)
	r = ab
j:
	ac = 1
	aJ = Fn789(m, l1, ac, ac, 0, d+6+r, 10-r)
	a = m.M
	m.G0 = d + 16
	if aJ == 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+475987, 2)
	a = m.M
	if aY == 0 {
		goto k
	}
	c = 1
	goto a
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = aP
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+86023+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+v+-2))) = uint8(aR)
	x = v + -1
	af = int32(uint32(w) >> 4)
	if af != 0 {
		v = x
		w = af
		goto l
	}
	ag = 1
	aS = m.G1
	aT = Fn789(m, l1, ag, aS+476457, 2, b+8+x+-1, 9-x)
	a = m.M
	if aT != 0 {
		c = ag
		goto a
	}
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = aK
m:
	aL = m.G1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+477204+t&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(aM)
	u = s + -1
	ad = int32(uint32(t) >> 4)
	if ad != 0 {
		s = u
		t = ad
		goto m
	}
	ae = 1
	aN = m.G1
	aO = Fn789(m, l1, ae, aN+476457, 2, b+8+u+-1, 9-u)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ae
	goto a
g:
	X = o + -2
	aF = m.G1
	Y = 65535
	Z = 100
	aa = base.I32_div_u_s(f&Y, Z)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+489912+(f-aa*Z)&Y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+X))) = uint16(aG)
	p = aa
	q = X
	goto h
k:
	y = l0 + 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah&33554432 != 0 {
		goto n
	}
	if ah&67108864 != 0 {
		goto o
	}
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < 1000 {
		B = 10
		g = j
		goto p
	}
	z = 10
	k = j
q:
	ai = e + 6 + z
	aj = -4
	a0 = m.G1
	ak = a0 + 489912
	al = 10000
	A = base.I32_div_u_s(k, al)
	am = k - A*al
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	aq = 1
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+ap<<(uint(aq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aj))) = uint16(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+(am-ap*ao)&an<<(uint(aq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ai+-2))) = uint16(a2)
	ar = z + aj
	if 9999999 < uint32(k) {
		z = ar
		k = A
		goto q
	}
	B = ar
	g = A
p:
	if 9 < uint32(g) {
		goto r
	}
	C = g
	D = B
s:
	if j == 0 {
		goto t
	}
	if C == 0 {
		E = D
		goto u
	}
t:
	aw = D + -1
	a5 = m.G1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+489912+C<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aw))) = uint8(a6)
	E = aw
u:
	ax = 1
	a7 = Fn789(m, l1, ax, ax, 0, e+6+E, 10-E)
	a = m.M
	m.G0 = e + 16
	c = a7
	goto a
o:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 9
	J = bd
v:
	be = m.G1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+86023+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+I+-2))) = uint8(bf)
	K = I + -1
	az = int32(uint32(J) >> 4)
	if az != 0 {
		I = K
		J = az
		goto v
	}
	bg = m.G1
	bh = Fn789(m, l1, 1, bg+476457, 2, b+8+K+-1, 9-K)
	a = m.M
	c = bh
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	F = 9
	G = a8
w:
	a9 = m.G1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+477204+G&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+F+-2))) = uint8(ba)
	H = F + -1
	ay = int32(uint32(G) >> 4)
	if ay != 0 {
		F = H
		G = ay
		goto w
	}
	bb = m.G1
	bc = Fn789(m, l1, 1, bb+476457, 2, b+8+H+-1, 9-H)
	a = m.M
	c = bc
	goto a
r:
	as = B + -2
	a3 = m.G1
	at = 65535
	au = 100
	av = base.I32_div_u_s(g&at, au)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+489912+(g-av*au)&at<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+as))) = uint16(a4)
	C = av
	D = as
	goto s
}
func Fn2812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, e, O, P, Q, i, y, f, z, j, R, S, T, U, A int32
	var B, C, D, k, l, n, c, E, o, V, W, d, X, g, F, p int32
	var G, q, Y, Z, aa, r, H, h, I, s, t, u, J, ab, ac, ad int32
	var v, K, ae, af, w, x int32
	var L int64
	N = m.G0
	b = N - 16
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn2813(m, O, P, l1)
	a = m.M
	x = Q
c:
	m.G0 = b + 16
	return x
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	j = base.I32_wrap_i64(L)
	if j&16777216 == 0 {
		k = e
		l = f
		n = j
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, z, f)
	a = m.M
	if U != 0 {
		goto a
	}
	A = j&-1612709888 | 536870960
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	B = 0
	C = e - f&65535
	if uint32(e) < uint32(C) {
		goto i
	}
	D = C
j:
	k = D
	l = B
	n = A
h:
	if i == 0 {
		q = l
		goto k
	}
	c = y
	E = i
	o = l
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch V {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g = W
b:
	F = o + g
	if uint32(F) < uint32(o) {
		goto o
	}
	p = F
p:
	G = E + -1
	if G != 0 {
		c = c + 12
		E = G
		o = p
		goto l
	}
	q = p
k:
	if uint32(q) < uint32(k&65535) {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = Fn2813(m, Y, Z, b)
	a = m.M
	w = aa
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	x = w
	goto c
a:
	x = 1
	goto c
i:
	D = B
	goto j
r:
	g = int32(uint32((d+393206)&(d+524188)^(d+916504)&(d+514288))>>17) + 1
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = X
	goto b
m:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if d != 0 {
		goto r
	}
	g = 1
	goto b
o:
	p = -1
	goto p
q:
	r = k - q
	H = 0
	switch int32(uint32(n)>>29) & 3 {
	default:
		h = H
	case 1, 3:
		goto s
	case 2:
		goto t
	}
e:
	I = n & 2097151
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = H
u:
	J = 65535
	if uint32(h&J) <= uint32(u&J) {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	if ac == 0 {
		u = u + 1
		goto u
	}
	goto a
t:
	h = int32(uint32(r&65534) >> 1)
	goto e
s:
	h = r
	goto e
v:
	ad = Fn2813(m, t, s, b)
	a = m.M
	if ad != 0 {
		goto a
	}
	v = 0
w:
	if uint32(v&65535) < uint32((r-h)&65535) {
		goto x
	}
	w = 0
	goto d
f:
	w = K
	goto d
x:
	K = 1
	ae = *(*int32)(unsafe.Add(a, uint32(s)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	if af == 0 {
		v = v + K
		goto w
	}
	goto f
	goto f
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, c, e, j, ah, v, w, K, x, y, z, L, d, g, A, N int32
	var p, ai, h, O, aj, P, Q, B, ak, al, am, an, R, ao, S, o int32
	var k, T, l, U, q, C, D, V, E, F, f, n, ap, r, aq, W int32
	var ar, i, G, X, Y, as, Z, H, aa, I, at, au, av, aw, ax, J int32
	var ab, ac, ad, s, ay, t, az, b, aA, aB, aC, aD, aE, aF, aG int32
	var aH, u, ae, af int64
	ag = m.G0
	c = ag - 16
	m.G0 = c
	e = l1
a:
	if e == l2 {
		goto g
	}
	j = e + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ah != 37 {
		e = j
		goto a
	}
	if j == l2 {
		e = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if 57 < uint32(v) {
		goto h
	}
	w = v + -48
i:
	if 15 < uint32(w) {
		e = j
		goto a
	}
	K = e + 2
	if K == l2 {
		e = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 57 < uint32(x) {
		goto j
	}
	y = x + -48
k:
	if 15 < uint32(y) {
		e = j
		goto a
	}
	z = e + 3
	L = z - l1
	d = L + -3
	g = l2 - l1
	if uint32(g) < uint32(d) {
		goto l
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
n:
	N = 4
	p = c + N
	ai = m.G0
	h = ai - 16
	m.G0 = h
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = O << 1
	Q = 8
	if uint32(Q) < uint32(P) {
		goto o
	}
	B = Q
p:
	Fn2750(m, h+N, O, aj, B)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ak != 1 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	s = 0
	ay = m.G1
	t = ay + 525372
	az = m.G0
	b = az - 32
	m.G0 = b
	if uint32(g) < uint32(s) {
		goto s
	}
	if uint32(g) < uint32(d) {
		goto t
	}
	aA = m.G2
	u = base.I64_extend_i32_u(aA+32) << 32
	if uint32(s) <= uint32(d) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	aB = m.G1
	Fn217(m, aB+1206, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
g:
	ad = l2 - l1
	goto d
h:
	w = (v+-65)&-33 + 10
	goto i
j:
	y = (x+-65)&-33 + 10
	goto k
m:
	A = Fn252(m, d, 1)
	a = m.M
	if A == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto v
	}
	base.MemoryCopy(m, A, l1, d)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto n
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = w<<4 | y
	*(*uint8)(unsafe.Add(a, uint32(R+d))) = uint8(ao)
	S = L + -2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	if z == l2 {
		goto e
	}
	o = S
	k = z
	T = R
x:
	l = k + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U != 37 {
		f = l
		n = U
		goto b
	}
	q = 37
	if l == l2 {
		f = l
		n = q
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 57 < uint32(C) {
		goto y
	}
	D = C + -48
z:
	if 15 < uint32(D) {
		f = l
		n = q
		goto b
	}
	V = k + 2
	if V == l2 {
		f = l
		n = q
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 57 < uint32(E) {
		goto A
	}
	F = E + -48
B:
	if 15 < uint32(F) {
		f = l
		n = q
		goto b
	}
	f = k + 3
	n = D<<4 | F
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != ap {
		J = T
		goto f
	}
	r = c + 4
	aq = base.I32_div_u_s(l2+2-f, int32(3))
	W = aq + 1
	ar = m.G0
	i = ar - 16
	m.G0 = i
	G = W + o
	if uint32(W) <= uint32(G) {
		goto C
	}
	X = 0
	Fn257(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = P
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	m.G0 = h + 16
	goto w
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == -1 {
		ad = g
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto c
y:
	D = (C+-65)&-33 + 10
	goto z
A:
	F = (E+-65)&-33 + 10
	goto B
f:
	*(*uint8)(unsafe.Add(a, uint32(J+o))) = uint8(n)
	ab = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	if f != l2 {
		o = ab
		k = f
		T = J
		goto x
	}
	goto e
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ax
	goto f
C:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = Y << 1
	if uint32(G) < uint32(Z) {
		goto E
	}
	H = G
F:
	aa = 8
	if uint32(aa) < uint32(H) {
		goto G
	}
	I = aa
H:
	Fn3023(m, i+4, Y, as, I)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if at != 1 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, au, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	H = Z
	goto F
G:
	I = H
	goto H
I:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	m.G0 = i + 16
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	aG = m.G1
	Fn217(m, aG+1881, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	aE = m.G2
	af = base.I64_extend_i32_u(aE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	aF = m.G1
	Fn217(m, aF+1881, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	aC = m.G2
	ae = base.I64_extend_i32_u(aC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	aD = m.G1
	Fn217(m, aD+1824, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2851(m *base.Module, l0 int32) {
	a := m.M
	var H, b, g, n, I, t, d, u, e, k, h, v, o, f, w, J int32
	var K, L, j, x, N, p, y, q, z, l, A, O, i, P, B, Q int32
	var C, D, E, r, s, R, c, F, S int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(g) < 9 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	u = l0 + 4
	e = I
	k = base.I32_clz(n)
	h = g
f:
	v = 32 - k
	o = int32(1) << (uint(v) % 32)
	if uint32(o) < uint32(d) {
		goto g
	}
	if uint32(d) < 8 {
		goto h
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(d) {
		goto i
	}
	f = int32(12) << (uint(v) % 32)
	if uint32(g) < 9 {
		goto j
	}
	if uint32(h) <= 178956970 {
		goto k
	}
i:
	w = m.G1
	Fn217(m, w+202154, 35, w+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 12
	r = m.G1
	s = 8
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 523144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + s
	F = m.G2
	G = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(F+28)<<(uint(G)%64) | base.I64_extend_i32_u(c+s)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(F+s)<<(uint(G)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, r+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = d * 12
	if E == D {
		goto n
	}
	base.MemoryCopy(m, u, e, E)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	if 178956971 <= uint32(h) {
		goto l
	}
	m.Env.Free(m, e)
	a = m.M
	goto b
g:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = m.G1
	O = m.G0
	i = O - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 202154
	P = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(P+B)<<32 | base.I64_extend_i32_u(i)
	Q = m.G1
	Fn217(m, Q+3861, i+B, A+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = l0 + 4
	d = g
	u = t
	e = t
	k = base.I32_clz(g)
	h = 8
	goto f
h:
	if 9 <= uint32(g) {
		goto m
	}
	goto b
a:
	Fn2748(m, f, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
k:
	if 2 < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	N = m.Env.Posix_memalign(m, b+8, int32(4), f)
	a = m.M
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto a
	}
	y = h * 12
	if uint32(y) < uint32(f) {
		goto p
	}
	q = f
q:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, p, e, q)
r:
	m.Env.Free(m, e)
	a = m.M
	l = p
	goto c
j:
	if 2 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = m.Env.Posix_memalign(m, b+8, int32(4), f)
	a = m.M
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
t:
	if j == 0 {
		goto a
	}
	x = d * 12
	if x == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, e, x)
	l = j
	goto c
s:
	L = m.Env.Malloc(m, f)
	a = m.M
	j = L
	goto t
o:
	z = m.Env.Realloc(m, e, f)
	a = m.M
	if z == 0 {
		goto a
	}
	l = z
	goto c
p:
	q = y
	goto q
}
func Fn2877(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, b, ac, w, I, ad, ae, i, n, af, J, j, f, e, K, x int32
	var d, o, p, q, L, ag, ah, y, ai, aj, z, N, O, ak, r, A int32
	var P, al, B, am, C, an, D, k, s, ao, Q, l, ap, t, R, aq int32
	var ar, u, as, at, au, av, S, aw, ax, T, ay, E, v, az, aA, U int32
	var V, aB, aC, F, aD, W, G, X, H, aE, h, Y, Z, aF int32
	var g, c, aG, aH, aa int64
	ab = m.G0
	b = ab - 48
	m.G0 = b
	ac = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	if w <= -1 {
		goto j
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))) = w + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[1]))))
	if ad == 0 {
		goto k
	}
	Fn186(m)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = ae
l:
	if i == -1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = base.B2i32(n == i)
	if n == i {
		goto n
	}
	J = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	if af == 0 {
		i = n
		goto l
	}
	j = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		goto f
	}
	K = e + -7
	if uint32(e) < uint32(K) {
		goto p
	}
	x = K
q:
	d = 0
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto s
	}
	if ((f+3)&-4-f-d)&3 != 0 {
		goto t
	}
	if uint32(x) <= uint32(d) {
		k = d
		goto g
	}
	q = d
u:
	L = f + q
	ag = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if (ag|ah)&-2139062144 != 0 {
		k = q
		goto g
	}
	y = q + 8
	if uint32(y) < uint32(x) {
		q = y
		goto u
	}
	k = y
g:
	if uint32(e) <= uint32(k) {
		l = k
		goto b
	}
	s = k
v:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if ao < 0 {
		l = s
		goto b
	}
	Q = s + 1
	if e != Q {
		s = Q
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap != 1 {
		goto x
	}
	t = m.Env.Malloc(m, int32(8))
	a = m.M
	if t != 0 {
		goto y
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	H = m.G1
	aE = m.G0
	h = aE - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 526252
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 47
	Y = m.G2
	aa = 32
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(Y+28)<<(uint(aa)%64) | base.I64_extend_i32_u(h+Z)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(Y+Z)<<(uint(aa)%64) | base.I64_extend_i32_u(h)
	aF = m.G1
	Fn217(m, aF+3518, h+16, H+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = m.G0
	F = aC - 16
	m.G0 = F
	if w != -1 {
		goto B
	}
	aD = m.G2
	W = 8
	G = m.G1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(aD+W)<<32 | base.I64_extend_i32_u(G+525876)
	Fn217(m, G+3861, F+W, G+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0]))) = aB + -1
	m.G0 = b + 48
	return U
i:
	if E != 0 {
		goto C
	}
	m.Env.PyErr_SetRaisedException(m, v)
	a = m.M
D:
	U = 0
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 13
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 202792
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + -1
	E = t
	v = T + 524020
	goto i
x:
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = m.Env.PyUnicode_FromStringAndSize(m, au, av)
	a = m.M
	if S == 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + -1
	U = S
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	aq = Fn439(m, b+28, R+206518, 24)
	a = m.M
	if aq != 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	u = m.Env.Malloc(m, int32(12))
	a = m.M
	if u == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = as
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aH
	at = m.G1
	E = u
	v = at + 526220
	goto i
n:
	J = i + 1
	goto o
p:
	x = 0
	goto q
b:
	if uint32(l) < uint32(e) {
		d = l
		goto r
	}
	goto f
t:
	l = d + 1
	goto b
s:
	g = 1103806595072
	ai = m.G1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+76402+o))))
	switch aj + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto w
d:
	l = D + 1
	goto b
c:
	C = d + 2
	if uint32(e) <= uint32(C) {
		c = 0
		goto a
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	if an <= -65 {
		D = C
		goto d
	}
	c = 2203318222848
	goto a
I:
	A = int32(*(*int8)(unsafe.Add(a, uint32(f+O))))
	switch o + -240 {
	case 0:
		goto J
	default:
	case 4:
		goto K
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if A < -64 {
		goto e
	}
	c = g
	goto a
L:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+N))))
	switch o + -224 {
	case 0:
		goto M
	default:
	case 13:
		goto N
	}
	if uint32((p+31)&255) < 12 {
		goto O
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
P:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if -65 < ak {
		c = g
		goto a
	}
	D = z
	goto d
H:
	O = d + 1
	if uint32(O) < uint32(e) {
		goto I
	}
	c = 0
	goto a
G:
	N = d + 1
	if uint32(N) < uint32(e) {
		goto L
	}
	c = 0
	goto a
F:
	z = d + 1
	if uint32(z) < uint32(e) {
		goto P
	}
	c = 0
	goto a
N:
	if -97 < r {
		c = g
		goto a
	}
	goto c
M:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
O:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	P = d + 2
	if uint32(P) < uint32(e) {
		goto Q
	}
	c = 0
	goto a
K:
	if -113 < A {
		c = g
		goto a
	}
	goto e
J:
	if uint32((A+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
Q:
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+P))))
	if !(al <= -65) {
		c = 2203318222848
		goto a
	}
	B = d + 3
	if uint32(e) <= uint32(B) {
		c = 0
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+B))))
	if am < -64 {
		D = B
		goto d
	}
	c = 3302829850624
	goto a
E:
	ax = m.G1
	Fn167(m, ax+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Fn190(m, E, az, aA)
	a = m.M
	goto D
B:
	X = m.G1
	Fn217(m, X+205496, 125, X+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, g, k, y, z, d, e, l, A, B, n, C, o, D int32
	var E, f, F, G, p, q, H, I, h, J, r, i, s, K, j, L int32
	var c, t, u, N int32
	var O, P, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if y == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = z
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if e != d {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.Env.PyBytes_FromStringAndSize(m, A, B)
	a = m.M
	if n == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + -1
	p = n
h:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = H + -1
	m.G0 = b + 48
	return p
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	N = m.G1
	Fn217(m, N+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = m.G1
	Fn167(m, K+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = m.G0
	h = I - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	J = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(J+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	D = Fn439(m, b+28, o+206518, 24)
	a = m.M
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	G = m.G2
	Fn190(m, f, 12, G+59)
	a = m.M
	p = 0
	goto h
e:
	l = d + 1
	goto f
k:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, d, I, w, q, f, x, g, y, h, z, J, i, A, r int32
	var K, X, s, p, L, Y, Z, c, N, O, j, P, e, Q, B, t int32
	var k, C, l, D, n, E, R, o, F, u, S, aa, v, G, T, ab int32
	var ac, H, U, V, ad int32
	var ae, af int64
	W = m.G0
	b = W - 32
	m.G0 = b
	d = b + 12
	I = l3 + 5
	w = l3 + 1
	if uint32(I) < uint32(w) {
		goto h
	}
	if uint32(l2) < uint32(I) {
		goto h
	}
	q = l1 + w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((f+-48)&255) < 10 {
		x = f
		goto i
	}
	if uint32((f+-97)&255) < 6 {
		goto q
	}
	if 6 <= uint32((f+-65)&255) {
		s = w
		goto b
	}
	x = f + -55
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((g+-48)&255) < 10 {
		goto r
	}
	if uint32((g+-97)&255) < 6 {
		goto s
	}
	if uint32((g+-65)&255) <= 5 {
		goto t
	}
	s = l3 + 2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == -1 {
		goto u
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
a:
	m.G0 = b + 32
	return
q:
	x = f + -87
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(l2) << 32
	goto j
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if uint32((h+-48)&255) < 10 {
		goto v
	}
	if uint32((h+-97)&255) < 6 {
		goto w
	}
	if uint32((h+-65)&255) <= 5 {
		goto x
	}
	s = l3 + 3
	goto b
r:
	y = g & 15
	goto c
s:
	y = g + -87
	goto c
t:
	y = g + -55
	goto c
d:
	J = l3 + 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if uint32((i+-48)&255) < 10 {
		goto y
	}
	if uint32((i+-97)&255) < 6 {
		goto z
	}
	if 5 < uint32((i+-65)&255) {
		s = J
		goto b
	}
	A = i + -55
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	r = 255
	K = 4
	X = (x&r<<8+y&r<<(uint(K)%32)+z&r)<<(uint(K)%32) + A&r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(X)
	goto j
v:
	z = h & 15
	goto d
w:
	z = h + -87
	goto d
x:
	z = h + -55
	goto d
y:
	A = i & 15
	goto k
z:
	A = i + -87
	goto k
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = p & 64512
	if N == 55296 {
		goto A
	}
	if N != 56320 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto a
l:
	if uint32(l2) <= uint32(j) {
		goto C
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if ad != 92 {
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 2
	goto a
F:
	e = b + 12
	Q = c + 7
	B = c + 3
	if uint32(Q) < uint32(B) {
		goto m
	}
	if uint32(l2) < uint32(Q) {
		goto m
	}
	t = l1 + B
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((k+-48)&255) < 10 {
		C = k
		goto n
	}
	if uint32((k+-97)&255) < 6 {
		goto G
	}
	if 6 <= uint32((k+-65)&255) {
		v = B
		goto e
	}
	C = k + -55
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((l+-48)&255) < 10 {
		goto H
	}
	if uint32((l+-97)&255) < 6 {
		goto I
	}
	if uint32((l+-65)&255) <= 5 {
		goto J
	}
	v = c + 4
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
o:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == -1 {
		goto K
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
B:
	if uint32(p^-1058816) < 4293855232 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
A:
	O = c + 3
	j = c + 1
	if uint32(O) < uint32(j) {
		goto l
	}
	if uint32(l2) < uint32(O) {
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1+j))))
	if P == 30044 {
		goto F
	}
	if P&255 == 92 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto a
G:
	C = k + -87
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = base.I64_extend_i32_u(l2) << 32
	goto o
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if uint32((n+-48)&255) < 10 {
		goto M
	}
	if uint32((n+-97)&255) < 6 {
		goto N
	}
	if uint32((n+-65)&255) <= 5 {
		goto O
	}
	v = c + 5
	goto e
H:
	D = l & 15
	goto f
I:
	D = l + -87
	goto f
J:
	D = l + -55
	goto f
g:
	R = c + 6
	o = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32((o+-48)&255) < 10 {
		goto P
	}
	if uint32((o+-97)&255) < 6 {
		goto Q
	}
	if 5 < uint32((o+-65)&255) {
		v = R
		goto e
	}
	F = o + -55
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	u = 255
	S = 4
	aa = (C&u<<8+D&u<<(uint(S)%32)+E&u)<<(uint(S)%32) + F&u
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aa)
	goto o
M:
	E = n & 15
	goto g
N:
	E = n + -87
	goto g
O:
	E = n + -55
	goto g
P:
	F = o & 15
	goto p
Q:
	F = o + -87
	goto p
K:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G&64512 != 56320 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
		*(*int32)(unsafe.Add(a, uint32(l0))) = 18
		goto a
	}
	U = 65535
	V = (p+10240)&U<<10 + (G+9216)&U + 65536
	if !(uint32(V^55296+-1114112) < 4293855232) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	goto a
}
func Fn3144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, q, A, B, d, j, C, D, e, f, E, F, G, H int32
	var r, s, k, l, n, g, o, I, p, J, t, K, L, h, i, N int32
	var O, u, v, w, P, c, Q int32
	var x int64
	y = m.G0
	b = y - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A+l4))))
	if B <= -65 {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	u = m.G2
	v = 32
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(u+v)<<(uint(x)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(u+358)<<(uint(x)%64) | base.I64_extend_i32_u(b+36)
	w = m.G1
	P = m.G0
	c = P - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 1606
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w + 526796
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = m.G1
	O = m.G1
	Fn296(m, O+76355, 43, N+527624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
j:
	if uint32(l4) < uint32(d) {
		goto k
	}
	if l4 != d {
		goto c
	}
	h = l2
	i = l3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	if l4 == q {
		goto i
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = f + 1
	if uint32(r) < uint32(e) {
		goto l
	}
	s = r
m:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
n:
	if uint32(d) <= uint32(g) {
		goto o
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < I {
		h = l
		i = n
		goto a
	}
p:
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn3145(m, b+48, H, G, b+8, F, E)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if K != 0 {
		k = k + 1
		l = J
		n = t
		g = t
		o = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	s = e
	goto m
o:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto p
c:
	if e == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto e
k:
	L = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < L {
		h = l2
		i = l3
		goto a
	}
	goto c
	goto c
}
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, q, D, E, d, j, F, G, e, f, r, s, H, k int32
	var l, n, g, o, I, p, t, u, v, w, J, K, h, i, x, y int32
	var z, L, c, N int32
	var A int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(D+l4))))
	if E <= -65 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = m.G2
	y = 32
	A = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(x+y)<<(uint(A)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(x+358)<<(uint(A)%64) | base.I64_extend_i32_u(b+36)
	z = m.G1
	L = m.G0
	c = L - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 1606
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 526796
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
e:
	J = m.G1
	K = m.G1
	Fn296(m, K+76355, 43, J+527624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
m:
	if uint32(d) <= uint32(g) {
		goto n
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < I {
		h = l
		i = n
		goto a
	}
o:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn3162(m, b+48, l5, l6, b+8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto p
	}
	if u != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = k + 1
	l = t
	n = v
	g = v
	o = p
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	if l4 == q {
		goto k
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto q
	}
	r = f + 1
	if uint32(r) < uint32(e) {
		goto r
	}
	s = r
s:
	goto l
q:
	if uint32(l4) < uint32(d) {
		goto t
	}
	if l4 != d {
		goto g
	}
	h = l2
	i = l3
	goto a
r:
	s = e
	goto s
g:
	if e == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto d
t:
	H = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < H {
		h = l2
		i = l3
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	w = 2
	goto h
f:
	w = 0
	goto h
n:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto o
	goto f
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, h, n, w, ai, d, aj, r, o, ak, K, x, al, L int32
	var am, N, an, p, ao, c, ap, aq, s, O, ar, t, as, at, au, y int32
	var z, av, u, aw, f, A, P, ax, Q, B, ay, az, aA, aB, aC, i int32
	var R, aD, aE, S, C, q, aF, aG, g, D, T, aH, U, E, aI, aJ int32
	var aK, aL, aM, V, aN, j, W, k, X, F, aO, Y, aP, aQ, Z, aa int32
	var G, ab, H, e, I, aR, aS, aT, ac, ad, ae, aU, l, aV, af, aW int32
	var aX, v, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, J, ba, bb int64
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = m.G0
	h = ah - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(n) {
		goto i
	}
	if d == n {
		goto c
	}
j:
	ao = m.G1
	Fn258(m, w, n, d, n, ao+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p != 124 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = a0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aq != 0 {
		goto m
	}
	s = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if O == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = ar + O*112
	as = *(*int32)(unsafe.Add(a, uint32(t+-112)))
	if as == -1 {
		goto o
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a2
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	y = m.Env.Malloc(m, int32(8))
	a = m.M
	if y == 0 {
		goto p
	}
	Fn3772(m, b+8, l2)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != av {
		goto e
	}
	u = c + 20
	aw = m.G0
	f = aw - 16
	m.G0 = f
	A = 4
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = P << 1
	if uint32(A) < uint32(Q) {
		goto q
	}
	B = A
r:
	Fn3691(m, f+A, P, ax, B, 4, 112)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ay != 1 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d == n {
		goto t
	}
	r = w + d
	o = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if o <= -1 {
		goto u
	}
	p = o & 255
d:
	m.G0 = h + 16
	goto k
i:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(w+d))))
	if aj < -64 {
		goto j
	}
	goto c
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	p = L<<6 | an&63 | x<<18&1835008
	goto d
t:
	am = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(am+32)<<32 | base.I64_extend_i32_u(h+4)
	N = m.G1
	Fn217(m, N+1099, h+8, N+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	K = ak & 63
	x = o & 31
	if !(4294967263 < uint32(o)) {
		p = x<<6 | K
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	L = K<<6 | al&63
	if 4294967280 <= uint32(o) {
		goto v
	}
	p = L | x<<12
	goto d
p:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = m.G1
	aX = m.G0
	v = aX - 16
	m.G0 = v
	aY = m.G2
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aY+69)<<32 | base.I64_extend_i32_u(v+15)
	aZ = m.G1
	Fn217(m, aZ+3861, v, aW+535260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G1
	ae = 0
	aU = m.G0
	l = aU - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad + 211380
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 72
	aV = m.G1
	af = aV + 534508
	Fn784(m, ae, l+8, af, l+12, af, ae, l, ad+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == k {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	F = *(*int32)(unsafe.Add(a, uint32(j)+84))
	aO = Fn3196(m, l1)
	a = m.M
	if aO != 10 {
		goto w
	}
	if F == -1 {
		goto x
	}
	Y = 1
	Z = Y
	aa = F + Y
y:
	G = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(G) {
		goto z
	}
	H = 1
g:
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aa
	e = H + W
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = e
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(k) {
		goto A
	}
	if e == k {
		goto b
	}
B:
	aT = m.G1
	Fn258(m, I, k, e, k, aT+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3772(m, b+16, l2)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = t + -100
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	q = t + -108
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != aF {
		goto h
	}
	aG = m.G0
	g = aG - 16
	m.G0 = g
	D = 4
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = T << 1
	if uint32(D) < uint32(U) {
		goto C
	}
	E = D
D:
	Fn3691(m, g+D, T, aH, E, 4, 8)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aI != 1 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = aC + z*112
	R = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = 8589934591
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z + R
	goto f
q:
	B = Q
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aB
	m.G0 = f + 16
	goto e
h:
	aM = *(*int32)(unsafe.Add(a, uint32(t+-104)))
	V = aM + C<<3
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	*(*int32)(unsafe.Add(a, uint32(S))) = C + 1
	goto f
C:
	E = U
	goto D
E:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aL
	m.G0 = g + 16
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	ac = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	m.G0 = b + 96
	return
a:
	goto F
x:
	aQ = m.G1
	Fn247(m, aQ+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if X != -1 {
		Z = X + 1
		aa = F
		goto y
	}
	aP = m.G1
	Fn247(m, aP+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if !(2048 <= uint32(G)) {
		H = 2
		goto g
	}
	if uint32(G) < 65536 {
		goto G
	}
	ab = 4
H:
	H = ab
	goto g
G:
	ab = 3
	goto H
b:
	if e == k {
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if -1 < aS {
		goto a
	}
	goto a
A:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if aR < -64 {
		goto B
	}
	goto b
	goto b
}
func Fn3211(m *base.Module, l0 int32) {
	a := m.M
	var aA, i, b, c, K, j, L, z, A, o, N, p, O, P, Q, k int32
	var B, C, D, E, F, R, aB, S, q, T, r, s, U, V, aC, W int32
	var X, Y, Z, aa, ab, ac, h, d, t, u, ad, ae, v, af, w, ag int32
	var ah, x, y, ai, aj, aD, aE, aF, aG, f, G, ak, aH, al, H, aI int32
	var aJ, aK, aL, aM, I, am, an, l, n, ao, ap, aq, g, ar, aN, aO int32
	var as, e, aP, aQ, at, au, av, J, aR, aw, ax, aS, aT int32
	var ay, aU, az int64
	aA = m.G0
	i = aA - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = b + 1
	j = c
d:
	L = K + -1
	if uint32(L) < 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	N = j + 8
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if o == p {
		goto e
	}
	O = base.B2i32(uint32(p) <= uint32(o))
f:
	if O != 0 {
		goto g
	}
	if uint32(p) < uint32(o) {
		goto h
	}
	P = p
i:
	if uint32(z) < uint32(A) {
		goto j
	}
	Q = A
k:
	if uint32(Q+1) < uint32(P) {
		K = L
		j = N
		goto d
	}
g:
	if uint32(b) < 2 {
		goto l
	}
	if uint32(b) < 21 {
		goto m
	}
	Fn3686(m, c, b)
	a = m.M
n:
	ac = b
o:
	h = c
	d = ac
	t = 4
	u = 0
p:
	if uint32(d) <= uint32(b) {
		goto q
	}
	ad = h + d<<3
	ae = ad + -8
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = h + t
	w = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	if uint32(w) < uint32(v) {
		goto r
	}
	ag = w
s:
	ah = ad + -4
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(x) < uint32(y) {
		goto t
	}
	ai = y
u:
	if uint32(ag) <= uint32(ai+1) {
		goto v
	}
q:
	if uint32(d) <= uint32(u) {
		goto w
	}
	aj = h + t
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj+-4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aF {
		I = h
		goto b
	}
	aG = m.G0
	f = aG - 16
	m.G0 = f
	G = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = ak << 1
	if uint32(G) < uint32(al) {
		goto x
	}
	H = G
y:
	Fn3691(m, f+G, ak, aH, H, 4, 8)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI != 1 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	J = i + 4
	aR = m.G1
	aw = aR + 534444
	ax = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if aS != 1 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	Fn241(m, ax, aT, g, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
e:
	O = base.B2i32(uint32(A) <= uint32(z))
	goto f
h:
	P = o
	goto i
j:
	Q = z
	goto k
l:
	if b != 0 {
		ac = 1
		goto o
	}
	ab = m.G1
	Fn217(m, ab+211232, 83, ab+534700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = c
	D = c + 8
	F = 0
	k = B
	C = D
	E = F
C:
	R = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int64)(unsafe.Add(a, uint32(k)+8))
	q = base.I32_wrap_i64(ay)
	if S == q {
		goto D
	}
	T = base.B2i32(uint32(q) < uint32(S))
E:
	if T != 1 {
		goto F
	}
	r = E
G:
	s = c + r
	aU = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s+8))) = aU
	if r != 0 {
		goto H
	}
	Y = c
I:
	*(*int64)(unsafe.Add(a, uint32(Y))) = ay
F:
	Z = 8
	aa = C + Z
	if aa != c+b<<3 {
		B = C
		D = aa
		F = E + Z
		k = B
		C = D
		E = F
		goto C
	}
	goto n
D:
	T = base.B2i32(uint32(R) < uint32(aB))
	goto E
J:
	Y = c + V + 8
	goto I
H:
	U = -8
	V = r + U
	aC = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	W = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if W == q {
		goto K
	}
	X = base.B2i32(uint32(q) < uint32(W))
L:
	if X != 0 {
		r = V
		goto G
	}
	goto J
K:
	X = base.B2i32(uint32(R) < uint32(aC))
	goto L
M:
	if uint32(g) < uint32(b) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	at = g - b
	au = at << 3
	if au == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av, av+b<<3, au)
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	goto a
w:
	aN = m.G1
	aO = m.G0
	as = 32
	e = aO - as
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	aP = m.G2
	az = base.I64_extend_i32_u(aP+as) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az | base.I64_extend_i32_u(e+12)
	aQ = m.G1
	Fn217(m, aQ+1375, e+16, aN+534684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = u + 1
	if b == ar {
		goto M
	}
	h = aq
	d = g
	t = t + 8
	u = ar
	goto p
v:
	if uint32(v) < uint32(w) {
		goto O
	}
	l = w
P:
	if uint32(y) < uint32(x) {
		goto Q
	}
	n = y
R:
	if uint32(n) < uint32(l) {
		goto S
	}
	ao = n
T:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ao
	if uint32(l) < uint32(n) {
		goto U
	}
	ap = n
V:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap
	aq = h
	g = d
	goto c
r:
	ag = v
	goto s
t:
	ai = x
	goto u
b:
	am = I + d<<3
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
	an = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	aq = I
	g = an
	goto c
W:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = aM
	goto b
x:
	H = al
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	m.G0 = f + 16
	goto W
O:
	l = v
	goto P
Q:
	n = x
	goto R
S:
	ao = l
	goto T
U:
	ap = l
	goto V
B:
	Fn241(m, 0, ax, g, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3212(m *base.Module, l0 int32) {
	a := m.M
	var aB, i, b, c, L, j, N, z, A, p, O, q, P, Q, R, k int32
	var B, C, D, E, F, G, aC, l, S, T, r, s, aD, U, V, aE int32
	var W, X, Y, aF, Z, aa, ab, ac, h, d, t, u, ad, ae, v, af int32
	var w, ag, ah, x, y, ai, aj, aG, aH, aI, aJ, f, H, ak, aK, al int32
	var I, am, aL, aM, aN, aO, aP, J, an, ao, ap, n, o, aq, ar, as int32
	var g, at, aQ, aR, au, e, aS, aT, av, aw, ax, K, aU, ay, az, aV int32
	var aW int32
	var aA int64
	aB = m.G0
	i = aB - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = b + 1
	j = c
d:
	N = L + -1
	if uint32(N) < 2 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = j + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if p == q {
		goto e
	}
	P = base.B2i32(uint32(q) <= uint32(p))
f:
	if P != 0 {
		goto g
	}
	if uint32(z) < uint32(A) {
		goto h
	}
	Q = A
i:
	if uint32(q) < uint32(p) {
		goto j
	}
	R = q
k:
	if uint32(Q+1) < uint32(R) {
		L = N
		j = O
		goto d
	}
g:
	if uint32(b) < 2 {
		goto l
	}
	if uint32(b) < 21 {
		goto m
	}
	Fn3548(m, c, b)
	a = m.M
n:
	ac = b
o:
	h = c
	d = ac
	t = 1
	u = 0
p:
	if uint32(d) <= uint32(b) {
		goto q
	}
	ad = h + d<<1
	ae = ad + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = h + t
	w = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32(v) < uint32(w) {
		goto r
	}
	ag = w
s:
	ah = ad + -2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(af+-1))))
	if uint32(y) < uint32(x) {
		goto t
	}
	ai = y
u:
	if uint32(ai) <= uint32(ag+1) {
		goto v
	}
q:
	if uint32(d) <= uint32(u) {
		goto w
	}
	aj = h + t
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aI {
		J = h
		goto b
	}
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	H = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = ak << 1
	if uint32(H) < uint32(al) {
		goto x
	}
	I = H
y:
	am = 1
	Fn3691(m, f+H, ak, aK, I, am, 2)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != am {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aM, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	K = i + 4
	aU = m.G1
	ay = aU + 534444
	az = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if aV != 1 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	Fn241(m, az, aW, g, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
e:
	P = base.B2i32(uint32(A) <= uint32(z))
	goto f
h:
	Q = z
	goto i
j:
	R = p
	goto k
l:
	if b != 0 {
		ac = 1
		goto o
	}
	ab = m.G1
	Fn217(m, ab+211232, 83, ab+534700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = c
	D = c + 2
	F = 0
	k = B
	C = D
	E = F
C:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == S {
		goto D
	}
	T = base.B2i32(uint32(l) < uint32(S))
E:
	if T != 1 {
		goto F
	}
	r = E
G:
	s = c + r
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(s+2))) = uint16(aD)
	if r != 0 {
		goto H
	}
	Y = c
I:
	aF = G<<8 | l
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(aF)
F:
	Z = 2
	aa = C + Z
	if aa != c+b<<1 {
		B = C
		D = aa
		F = E + Z
		k = B
		C = D
		E = F
		goto C
	}
	goto n
D:
	T = base.B2i32(uint32(G) < uint32(aC))
	goto E
J:
	Y = c + V + 2
	goto I
H:
	U = -2
	V = r + U
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s+U))))
	if l == W {
		goto K
	}
	X = base.B2i32(uint32(l) < uint32(W))
L:
	if X != 0 {
		r = V
		goto G
	}
	goto J
K:
	X = base.B2i32(uint32(G) < uint32(aE))
	goto L
M:
	if uint32(g) < uint32(b) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	av = g - b
	aw = av << 1
	if aw == 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ax, ax+b<<1, aw)
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	goto a
w:
	aQ = m.G1
	aR = m.G0
	au = 32
	e = aR - au
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	aS = m.G2
	aA = base.I64_extend_i32_u(aS+au) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA | base.I64_extend_i32_u(e+12)
	aT = m.G1
	Fn217(m, aT+1375, e+16, aQ+534684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = u + 1
	if b == at {
		goto M
	}
	h = as
	d = g
	t = t + 2
	u = at
	goto p
v:
	if uint32(x) < uint32(y) {
		goto O
	}
	n = y
P:
	if uint32(w) < uint32(v) {
		goto Q
	}
	o = w
R:
	if uint32(o) < uint32(n) {
		goto S
	}
	aq = o
T:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aq)
	if uint32(n) < uint32(o) {
		goto U
	}
	ar = o
V:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ar)
	as = h
	g = d
	goto c
r:
	ag = v
	goto s
t:
	ai = x
	goto u
b:
	an = 1
	ao = J + d<<(uint(an)%32)
	*(*uint8)(unsafe.Add(a, uint32(ao)+1)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aH)
	ap = d + an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	as = J
	g = ap
	goto c
W:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = aP
	goto b
x:
	I = al
	goto y
z:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	m.G0 = f + 16
	goto W
O:
	n = x
	goto P
Q:
	o = v
	goto R
S:
	aq = n
	goto T
U:
	ar = n
	goto V
B:
	Fn241(m, 0, az, g, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, o, g, p, q, r, d, s, e, t, u, v, h, n, w int32
	var i, x, j, y, f, z, A, b, c, B, C, D int32
	var E int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < 0 {
		goto b
	}
	l = 4
c:
	switch l {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	p = m.G1
	b = p + 528140
	c = g
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c+(B+-1)&-8+8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
k:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 264, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 408, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2748(m, 80, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = m.Env.Malloc(m, int32(20))
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	E = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	A = m.G1
	b = A + 528356
	c = f
	goto a
h:
	j = m.Env.Malloc(m, int32(264))
	a = m.M
	if j == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	base.MemoryCopy(m, j+8, l1+4, int32(256))
	y = m.G1
	b = y + 528320
	c = j
	goto a
g:
	i = m.Env.Malloc(m, int32(408))
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	base.MemoryCopy(m, i+8, l1, int32(400))
	x = m.G1
	b = x + 528284
	c = i
	goto a
f:
	h = m.Env.Malloc(m, int32(80))
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	n = 8
	base.MemoryCopy(m, h+n, l1+n, int32(72))
	w = m.G1
	b = w + 528248
	c = h
	goto a
e:
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(u)
	v = m.G1
	b = v + 528212
	c = e
	goto a
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	s = m.G1
	b = s + 528176
	c = d
	goto a
b:
	l = k ^ -2147483648
	goto c
}
func Fn3298(m *base.Module, l0 int32) {
	a := m.M
	var aA, i, b, c, N, j, O, A, B, p, P, q, Q, R, S, k int32
	var C, D, E, F, G, H, aB, l, T, U, r, s, aC, V, W, aD int32
	var X, Y, Z, aE, aa, ab, ac, ad, h, d, t, u, ae, af, v, ag int32
	var w, ah, ai, x, y, aj, ak, aF, aG, aH, aI, f, I, al, aJ, am int32
	var J, an, aK, aL, aM, aN, aO, K, ao, ap, aq, n, o, ar, as, z int32
	var g, at, aP, aQ, au, e, aR, aS, av, aw, L, aT, ax, ay, aU, aV int32
	var az int64
	aA = m.G0
	i = aA - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = b + 1
	j = c
d:
	O = N + -1
	if uint32(O) < 2 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = j + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if p == q {
		goto e
	}
	Q = base.B2i32(uint32(q) <= uint32(p))
f:
	if Q != 0 {
		goto g
	}
	if uint32(A) < uint32(B) {
		goto h
	}
	R = B
i:
	if uint32(q) < uint32(p) {
		goto j
	}
	S = q
k:
	if uint32(R+1) < uint32(S) {
		N = O
		j = P
		goto d
	}
g:
	if uint32(b) < 2 {
		goto l
	}
	if uint32(b) < 21 {
		goto m
	}
	Fn3548(m, c, b)
	a = m.M
n:
	ad = b
o:
	h = c
	d = ad
	t = 1
	u = 0
p:
	if uint32(d) <= uint32(b) {
		goto q
	}
	ae = h + d<<1
	af = ae + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = h + t
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(v) < uint32(w) {
		goto r
	}
	ah = w
s:
	ai = ae + -2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-1))))
	if uint32(y) < uint32(x) {
		goto t
	}
	aj = y
u:
	if uint32(aj) <= uint32(ah+1) {
		goto v
	}
q:
	if uint32(d) <= uint32(u) {
		goto w
	}
	ak = h + t
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ak+-1))))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aH {
		K = h
		goto b
	}
	aI = m.G0
	f = aI - 16
	m.G0 = f
	I = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = al << 1
	if uint32(I) < uint32(am) {
		goto x
	}
	J = I
y:
	an = 1
	Fn3691(m, f+I, al, aJ, J, an, 2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK != an {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aL, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	L = i + 4
	aT = m.G1
	ax = aT + 534444
	ay = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if aU != 1 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	Fn241(m, ay, aV, g, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
e:
	Q = base.B2i32(uint32(B) <= uint32(A))
	goto f
h:
	R = A
	goto i
j:
	S = p
	goto k
l:
	if b != 0 {
		ad = 1
		goto o
	}
	ac = m.G1
	Fn217(m, ac+211232, 83, ac+534700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = c
	E = c + 2
	G = 0
	k = C
	D = E
	F = G
C:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == T {
		goto D
	}
	U = base.B2i32(uint32(l) < uint32(T))
E:
	if U != 1 {
		goto F
	}
	r = F
G:
	s = c + r
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(s+2))) = uint16(aC)
	if r != 0 {
		goto H
	}
	Z = c
I:
	aE = H<<8 | l
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aE)
F:
	aa = 2
	ab = D + aa
	if ab != c+b<<1 {
		C = D
		E = ab
		G = F + aa
		k = C
		D = E
		F = G
		goto C
	}
	goto n
D:
	U = base.B2i32(uint32(H) < uint32(aB))
	goto E
J:
	Z = c + W + 2
	goto I
H:
	V = -2
	W = r + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s+V))))
	if l == X {
		goto K
	}
	Y = base.B2i32(uint32(l) < uint32(X))
L:
	if Y != 0 {
		r = W
		goto G
	}
	goto J
K:
	Y = base.B2i32(uint32(H) < uint32(aD))
	goto L
M:
	if uint32(g) < uint32(b) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	av = g - b
	aw = av << 1
	if aw == 0 {
		goto N
	}
	base.MemoryCopy(m, z, z+b<<1, aw)
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	goto a
w:
	aP = m.G1
	aQ = m.G0
	au = 32
	e = aQ - au
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	aR = m.G2
	az = base.I64_extend_i32_u(aR+au) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az | base.I64_extend_i32_u(e+12)
	aS = m.G1
	Fn217(m, aS+1375, e+16, aP+534684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = u + 1
	if b == at {
		goto M
	}
	h = z
	d = g
	t = t + 2
	u = at
	goto p
v:
	if uint32(x) < uint32(y) {
		goto O
	}
	n = y
P:
	if uint32(w) < uint32(v) {
		goto Q
	}
	o = w
R:
	if uint32(o) < uint32(n) {
		goto S
	}
	ar = o
T:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ar)
	if uint32(n) < uint32(o) {
		goto U
	}
	as = o
V:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(as)
	z = h
	g = d
	goto c
r:
	ah = v
	goto s
t:
	aj = x
	goto u
b:
	ao = 1
	ap = K + d<<(uint(ao)%32)
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aG)
	aq = d + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	z = K
	g = aq
	goto c
W:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = aO
	goto b
x:
	J = am
	goto y
z:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	m.G0 = f + 16
	goto W
O:
	n = x
	goto P
Q:
	o = v
	goto R
S:
	ar = n
	goto T
U:
	as = n
	goto V
B:
	Fn241(m, 0, ay, g, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, av, aw, B, C, ax, v, ay, c, d, az, o, f, g, aA int32
	var D, aB, p, E, F, G, H, I, J, K, L, h, i, aC, N, aD int32
	var q, O, P, Q, R, S, T, U, V, aE, w, e, aF, r, j, k int32
	var aG, W, aH, s, X, Y, Z, aa, ab, ac, ad, ae, l, n, aI, af int32
	var aJ, t, ag, ah, ai, aj, ak, al, am, an, aK, x, aL, aM, u, ao int32
	var aN, aO, ap, aP, aq, y, ar, as, at, aQ, aR, aS, z, A, aT, aU int64
	var aV, aW, aX, aY int64
	au = m.G0
	b = au - 304
	m.G0 = b
	av = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[78]))))
	if aw != 1 {
		C = m.G1
		Fn2248(m, b)
		a = m.M
		ax = 1
		*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[78]))) = uint8(ax)
		ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))) = ap
		aP = *(*int64)(unsafe.Add(a, uint32(b)))
		aq = ap
		y = aP
	} else {
		B = m.G1
		aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
		aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
		aq = aN
		y = aO
	}
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))) = y + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	c = *(*int32)(unsafe.Add(a, uint32(ay)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	d = b + 248
	az = m.G0
	o = az - 16
	m.G0 = o
	if c <= -1 {
		aE = m.G2
		w = m.G1
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(aE+39)<<32 | base.I64_extend_i32_u(w+207164)
		Fn217(m, w+2171, o+8, w+531512)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if uint32(c) <= uint32(f) {
			L = c
		} else {
			g = c - f
			aA = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(g) <= uint32(aA-f) {
				p = f
			} else {
				D = 4
				Fn3153(m, d, f, g, D, D)
				a = m.M
				aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
				p = aB
			}
			E = *(*int32)(unsafe.Add(a, uint32(d)+4))
			F = 2
			G = E + p<<(uint(F)%32)
			if uint32(g) < uint32(F) {
				J = p
				K = G
			} else {
				H = g<<2 + -4
				if H == 0 {
				} else {
					base.MemoryFill(m, G, int32(0), H)
				}
				I = p + g
				J = I + -1
				K = E + I<<2 + -4
			}
			*(*int32)(unsafe.Add(a, uint32(K))) = 0
			L = J + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if uint32(c) <= uint32(h) {
			V = c
		} else {
			i = c - h
			aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if uint32(i) <= uint32(aC-h) {
				q = h
			} else {
				N = 4
				Fn3153(m, b+260, h, i, N, N)
				a = m.M
				aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
				q = aD
			}
			O = *(*int32)(unsafe.Add(a, uint32(d)+16))
			P = 2
			Q = O + q<<(uint(P)%32)
			if uint32(i) < uint32(P) {
				T = Q
				U = q
			} else {
				R = i<<2 + -4
				if R == 0 {
				} else {
					base.MemoryFill(m, Q, int32(0), R)
				}
				S = q + i
				T = O + S<<2 + -4
				U = S + -1
			}
			*(*int32)(unsafe.Add(a, uint32(T))) = 0
			V = U + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
		m.G0 = o + 16
		*(*int64)(unsafe.Add(a, uint32(b)+292)) = 4
		*(*int64)(unsafe.Add(a, uint32(b)+284)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+276)) = 17179869184
		*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
		e = b + 276
		aF = m.G0
		r = aF - 16
		m.G0 = r
		if c <= -1 {
			aK = m.G2
			x = m.G1
			*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(aK+39)<<32 | base.I64_extend_i32_u(x+207164)
			Fn217(m, x+2171, r+8, x+531512)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if uint32(c) <= uint32(j) {
				ae = c
			} else {
				k = c - j
				aG = *(*int32)(unsafe.Add(a, uint32(e)))
				if uint32(k) <= uint32(aG-j) {
					s = j
				} else {
					W = 4
					Fn3153(m, e, j, k, W, W)
					a = m.M
					aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
					s = aH
				}
				X = *(*int32)(unsafe.Add(a, uint32(e)+4))
				Y = 2
				Z = X + s<<(uint(Y)%32)
				if uint32(k) < uint32(Y) {
					ac = s
					ad = Z
				} else {
					aa = k<<2 + -4
					if aa == 0 {
					} else {
						base.MemoryFill(m, Z, int32(0), aa)
					}
					ab = s + k
					ac = ab + -1
					ad = X + ab<<2 + -4
				}
				*(*int32)(unsafe.Add(a, uint32(ad))) = 0
				ae = ac + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
			l = *(*int32)(unsafe.Add(a, uint32(e)+20))
			if uint32(c) <= uint32(l) {
				an = c
			} else {
				n = c - l
				aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if uint32(n) <= uint32(aI-l) {
					t = l
				} else {
					af = 4
					Fn3153(m, b+288, l, n, af, af)
					a = m.M
					aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
					t = aJ
				}
				ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
				ah = 2
				ai = ag + t<<(uint(ah)%32)
				if uint32(n) < uint32(ah) {
					al = ai
					am = t
				} else {
					aj = n<<2 + -4
					if aj == 0 {
					} else {
						base.MemoryFill(m, ai, int32(0), aj)
					}
					ak = t + n
					al = ag + ak<<2 + -4
					am = ak + -1
				}
				*(*int32)(unsafe.Add(a, uint32(al))) = 0
				an = am + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = an
			m.G0 = r + 16
			aL = *(*int32)(unsafe.Add(a, uint32(b)+272))
			*(*int32)(unsafe.Add(a, uint32(b)+216)) = aL
			ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
			*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
			as = *(*int64)(unsafe.Add(a, uint32(b)+256))
			*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
			at = *(*int64)(unsafe.Add(a, uint32(b)+248))
			*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
			aQ = *(*int64)(unsafe.Add(a, uint32(b)+276))
			*(*int64)(unsafe.Add(a, uint32(b)+220)) = aQ
			aR = *(*int64)(unsafe.Add(a, uint32(b)+284))
			*(*int64)(unsafe.Add(a, uint32(b)+228)) = aR
			aS = *(*int64)(unsafe.Add(a, uint32(b)+292))
			*(*int64)(unsafe.Add(a, uint32(b)+236)) = aS
			aM = *(*int32)(unsafe.Add(a, uint32(b)+300))
			*(*int32)(unsafe.Add(a, uint32(b)+244)) = aM
			z = 17179869184
			*(*int64)(unsafe.Add(a, uint32(b)+140)) = z
			*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4
			A = 0
			*(*int64)(unsafe.Add(a, uint32(b)+124)) = A
			*(*int64)(unsafe.Add(a, uint32(b)+116)) = z
			u = 0
			*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
			aT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
			aU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
			*(*int64)(unsafe.Add(a, uint32(b))) = aU
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
			aV = *(*int64)(unsafe.Add(a, uint32(b)+240))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
			aW = *(*int64)(unsafe.Add(a, uint32(b)+232))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
			aX = *(*int64)(unsafe.Add(a, uint32(b)+224))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
			aY = *(*int64)(unsafe.Add(a, uint32(b)+216))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
			*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
			*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
			*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+196)) = b
			ao = 192
			Fn3180(m, b+ao)
			a = m.M
			base.MemoryCopy(m, l0, b, ao)
			m.G0 = b + 304
			return
		}
	}
}
func Fn3479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, v, g, i, w, x, y, j, z, A, k, l, n, B int32
	var C, o, D, E, F, G, H, I, J, K, c, p, e, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, s int32
	var h, ab, ac, ad, ae, af, t int32
	var ag, ah, ai int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if z&128 == 0 {
				K = Fn3480(m, g, l1)
				a = m.M
				c = K
			} else {
				A = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(n)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l, A+209068, k)
				a = m.M
				if C != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					D = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					E = Fn3480(m, g, b+16)
					a = m.M
					if E != 0 {
						c = o
					} else {
						F = m.G1
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+75299, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(l1)))
						S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+208740, 2)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn3480(m, e, l1)
							a = m.M
							d = V
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						O = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						P = Fn3480(m, e, b+16)
						a = m.M
						if P == 0 {
							W = m.G1
							X = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75299, 2)
							a = m.M
							d = aa
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+476493, 1)
		a = m.M
		t = af
	}
	m.G0 = b + 32
	return t
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, N, b, f, D, h, O, P, i, Q, R, S, d, j, E, T int32
	var U, k, l, V, W, n, F, X, Y, Z, o, p, aa, ab, q, G int32
	var ac, ad, r, ae, af, s, ag, H, g, ah, e, t, I, ai, aj, u int32
	var v, ak, al, w, J, am, an, ao, x, y, ap, aq, z, K, ar, as int32
	var A, at, au, av, aw, ax, L, ay, az, aA, aB, aC, aD, aE, B, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c int32
	var aR, aS, aT int64
	C = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if O == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto f
	}
	i = 1
	Q = m.G1
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, Q+75301, i)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto g
	}
	if E&67108864 != 0 {
		goto h
	}
	T = Fn524(m, j, l1)
	a = m.M
	r = T
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
i:
	L = l0 + 4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ay&128 != 0 {
		goto j
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, az+208740, 2)
	a = m.M
	if aD == 0 {
		goto k
	}
	c = 1
	goto a
f:
	ae = m.G1
	af = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ae+75302, 2)
	a = m.M
	if af == 0 {
		goto l
	}
	c = 1
	goto a
h:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = Z
m:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86023+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(ab)
	q = o + -1
	G = int32(uint32(p) >> 4)
	if G != 0 {
		o = q
		p = G
		goto m
	}
	ac = m.G1
	ad = Fn789(m, l1, 1, ac+476457, 2, d+8+q+-1, 9-q)
	a = m.M
	r = ad
	goto b
g:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = U
n:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+477204+l&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(W)
	n = k + -1
	F = int32(uint32(l) >> 4)
	if F != 0 {
		k = n
		l = F
		goto n
	}
	X = m.G1
	Y = Fn789(m, l1, 1, X+476457, 2, d+8+n+-1, 9-n)
	a = m.M
	r = Y
	goto b
l:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 521948
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	ah = m.G0
	e = ah - H
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto o
	}
	if I&67108864 != 0 {
		goto p
	}
	ai = Fn524(m, t, g)
	a = m.M
	A = ai
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+75299, 2)
	a = m.M
	if ax != 0 {
		c = s
		goto a
	}
	goto i
p:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = ao
q:
	ap = m.G1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+86023+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(aq)
	z = x + -1
	K = int32(uint32(y) >> 4)
	if K != 0 {
		x = z
		y = K
		goto q
	}
	ar = m.G1
	as = Fn789(m, g, 1, ar+476457, 2, e+8+z+-1, 9-z)
	a = m.M
	A = as
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = aj
r:
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+477204+v&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(al)
	w = u + -1
	J = int32(uint32(v) >> 4)
	if J != 0 {
		u = w
		v = J
		goto r
	}
	am = m.G1
	an = Fn789(m, g, 1, am+476457, 2, e+8+w+-1, 9-w)
	a = m.M
	A = an
	goto c
d:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, aM+209296, 1)
	a = m.M
	c = aQ
	goto a
j:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 521948
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aG = Fn3482(m, L, b+32)
	a = m.M
	if aG != 0 {
		c = B
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH+75299, 2)
	a = m.M
	if aL != 0 {
		c = B
		goto a
	}
	goto d
k:
	aE = Fn3482(m, L, l1)
	a = m.M
	if aE == 0 {
		goto d
	}
	c = 1
	goto a
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, g, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn3482(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn3482(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn3482(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn3482(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, c, u, j, L, g, h, k, N, O, P, Q, R, v, d int32
	var S, w, T, x, y, U, o, p, V, z, A, l, q, r, n, W int32
	var X, Y, Z, e, s, B, aa, C, t, ab, ac, ad, ae, af, i, D int32
	var E, F, G, H, ag, f, ah, I, ai, J int32
	var aj, ak, al, am, an, ao, ap, aq int64
	K = m.G0
	b = K - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l3) < uint32(u) {
		goto d
	}
	j = u
e:
	if j != 0 {
		goto f
	}
	d = 0
a:
	if uint32(l3) <= uint32(d) {
		goto g
	}
	Fn3546(m, b, l1, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == -2 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
i:
	m.G0 = b + 64
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = L + 14
	h = 0
	k = l2
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+-2))))
	if N != 1 {
		d = h
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O != P {
		d = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if Q != R {
		d = h
		goto a
	}
	v = h + 1
	if j != v {
		g = g + 16
		h = v
		k = k + 2
		goto j
	}
	d = j
	goto a
d:
	j = l3
	goto e
k:
	J = m.G1
	Fn217(m, J+207825, 121, J+530680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = m.G1
	ag = m.G0
	f = ag - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 207885
	ah = m.G2
	I = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ah+I)<<32 | base.I64_extend_i32_u(f)
	ai = m.G1
	Fn217(m, ai+3861, f+I, H+530696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = m.G1
	Fn217(m, G+207900, 87, G+530728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = T + w<<4
	y = x + -4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if U == 1 {
		goto k
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(o)
	p = l2 + d<<(uint(o)%32)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(x+-3))) = uint16(V)
	z = l3 - d
	if z == o {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = c + 20
	q = A << 4
	r = A
	n = p + 2
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != Y {
		goto c
	}
	Z = m.G0
	e = Z - 16
	m.G0 = e
	s = 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = B << 1
	if uint32(s) < uint32(C) {
		goto n
	}
	t = s
o:
	Fn3157(m, e+s, B, aa, t, 4, 16)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab != 1 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto i
c:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = af + q
	*(*int64)(unsafe.Add(a, uint32(i))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(i+14))) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(i+13))) = uint8(X)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	E = r + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	F = n + 2
	if F != p+z<<1 {
		q = q + 16
		r = E
		n = F
		goto m
	}
	goto b
n:
	t = C
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	m.G0 = e + 16
	goto c
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, q, d, r, e, f, i, j, F, c, s, o, t, u, v, w int32
	var x, b, y, k, p, z, A, g, B, C, D, G, H, E, h, I int32
	var l, J, K int64
	if 107374183 <= uint32(l2) {
		goto c
	}
	n = l2 * 20
	if n != 0 {
		goto d
	}
	d = 4
	r = 0
e:
	if uint32(l2) < 2 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto g
	}
	j = i << 3
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = d
	s = l2 + -1
h:
	o = m.Env.Malloc(m, j)
	a = m.M
	if o == 0 {
		goto i
	}
	if j == 0 {
		goto j
	}
	base.MemoryCopy(m, o, F, j)
j:
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	t = c + 20
	u = s + -1
	if u != 0 {
		c = t
		s = u
		goto h
	}
	h = t
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return
i:
	Fn194(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G1
	Fn217(m, E+202154, 35, E+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = m.Env.Malloc(m, n)
	a = m.M
	if q == 0 {
		goto k
	}
	d = q
	r = l2
	goto e
f:
	if l2 != 0 {
		h = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, H)
	a = m.M
	goto b
g:
	v = l2 + -1
	w = 3
	x = v & w
	if uint32(l2+-2) < uint32(w) {
		A = d
		goto l
	}
	b = d
	y = v & -4
m:
	l = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+76))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+72))) = e
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+68))) = k
	*(*int64)(unsafe.Add(a, uint32(b+60))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+56))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int64)(unsafe.Add(a, uint32(b+40))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+36))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int64)(unsafe.Add(a, uint32(b+20))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	p = b + 80
	z = y + -4
	if z != 0 {
		b = p
		y = z
		goto m
	}
	if x == 0 {
		h = p
		goto a
	}
	A = p
l:
	g = A
	B = x
n:
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869184
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = e
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	C = g + 20
	D = B + -1
	if D != 0 {
		g = C
		B = D
		goto n
	}
	h = C
	goto a
}
func Fn3592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, o, p, e, q, g, z, A, l, B, C, h, i, f int32
	var r, D, E, F, G, H, I, n, d, s, j, t, k, u, J, K int32
	var L, N, O, P, v, w, Q, R, c int32
	var S int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, y+210337, 9)
	a = m.M
	if z != 0 {
		c = p
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if A&128 != 0 {
		goto b
	}
	l = 1
	B = m.G1
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, B+75301, l)
	a = m.M
	if C != 0 {
		c = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 44
	i = m.G2
	f = m.G1
	r = 13
	D = Fn900(m, l1, f+210612, 14, f+210626, 11, h+8, i+407, f+210637, r, h+20, i+408, f+210650, r, h+32, i+409, f+210663, 12, b+28, i+113)
	a = m.M
	if D != 0 {
		c = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = G
	w = E
c:
	Q = m.G1
	R = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, w, Q+209296, 1)
	a = m.M
	c = R
a:
	m.G0 = b + 48
	return c
b:
	H = m.G1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, H+75302, 2)
	a = m.M
	if I != 0 {
		c = p
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521948
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + s
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	t = 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + t
	k = m.G2
	u = 13
	J = Fn900(m, b+28, d+210612, 14, d+210626, 11, j+8, k+407, d+210637, u, j+20, k+408, d+210650, u, j+32, k+409, d+210663, s, b+t, k+113)
	a = m.M
	if J != 0 {
		c = n
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+75299, 2)
	a = m.M
	if P != 0 {
		c = n
		goto a
	}
	v = g
	w = e
	goto c
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, g, i, v, w, x, j, y, z, k, l, n, A int32
	var B, o, C, D, E, F, G, H, I, J, c, e, p, q, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, r, h int32
	var aa, ab, ac, ad, ae, s int32
	var af, ag, ah int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				J = Fn3613(m, g, l1)
				a = m.M
				c = J
			} else {
				z = m.G1
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(n)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l, z+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn3613(m, g, b+16)
					a = m.M
					if D != 0 {
						c = o
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn3613(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn3613(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		s = ae
	}
	m.G0 = b + 32
	return s
}
func Fn3606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, s, g, i, t, u, v, j, w, x, k, y, z, A int32
	var B, l, C, D, E, F, G, H, I, J, c, e, n, o, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, d, p, h int32
	var aa, ab, ac, ad, ae, q int32
	var af, ag, ah, ai int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+476492, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				J = Fn3611(m, g, l1)
				a = m.M
				c = J
			} else {
				x = m.G1
				k = 1
				y = *(*int32)(unsafe.Add(a, uint32(l1)))
				z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+209068, k)
				a = m.M
				if B != 0 {
					c = k
				} else {
					af = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = af
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn3611(m, g, b+16)
					a = m.M
					if D != 0 {
						c = l
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(b)+16))
						G = *(*int32)(unsafe.Add(a, uint32(b)+20))
						H = *(*int32)(unsafe.Add(a, uint32(G)+12))
						I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
						a = m.M
						c = I
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 32
			n = f<<5 + -32
			o = c
			for {
				if o&1 == 0 {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if K&128 == 0 {
						P = m.G1
						Q = *(*int32)(unsafe.Add(a, uint32(l1)))
						R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						S = *(*int32)(unsafe.Add(a, uint32(R)+12))
						T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208740, 2)
						a = m.M
						if T != 0 {
							d = 1
						} else {
							U = Fn3611(m, e, l1)
							a = m.M
							d = U
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						L = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
						*(*int64)(unsafe.Add(a, uint32(b))) = ah
						N = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 521948
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn3611(m, e, b+16)
						a = m.M
						if O == 0 {
							V = m.G1
							W = *(*int32)(unsafe.Add(a, uint32(b)+16))
							X = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75299, 2)
							a = m.M
							d = Z
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -32
				if p != 0 {
					e = e + 32
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+476493, 1)
		a = m.M
		q = ae
	}
	m.G0 = b + 32
	return q
}
func Fn3613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, k, b, d, j, e, l, n, f, o, p, q, r, s, g, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, c int32
	var U, V, W int64
	i = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if l == i {
		goto c
	}
	c = 1
a:
	m.G0 = b + 48
	return c
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	f = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75301, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn3612(m, b+8, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if A&128 != 0 {
		goto f
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208740, 2)
	a = m.M
	if F == 0 {
		goto g
	}
	c = 1
	goto a
d:
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75302, 2)
	a = m.M
	if s != 0 {
		c = 1
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 521948
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	u = Fn3612(m, b+8, b+32)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75299, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	goto e
b:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+209296, 1)
	a = m.M
	c = T
	goto a
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 521948
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	I = Fn3612(m, b+12, b+32)
	a = m.M
	if I != 0 {
		c = h
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75299, 2)
	a = m.M
	if O != 0 {
		c = h
		goto a
	}
	goto b
g:
	G = Fn3612(m, b+12, l1)
	a = m.M
	if G == 0 {
		goto b
	}
	c = 1
	goto a
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, ad, z, h, ae, A, i, af, ag, B, j, C, g, d, n, D int32
	var o, E, F, f, p, G, H, q, I, r, J, s, K, k, t, L int32
	var N, u, v, O, P, w, Q, x, l, R, ah, ai, S, T, U, V int32
	var W, X, y, aj, Y, Z, aa, b, c, ab, e int32
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac == -1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad != -1 {
		e = l1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	if z == h {
		e = h
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = z
	i = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.Env.Free(m, ag)
	a = m.M
e:
	B = A + -1
	if B != 0 {
		A = B
		i = i + 16
		goto d
	}
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
c:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == -1 {
		e = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		e = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g == 1 {
		x = n
		goto b
	}
	D = 268435455
	o = g + D
	E = 3
	F = o & E
	if uint32(o&D+-1) < uint32(E) {
		L = n
		N = 0
		goto f
	}
	f = d + 72
	p = n
	G = 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(f+-48)))
	if uint32(p) < uint32(H) {
		goto h
	}
	q = H
i:
	I = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	if uint32(q) < uint32(I) {
		goto j
	}
	r = I
k:
	J = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	if uint32(r) < uint32(J) {
		goto l
	}
	s = J
m:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(s) < uint32(K) {
		goto n
	}
	k = K
o:
	t = G + 4
	if o&268435452 != t {
		f = f + 64
		p = k
		G = t
		goto g
	}
	if F == 0 {
		x = k
		goto b
	}
	L = k
	N = t
f:
	u = N<<4 + d + 24
	v = L
	O = F
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(v) < uint32(P) {
		goto q
	}
	w = P
r:
	Q = O + -1
	if Q != 0 {
		u = u + 16
		v = w
		O = Q
		goto p
	}
	x = w
b:
	if x != 0 {
		goto s
	}
	l = d
	R = g
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.Env.Free(m, ai)
	a = m.M
u:
	S = R + -1
	if S != 0 {
		l = l + 16
		R = S
		goto t
	}
	if C == 0 {
		goto v
	}
	m.Env.Free(m, d)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	e = j
	goto a
h:
	q = p
	goto i
j:
	r = q
	goto k
l:
	s = r
	goto m
n:
	k = s
	goto o
q:
	w = v
	goto r
s:
	T = 4
	U = g << (uint(T) % 32)
	V = U + -16
	W = (int32(uint32(V)>>(uint(T)%32)) + 1) & 7
	if W == 0 {
		aa = d
		goto w
	}
	X = W << 4
	y = d
x:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(y+12))) = uint8(aj)
	Y = y + 16
	Z = X + -16
	if Z != 0 {
		X = Z
		y = Y
		goto x
	}
	aa = Y
w:
	if uint32(V) < 112 {
		e = j
		goto a
	}
	b = aa
y:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b+124))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+108))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+92))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+76))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+60))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(c)
	ab = b + 128
	if ab != d+U {
		b = ab
		goto y
	}
	e = c
	goto a
}
func Fn3716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, a9, r, h, ba, bb, bc, ai, bd, be, aj, ak, al, bf, bg int32
	var am, bh, an, p, bi, c, ao, k, ap, bj, aq, ar, bk, s, t, as int32
	var bl, bm, u, at, bn, bo, v, w, bp, au, bq, x, av, br, bs, bt int32
	var y, z, bu, aw, bv, A, ax, bw, bx, B, by, bz, bA, bB, bC, bD int32
	var d, ay, l, az, bE, aA, aB, bF, C, D, aC, bG, bH, E, aD, bI int32
	var bJ, F, G, bK, aE, bL, H, aF, bM, bN, bO, I, J, bP, aG, bQ int32
	var K, aH, bR, bS, L, i, aI, g, aJ, aK, bT, bU, bV, aL, q, bW int32
	var e, aM, n, aN, bX, aO, aP, bY, N, O, aQ, bZ, b0, P, aR, b1 int32
	var b2, Q, R, b3, aS, b4, S, aT, b5, b6, b7, T, U, b8, aU, b9 int32
	var V, aV, ca, cb, W, cc, cd, ce, cf, cg, ch, f, aW, o, aX, ci int32
	var aY, aZ, cj, X, Y, a0, ck, cl, Z, a1, cm, cn, aa, ab, co, a2 int32
	var cp, ac, a3, cq, cr, cs, ad, ae, ct, a4, cu, af, a5, cv, cw, ag int32
	var cx, cy, cz, cA, cB, j, a6, ah, cC, cD, cE, cF, cG, a7 int32
	var cH, cI, cJ int64
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	a9 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, a9+476492, 1)
	a = m.M
	if r != 0 {
		goto h
	}
	ah = ai
c:
	if ah != 0 {
		a7 = 1
		goto i
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, cD, cC+476493, 1)
	a = m.M
	a7 = cG
i:
	m.G0 = b + 32
	return a7
h:
	if ai != 0 {
		i = 1
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bd&128 == 0 {
		goto j
	}
	be = m.G1
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ak, be+209068, aj)
	a = m.M
	if bg != 0 {
		i = aj
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 521948
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	an = 16
	p = b + an
	bi = m.G0
	c = bi - an
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao&33554432 != 0 {
		goto k
	}
	if ao&67108864 != 0 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(k) < 10 {
		s = 3
		t = k
		goto m
	}
	ap = 1
	bj = m.G1
	aq = 100
	ar = base.I32_div_u_s(k, aq)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+489912+(k-ar*aq)&255<<(uint(ap)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	s = ap
	t = ar
m:
	if k == 0 {
		goto n
	}
	if t == 0 {
		u = s
		goto o
	}
n:
	as = s + -1
	bl = m.G1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+489912+t<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+as))) = uint8(bm)
	u = as
o:
	at = 1
	bn = Fn789(m, p, at, at, 0, c+11+u, u^3)
	a = m.M
	B = bn
d:
	m.G0 = c + 16
	if B != 0 {
		i = am
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, bz, by+75299, 2)
	a = m.M
	i = bC
a:
	if r == 1 {
		ah = i
		goto c
	}
	aI = i
	g = h + 1
	aJ = r + -1
p:
	aK = 1
	if aI&aK != 0 {
		j = aK
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bT&128 == 0 {
		goto q
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + 521948
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aL = 16
	q = b + aL
	bW = m.G0
	e = bW - aL
	m.G0 = e
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aM&33554432 != 0 {
		goto r
	}
	if aM&67108864 != 0 {
		goto s
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(n) < 10 {
		N = 3
		O = n
		goto t
	}
	aN = 1
	bX = m.G1
	aO = 100
	aP = base.I32_div_u_s(n, aO)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+489912+(n-aP*aO)&255<<(uint(aN)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bY)
	N = aN
	O = aP
t:
	if n == 0 {
		goto u
	}
	if O == 0 {
		P = N
		goto v
	}
u:
	aQ = N + -1
	bZ = m.G1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+489912+O<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aQ))) = uint8(b0)
	P = aQ
v:
	aR = 1
	b1 = Fn789(m, q, aR, aR, 0, e+11+P, P^3)
	a = m.M
	W = b1
e:
	m.G0 = e + 16
	if W == 0 {
		goto w
	}
	j = 1
b:
	a6 = aJ + -1
	if a6 != 0 {
		aI = j
		g = g + 1
		aJ = a6
		goto p
	}
	ah = j
	goto c
j:
	bD = m.G0
	d = bD - 16
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay&33554432 != 0 {
		goto x
	}
	if ay&67108864 != 0 {
		goto y
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l) < 10 {
		C = 3
		D = l
		goto z
	}
	az = 1
	bE = m.G1
	aA = 100
	aB = base.I32_div_u_s(l, aA)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+489912+(l-aB*aA)&255<<(uint(az)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bF)
	C = az
	D = aB
z:
	if l == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aC = C + -1
	bG = m.G1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aC))) = uint8(bH)
	E = aC
B:
	aD = 1
	bI = Fn789(m, l1, aD, aD, 0, d+11+E, E^3)
	a = m.M
	L = bI
f:
	m.G0 = d + 16
	i = L
	goto a
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = 3
	z = bt
C:
	bu = m.G1
	aw = 15
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+86023+z&aw))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+y+-2))) = uint8(bv)
	A = y + -1
	ax = int32(uint32(z)>>4) & aw
	if ax != 0 {
		y = A
		z = ax
		goto C
	}
	bw = m.G1
	bx = Fn789(m, p, 1, bw+476457, 2, c+14+A+-1, 3-A)
	a = m.M
	B = bx
	goto d
k:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = 3
	w = bo
D:
	bp = m.G1
	au = 15
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+477204+w&au))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+v+-2))) = uint8(bq)
	x = v + -1
	av = int32(uint32(w)>>4) & au
	if av != 0 {
		v = x
		w = av
		goto D
	}
	br = m.G1
	bs = Fn789(m, p, 1, br+476457, 2, c+9+x+-1, 3-x)
	a = m.M
	B = bs
	goto d
y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	I = 3
	J = bO
E:
	bP = m.G1
	aG = 15
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+86023+J&aG))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bQ)
	K = I + -1
	aH = int32(uint32(J)>>4) & aG
	if aH != 0 {
		I = K
		J = aH
		goto E
	}
	bR = m.G1
	bS = Fn789(m, l1, 1, bR+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bS
	goto f
x:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = 3
	G = bJ
F:
	bK = m.G1
	aE = 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+477204+G&aE))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bL)
	H = F + -1
	aF = int32(uint32(G)>>4) & aE
	if aF != 0 {
		F = H
		G = aF
		goto F
	}
	bM = m.G1
	bN = Fn789(m, l1, 1, bM+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bN
	goto f
w:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, cy, cx+75299, 2)
	a = m.M
	j = cB
	goto b
q:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, cd, cc+208740, 2)
	a = m.M
	if cg != 0 {
		j = 1
		goto b
	}
	ch = m.G0
	f = ch - 16
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW&33554432 != 0 {
		goto G
	}
	if aW&67108864 != 0 {
		goto H
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 10 {
		X = 3
		Y = o
		goto I
	}
	aX = 1
	ci = m.G1
	aY = 100
	aZ = base.I32_div_u_s(o, aY)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci+489912+(o-aZ*aY)&255<<(uint(aX)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cj)
	X = aX
	Y = aZ
I:
	if o == 0 {
		goto J
	}
	if Y == 0 {
		Z = X
		goto K
	}
J:
	a0 = X + -1
	ck = m.G1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+489912+Y<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a0))) = uint8(cl)
	Z = a0
K:
	a1 = 1
	cm = Fn789(m, l1, a1, a1, 0, f+11+Z, Z^3)
	a = m.M
	ag = cm
g:
	m.G0 = f + 16
	j = ag
	goto b
s:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = 3
	U = b7
L:
	b8 = m.G1
	aU = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+86023+U&aU))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+T+-2))) = uint8(b9)
	V = T + -1
	aV = int32(uint32(U)>>4) & aU
	if aV != 0 {
		T = V
		U = aV
		goto L
	}
	ca = m.G1
	cb = Fn789(m, q, 1, ca+476457, 2, e+14+V+-1, 3-V)
	a = m.M
	W = cb
	goto e
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = 3
	R = b2
M:
	b3 = m.G1
	aS = 15
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+477204+R&aS))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+Q+-2))) = uint8(b4)
	S = Q + -1
	aT = int32(uint32(R)>>4) & aS
	if aT != 0 {
		Q = S
		R = aT
		goto M
	}
	b5 = m.G1
	b6 = Fn789(m, q, 1, b5+476457, 2, e+9+S+-1, 3-S)
	a = m.M
	W = b6
	goto e
H:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = 3
	ae = cs
N:
	ct = m.G1
	a4 = 15
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+86023+ae&a4))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ad+-2))) = uint8(cu)
	af = ad + -1
	a5 = int32(uint32(ae)>>4) & a4
	if a5 != 0 {
		ad = af
		ae = a5
		goto N
	}
	cv = m.G1
	cw = Fn789(m, l1, 1, cv+476457, 2, f+14+af+-1, 3-af)
	a = m.M
	ag = cw
	goto g
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = 3
	ab = cn
O:
	co = m.G1
	a2 = 15
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+477204+ab&a2))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+aa+-2))) = uint8(cp)
	ac = aa + -1
	a3 = int32(uint32(ab)>>4) & a2
	if a3 != 0 {
		aa = ac
		ab = a3
		goto O
	}
	cq = m.G1
	cr = Fn789(m, l1, 1, cq+476457, 2, f+9+ac+-1, 3-ac)
	a = m.M
	ag = cr
	goto g
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, f, r, g, s, t, u, i, v, w, j, x, y, z, A int32
	var k, B, C, D, E, F, G, H, I, c, e, l, n, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, d, o, h, Z int32
	var aa, ab, ac, ad, p int32
	var ae, af, ag, ah int64
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, r+476492, 1)
	a = m.M
	if f != 0 {
		if i != 0 {
			c = 1
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if v&128 == 0 {
				I = Fn3724(m, g, l1)
				a = m.M
				c = I
			} else {
				w = m.G1
				j = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+209068, j)
				a = m.M
				if A != 0 {
					c = j
				} else {
					ae = *(*int64)(unsafe.Add(a, uint32(l1)))
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
					*(*int64)(unsafe.Add(a, uint32(b))) = ae
					B = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 521948
					af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					C = Fn3724(m, g, b+16)
					a = m.M
					if C != 0 {
						c = k
					} else {
						D = m.G1
						E = *(*int32)(unsafe.Add(a, uint32(b)+16))
						F = *(*int32)(unsafe.Add(a, uint32(b)+20))
						G = *(*int32)(unsafe.Add(a, uint32(F)+12))
						H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+75299, 2)
						a = m.M
						c = H
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 2
			l = f<<1 + -2
			n = c
			for {
				if n&1 == 0 {
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if J&128 == 0 {
						O = m.G1
						P = *(*int32)(unsafe.Add(a, uint32(l1)))
						Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
						S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, O+208740, 2)
						a = m.M
						if S != 0 {
							d = 1
						} else {
							T = Fn3724(m, e, l1)
							a = m.M
							d = T
						}
					} else {
						ag = *(*int64)(unsafe.Add(a, uint32(l1)))
						K = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(K)
						*(*int64)(unsafe.Add(a, uint32(b))) = ag
						L = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 521948
						ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						N = Fn3724(m, e, b+16)
						a = m.M
						if N == 0 {
							U = m.G1
							V = *(*int32)(unsafe.Add(a, uint32(b)+16))
							W = *(*int32)(unsafe.Add(a, uint32(b)+20))
							X = *(*int32)(unsafe.Add(a, uint32(W)+12))
							Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75299, 2)
							a = m.M
							d = Y
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				o = l + -2
				if o != 0 {
					e = e + 2
					l = o
					n = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = i
	}
	if h != 0 {
		p = 1
	} else {
		Z = m.G1
		aa = *(*int32)(unsafe.Add(a, uint32(l1)))
		ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, Z+476493, 1)
		a = m.M
		p = ad
	}
	m.G0 = b + 32
	return p
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, a9, r, h, ba, bb, bc, ai, bd, be, aj, ak, al, bf, bg int32
	var am, bh, an, p, bi, c, ao, k, ap, bj, aq, ar, bk, s, t, as int32
	var bl, bm, u, at, bn, bo, v, w, bp, au, bq, x, av, br, bs, bt int32
	var y, z, bu, aw, bv, A, ax, bw, bx, B, by, bz, bA, bB, bC, bD int32
	var d, ay, l, az, bE, aA, aB, bF, C, D, aC, bG, bH, E, aD, bI int32
	var bJ, F, G, bK, aE, bL, H, aF, bM, bN, bO, I, J, bP, aG, bQ int32
	var K, aH, bR, bS, L, i, aI, g, aJ, aK, bT, bU, bV, aL, q, bW int32
	var e, aM, n, aN, bX, aO, aP, bY, N, O, aQ, bZ, b0, P, aR, b1 int32
	var b2, Q, R, b3, aS, b4, S, aT, b5, b6, b7, T, U, b8, aU, b9 int32
	var V, aV, ca, cb, W, cc, cd, ce, cf, cg, ch, f, aW, o, aX, ci int32
	var aY, aZ, cj, X, Y, a0, ck, cl, Z, a1, cm, cn, aa, ab, co, a2 int32
	var cp, ac, a3, cq, cr, cs, ad, ae, ct, a4, cu, af, a5, cv, cw, ag int32
	var cx, cy, cz, cA, cB, j, a6, ah, cC, cD, cE, cF, cG, a7 int32
	var cH, cI, cJ int64
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	a9 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, a9+476492, 1)
	a = m.M
	if r != 0 {
		goto h
	}
	ah = ai
c:
	if ah != 0 {
		a7 = 1
		goto i
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, cD, cC+476493, 1)
	a = m.M
	a7 = cG
i:
	m.G0 = b + 32
	return a7
h:
	if ai != 0 {
		i = 1
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bd&128 == 0 {
		goto j
	}
	be = m.G1
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ak, be+209068, aj)
	a = m.M
	if bg != 0 {
		i = aj
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 521948
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	an = 16
	p = b + an
	bi = m.G0
	c = bi - an
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao&33554432 != 0 {
		goto k
	}
	if ao&67108864 != 0 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(k) < 10 {
		s = 3
		t = k
		goto m
	}
	ap = 1
	bj = m.G1
	aq = 100
	ar = base.I32_div_u_s(k, aq)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+489912+(k-ar*aq)&255<<(uint(ap)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	s = ap
	t = ar
m:
	if k == 0 {
		goto n
	}
	if t == 0 {
		u = s
		goto o
	}
n:
	as = s + -1
	bl = m.G1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+489912+t<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+as))) = uint8(bm)
	u = as
o:
	at = 1
	bn = Fn789(m, p, at, at, 0, c+11+u, u^3)
	a = m.M
	B = bn
d:
	m.G0 = c + 16
	if B != 0 {
		i = am
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, bz, by+75299, 2)
	a = m.M
	i = bC
a:
	if r == 1 {
		ah = i
		goto c
	}
	aI = i
	g = h + 1
	aJ = r + -1
p:
	aK = 1
	if aI&aK != 0 {
		j = aK
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bT&128 == 0 {
		goto q
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + 521948
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aL = 16
	q = b + aL
	bW = m.G0
	e = bW - aL
	m.G0 = e
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aM&33554432 != 0 {
		goto r
	}
	if aM&67108864 != 0 {
		goto s
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(n) < 10 {
		N = 3
		O = n
		goto t
	}
	aN = 1
	bX = m.G1
	aO = 100
	aP = base.I32_div_u_s(n, aO)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+489912+(n-aP*aO)&255<<(uint(aN)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bY)
	N = aN
	O = aP
t:
	if n == 0 {
		goto u
	}
	if O == 0 {
		P = N
		goto v
	}
u:
	aQ = N + -1
	bZ = m.G1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+489912+O<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aQ))) = uint8(b0)
	P = aQ
v:
	aR = 1
	b1 = Fn789(m, q, aR, aR, 0, e+11+P, P^3)
	a = m.M
	W = b1
e:
	m.G0 = e + 16
	if W == 0 {
		goto w
	}
	j = 1
b:
	a6 = aJ + -1
	if a6 != 0 {
		aI = j
		g = g + 1
		aJ = a6
		goto p
	}
	ah = j
	goto c
j:
	bD = m.G0
	d = bD - 16
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay&33554432 != 0 {
		goto x
	}
	if ay&67108864 != 0 {
		goto y
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l) < 10 {
		C = 3
		D = l
		goto z
	}
	az = 1
	bE = m.G1
	aA = 100
	aB = base.I32_div_u_s(l, aA)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+489912+(l-aB*aA)&255<<(uint(az)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bF)
	C = az
	D = aB
z:
	if l == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aC = C + -1
	bG = m.G1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+489912+D<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aC))) = uint8(bH)
	E = aC
B:
	aD = 1
	bI = Fn789(m, l1, aD, aD, 0, d+11+E, E^3)
	a = m.M
	L = bI
f:
	m.G0 = d + 16
	i = L
	goto a
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = 3
	z = bt
C:
	bu = m.G1
	aw = 15
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+86023+z&aw))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+y+-2))) = uint8(bv)
	A = y + -1
	ax = int32(uint32(z)>>4) & aw
	if ax != 0 {
		y = A
		z = ax
		goto C
	}
	bw = m.G1
	bx = Fn789(m, p, 1, bw+476457, 2, c+14+A+-1, 3-A)
	a = m.M
	B = bx
	goto d
k:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = 3
	w = bo
D:
	bp = m.G1
	au = 15
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+477204+w&au))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+v+-2))) = uint8(bq)
	x = v + -1
	av = int32(uint32(w)>>4) & au
	if av != 0 {
		v = x
		w = av
		goto D
	}
	br = m.G1
	bs = Fn789(m, p, 1, br+476457, 2, c+9+x+-1, 3-x)
	a = m.M
	B = bs
	goto d
y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	I = 3
	J = bO
E:
	bP = m.G1
	aG = 15
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+86023+J&aG))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bQ)
	K = I + -1
	aH = int32(uint32(J)>>4) & aG
	if aH != 0 {
		I = K
		J = aH
		goto E
	}
	bR = m.G1
	bS = Fn789(m, l1, 1, bR+476457, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bS
	goto f
x:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = 3
	G = bJ
F:
	bK = m.G1
	aE = 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+477204+G&aE))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bL)
	H = F + -1
	aF = int32(uint32(G)>>4) & aE
	if aF != 0 {
		F = H
		G = aF
		goto F
	}
	bM = m.G1
	bN = Fn789(m, l1, 1, bM+476457, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bN
	goto f
w:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, cy, cx+75299, 2)
	a = m.M
	j = cB
	goto b
q:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, cd, cc+208740, 2)
	a = m.M
	if cg != 0 {
		j = 1
		goto b
	}
	ch = m.G0
	f = ch - 16
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW&33554432 != 0 {
		goto G
	}
	if aW&67108864 != 0 {
		goto H
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 10 {
		X = 3
		Y = o
		goto I
	}
	aX = 1
	ci = m.G1
	aY = 100
	aZ = base.I32_div_u_s(o, aY)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci+489912+(o-aZ*aY)&255<<(uint(aX)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cj)
	X = aX
	Y = aZ
I:
	if o == 0 {
		goto J
	}
	if Y == 0 {
		Z = X
		goto K
	}
J:
	a0 = X + -1
	ck = m.G1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+489912+Y<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a0))) = uint8(cl)
	Z = a0
K:
	a1 = 1
	cm = Fn789(m, l1, a1, a1, 0, f+11+Z, Z^3)
	a = m.M
	ag = cm
g:
	m.G0 = f + 16
	j = ag
	goto b
s:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = 3
	U = b7
L:
	b8 = m.G1
	aU = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+86023+U&aU))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+T+-2))) = uint8(b9)
	V = T + -1
	aV = int32(uint32(U)>>4) & aU
	if aV != 0 {
		T = V
		U = aV
		goto L
	}
	ca = m.G1
	cb = Fn789(m, q, 1, ca+476457, 2, e+14+V+-1, 3-V)
	a = m.M
	W = cb
	goto e
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = 3
	R = b2
M:
	b3 = m.G1
	aS = 15
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+477204+R&aS))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+Q+-2))) = uint8(b4)
	S = Q + -1
	aT = int32(uint32(R)>>4) & aS
	if aT != 0 {
		Q = S
		R = aT
		goto M
	}
	b5 = m.G1
	b6 = Fn789(m, q, 1, b5+476457, 2, e+9+S+-1, 3-S)
	a = m.M
	W = b6
	goto e
H:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = 3
	ae = cs
N:
	ct = m.G1
	a4 = 15
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+86023+ae&a4))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ad+-2))) = uint8(cu)
	af = ad + -1
	a5 = int32(uint32(ae)>>4) & a4
	if a5 != 0 {
		ad = af
		ae = a5
		goto N
	}
	cv = m.G1
	cw = Fn789(m, l1, 1, cv+476457, 2, f+14+af+-1, 3-af)
	a = m.M
	ag = cw
	goto g
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = 3
	ab = cn
O:
	co = m.G1
	a2 = 15
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+477204+ab&a2))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+aa+-2))) = uint8(cp)
	ac = aa + -1
	a3 = int32(uint32(ab)>>4) & a2
	if a3 != 0 {
		aa = ac
		ab = a3
		goto O
	}
	cq = m.G1
	cr = Fn789(m, l1, 1, cq+476457, 2, f+9+ac+-1, 3-ac)
	a = m.M
	ag = cr
	goto g
}
func Fn3812(m *base.Module, l0 int32) {
	a := m.M
	var l, L, b, r, f, s, t, e, n, g, N, O, P, u, Q, R int32
	var h, v, d, w, S, T, U, V, W, x, i, y, o, j, X, z int32
	var A, Y, p, B, q, C, Z, D, E, F, k, G, aa, ab, H, ac int32
	var ad, ae, af, ag, I, c, ah, ai int32
	var J, aj, ak, K int64
	l = 0
	L = m.G0
	b = L - 64
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	J = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == l {
		j = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 0
	e = t
	n = t
c:
	g = s + n
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = *(*int32)(unsafe.Add(a, uint32(g+8)))
	P = Fn3813(m, b+52, N, O)
	a = m.M
	if P == 0 {
		goto d
	}
	u = n + 16
	if f<<4 != u {
		e = e + 1
		n = u
		goto c
	}
	j = f
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = z
	B = A << 2
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(j) <= uint32(q) {
		goto g
	}
	C = 4
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+q<<(uint(C)%32))+12)) = uint8(Z)
	D = B + -4
	if D != 0 {
		p = p + C
		B = D
		goto f
	}
e:
	if X == 0 {
		goto h
	}
	m.Env.Free(m, z)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto i
	}
	k = E
	G = F
j:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	m.Env.Free(m, ab)
	a = m.M
k:
	H = G + -1
	if H != 0 {
		k = k + 12
		G = H
		goto j
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto l
	}
	m.Env.Free(m, E)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, ae)
	a = m.M
m:
	m.G0 = b + 64
	return
d:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.Env.Free(m, R)
	a = m.M
n:
	if uint32(f) <= uint32(e+1) {
		o = e
		goto o
	}
	h = e
	v = e ^ -1 + f
	d = g + 16
p:
	w = d + 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = Fn3813(m, b+52, S, T)
	a = m.M
	if U != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V == 0 {
		i = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.Free(m, W)
	a = m.M
	i = h
b:
	y = v + -1
	if y != 0 {
		h = i
		v = y
		d = d + 16
		goto p
	}
	o = i
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	j = o
	goto a
q:
	x = s + h<<4
	aj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ak
	i = h + 1
	goto b
g:
	af = m.G1
	ag = m.G0
	I = 32
	c = ag - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	ah = m.G2
	K = base.I64_extend_i32_u(ah+I) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K | base.I64_extend_i32_u(c+12)
	ai = m.G1
	Fn217(m, ai+1375, c+16, af+571956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, d, j, K, x, q, L, y, N, f, e, g, n, c, O int32
	var o, P, h, r, z, A, Q, B, C, s, t, R, S, T, U, V int32
	var W, X, Y, D, Z, aa, ab, ac, ad, ae, af, p, ag, i, u, E int32
	var F, ah, G, H, v, w, ai, aj, ak, al, am, I, an, ao, ap, aq int32
	var k, l int32
	J = m.G0
	b = J - 32
	m.G0 = b
	if l4 != l5 {
		goto j
	}
	g = -1
	n = l4
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2&255 != 2 {
		goto k
	}
	switch base.I32_rotl(g+1, int32(30)) {
	case 0, 12:
		goto d
	default:
	case 9, 16:
		k = l4
		l = l5
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != c {
		goto e
	}
	o = 1
	P = m.G0
	h = P - 16
	m.G0 = h
	r = o + c
	if uint32(o) <= uint32(r) {
		goto l
	}
	z = 0
	Fn257(m, z, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = l4
m:
	j = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if j <= -1 {
		goto n
	}
	f = j & 255
	e = d + 1
c:
	if 13 < uint32(f) {
		g = f
		n = e
		goto b
	}
	if int32(1)<<(uint(f)%32)&9728 == 0 {
		g = f
		n = e
		goto b
	}
	if e != l5 {
		d = e
		goto m
	}
	g = -1
	n = e
	goto b
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = K & 63
	q = j & 31
	if !(4294967263 < uint32(j)) {
		f = q<<6 | x
		e = d + 2
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	y = x<<6 | L&63
	if !(4294967280 <= uint32(j)) {
		f = y | q<<12
		e = d + 3
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	f = y<<6 | N&63 | q<<18&1835008
	e = d + 4
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	m.G0 = b + 32
	return
k:
	if g != 92 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.T0[aa].(func(*base.Module, int32, int32))(m, D, 0)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+c+-1))))
	if ac != 47 {
		goto g
	}
	Fn3927(m, b+24, l1, l2, l3, c, l4, l5)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = ae
	l = ad
	goto a
d:
	Fn3914(m, b, l1, c, l4, l5)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Y
	l = X
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = 47
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(W)
	goto d
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 8
	C = A << 1
	if uint32(r) < uint32(C) {
		goto o
	}
	s = r
p:
	if uint32(s) < uint32(B) {
		goto q
	}
	t = s
r:
	Fn3910(m, h+4, A, Q, t, o, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if R != 1 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = C
	goto p
q:
	t = B
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	m.G0 = h + 16
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != c {
		goto h
	}
	p = 1
	ag = m.G0
	i = ag - 16
	m.G0 = i
	u = p + c
	if uint32(p) <= uint32(u) {
		goto t
	}
	E = 0
	Fn257(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(I)
	if g == I {
		goto i
	}
	if g == 92 {
		goto i
	}
	Fn3927(m, b+8, l1, l2, l3, c, l4, l5)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = ao
	l = an
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = 8
	H = F << 1
	if uint32(u) < uint32(H) {
		goto u
	}
	v = u
v:
	if uint32(v) < uint32(G) {
		goto w
	}
	w = v
x:
	Fn3910(m, i+4, F, ah, w, p, p)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ai != 1 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = H
	goto v
w:
	w = G
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	m.G0 = i + 16
	goto h
i:
	Fn3927(m, b+16, l1, l2, l3, c, n, l5)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = aq
	l = ap
	goto a
}
