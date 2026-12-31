//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p50"
	"unsafe"
)

func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, c, t, g, Q, k, R, l, u, v, d, w, S, T int32
	var U, n, V, o, x, h, y, W, p, z, q, A, X, r, B, Y int32
	var Z, aa, i, C, ab, ac, D, E, F, G, e, j, H, I, J, K int32
	var L, s, ad, f, ae, N, af, ag int32
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = P
a:
	t = c & 3
g:
	if t == 3 {
		goto g
	}
	switch t {
	default:
	case 1:
		goto h
	case 2:
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == c {
		goto i
	}
	C = i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	if i != c {
		c = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto k
	}
	E = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = D & 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F != 1 {
		goto m
	}
	G = D + -1
	if G == 0 {
		goto c
	}
	e = G
n:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if j == H {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + -1
	if K != J {
		goto p
	}
	Fn3019(m, j)
	a = m.M
p:
	if I != 0 {
		e = I
		goto n
	}
c:
	m.G0 = b + 16
	return
o:
	af = m.G1
	ag = m.G1
	Fn296(m, ag+76155, 43, af+525148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	L = 0
	s = m.G1
	ad = m.G0
	f = ad - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + 461716
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 4
	ae = m.G1
	N = ae + 521628
	Fn781(m, L, f+8, N, f+12, N, L, s, s+525164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = c
q:
	Q = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if 2 < uint32(k) {
		goto r
	}
	R = Fn3018(m, k)
	a = m.M
	v = R
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == g {
		goto t
	}
	w = d
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g & -4
	if d != g {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if T != 0 {
		goto w
	}
x:
	U = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	if 2 < uint32(n) {
		goto y
	}
	V = Fn3018(m, n)
	a = m.M
	h = V
z:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y + -1
	if y != 1 {
		goto A
	}
	Fn3019(m, h)
	a = m.M
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if W == 0 {
		goto x
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + -1
	if z == 1 {
		goto d
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aa
	goto a
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3019(m, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Z
	goto a
B:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + -1
	if B != 1 {
		goto b
	}
	goto d
v:
	if d&3 != 1 {
		goto B
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + -1
	if A != 1 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3019(m, X)
	a = m.M
e:
	g = d
	goto q
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = k + -8
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	if u <= -1 {
		goto f
	}
	v = l
	goto s
t:
	w = b + 4 | 1
	goto u
y:
	o = n + -8
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	if x <= -1 {
		goto f
	}
	h = o
	goto z
i:
	C = c + 1
	goto j
k:
	E = 2
	goto l
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, j, o, G, H, p, q, e, I, J, K, r, L, s int32
	var g, N, t, u, O, P, Q, v, R, c, S, T, U, V, h, W int32
	var X, Y, w, i, k, x, Z, f, aa, y, ab, ac, ad, z, A, ae int32
	var af, l, ag, B, n, C, D, ah, d, ai, aj int32
	var ak int64
	E = m.G0
	b = E - 128
	m.G0 = b
	F = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	if j <= -1 {
		goto b
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))) = j + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))))
	if G == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	H = m.G1
	Fn249(m, b+16, H+499652, l1, l2, l3, b, 2)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ak == 1 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == p {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&32 != 0 {
		goto f
	}
	K = m.G14
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r {
		goto g
	}
	L = m.G14
	*(*int32)(unsafe.Add(a, uint32(L))) = r + 1
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
h:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto i
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(t)
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u + 526372
	Fn265(m, b+64, u+52891, 11, b+96)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = O
	i = Q
	k = P
j:
	if w != 1 {
		goto k
	}
	if k != 0 {
		goto l
	}
	m.Env.PyErr_SetRaisedException(m, i)
	a = m.M
m:
	z = 0
n:
	A = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1]))) = ae + -1
	m.G0 = b + 128
	return z
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = m.G1
	Fn167(m, aj+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G1
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 202213
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = m.G0
	l = af - 16
	m.G0 = l
	if j != -1 {
		goto p
	}
	ag = m.G2
	B = 8
	n = m.G1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ag+B)<<32 | base.I64_extend_i32_u(n+525684)
	Fn217(m, n+3861, l+B, n+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = Y
	i = W
	k = X
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn266(m, b+16, q, b+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	z = h
	goto n
e:
	v = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 202213
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn190(m, k, ac, ad)
	a = m.M
	goto m
k:
	x = m.G1
	Z = m.G0
	f = Z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 205095
	aa = m.G2
	y = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(aa+y)<<32 | base.I64_extend_i32_u(f)
	ab = m.G1
	Fn217(m, ab+3861, f+y, x+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = m.G1
	Fn217(m, C+205296, 125, C+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, f, B, C, D, E, F, g, n, G, o, c, H, I, d int32
	var i, p, J, K, L, q, r, N, O, e, j, s, P, Q, R, t int32
	var u, k, v, S, T, l, w, x, h, U, y, V int32
	var z, W, X, Y, Z, aa, ab, ac int64
	A = m.G0
	b = A - 64
	m.G0 = b
	z = m.Env.PyLong_AsLongLong(m, l1)
	a = m.M
	if z != -1 {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto c
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if D == 2 {
		goto f
	}
	Fn187(m, b+63)
	a = m.M
f:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if C == F {
		goto g
	}
	g = b + 24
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
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Z
	m.G0 = c + o
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if I == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto i
	}
	m.T0[p].(func(*base.Module, int32))(m, i)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J == 0 {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
a:
	Fn444(m, b+16, l1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N != 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 64
	return
k:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto m
	}
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P == 0 {
		goto b
	}
	m.Env.Free(m, j)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	S = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(S+44)<<32 | base.I64_extend_i32_u(b)
	T = m.G1
	Fn214(m, b+4, T+748, b+16)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	ac = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V + 492944
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	if !(0 < L) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
l:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	if !(0 < R) {
		Fn224(m, e)
		a = m.M
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, p, g, F, G, H, I, J, h, q, K, r, c, L, i int32
	var e, s, t, j, N, O, P, Q, R, k, u, S, v, d, T, U int32
	var w, V, n, x, y, z, A, l, B, C, f, D, o, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao int64
	E = m.G0
	b = E - 96
	m.G0 = b
	p = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if p != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto e
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	if H == 2 {
		goto f
	}
	Fn187(m, b+95)
	a = m.M
f:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if G == J {
		goto g
	}
	h = b + 56
	q = 0
	K = m.G0
	r = 48
	c = K - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	m.G0 = c + r
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = b + 56
	ab = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn437(m, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
i:
	t = m.Env.PyType_GetQualName(m, e)
	a = m.M
	if t != 0 {
		goto j
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if P == 2 {
		goto l
	}
	Fn187(m, b+95)
	a = m.M
l:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if O == R {
		goto m
	}
	k = b + 56
	u = 0
	S = m.G0
	v = 48
	d = S - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(u)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(T)
	Fn3039(m, d+36, d+47)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ai
	m.G0 = d + v
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	l = b + 56
	aj = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn437(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	f = m.Env.Malloc(m, int32(20))
	a = m.M
	if f == 0 {
		goto o
	}
	D = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	o = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	an = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(f))) = ao
a:
	m.G0 = b + 96
	return
o:
	Fn194(m, 1, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, b+56)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
k:
	Fn189(m, b+56)
	a = m.M
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	U = m.G2
	w = 44
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(U+w)<<32 | base.I64_extend_i32_u(b+w)
	V = m.G1
	Fn214(m, l0, V+30804, b+48)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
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
}
func Fn381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, g, f, K, L, N, i, n, o int32
	var h, p, q, O, r, P, s, Q, j, R, c, t, u, S, k, T int32
	var d, v, w, U, l, V, e, x, y, W, z int32
	var X, Y, Z, aa, A, ab, ac, ad, ae, B, af, ag, ah, ai, C int64
	D = m.G0
	b = D - 80
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn447(m, b+8)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if E == H {
		goto d
	}
	Fn447(m, b+8)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
	if f == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	K = Fn337(m, l1)
	a = m.M
	if K != 0 {
		goto f
	}
	Fn447(m, b+8)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 1 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
i:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526372
	z = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 80
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	z = 0
	goto k
j:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	l = m.G1
	V = m.G0
	e = V - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 205864
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + 525444
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 48
	x = m.G2
	C = 32
	y = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(x+28)<<(uint(C)%64) | base.I64_extend_i32_u(e+y)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(x+y)<<(uint(C)%64) | base.I64_extend_i32_u(e)
	W = m.G1
	Fn217(m, W+3518, e+16, l+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	k = m.G1
	T = m.G0
	d = T - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 205864
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	v = m.G2
	B = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(v+28)<<(uint(B)%64) | base.I64_extend_i32_u(d+w)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(v+w)<<(uint(B)%64) | base.I64_extend_i32_u(d)
	U = m.G1
	Fn217(m, U+3518, d+16, k+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	j = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	t = m.G2
	A = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(A)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(A)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, j+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
l:
	Q = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(Q)
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
m:
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(P)
	goto b
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, f, e, p, q, r, j, k, l, n, s, t, g, d, u int32
	var v, h, G, H, I, J, K, i, w, L, x, c, N, O, y, P int32
	var o, z, A, B, C, D, E, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	F = m.G0
	b = F - 96
	m.G0 = b
	f = m.Env.PyObject_Str(m, l1)
	a = m.M
	if f == 0 {
		goto e
	}
	Fn423(m, b+48, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q == -1 {
		goto f
	}
	k = e
	l = q
	n = p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 96
	return
g:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = b + 56
	Fn239(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn437(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
i:
	v = m.Env.PyType_GetQualName(m, d)
	a = m.M
	if v != 0 {
		goto j
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto k
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if I == 2 {
		goto l
	}
	Fn187(m, b+95)
	a = m.M
l:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if H == K {
		goto g
	}
	i = b + 56
	w = 0
	L = m.G0
	x = 48
	c = L - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = Y
	m.G0 = c + x
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn437(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q + 54628
	goto a
f:
	if e == 0 {
		r = 0
		k = r
		l = r
		n = 1
		goto b
	}
	j = m.Env.Malloc(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, j, p, e)
n:
	k = e
	l = e
	n = j
	goto b
k:
	Fn189(m, b+56)
	a = m.M
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	O = m.G2
	y = 44
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(O+y)<<32 | base.I64_extend_i32_u(b+y)
	P = m.G1
	Fn214(m, l0, P+30776, b+48)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if A != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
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
}
func Fn419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, d, I, k, r, g, s, h, l, t, n, u, v, J int32
	var K, L, N, f, o, w, O, P, Q, x, y, R, z, S, i, A int32
	var T, U, B, e, V, j, p, C, q, W, c, D, E, X int32
	var Y, Z, F int64
	G = m.G0
	b = G - 80
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch H {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 178956971 <= uint32(d) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = d * 12
	if k != 0 {
		goto g
	}
	g = 4
	s = 0
h:
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
j:
	if s == 0 {
		goto b
	}
	m.Env.Free(m, g)
	a = m.M
b:
	m.G0 = b + 80
	return
k:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = m.G1
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	D = m.G2
	F = 32
	E = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(D+28)<<(uint(F)%64) | base.I64_extend_i32_u(c+E)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(D+E)<<(uint(F)%64) | base.I64_extend_i32_u(c)
	X = m.G1
	Fn217(m, X+3518, c+16, q+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = m.G1
	Fn217(m, C+201954, 35, C+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto n
	}
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
g:
	r = m.Env.Malloc(m, k)
	a = m.M
	if r == 0 {
		goto m
	}
	g = r
	s = d
	goto h
i:
	h = g
	l = I
	t = d
o:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
p:
	v = b + 16
	Fn434(m, v, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 48
	K = Fn435(m, v, b+60)
	a = m.M
	if K != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto r
	}
	m.T0[w].(func(*base.Module, int32))(m, o)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = Z
	z = t + -1
	if z != 0 {
		h = h + 12
		l = l + 4
		t = z
		goto o
	}
	S = m.G1
	Fn416(m, l0, g, d, S+208868, 1)
	a = m.M
	i = g
	A = d
s:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.Env.Free(m, U)
	a = m.M
t:
	B = A + -1
	if B != 0 {
		i = i + 12
		A = B
		goto s
	}
	goto j
q:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	if !(0 < Q) {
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
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = m.Env.Malloc(m, e)
	a = m.M
	if j == 0 {
		goto k
	}
	if e == 0 {
		p = j
		goto c
	}
	base.MemoryCopy(m, j, V, e)
	p = j
	goto c
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, F, b, e, G, H, I, J, K, L, h, g, q, N, f, O int32
	var i, r, P, Q, R, S, T, s, t, j, u, v, w, x, U, k int32
	var V, c, y, z, W, l, X, d, A, B, Y, Z, n, o, aa, ab int32
	var ac, ad, ae, C int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, D, ap, aq, ar, as, E int64
	p = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn447(m, b+8)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 1 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if G == J {
		goto g
	}
	Fn447(m, b+8)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == 1 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g + 1
	if g == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	Fn810(m, l0, l1, 0)
	a = m.M
i:
	m.G0 = b + 80
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac<<8 | ad<<16 | ae
	C = q
	goto c
d:
	n = 0
	o = p
	goto b
j:
	Z = m.G1
	Fn167(m, Z+525948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	l = m.G1
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 205864
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	A = m.G2
	E = 32
	B = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(A+28)<<(uint(E)%64) | base.I64_extend_i32_u(d+B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(A+B)<<(uint(E)%64) | base.I64_extend_i32_u(d)
	Y = m.G1
	Fn217(m, Y+3518, d+16, l+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	k = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	y = m.G2
	D = 32
	z = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+z)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+z)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	W = m.G1
	Fn217(m, W+3518, c+16, k+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if N == q {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = m.G15
	if f == O {
		goto d
	}
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn811(m, b+8, b+4, 0)
	a = m.M
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != r {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = i
	u = r
	v = R
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	switch u {
	case 0:
		goto n
	default:
	case 2:
		n = 0
		o = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	C = 1
	goto c
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 1 {
		goto o
	}
	s = i
	t = 2
p:
	j = s
	u = t
	v = p
	goto m
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = T
	t = 0
	goto p
n:
	n = 1
	o = j
	goto b
}
func Fn537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, l, x, y, z, A, B, n, o, C, p, e, D, E, F int32
	var G, H, f, q, I, r, c, J, g, s, h, K, L, N, O, P int32
	var i, t, Q, u, d, R, j, v, S, T, U, k int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as int64
	w = m.G0
	b = w - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 43649
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 159
	if x != 2 {
		goto d
	}
	y = m.G1
	n = y + 604416
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyObject_IsInstance(m, o, C)
	a = m.M
	if -1 < p {
		goto f
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	if F == 2 {
		goto h
	}
	Fn187(m, b+159)
	a = m.M
h:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if E == H {
		goto i
	}
	f = b + 80
	q = 0
	I = m.G0
	r = 48
	c = I - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	m.G0 = c + r
j:
	g = b + 80
	Z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
b:
	k = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 160
	return
k:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn408(m, b+16, l1)
	a = m.M
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S != v {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ar
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	k = v
	goto a
c:
	j = b + 120
	al = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto b
n:
	Fn189(m, b+120)
	a = m.M
	goto c
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto b
d:
	z = m.G1
	Fn446(m, b+16, z+604412, b+60)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = B
	goto e
f:
	if p == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	k = 0
	goto a
g:
	Fn189(m, b+80)
	a = m.M
	goto j
p:
	s = m.Env.PyObject_Size(m, o)
	a = m.M
	if -1 < s {
		goto l
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto n
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	if N == 2 {
		goto q
	}
	Fn187(m, b+159)
	a = m.M
q:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	if L == P {
		goto k
	}
	i = b + 120
	t = 0
	Q = m.G0
	u = 48
	d = Q - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(R)
	Fn3039(m, d+36, d+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	m.G0 = d + u
	goto c
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	k = 0
	goto a
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, r, n, f, J, K, L, N, O, g, s, P, t, c, Q int32
	var o, h, i, u, v, R, e, j, S, T, U, V, W, k, w, X int32
	var x, d, Y, y, z, Z, aa, A, B, C, p int32
	var ab, ac, ad, ae, af, ag, ah, ai, q, D, E, l, aj, ak, al, am int64
	var an, ao, ap, aq, F, G, H, ar, as int64
	I = m.G0
	b = I - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = m.Env.PyObject_Hash(m, r)
	a = m.M
	if n != -1 {
		goto f
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto g
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	if L == 2 {
		goto h
	}
	Fn187(m, b+143)
	a = m.M
h:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if K == O {
		goto i
	}
	g = b + 24
	s = 0
	P = m.G0
	t = 48
	c = P - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Q)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	m.G0 = c + t
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	o = b + 32
	ag = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	p = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 144
	return
b:
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+80))
	as = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	p = 1
	goto a
k:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = b + 104
	i = l2 & n
	u = 0
l:
	q = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	D = q ^ base.I64_extend_i32_u(int32(uint32(n)>>25))*72340172838076673
	E = (D ^ -1) & (D + -72340172838076673) & -9187201950435737472
	if E == 0 {
		goto c
	}
	l = E
m:
	v = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(l)))>>3) + i) & l2
	R = *(*int32)(unsafe.Add(a, uint32(l1-v<<4+-4)))
	e = m.Env.PyObject_RichCompare(m, r, R, int32(2))
	a = m.M
	if e != 0 {
		goto n
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto o
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	if U == 2 {
		goto p
	}
	Fn187(m, b+143)
	a = m.M
p:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if T == W {
		goto k
	}
	k = b + 104
	w = 0
	X = m.G0
	x = 48
	d = X - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(w)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(Y)
	Fn3039(m, d+36, d+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = am
	m.G0 = d + x
q:
	an = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	goto b
g:
	Fn189(m, b+24)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	p = 0
	goto a
r:
	C = l1 - v<<4 + -8
	goto d
c:
	A = 0
	if base.B2i32(q&(q<<1)&-9187201950435737472 == 0) == A {
		C = A
		goto d
	}
	B = u + 8
	i = (i + B) & l2
	u = B
	goto l
n:
	Fn602(m, b+56, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if Z != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aa != 0 {
		goto r
	}
	F = (l + -1) & l
	if base.B2i32(F == 0) == 0 {
		l = F
		goto m
	}
	goto c
o:
	Fn189(m, b+104)
	a = m.M
	goto q
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, C, aN, aO, aP, aQ, aR, aS, x, o, aT, aU, aV, U, V int32
	var aW, D, aX, aY, aZ, W, a0, E, p, a1, a2, X, c, g, a3, d int32
	var Y, a4, a5, a6, q, Z, a7, l, a8, F, aa, a9, G, ba, ab, ac int32
	var ad, r, bb, y, ae, bc, z, bd, H, be, I, af, bf, J, bg, ag int32
	var ah, bh, bi, K, s, bj, bk, ai, e, h, bl, f, aj, bm, bn, bo int32
	var t, ak, bp, n, bq, L, al, br, N, bs, am, an, ao, u, bt, A int32
	var ap, bu, B, bv, O, bw, P, aq, bx, Q, by, ar, as, bz, bA, R int32
	var bB, i, at, au, bC, S, bD, j, av, aw, bE, T, bF, k, ax, ay int32
	var bG int32
	var bH, bI, bJ, bK, bL, az, aA, aB, v, aC, aD, aE, aF, w, aG, bM int64
	var bN, bO, bP, aH, bQ, bR, bS, bT, aI, aJ int64
	var aK, aL float64
	_, _ = a7, bp
	aM = m.G0
	b = aM - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn447(m, b+48)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN == aQ {
		goto m
	}
	Fn447(m, b+48)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	Fn473(m, b+8, l2)
	a = m.M
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aT != 1 {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn620(m, b+88, b+48)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
c:
	m.G0 = b + 128
	return
o:
	T = m.G1
	bF = m.G0
	k = bF - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	ax = m.G2
	aJ = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(k+ay)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aJ)%64) | base.I64_extend_i32_u(k)
	bG = m.G1
	Fn217(m, bG+3518, k+16, T+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	S = m.G1
	bD = m.G0
	j = bD - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	av = m.G2
	aI = 32
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(av+28)<<(uint(aI)%64) | base.I64_extend_i32_u(j+aw)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(av+aw)<<(uint(aI)%64) | base.I64_extend_i32_u(j)
	bE = m.G1
	Fn217(m, bE+3518, j+16, S+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	R = m.G1
	bB = m.G0
	i = bB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	at = m.G2
	aH = 32
	au = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(at+28)<<(uint(aH)%64) | base.I64_extend_i32_u(i+au)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(at+au)<<(uint(aH)%64) | base.I64_extend_i32_u(i)
	bC = m.G1
	Fn217(m, bC+3518, i+16, R+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	switch l1 & 255 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	aY = Fn470(m, b+88, b+48)
	a = m.M
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn644(m, l0, l3, W, a0)
	a = m.M
	if aZ == 0 {
		goto c
	}
	m.Env.Free(m, W)
	a = m.M
	goto c
m:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(C)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aV)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C)+13)))
	V = 8
	aW = U<<(uint(V)%32) | int32(uint32(U)>>(uint(V)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aW)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	K = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bj = base.I32_rem_u_s(s, int32(100))
	if bj == 0 {
		goto r
	}
	ai = s & 3
s:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	h = base.B2i32(ai == 0)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch bl + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	default:
	}
	f = h + e + 334
a:
	aD = base.I64_extend_i32_u(s)
	if s != 0 {
		goto D
	}
	aF = 0
E:
	aL = base.F64_convert_i64_s(((aD*365+base.I64_extend_i32_u(f+-1)&65535+aF)*86400 + -62167219200) * 1000)
	bo = m.G0
	t = bo - 32
	m.G0 = t
	w = base.I64_reinterpret_f64(aL)
	aG = w & 9218868437227405312
	if w&4503599627370495 != 0 {
		goto F
	}
	if aG != 9218868437227405312 {
		goto f
	}
	ak = m.G1
	bp = base.B2i32(-1 < w)
	if -1 < w {
		goto G
	}
	n = 9
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) <= uint32(bq-L) {
		N = L
		goto I
	}
	al = 1
	Fn255(m, l3, L, n, al, al)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = br
I:
	if n == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < w {
		goto K
	}
	am = ak + 41899
L:
	base.MemoryCopy(m, bs+N, am, n)
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = t + 32
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = b + 48
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a1 = base.I32_rem_u_s(p, int32(100))
	if a1 == 0 {
		goto M
	}
	X = p & 3
N:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	g = base.B2i32(X == 0)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch a3 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	default:
	}
	d = g + c + 334
b:
	az = base.I64_extend_i32_u(p)
	if p != 0 {
		goto Y
	}
	aB = 0
Z:
	aK = base.F64_convert_i64_s((az*365+base.I64_extend_i32_u(d+-1)&65535+aB)*86400 + -62167219200)
	a6 = m.G0
	q = a6 - 32
	m.G0 = q
	v = base.I64_reinterpret_f64(aK)
	aC = v & 9218868437227405312
	if v&4503599627370495 != 0 {
		goto aa
	}
	if aC != 9218868437227405312 {
		goto h
	}
	Z = m.G1
	a7 = base.B2i32(-1 < v)
	if -1 < v {
		goto ab
	}
	l = 9
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) <= uint32(a8-F) {
		G = F
		goto ad
	}
	aa = 1
	Fn255(m, l3, F, l, aa, aa)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = a9
ad:
	if l == 0 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < v {
		goto af
	}
	ab = Z + 41899
ag:
	base.MemoryCopy(m, ba+G, ab, l)
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = G + l
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = q + 32
	goto c
M:
	a2 = base.I32_rem_u_s(p, int32(400))
	X = a2
	goto N
X:
	d = g + c + 304
	goto b
W:
	d = g + c + 273
	goto b
V:
	d = g + c + 243
	goto b
U:
	d = g + c + 212
	goto b
T:
	d = g + c + 181
	goto b
S:
	d = g + c + 151
	goto b
R:
	d = g + c + 120
	goto b
Q:
	d = g + c + 90
	goto b
P:
	d = g + c + 59
	goto b
O:
	d = c + 31
	goto b
Y:
	aA = az + -1
	Y = base.I32_wrap_i64(aA) & 65535
	a4 = base.I32_div_u_s(Y, int32(100))
	a5 = base.I32_div_u_s(Y, int32(400))
	aB = int64(uint64(aA)>>2) - base.I64_extend_i32_u(a4) + base.I64_extend_i32_u(a5) + 1
	goto Z
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(be-I) {
		J = I
		goto ai
	}
	af = 1
	Fn255(m, l3, I, 3, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bf
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 3
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = bg + J
	ah = m.G1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(bi)
	goto i
h:
	ac = q + 8
	ad = Fn820(m, aK, ac)
	a = m.M
	r = ad - ac
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bb-y) {
		goto aj
	}
	ae = 1
	Fn255(m, l3, y, r, ae, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = bc
ak:
	if r == 0 {
		H = z
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bd+z, q+8, r)
	H = z
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H + r
	goto i
aa:
	if aC == 9218868437227405312 {
		goto ah
	}
	goto h
ab:
	l = 8
	goto ac
af:
	ab = Z + 41908
	goto ag
aj:
	if ad == q+8 {
		H = y
		goto j
	}
	z = y
	goto ak
r:
	bk = base.I32_rem_u_s(s, int32(400))
	ai = bk
	goto s
C:
	f = h + e + 304
	goto a
B:
	f = h + e + 273
	goto a
A:
	f = h + e + 243
	goto a
z:
	f = h + e + 212
	goto a
y:
	f = h + e + 181
	goto a
x:
	f = h + e + 151
	goto a
w:
	f = h + e + 120
	goto a
v:
	f = h + e + 90
	goto a
u:
	f = h + e + 59
	goto a
t:
	f = e + 31
	goto a
D:
	aE = aD + -1
	aj = base.I32_wrap_i64(aE) & 65535
	bm = base.I32_div_u_s(aj, int32(100))
	bn = base.I32_div_u_s(aj, int32(400))
	aF = int64(uint64(aE)>>2) - base.I64_extend_i32_u(bm) + base.I64_extend_i32_u(bn) + 1
	goto E
al:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bw-P) {
		Q = P
		goto am
	}
	aq = 1
	Fn255(m, l3, P, 3, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = bx
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Q + 3
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = by + Q
	as = m.G1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(bA)
	goto g
f:
	an = t + 8
	ao = Fn820(m, aL, an)
	a = m.M
	u = ao - an
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(u) <= uint32(bt-A) {
		goto an
	}
	ap = 1
	Fn255(m, l3, A, u, ap, ap)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bu
ao:
	if u == 0 {
		O = B
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bv+B, t+8, u)
	O = B
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = O + u
	goto g
F:
	if aG == 9218868437227405312 {
		goto al
	}
	goto f
G:
	n = 8
	goto H
K:
	am = ak + 41908
	goto L
an:
	if ao == t+8 {
		O = A
		goto k
	}
	B = A
	goto ao
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var P, b, Q, R, S, T, f, g, U, V, w, W, X, Y, Z, aa int32
	var ab, ac, c, ad, ae, l, h, af, d, n, x, y, ag, z, A, o int32
	var p, ah, ai, aj, ak, al, q, am, an, ao, ap, aq, r, i, ar, e int32
	var s, B, C, as, D, E, t, u, at, au, av, aw, ax, v, ay, az int32
	var aA, aB, j, k, F, G, H, I, J, K, L, N, O int32
	var aC, aD, aE, aF, aG int64
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn542(m, b+8, Q, R, l2, l4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 1 {
		goto k
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn623(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
l:
	O = m.G1
	Fn217(m, O+211140, 81, O+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = m.G15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V&base.B2i32(U == w) != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if Z == 1 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if ad == 1 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != l {
		q = l
		goto g
	}
	h = 1
	af = m.G0
	d = af - 16
	m.G0 = d
	n = h + l
	if uint32(h) <= uint32(n) {
		goto m
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l7)+1)) = uint8(ao)
	Fn644(m, b+8, c, ac, ab)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != -1 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != r {
		v = r
		goto i
	}
	i = 1
	ar = m.G0
	e = ar - 16
	m.G0 = e
	s = i + r
	if uint32(i) <= uint32(s) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 44
	*(*uint8)(unsafe.Add(a, uint32(am+q))) = uint8(an)
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = al
	goto g
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto p
	}
	o = n
q:
	if uint32(o) < uint32(z) {
		goto r
	}
	p = o
s:
	Fn259(m, d+4, y, ag, p, h, h)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != 1 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = A
	goto q
r:
	p = z
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	m.G0 = d + 16
	goto o
j:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Y
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = 58
	*(*uint8)(unsafe.Add(a, uint32(ay+v))) = uint8(az)
	Fn615(m, b+8, aa+8, l3, c, l4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == -1 {
		goto u
	}
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ax
	goto i
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 8
	E = C << 1
	if uint32(s) < uint32(E) {
		goto w
	}
	t = s
x:
	if uint32(t) < uint32(D) {
		goto y
	}
	u = t
z:
	Fn259(m, e+4, C, as, u, i, i)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at != 1 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, au, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = E
	goto x
y:
	u = D
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	m.G0 = e + 16
	goto v
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, C, aN, aO, aP, aQ, aR, aS, x, o, aT, aU, aV, U, V int32
	var aW, D, aX, aY, aZ, W, a0, E, p, a1, a2, X, c, g, a3, d int32
	var Y, a4, a5, a6, q, Z, a7, l, a8, F, aa, a9, G, ba, ab, ac int32
	var ad, r, bb, y, ae, bc, z, bd, H, be, I, af, bf, J, bg, ag int32
	var ah, bh, bi, K, s, bj, bk, ai, e, h, bl, f, aj, bm, bn, bo int32
	var t, ak, bp, n, bq, L, al, br, N, bs, am, an, ao, u, bt, A int32
	var ap, bu, B, bv, O, bw, P, aq, bx, Q, by, ar, as, bz, bA, R int32
	var bB, i, at, au, bC, S, bD, j, av, aw, bE, T, bF, k, ax, ay int32
	var bG int32
	var bH, bI, bJ, bK, bL, az, aA, aB, v, aC, aD, aE, aF, w, aG, bM int64
	var bN, bO, bP, aH, bQ, bR, bS, bT, aI, aJ int64
	var aK, aL float64
	_, _ = a7, bp
	aM = m.G0
	b = aM - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn447(m, b+48)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN == aQ {
		goto m
	}
	Fn447(m, b+48)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	Fn473(m, b+8, l2)
	a = m.M
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aT != 1 {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn620(m, b+88, b+48)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
c:
	m.G0 = b + 128
	return
o:
	T = m.G1
	bF = m.G0
	k = bF - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	ax = m.G2
	aJ = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(k+ay)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aJ)%64) | base.I64_extend_i32_u(k)
	bG = m.G1
	Fn217(m, bG+3518, k+16, T+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	S = m.G1
	bD = m.G0
	j = bD - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	av = m.G2
	aI = 32
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(av+28)<<(uint(aI)%64) | base.I64_extend_i32_u(j+aw)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(av+aw)<<(uint(aI)%64) | base.I64_extend_i32_u(j)
	bE = m.G1
	Fn217(m, bE+3518, j+16, S+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	R = m.G1
	bB = m.G0
	i = bB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	at = m.G2
	aH = 32
	au = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(at+28)<<(uint(aH)%64) | base.I64_extend_i32_u(i+au)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(at+au)<<(uint(aH)%64) | base.I64_extend_i32_u(i)
	bC = m.G1
	Fn217(m, bC+3518, i+16, R+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	switch l1 & 255 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	aY = Fn470(m, b+88, b+48)
	a = m.M
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn673(m, l0, l3, W, a0)
	a = m.M
	if aZ == 0 {
		goto c
	}
	m.Env.Free(m, W)
	a = m.M
	goto c
m:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(C)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aV)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C)+13)))
	V = 8
	aW = U<<(uint(V)%32) | int32(uint32(U)>>(uint(V)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aW)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	K = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bj = base.I32_rem_u_s(s, int32(100))
	if bj == 0 {
		goto r
	}
	ai = s & 3
s:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	h = base.B2i32(ai == 0)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch bl + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	default:
	}
	f = h + e + 334
a:
	aD = base.I64_extend_i32_u(s)
	if s != 0 {
		goto D
	}
	aF = 0
E:
	aL = base.F64_convert_i64_s(((aD*365+base.I64_extend_i32_u(f+-1)&65535+aF)*86400 + -62167219200) * 1000)
	bo = m.G0
	t = bo - 32
	m.G0 = t
	w = base.I64_reinterpret_f64(aL)
	aG = w & 9218868437227405312
	if w&4503599627370495 != 0 {
		goto F
	}
	if aG != 9218868437227405312 {
		goto f
	}
	ak = m.G1
	bp = base.B2i32(-1 < w)
	if -1 < w {
		goto G
	}
	n = 9
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) <= uint32(bq-L) {
		N = L
		goto I
	}
	al = 1
	Fn255(m, l3, L, n, al, al)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = br
I:
	if n == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < w {
		goto K
	}
	am = ak + 41899
L:
	base.MemoryCopy(m, bs+N, am, n)
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = t + 32
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = b + 48
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a1 = base.I32_rem_u_s(p, int32(100))
	if a1 == 0 {
		goto M
	}
	X = p & 3
N:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	g = base.B2i32(X == 0)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch a3 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	default:
	}
	d = g + c + 334
b:
	az = base.I64_extend_i32_u(p)
	if p != 0 {
		goto Y
	}
	aB = 0
Z:
	aK = base.F64_convert_i64_s((az*365+base.I64_extend_i32_u(d+-1)&65535+aB)*86400 + -62167219200)
	a6 = m.G0
	q = a6 - 32
	m.G0 = q
	v = base.I64_reinterpret_f64(aK)
	aC = v & 9218868437227405312
	if v&4503599627370495 != 0 {
		goto aa
	}
	if aC != 9218868437227405312 {
		goto h
	}
	Z = m.G1
	a7 = base.B2i32(-1 < v)
	if -1 < v {
		goto ab
	}
	l = 9
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) <= uint32(a8-F) {
		G = F
		goto ad
	}
	aa = 1
	Fn255(m, l3, F, l, aa, aa)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = a9
ad:
	if l == 0 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < v {
		goto af
	}
	ab = Z + 41899
ag:
	base.MemoryCopy(m, ba+G, ab, l)
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = G + l
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = q + 32
	goto c
M:
	a2 = base.I32_rem_u_s(p, int32(400))
	X = a2
	goto N
X:
	d = g + c + 304
	goto b
W:
	d = g + c + 273
	goto b
V:
	d = g + c + 243
	goto b
U:
	d = g + c + 212
	goto b
T:
	d = g + c + 181
	goto b
S:
	d = g + c + 151
	goto b
R:
	d = g + c + 120
	goto b
Q:
	d = g + c + 90
	goto b
P:
	d = g + c + 59
	goto b
O:
	d = c + 31
	goto b
Y:
	aA = az + -1
	Y = base.I32_wrap_i64(aA) & 65535
	a4 = base.I32_div_u_s(Y, int32(100))
	a5 = base.I32_div_u_s(Y, int32(400))
	aB = int64(uint64(aA)>>2) - base.I64_extend_i32_u(a4) + base.I64_extend_i32_u(a5) + 1
	goto Z
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(be-I) {
		J = I
		goto ai
	}
	af = 1
	Fn255(m, l3, I, 3, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bf
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 3
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = bg + J
	ah = m.G1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(bi)
	goto i
h:
	ac = q + 8
	ad = Fn820(m, aK, ac)
	a = m.M
	r = ad - ac
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bb-y) {
		goto aj
	}
	ae = 1
	Fn255(m, l3, y, r, ae, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = bc
ak:
	if r == 0 {
		H = z
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bd+z, q+8, r)
	H = z
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H + r
	goto i
aa:
	if aC == 9218868437227405312 {
		goto ah
	}
	goto h
ab:
	l = 8
	goto ac
af:
	ab = Z + 41908
	goto ag
aj:
	if ad == q+8 {
		H = y
		goto j
	}
	z = y
	goto ak
r:
	bk = base.I32_rem_u_s(s, int32(400))
	ai = bk
	goto s
C:
	f = h + e + 304
	goto a
B:
	f = h + e + 273
	goto a
A:
	f = h + e + 243
	goto a
z:
	f = h + e + 212
	goto a
y:
	f = h + e + 181
	goto a
x:
	f = h + e + 151
	goto a
w:
	f = h + e + 120
	goto a
v:
	f = h + e + 90
	goto a
u:
	f = h + e + 59
	goto a
t:
	f = e + 31
	goto a
D:
	aE = aD + -1
	aj = base.I32_wrap_i64(aE) & 65535
	bm = base.I32_div_u_s(aj, int32(100))
	bn = base.I32_div_u_s(aj, int32(400))
	aF = int64(uint64(aE)>>2) - base.I64_extend_i32_u(bm) + base.I64_extend_i32_u(bn) + 1
	goto E
al:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bw-P) {
		Q = P
		goto am
	}
	aq = 1
	Fn255(m, l3, P, 3, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = bx
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Q + 3
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = by + Q
	as = m.G1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(bA)
	goto g
f:
	an = t + 8
	ao = Fn820(m, aL, an)
	a = m.M
	u = ao - an
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(u) <= uint32(bt-A) {
		goto an
	}
	ap = 1
	Fn255(m, l3, A, u, ap, ap)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bu
ao:
	if u == 0 {
		O = B
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bv+B, t+8, u)
	O = B
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = O + u
	goto g
F:
	if aG == 9218868437227405312 {
		goto al
	}
	goto f
G:
	n = 8
	goto H
K:
	am = ak + 41908
	goto L
an:
	if ao == t+8 {
		O = A
		goto k
	}
	B = A
	goto ao
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var P, b, Q, R, S, T, f, g, U, V, w, W, X, Y, Z, aa int32
	var ab, ac, c, ad, ae, l, h, af, d, n, x, y, ag, z, A, o int32
	var p, ah, ai, aj, ak, al, q, am, an, ao, ap, aq, r, i, ar, e int32
	var s, B, C, as, D, E, t, u, at, au, av, aw, ax, v, ay, az int32
	var aA, aB, j, k, F, G, H, I, J, K, L, N, O int32
	var aC, aD, aE, aF, aG int64
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn542(m, b+8, Q, R, l2, l4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 1 {
		goto k
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn623(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
l:
	O = m.G1
	Fn217(m, O+211140, 81, O+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = m.G15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V&base.B2i32(U == w) != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if Z == 1 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if ad == 1 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != l {
		q = l
		goto g
	}
	h = 1
	af = m.G0
	d = af - 16
	m.G0 = d
	n = h + l
	if uint32(h) <= uint32(n) {
		goto m
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l7)+1)) = uint8(ao)
	Fn673(m, b+8, c, ac, ab)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != -1 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != r {
		v = r
		goto i
	}
	i = 1
	ar = m.G0
	e = ar - 16
	m.G0 = e
	s = i + r
	if uint32(i) <= uint32(s) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 44
	*(*uint8)(unsafe.Add(a, uint32(am+q))) = uint8(an)
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = al
	goto g
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto p
	}
	o = n
q:
	if uint32(o) < uint32(z) {
		goto r
	}
	p = o
s:
	Fn259(m, d+4, y, ag, p, h, h)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != 1 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = A
	goto q
r:
	p = z
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	m.G0 = d + 16
	goto o
j:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Y
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = 58
	*(*uint8)(unsafe.Add(a, uint32(ay+v))) = uint8(az)
	Fn617(m, b+8, aa+8, l3, c, l4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == -1 {
		goto u
	}
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ax
	goto i
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 8
	E = C << 1
	if uint32(s) < uint32(E) {
		goto w
	}
	t = s
x:
	if uint32(t) < uint32(D) {
		goto y
	}
	u = t
z:
	Fn259(m, e+4, C, as, u, i, i)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at != 1 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, au, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = E
	goto x
y:
	u = D
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	m.G0 = e + 16
	goto v
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, C, aN, aO, aP, aQ, aR, aS, x, o, aT, aU, aV, U, V int32
	var aW, D, aX, aY, aZ, W, a0, E, p, a1, a2, X, c, g, a3, d int32
	var Y, a4, a5, a6, q, Z, a7, l, a8, F, aa, a9, G, ba, ab, ac int32
	var ad, r, bb, y, ae, bc, z, bd, H, be, I, af, bf, J, bg, ag int32
	var ah, bh, bi, K, s, bj, bk, ai, e, h, bl, f, aj, bm, bn, bo int32
	var t, ak, bp, n, bq, L, al, br, N, bs, am, an, ao, u, bt, A int32
	var ap, bu, B, bv, O, bw, P, aq, bx, Q, by, ar, as, bz, bA, R int32
	var bB, i, at, au, bC, S, bD, j, av, aw, bE, T, bF, k, ax, ay int32
	var bG int32
	var bH, bI, bJ, bK, bL, az, aA, aB, v, aC, aD, aE, aF, w, aG, bM int64
	var bN, bO, bP, aH, bQ, bR, bS, bT, aI, aJ int64
	var aK, aL float64
	_, _ = a7, bp
	aM = m.G0
	b = aM - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn447(m, b+48)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN == aQ {
		goto m
	}
	Fn447(m, b+48)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	Fn473(m, b+8, l2)
	a = m.M
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aT != 1 {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn620(m, b+88, b+48)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
c:
	m.G0 = b + 128
	return
o:
	T = m.G1
	bF = m.G0
	k = bF - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	ax = m.G2
	aJ = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(k+ay)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aJ)%64) | base.I64_extend_i32_u(k)
	bG = m.G1
	Fn217(m, bG+3518, k+16, T+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	S = m.G1
	bD = m.G0
	j = bD - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	av = m.G2
	aI = 32
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(av+28)<<(uint(aI)%64) | base.I64_extend_i32_u(j+aw)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(av+aw)<<(uint(aI)%64) | base.I64_extend_i32_u(j)
	bE = m.G1
	Fn217(m, bE+3518, j+16, S+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	R = m.G1
	bB = m.G0
	i = bB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	at = m.G2
	aH = 32
	au = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(at+28)<<(uint(aH)%64) | base.I64_extend_i32_u(i+au)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(at+au)<<(uint(aH)%64) | base.I64_extend_i32_u(i)
	bC = m.G1
	Fn217(m, bC+3518, i+16, R+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	switch l1 & 255 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	aY = Fn470(m, b+88, b+48)
	a = m.M
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn715(m, l0, l3, W, a0)
	a = m.M
	if aZ == 0 {
		goto c
	}
	m.Env.Free(m, W)
	a = m.M
	goto c
m:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(C)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aV)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C)+13)))
	V = 8
	aW = U<<(uint(V)%32) | int32(uint32(U)>>(uint(V)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aW)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	K = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bj = base.I32_rem_u_s(s, int32(100))
	if bj == 0 {
		goto r
	}
	ai = s & 3
s:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	h = base.B2i32(ai == 0)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch bl + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	default:
	}
	f = h + e + 334
a:
	aD = base.I64_extend_i32_u(s)
	if s != 0 {
		goto D
	}
	aF = 0
E:
	aL = base.F64_convert_i64_s(((aD*365+base.I64_extend_i32_u(f+-1)&65535+aF)*86400 + -62167219200) * 1000)
	bo = m.G0
	t = bo - 32
	m.G0 = t
	w = base.I64_reinterpret_f64(aL)
	aG = w & 9218868437227405312
	if w&4503599627370495 != 0 {
		goto F
	}
	if aG != 9218868437227405312 {
		goto f
	}
	ak = m.G1
	bp = base.B2i32(-1 < w)
	if -1 < w {
		goto G
	}
	n = 9
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) <= uint32(bq-L) {
		N = L
		goto I
	}
	al = 1
	Fn255(m, l3, L, n, al, al)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = br
I:
	if n == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < w {
		goto K
	}
	am = ak + 41899
L:
	base.MemoryCopy(m, bs+N, am, n)
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = t + 32
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = b + 48
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a1 = base.I32_rem_u_s(p, int32(100))
	if a1 == 0 {
		goto M
	}
	X = p & 3
N:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	g = base.B2i32(X == 0)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch a3 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	default:
	}
	d = g + c + 334
b:
	az = base.I64_extend_i32_u(p)
	if p != 0 {
		goto Y
	}
	aB = 0
Z:
	aK = base.F64_convert_i64_s((az*365+base.I64_extend_i32_u(d+-1)&65535+aB)*86400 + -62167219200)
	a6 = m.G0
	q = a6 - 32
	m.G0 = q
	v = base.I64_reinterpret_f64(aK)
	aC = v & 9218868437227405312
	if v&4503599627370495 != 0 {
		goto aa
	}
	if aC != 9218868437227405312 {
		goto h
	}
	Z = m.G1
	a7 = base.B2i32(-1 < v)
	if -1 < v {
		goto ab
	}
	l = 9
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) <= uint32(a8-F) {
		G = F
		goto ad
	}
	aa = 1
	Fn255(m, l3, F, l, aa, aa)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = a9
ad:
	if l == 0 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < v {
		goto af
	}
	ab = Z + 41899
ag:
	base.MemoryCopy(m, ba+G, ab, l)
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = G + l
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = q + 32
	goto c
M:
	a2 = base.I32_rem_u_s(p, int32(400))
	X = a2
	goto N
X:
	d = g + c + 304
	goto b
W:
	d = g + c + 273
	goto b
V:
	d = g + c + 243
	goto b
U:
	d = g + c + 212
	goto b
T:
	d = g + c + 181
	goto b
S:
	d = g + c + 151
	goto b
R:
	d = g + c + 120
	goto b
Q:
	d = g + c + 90
	goto b
P:
	d = g + c + 59
	goto b
O:
	d = c + 31
	goto b
Y:
	aA = az + -1
	Y = base.I32_wrap_i64(aA) & 65535
	a4 = base.I32_div_u_s(Y, int32(100))
	a5 = base.I32_div_u_s(Y, int32(400))
	aB = int64(uint64(aA)>>2) - base.I64_extend_i32_u(a4) + base.I64_extend_i32_u(a5) + 1
	goto Z
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(be-I) {
		J = I
		goto ai
	}
	af = 1
	Fn255(m, l3, I, 3, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bf
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 3
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = bg + J
	ah = m.G1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(bi)
	goto i
h:
	ac = q + 8
	ad = Fn820(m, aK, ac)
	a = m.M
	r = ad - ac
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bb-y) {
		goto aj
	}
	ae = 1
	Fn255(m, l3, y, r, ae, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = bc
ak:
	if r == 0 {
		H = z
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bd+z, q+8, r)
	H = z
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H + r
	goto i
aa:
	if aC == 9218868437227405312 {
		goto ah
	}
	goto h
ab:
	l = 8
	goto ac
af:
	ab = Z + 41908
	goto ag
aj:
	if ad == q+8 {
		H = y
		goto j
	}
	z = y
	goto ak
r:
	bk = base.I32_rem_u_s(s, int32(400))
	ai = bk
	goto s
C:
	f = h + e + 304
	goto a
B:
	f = h + e + 273
	goto a
A:
	f = h + e + 243
	goto a
z:
	f = h + e + 212
	goto a
y:
	f = h + e + 181
	goto a
x:
	f = h + e + 151
	goto a
w:
	f = h + e + 120
	goto a
v:
	f = h + e + 90
	goto a
u:
	f = h + e + 59
	goto a
t:
	f = e + 31
	goto a
D:
	aE = aD + -1
	aj = base.I32_wrap_i64(aE) & 65535
	bm = base.I32_div_u_s(aj, int32(100))
	bn = base.I32_div_u_s(aj, int32(400))
	aF = int64(uint64(aE)>>2) - base.I64_extend_i32_u(bm) + base.I64_extend_i32_u(bn) + 1
	goto E
al:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bw-P) {
		Q = P
		goto am
	}
	aq = 1
	Fn255(m, l3, P, 3, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = bx
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Q + 3
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = by + Q
	as = m.G1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(bA)
	goto g
f:
	an = t + 8
	ao = Fn820(m, aL, an)
	a = m.M
	u = ao - an
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(u) <= uint32(bt-A) {
		goto an
	}
	ap = 1
	Fn255(m, l3, A, u, ap, ap)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bu
ao:
	if u == 0 {
		O = B
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bv+B, t+8, u)
	O = B
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = O + u
	goto g
F:
	if aG == 9218868437227405312 {
		goto al
	}
	goto f
G:
	n = 8
	goto H
K:
	am = ak + 41908
	goto L
an:
	if ao == t+8 {
		O = A
		goto k
	}
	B = A
	goto ao
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, C, aN, aO, aP, aQ, aR, aS, x, o, aT, aU, aV, U, V int32
	var aW, D, aX, aY, aZ, W, a0, E, p, a1, a2, X, c, g, a3, d int32
	var Y, a4, a5, a6, q, Z, a7, l, a8, F, aa, a9, G, ba, ab, ac int32
	var ad, r, bb, y, ae, bc, z, bd, H, be, I, af, bf, J, bg, ag int32
	var ah, bh, bi, K, s, bj, bk, ai, e, h, bl, f, aj, bm, bn, bo int32
	var t, ak, bp, n, bq, L, al, br, N, bs, am, an, ao, u, bt, A int32
	var ap, bu, B, bv, O, bw, P, aq, bx, Q, by, ar, as, bz, bA, R int32
	var bB, i, at, au, bC, S, bD, j, av, aw, bE, T, bF, k, ax, ay int32
	var bG int32
	var bH, bI, bJ, bK, bL, az, aA, aB, v, aC, aD, aE, aF, w, aG, bM int64
	var bN, bO, bP, aH, bQ, bR, bS, bT, aI, aJ int64
	var aK, aL float64
	_, _ = a7, bp
	aM = m.G0
	b = aM - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn447(m, b+48)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN == aQ {
		goto m
	}
	Fn447(m, b+48)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	Fn473(m, b+8, l2)
	a = m.M
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aT != 1 {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn620(m, b+88, b+48)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
c:
	m.G0 = b + 128
	return
o:
	T = m.G1
	bF = m.G0
	k = bF - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	ax = m.G2
	aJ = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(k+ay)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aJ)%64) | base.I64_extend_i32_u(k)
	bG = m.G1
	Fn217(m, bG+3518, k+16, T+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	S = m.G1
	bD = m.G0
	j = bD - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	av = m.G2
	aI = 32
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(av+28)<<(uint(aI)%64) | base.I64_extend_i32_u(j+aw)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(av+aw)<<(uint(aI)%64) | base.I64_extend_i32_u(j)
	bE = m.G1
	Fn217(m, bE+3518, j+16, S+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	R = m.G1
	bB = m.G0
	i = bB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	at = m.G2
	aH = 32
	au = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(at+28)<<(uint(aH)%64) | base.I64_extend_i32_u(i+au)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(at+au)<<(uint(aH)%64) | base.I64_extend_i32_u(i)
	bC = m.G1
	Fn217(m, bC+3518, i+16, R+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	switch l1 & 255 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	aY = Fn470(m, b+88, b+48)
	a = m.M
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn742(m, l0, l3, W, a0)
	a = m.M
	if aZ == 0 {
		goto c
	}
	m.Env.Free(m, W)
	a = m.M
	goto c
m:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(C)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aV)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C)+13)))
	V = 8
	aW = U<<(uint(V)%32) | int32(uint32(U)>>(uint(V)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aW)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	K = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bj = base.I32_rem_u_s(s, int32(100))
	if bj == 0 {
		goto r
	}
	ai = s & 3
s:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	h = base.B2i32(ai == 0)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch bl + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	default:
	}
	f = h + e + 334
a:
	aD = base.I64_extend_i32_u(s)
	if s != 0 {
		goto D
	}
	aF = 0
E:
	aL = base.F64_convert_i64_s(((aD*365+base.I64_extend_i32_u(f+-1)&65535+aF)*86400 + -62167219200) * 1000)
	bo = m.G0
	t = bo - 32
	m.G0 = t
	w = base.I64_reinterpret_f64(aL)
	aG = w & 9218868437227405312
	if w&4503599627370495 != 0 {
		goto F
	}
	if aG != 9218868437227405312 {
		goto f
	}
	ak = m.G1
	bp = base.B2i32(-1 < w)
	if -1 < w {
		goto G
	}
	n = 9
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) <= uint32(bq-L) {
		N = L
		goto I
	}
	al = 1
	Fn255(m, l3, L, n, al, al)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = br
I:
	if n == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < w {
		goto K
	}
	am = ak + 41899
L:
	base.MemoryCopy(m, bs+N, am, n)
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = t + 32
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = b + 48
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a1 = base.I32_rem_u_s(p, int32(100))
	if a1 == 0 {
		goto M
	}
	X = p & 3
N:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	g = base.B2i32(X == 0)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch a3 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	default:
	}
	d = g + c + 334
b:
	az = base.I64_extend_i32_u(p)
	if p != 0 {
		goto Y
	}
	aB = 0
Z:
	aK = base.F64_convert_i64_s((az*365+base.I64_extend_i32_u(d+-1)&65535+aB)*86400 + -62167219200)
	a6 = m.G0
	q = a6 - 32
	m.G0 = q
	v = base.I64_reinterpret_f64(aK)
	aC = v & 9218868437227405312
	if v&4503599627370495 != 0 {
		goto aa
	}
	if aC != 9218868437227405312 {
		goto h
	}
	Z = m.G1
	a7 = base.B2i32(-1 < v)
	if -1 < v {
		goto ab
	}
	l = 9
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) <= uint32(a8-F) {
		G = F
		goto ad
	}
	aa = 1
	Fn255(m, l3, F, l, aa, aa)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = a9
ad:
	if l == 0 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < v {
		goto af
	}
	ab = Z + 41899
ag:
	base.MemoryCopy(m, ba+G, ab, l)
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = G + l
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = q + 32
	goto c
M:
	a2 = base.I32_rem_u_s(p, int32(400))
	X = a2
	goto N
X:
	d = g + c + 304
	goto b
W:
	d = g + c + 273
	goto b
V:
	d = g + c + 243
	goto b
U:
	d = g + c + 212
	goto b
T:
	d = g + c + 181
	goto b
S:
	d = g + c + 151
	goto b
R:
	d = g + c + 120
	goto b
Q:
	d = g + c + 90
	goto b
P:
	d = g + c + 59
	goto b
O:
	d = c + 31
	goto b
Y:
	aA = az + -1
	Y = base.I32_wrap_i64(aA) & 65535
	a4 = base.I32_div_u_s(Y, int32(100))
	a5 = base.I32_div_u_s(Y, int32(400))
	aB = int64(uint64(aA)>>2) - base.I64_extend_i32_u(a4) + base.I64_extend_i32_u(a5) + 1
	goto Z
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(be-I) {
		J = I
		goto ai
	}
	af = 1
	Fn255(m, l3, I, 3, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bf
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 3
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = bg + J
	ah = m.G1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(bi)
	goto i
h:
	ac = q + 8
	ad = Fn820(m, aK, ac)
	a = m.M
	r = ad - ac
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bb-y) {
		goto aj
	}
	ae = 1
	Fn255(m, l3, y, r, ae, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = bc
ak:
	if r == 0 {
		H = z
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bd+z, q+8, r)
	H = z
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H + r
	goto i
aa:
	if aC == 9218868437227405312 {
		goto ah
	}
	goto h
ab:
	l = 8
	goto ac
af:
	ab = Z + 41908
	goto ag
aj:
	if ad == q+8 {
		H = y
		goto j
	}
	z = y
	goto ak
r:
	bk = base.I32_rem_u_s(s, int32(400))
	ai = bk
	goto s
C:
	f = h + e + 304
	goto a
B:
	f = h + e + 273
	goto a
A:
	f = h + e + 243
	goto a
z:
	f = h + e + 212
	goto a
y:
	f = h + e + 181
	goto a
x:
	f = h + e + 151
	goto a
w:
	f = h + e + 120
	goto a
v:
	f = h + e + 90
	goto a
u:
	f = h + e + 59
	goto a
t:
	f = e + 31
	goto a
D:
	aE = aD + -1
	aj = base.I32_wrap_i64(aE) & 65535
	bm = base.I32_div_u_s(aj, int32(100))
	bn = base.I32_div_u_s(aj, int32(400))
	aF = int64(uint64(aE)>>2) - base.I64_extend_i32_u(bm) + base.I64_extend_i32_u(bn) + 1
	goto E
al:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bw-P) {
		Q = P
		goto am
	}
	aq = 1
	Fn255(m, l3, P, 3, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = bx
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Q + 3
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = by + Q
	as = m.G1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(bA)
	goto g
f:
	an = t + 8
	ao = Fn820(m, aL, an)
	a = m.M
	u = ao - an
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(u) <= uint32(bt-A) {
		goto an
	}
	ap = 1
	Fn255(m, l3, A, u, ap, ap)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bu
ao:
	if u == 0 {
		O = B
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bv+B, t+8, u)
	O = B
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = O + u
	goto g
F:
	if aG == 9218868437227405312 {
		goto al
	}
	goto f
G:
	n = 8
	goto H
K:
	am = ak + 41908
	goto L
an:
	if ao == t+8 {
		O = A
		goto k
	}
	B = A
	goto ao
}
func Fn870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, g, r, s, t, u, i, v, w, x, j, b, y, e int32
	var k, z, l, n, o, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, X, f, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, d int32
	var at int64
	h = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	g = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, g+63102, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	i = m.G2
	v = Fn302(m, c+8, g+62999, 15, l0+12, i+82)
	a = m.M
	w = Fn302(m, v, g+62901, 6, l0+16, i+90)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if y&128 != 0 {
		goto c
	}
	e = 1
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = j & e
	if l != 0 {
		goto d
	}
	n = k + 75093
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, n, o)
	a = m.M
	if C != 0 {
		d = e
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+479830, 4)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209296, 2)
	a = m.M
	if N != 0 {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn783(m, O, P, Q, R)
	a = m.M
	if S != 0 {
		d = e
		goto a
	}
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ai&128 != 0 {
		goto i
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+75274, 2)
	a = m.M
	d = an
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75096, 3)
	a = m.M
	if X != 0 {
		d = p
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	Z = Fn838(m, c+16, Y+479830, 4)
	a = m.M
	if Z != 0 {
		d = f
		goto a
	}
	aa = m.G1
	ab = Fn838(m, c+16, aa+209296, 2)
	a = m.M
	if ab != 0 {
		d = f
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = Fn783(m, ad, ae, c+16, ac+521756)
	a = m.M
	if af != 0 {
		d = f
		goto a
	}
	ag = m.G1
	ah = Fn838(m, c+16, ag+75099, 2)
	a = m.M
	if ah == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208540
	goto e
f:
	o = 2
	goto g
i:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+208578, 1)
	a = m.M
	d = as
	goto a
}
func Fn871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, g, s, i, t, u, v, j, w, x, y, k, b, z int32
	var e, l, A, n, o, p, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, q, U, V, W, X, Y, f, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, d int32
	var au int64
	h = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	g = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 15
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, g+63145, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	j = m.G2
	w = Fn302(m, c+8, g+62999, i, l0+12, j+82)
	a = m.M
	x = Fn302(m, w, g+62901, 6, l0+16, j+90)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto c
	}
	e = 1
	l = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = k & e
	if n != 0 {
		goto d
	}
	o = l + 75093
e:
	if n != 0 {
		goto f
	}
	p = 3
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, o, p)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+479830, 4)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209296, 2)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn783(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = e
		goto a
	}
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto i
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+75274, 2)
	a = m.M
	d = ao
	goto a
c:
	q = 1
	if k&q != 0 {
		goto j
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75096, 3)
	a = m.M
	if Y != 0 {
		d = q
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn838(m, c+16, Z+479830, 4)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = Fn838(m, c+16, ab+209296, 2)
	a = m.M
	if ac != 0 {
		d = f
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn783(m, ae, af, c+16, ad+521756)
	a = m.M
	if ag != 0 {
		d = f
		goto a
	}
	ah = m.G1
	ai = Fn838(m, c+16, ah+75099, 2)
	a = m.M
	if ai == 0 {
		goto h
	}
	d = 1
	goto a
d:
	o = l + 208540
	goto e
f:
	p = 2
	goto g
i:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+208578, 1)
	a = m.M
	d = at
	goto a
}
func Fn884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, g, r, s, t, u, v, i, w, x, y, j, b, z int32
	var e, k, A, l, n, o, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, p, U, V, W, X, Y, f, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, d int32
	var au int64
	h = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	g = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, g+63014, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	v = m.G2
	i = v + 82
	w = Fn302(m, c+8, g+49719, 4, l0+12, i)
	a = m.M
	x = Fn302(m, w, g+43019, 6, l0+16, i)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto c
	}
	e = 1
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = j & e
	if l != 0 {
		goto d
	}
	n = k + 75093
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, n, o)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+479830, 4)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209296, 2)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn783(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = e
		goto a
	}
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto i
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+75274, 2)
	a = m.M
	d = ao
	goto a
c:
	p = 1
	if j&p != 0 {
		goto j
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75096, 3)
	a = m.M
	if Y != 0 {
		d = p
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn838(m, c+16, Z+479830, 4)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = Fn838(m, c+16, ab+209296, 2)
	a = m.M
	if ac != 0 {
		d = f
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn783(m, ae, af, c+16, ad+521756)
	a = m.M
	if ag != 0 {
		d = f
		goto a
	}
	ah = m.G1
	ai = Fn838(m, c+16, ah+75099, 2)
	a = m.M
	if ai == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = k + 208540
	goto e
f:
	o = 2
	goto g
i:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+208578, 1)
	a = m.M
	d = at
	goto a
}
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, r, f, s, g, C, t, D, u, E, F, d, G, H int32
	var I, J, K, e, L, h, i, j, N, O, k, v, l, P, Q, R int32
	var S, T, U, V, n, o, p, W, X, q, w, x, Y, Z, aa, ab int32
	var ac, ad, ae, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, B+66632, 2)
	a = m.M
	if C != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto d
	}
	u = 1
	E = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, E+75101, u)
	a = m.M
	if F != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(X)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Y = m.G1
	Z = Fn786(m, l1, x, Y+476257, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Z != 0 {
		c = x
		goto a
	}
g:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+209096, 1)
	a = m.M
	c = ae
a:
	m.G0 = b + 48
	return c
d:
	H = m.G1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75102, 2)
	a = m.M
	if I != 0 {
		c = r
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	N = m.G1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+477012+i&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(O)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	P = m.G1
	Q = Fn786(m, b+24, l, P+476257, 2, b+40+k+-1, 9-k)
	a = m.M
	if Q != 0 {
		c = l
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75099, 2)
	a = m.M
	if V != 0 {
		c = l
		goto a
	}
	goto g
e:
	G = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(G)
	n = d | 150994944
	goto b
h:
	L = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(L)
	h = e | 150994944
	goto c
}
func Fn912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, x, n, d, o, f, y, z, i, A, B, C, D int32
	var E, F, G, H, j, I, J, K, L, N, O, P, p, q, Q, R int32
	var S, r, e, s, g, T, U, k, V, W, X, Y, Z, aa, ab, ac int32
	var l, ad, ae, af, ag, ah, ai, aj, t, u, ak, al, c int32
	var am, an int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 4
	x = m.G1
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, x+62843, 8)
	a = m.M
	if y != 0 {
		c = n
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto c
	}
	i = 1
	A = m.G1
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75101, i)
	a = m.M
	if B != 0 {
		c = i
		goto a
	}
	C = Fn922(m, b+12, l1)
	a = m.M
	if C != 0 {
		c = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = F
	q = D
d:
	Q = m.G1
	R = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q, Q+209096, 1)
	a = m.M
	c = R
a:
	m.G0 = b + 48
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	S = m.G1
	r = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, S+62832, 11)
	a = m.M
	if T != 0 {
		c = r
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if U&128 != 0 {
		goto e
	}
	k = 1
	V = m.G1
	W = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, V+75101, k)
	a = m.M
	if W != 0 {
		c = k
		goto a
	}
	X = Fn923(m, b+12, l1)
	a = m.M
	if X != 0 {
		c = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = aa
	u = Y
f:
	ak = m.G1
	al = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, u, ak+209096, 1)
	a = m.M
	c = al
	goto a
c:
	G = m.G1
	H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, G+75102, 2)
	a = m.M
	if H != 0 {
		c = n
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 521756
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	J = Fn922(m, b+12, b+32)
	a = m.M
	if J != 0 {
		c = j
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+75099, 2)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	p = f
	q = d
	goto d
e:
	ab = m.G1
	ac = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, ab+75102, 2)
	a = m.M
	if ac != 0 {
		c = r
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 521756
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	ae = Fn923(m, b+12, b+32)
	a = m.M
	if ae != 0 {
		c = l
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75099, 2)
	a = m.M
	if aj != 0 {
		c = l
		goto a
	}
	t = g
	u = e
	goto f
}
func Fn922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, r, f, s, g, D, t, E, u, F, G, d, H int32
	var I, J, K, L, e, N, h, i, j, O, P, k, v, l, Q, R int32
	var S, T, U, V, W, n, o, p, X, Y, q, w, x, Z, aa, ab int32
	var ac, ad, ae, af, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, B+66632, 2)
	a = m.M
	if D != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(C)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if E&128 != 0 {
		goto d
	}
	u = 1
	F = m.G1
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, F+75101, u)
	a = m.M
	if G != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(Y)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Z = m.G1
	aa = Fn786(m, l1, x, Z+476257, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if aa != 0 {
		c = x
		goto a
	}
g:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+209096, 1)
	a = m.M
	c = af
a:
	m.G0 = b + 48
	return c
d:
	I = m.G1
	J = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, I+75102, 2)
	a = m.M
	if J != 0 {
		c = r
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	O = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+477012+i&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(P)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	Q = m.G1
	R = Fn786(m, b+24, l, Q+476257, 2, b+40+k+-1, 9-k)
	a = m.M
	if R != 0 {
		c = l
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75099, 2)
	a = m.M
	if W != 0 {
		c = l
		goto a
	}
	goto g
e:
	H = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(H)
	n = d | 150994944
	goto b
h:
	N = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(N)
	h = e | 150994944
	goto c
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, r, f, s, g, C, t, D, u, E, F, d, G, H int32
	var I, J, K, e, L, h, i, j, N, O, k, v, l, P, Q, R int32
	var S, T, U, V, n, o, p, W, X, q, w, x, Y, Z, aa, ab int32
	var ac, ad, ae, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, B+66632, 2)
	a = m.M
	if C != 0 {
		c = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto d
	}
	u = 1
	E = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, E+75101, u)
	a = m.M
	if F != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = t
	p = 9
f:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(X)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Y = m.G1
	Z = Fn786(m, l1, x, Y+476257, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Z != 0 {
		c = x
		goto a
	}
g:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+209096, 1)
	a = m.M
	c = ae
a:
	m.G0 = b + 48
	return c
d:
	H = m.G1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75102, 2)
	a = m.M
	if I != 0 {
		c = r
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = t
	j = 9
i:
	N = m.G1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+477012+i&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(O)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	P = m.G1
	Q = Fn786(m, b+24, l, P+476257, 2, b+40+k+-1, 9-k)
	a = m.M
	if Q != 0 {
		c = l
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75099, 2)
	a = m.M
	if V != 0 {
		c = l
		goto a
	}
	goto g
e:
	G = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(G)
	n = d | 150994944
	goto b
h:
	L = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(L)
	h = e | 150994944
	goto c
}
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, r, s, f, t, g, D, E, u, F, G, d, H int32
	var I, J, K, L, e, N, h, i, j, O, P, k, v, l, Q, R int32
	var S, T, U, V, W, n, o, p, X, Y, q, w, x, Z, aa, ab int32
	var ac, ad, ae, af, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	s = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	D = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, B+66632, 2)
	a = m.M
	if D != 0 {
		c = s
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if E&128 != 0 {
		goto d
	}
	u = 1
	F = m.G1
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, F+75101, u)
	a = m.M
	if G != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = r
	p = 9
f:
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(Y)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Z = m.G1
	aa = Fn786(m, l1, x, Z+476257, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if aa != 0 {
		c = x
		goto a
	}
g:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+209096, 1)
	a = m.M
	c = af
a:
	m.G0 = b + 48
	return c
d:
	I = m.G1
	J = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, I+75102, 2)
	a = m.M
	if J != 0 {
		c = s
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = r
	j = 9
i:
	O = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+477012+i&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(P)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	Q = m.G1
	R = Fn786(m, b+24, l, Q+476257, 2, b+40+k+-1, 9-k)
	a = m.M
	if R != 0 {
		c = l
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75099, 2)
	a = m.M
	if W != 0 {
		c = l
		goto a
	}
	goto g
e:
	H = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(H)
	n = d | 150994944
	goto b
h:
	N = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(N)
	h = e | 150994944
	goto c
}
func Fn989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, u, V, j, v, k, w, x, W, f, y int32
	var g, l, z, A, X, Y, h, B, Z, e, n, C, o, D, aa, E int32
	var p, q, ab, ac, ad, ae, af, r, F, G, ag, ah, c, ai, aj, i int32
	var H, ak, al, I, am, J, an, ao, ap, d, aq, ar, as, at, K, L int32
	var N, au, av, s, t int32
	var aw, ax, ay, az, aA, O, P int64
	Q = m.G0
	b = Q - 128
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	s = 0
	t = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 128
	return
d:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if S == 2 {
		goto e
	}
	Fn993(m, b+127)
	a = m.M
e:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	if U == -1 {
		goto f
	}
	u = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(v)
	w = 46
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Fn994(m, b+16, b+28)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == k {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = m.Env.Malloc(m, int32(32))
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	aw = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	g = y
	l = 12
	z = f
i:
	Fn994(m, b+8, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if g != Y {
		r = z
		goto c
	}
	h = b + 68
	B = 1
	Z = m.G0
	e = Z - 16
	m.G0 = e
	n = B + g
	if uint32(B) <= uint32(n) {
		goto k
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	if at == 2 {
		goto l
	}
	Fn996(m, b+80)
	a = m.M
l:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == 0 {
		s = N
		t = L
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.Env.Free(m, av)
	a = m.M
	s = N
	t = L
	goto b
m:
	Fn194(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G1
	ap = m.G0
	d = ap - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aq = m.G2
	P = base.I64_extend_i32_u(aq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P | base.I64_extend_i32_u(d+8)
	ar = m.G1
	Fn217(m, ar+1881, d+16, ao+500552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = m.G1
	Fn995(m, b+80, J, 2, an+76200, 1)
	a = m.M
	if am == 0 {
		goto a
	}
	m.Env.Free(m, J)
	a = m.M
	goto a
f:
	i = m.Env.Malloc(m, int32(6))
	a = m.M
	if i == 0 {
		goto m
	}
	H = m.G1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	I = 6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto a
j:
	if 1 < uint32(g) {
		goto n
	}
	ag = m.G1
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ai = m.G2
	O = base.I64_extend_i32_u(ai+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	aj = m.G1
	Fn217(m, aj+1881, c+16, ag+500552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = r + l
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F+-4))) = A
	G = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	g = G
	l = l + 8
	z = r
	goto i
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = af
	goto c
k:
	o = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = D << 1
	if uint32(n) < uint32(E) {
		goto p
	}
	p = n
q:
	if uint32(p) < uint32(o) {
		goto r
	}
	q = p
s:
	Fn259(m, e+o, D, aa, q, 4, 8)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab != 1 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = E
	goto q
r:
	q = o
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	m.G0 = e + 16
	goto o
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, c, d, I, J, K, L, N, ao, v, w, x, b, O, P, Q int32
	var ap, j, aq, R, ar, S, n, y, o, T, as, i, z, U, V, at int32
	var W, X, A, B, au, av, aw, ax, ay, az, p, q, C, D, Y, r int32
	var Z, E, F, s, k, aA, aB, aa, ab, ac, ad, G, H, t, l, aC int32
	var aD, ae, af, ag, ah, ai, aE, e, aF, aj, aG, f, aH, ak, al, aI int32
	var g, aJ, am, aK, h, aL, u int32
	var aM int64
	an = m.G0
	c = an - 16
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = 3
	J = l2 << (uint(I) % 32)
	K = J + -8
	L = d + int32(uint32(K)>>(uint(I)%32))*l4
	if uint32(L) < uint32(d) {
		goto f
	}
	N = l1 + J
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = l1 + 8
	w = v
	x = K
	b = L
g:
	if x == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	P = O + b
	if uint32(O) <= uint32(P) {
		w = w + 8
		x = x + -8
		b = P
		goto g
	}
f:
	Q = m.G1
	ap = m.G0
	j = ap - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 210829
	aq = m.G2
	R = 8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aq+R)<<32 | base.I64_extend_i32_u(j)
	ar = m.G1
	Fn217(m, ar+3861, j+R, Q+534300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
a:
	aM = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - u
	goto c
i:
	am = m.G1
	aK = m.G0
	h = aK - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am + 210882
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = am + 534284
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = m.G1
	aI = m.G0
	g = aI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al + 210882
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = al + 534284
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = m.G1
	Fn217(m, ak+201954, 35, ak+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
h:
	if b <= -1 {
		goto l
	}
	if b != 0 {
		goto m
	}
	n = 1
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto o
	}
	o = c + 4
	T = 1
	as = m.G0
	i = as - 16
	m.G0 = i
	z = d + 0
	if uint32(d) <= uint32(z) {
		goto p
	}
	U = 0
	Fn257(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	S = m.Env.Malloc(m, b)
	a = m.M
	if S == 0 {
		goto k
	}
	n = S
	goto n
b:
	Y = D + d
	r = b - Y
	Z = C + Y
	if l4 == 2 {
		goto q
	}
	if l2 == 1 {
		u = r
		goto a
	}
	E = Z
	F = r
	s = v
r:
	if F == 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aB)
	aa = F + -1
	if uint32(aa) < uint32(k) {
		goto t
	}
	ab = E + 1
	if k == 0 {
		goto u
	}
	base.MemoryCopy(m, ab, aA, k)
u:
	ac = aa - k
	ad = s + 8
	if ad != N {
		E = ab + k
		F = ac
		s = ad
		goto r
	}
	u = ac
	goto a
d:
	if d == 0 {
		C = p
		D = q
		goto b
	}
	base.MemoryCopy(m, p+q, ao, d)
	C = p
	D = q
	goto b
o:
	if d == 0 {
		C = n
		D = y
		goto b
	}
	p = n
	q = y
	goto d
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ay
	q = az
	goto d
p:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = 8
	X = V << 1
	if uint32(z) < uint32(X) {
		goto w
	}
	A = z
x:
	if uint32(A) < uint32(W) {
		goto y
	}
	B = A
z:
	Fn259(m, i+4, V, at, B, T, T)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if au != 1 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	A = X
	goto x
y:
	B = W
	goto z
A:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ax
	m.G0 = i + 16
	goto v
t:
	aj = m.G1
	aG = m.G0
	f = aG - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj + 210882
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aj + 534284
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ai = m.G1
	aE = m.G0
	e = aE - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai + 210882
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai + 534284
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l2 == 1 {
		u = r
		goto a
	}
	G = Z
	H = r
	t = v
B:
	if uint32(H) <= 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aD)
	ae = H + -2
	if uint32(ae) < uint32(l) {
		goto i
	}
	af = G + 2
	if l == 0 {
		goto C
	}
	base.MemoryCopy(m, af, aC, l)
C:
	ag = ae - l
	ah = t + 8
	if ah == N {
		u = ag
		goto a
	}
	G = af + l
	H = ag
	t = ah
	goto B
}
func Fn1077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, f, c, g, v, w, x, h, y, z, d, A int32
	var i, j, B, e, C, k, l, D, E, n, o, F, G, p, q int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	r = m.G0
	b = r - 64
	m.G0 = b
	Fn1110(m, b+8, l1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 1 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = J
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
a:
	m.G0 = b + 64
	return
c:
	f = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = K
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if v != 2 {
		goto d
	}
	h = f + 507276
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1047(m, b+8, y, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 1 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	switch g & 255 {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	if 0 < E {
		goto h
	}
	Fn224(m, c)
	a = m.M
	goto a
d:
	w = m.G1
	x = Fn272(m, w+507272, b+48)
	a = m.M
	h = x
	goto e
i:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	if 0 < G {
		goto j
	}
	Fn224(m, c)
	a = m.M
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	C = 35
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	Fn848(m, b+8, b+4, l2, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 1 {
		goto k
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, h, C, D, E, k, F, G, d, i, l, j, n, H, e int32
	var o, I, c, f, p, J, K, L, q, N, r, g, O, s, P, t int32
	var u, v, w, x, y, z, A, Q, R int32
	var S, T, U, V, W int64
	B = m.G0
	b = B - 64
	m.G0 = b
	h = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = S
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if C != 2 {
		goto f
	}
	k = h + 507636
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+8, F, k)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 1 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
f:
	D = m.G1
	E = Fn272(m, D+507632, b+48)
	a = m.M
	k = E
	goto g
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = m.G1
	R = m.G1
	Fn296(m, R+76155, 43, Q+515052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		j = i
		goto k
	}
	l = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	j = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto l
	}
	c = 0
	f = j
b:
	if 1073741823 < f {
		goto c
	}
	p = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if c == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if K&32 != 0 {
		goto m
	}
	L = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= q {
		goto n
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = q + 1
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
o:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto i
	}
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P + 526372
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(H+n<<2+-4)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = e
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	c = e
	f = I
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Fn848(m, l0, b+8, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, b, h, x, y, z, j, i, A, B, C, k, D, E, F int32
	var G, H, I, J, K, L, N, O, l, P, Q, R, n, c, d, S int32
	var f, T, g, o, U, e, V, W, X, Y, p, Z, aa, ab, ac, ad int32
	var q, ae, af, ag, ah, ai, r, s, aj, ak, al, t, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	v = l3
	w = m.G0
	b = w - 176
	m.G0 = b
	h = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = am
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if x != 2 {
		goto f
	}
	j = h + 501740
g:
	i = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = an
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if A != 2 {
		goto h
	}
	k = i + 501756
i:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn1133(m, b+128, E, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G != 1 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aq
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = I
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	ar = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = at
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
a:
	m.G0 = b + 176
	return
f:
	y = m.G1
	z = Fn272(m, y+501736, b+128)
	a = m.M
	j = z
	goto g
h:
	B = m.G1
	C = Fn272(m, B+501752, b+128)
	a = m.M
	k = C
	goto i
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ak)
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(v)
	goto a
e:
	if n == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+128)
	a = m.M
	if d != 0 {
		goto m
	}
	Fn239(m, b+56)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	f = b + 60
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aw
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
n:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = R
	goto e
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 1 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+136))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
		n = 1
		goto e
	}
	if l2 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1133(m, b+8, L, D)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 1 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = O
	goto k
m:
	g = b + 88
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = m.G0
	e = U - 16
	m.G0 = e
	switch o + -5 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ad = m.G2
	q = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(ad+q)<<32 | base.I64_extend_i32_u(e)
	ae = m.G1
	Fn973(m, b+96, ae+29916, e+q)
	a = m.M
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
d:
	m.G0 = e + 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ah != 1 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto n
r:
	ag = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ag)
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	p = d + 4
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if Y^1651666790|(Z^25705) != 0 {
		goto s
	}
	aa = 256
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aa)
	goto d
p:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if V^1869376609|(W^119) != 0 {
		goto c
	}
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(X)
	goto d
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ab^1869506409|(ac^25970) == 0 {
		goto r
	}
	goto c
	goto c
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, b, k, e, J, K, L, N, O, f, l, P, n, c, Q int32
	var g, d, R, S, T, o, U, p, h, V, W, j, q, r, s, X int32
	var Y, Z, aa, ab, t, u, v, w, x, y, z, A, B, C, D, ac int32
	var ad, ae, E, F, G int32
	var af, ag, ah, ai, aj, ak, al, am, an, H int64
	i = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	k = m.Env.PyDict_GetItemRef(m, l1, l2, b+88)
	a = m.M
	if k < i {
		goto c
	}
	if k != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 96
	return
e:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&16 != 0 {
		goto g
	}
	T = m.G6
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < o {
		goto h
	}
	U = m.G6
	*(*int32)(unsafe.Add(a, uint32(U))) = o + 1
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
i:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto e
	}
	V = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	W = m.G1
	j = 0
	w = h
	x = j
	y = W + 526372
	H = 0
	z = 1
	A = j
	B = j
	C = i
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	D = b + 85
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B | x&255
	E = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	if L == 2 {
		goto m
	}
	Fn187(m, b+95)
	a = m.M
m:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if K == O {
		goto f
	}
	f = b + 16
	l = 0
	P = m.G0
	n = 48
	c = P - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(l)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Q)
	Fn3039(m, c+36, c+47)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	m.G0 = c + n
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 16
	aj = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	goto a
l:
	Fn189(m, b+16)
	a = m.M
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	E = r
	goto k
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+88)
	a = m.M
	if s != 0 {
		goto o
	}
	Fn239(m, b+56)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	w = Z
	x = t
	y = Y
	H = an
	z = aa
	A = X
	B = t & -256
	C = ab
	goto j
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, v, g, e, f, w, x, h, j, P, Q, p, k, q, d int32
	var l, r, n, y, o, R, S, T, U, V, z, W, A, c, X, B int32
	var C, s, D, E, t, F, u, G, H, I, J, K, Y, Z, i, aa int32
	var L, N, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	O = m.G0
	b = O - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = m.Env.PyList_New(m, e)
	a = m.M
	if f == 0 {
		goto h
	}
	if e == 0 {
		k = g
		goto i
	}
	w = e << 2
	x = 0
	h = x
	j = x
j:
	if w == h {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(P+h))) = Q
	p = h + 4
	if w != p {
		h = p
		j = j + 1
		goto j
	}
	k = g + p
i:
	q = g + e<<2
	if k == q {
		goto a
	}
	d = b + 56
	l = k
	r = g + e<<2 - k + -4
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	y = m.Env.PyList_Append(m, f, n)
	a = m.M
	if -1 < y {
		goto b
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto m
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	if T == 2 {
		goto n
	}
	Fn187(m, b+95)
	a = m.M
n:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if S == V {
		goto o
	}
	z = 0
	W = m.G0
	A = 48
	c = W - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	m.G0 = c + A
	ag = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
b:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	s = l + 4
	if y < 0 {
		goto d
	}
	if s != q {
		l = s
		r = r + -4
		goto l
	}
a:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if v == N {
		goto e
	}
p:
	m.Env.Free(m, g)
	a = m.M
e:
	m.G0 = b + 96
	return
h:
	ab = m.G1
	Fn167(m, ab+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if e == j {
		goto a
	}
	J = 8
	K = 12
	Y = m.G1
	Z = m.G0
	i = Z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + J
	aa = m.G1
	L = aa + 595048
	Fn781(m, 0, i+J, L, i+K, L, Y+201971, 205, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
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
	if q == s {
		goto q
	}
	t = l + 4
	F = int32(uint32(r) >> 2)
r:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	I = F + -1
	if I != 0 {
		t = t + 4
		F = I
		goto r
	}
q:
	if v != 0 {
		goto p
	}
	goto e
m:
	Fn189(m, b+16)
	a = m.M
	goto b
	goto d
}
func Fn1257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, d, x, y, z, A, B, c, h, i, C, D int32
	var E, F, G, j, k, f, l, n, o, e, H, I, J, p, K, L int32
	var N, g, q, r, s, O, P int32
	var Q, R int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = m.G18
	if u == v {
		goto e
	}
	w = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d {
		goto c
	}
	x = m.G18
	*(*int32)(unsafe.Add(a, uint32(x))) = d + 1
	if d == 1073741823 {
		goto c
	}
	y = m.G18
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	if d != 0 {
		goto c
	}
	z = m.G18
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c:
	Fn311(m, b+8, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto h
	}
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 203144
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o + 524204
b:
	m.G0 = b + 48
	return
j:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch H + -2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 14:
		goto m
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 81
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 203144
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 523828
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	goto b
g:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	if 0 < G {
		goto n
	}
	Fn224(m, c)
	a = m.M
	goto a
e:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	E = m.G19
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == E))
	goto b
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	goto b
m:
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	R = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if Q^7453010347690127988|(R^8315736636133765933) == 0 {
		goto o
	}
	goto d
k:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if K != 28271 {
		goto d
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(L)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	goto b
l:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (I^26223|(J^102))&65535 != 0 {
		goto d
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	goto b
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, f, n, i, D, o, e, E, F, G, H, I int32
	var g, p, J, q, c, K, L, j, N, O, d, r, s, h, P, t int32
	var u, Q, k, R, S, T, l, v, w int32
	var U, V, W, X, x, Y, Z, aa, ab, y int64
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 461482
	if l1 == 0 {
		goto e
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = m.Env.PyUnicode_FromStringAndSize(m, B+461482, int32(5))
	a = m.M
	if f == 0 {
		goto f
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	i = m.Env.PyDict_GetItemRef(m, C, f, b+16)
	a = m.M
	if i < n {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto h
	}
	o = 0
i:
	d = o
b:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if 0 <= i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 40
	Y = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
a:
	m.G0 = b + 80
	return
k:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G1
	Fn167(m, O+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	j = 8
	x = base.I64_extend_i32_u(L+j) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+j)
	N = m.G1
	Fn347(m, l0+j, N+3932, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if G == 2 {
		goto m
	}
	Fn187(m, b+79)
	a = m.M
m:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if F == I {
		goto k
	}
	g = b + 40
	p = 0
	J = m.G0
	q = 48
	c = J - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(K)
	Fn3039(m, c+36, c+47)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	m.G0 = c + q
	d = e
	goto b
h:
	o = D
	goto i
l:
	Fn189(m, b+40)
	a = m.M
	d = e
	goto b
j:
	if d == 0 {
		goto n
	}
	P = m.G15
	if d == P {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if 1073741823 < l {
		goto a
	}
	w = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
o:
	S = m.G15
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	v = 0
	goto d
n:
	Q = m.G2
	k = 8
	y = base.I64_extend_i32_u(Q+k) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+k)
	R = m.G1
	Fn347(m, l0+k, R+3932, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
p:
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	l = u
	v = d
	goto d
}
func Fn1422(m *base.Module, l0 int32) {
	a := m.M
	var b, r, i, s, e, j, t, k, l, u, v, n, w, x, o, y int32
	var z, W, X, A, B, Y, c, Z, aa, C, D, E, F, G, p, H int32
	var ab, f, ac, I, J, K, d, ad, ae, L, N, O, P, g, Q, R int32
	var S, T, af int32
	var ag, q, ah, U, V, h int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if i == 0 {
		} else {
			s = i << 4
			if s+i == -25 {
			} else {
				m.Env.Free(m, r-s+-16)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if j == 0 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if t == 0 {
			} else {
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				k = e
				l = e + 8
				u = t
				q = (ag ^ -1) & -9187201950435737472
				for {
					if q != 0 {
						o = k
						y = l
						h = q
					} else {
						v = k
						n = l
						for {
							w = n + 8
							x = v + -128
							ah = *(*int64)(unsafe.Add(a, uint32(n)))
							U = -9187201950435737472
							V = ah & U
							if V == U {
								v = x
								n = w
								continue
							}
							break
							break
						}
						o = x
						y = w
						h = V ^ -9187201950435737472
					}
					z = o - base.I32_wrap_i64(base.I64_ctz(h))<<1&240
					W = *(*int32)(unsafe.Add(a, uint32(z+-16)))
					if W == 0 {
					} else {
						X = *(*int32)(unsafe.Add(a, uint32(z+-12)))
						m.Env.Free(m, X)
						a = m.M
					}
					A = u + -1
					if A != 0 {
						k = o
						l = y
						u = A
						q = (h + -1) & h
						continue
					}
					break
					break
				}
			}
			B = j << 4
			if B+j == -25 {
			} else {
				Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
				m.Env.Free(m, Y-B+-16)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c == 0 {
	} else {
		Z = m.G1
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
		if 0 < aa {
			C = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < C {
			} else {
				D = C + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = D
				if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == -1 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b)+128))
		G = *(*int32)(unsafe.Add(a, uint32(b)+132))
		if G == 0 {
		} else {
			p = F
			H = G
			for {
				ab = m.G1
				f = *(*int32)(unsafe.Add(a, uint32(p)))
				ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
				if 0 < ac {
					I = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < I {
					} else {
						J = I + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = J
						if J != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
						}
					}
				} else {
					Fn224(m, f)
					a = m.M
				}
				K = H + -1
				if K != 0 {
					p = p + 8
					H = K
					continue
				}
				break
				break
			}
		}
		if E == 0 {
		} else {
			m.Env.Free(m, F)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == 0 {
	} else {
		ad = m.G1
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
		if 0 < ae {
			L = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < L {
			} else {
				N = L + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = N
				if N != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		} else {
			Fn224(m, d)
			a = m.M
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
	} else {
		g = O
		Q = P
		for {
			R = *(*int32)(unsafe.Add(a, uint32(g)))
			S = *(*int32)(unsafe.Add(a, uint32(R)))
			*(*int32)(unsafe.Add(a, uint32(R))) = S + -1
			if S != 1 {
			} else {
				Fn1372(m, g)
				a = m.M
			}
			T = Q + -1
			if T != 0 {
				g = g + 4
				Q = T
				continue
			}
			break
			break
		}
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
	} else {
		m.Env.Free(m, O)
		a = m.M
	}
	m.Env.Free(m, b)
	a = m.M
	return
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, c, h, e, s, t, u, v, j, w, x, y, k, b, z int32
	var f, l, A, n, o, p, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, q, U, V, W, X, Y, g, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, d int32
	var au int64
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	h = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, h+64204, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	j = m.G2
	w = Fn302(m, c+8, h+62109, 9, e+40, j+167)
	a = m.M
	x = Fn302(m, w, h+58241, 12, e, j+251)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == i {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto c
	}
	f = 1
	l = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = k & f
	if n != 0 {
		goto d
	}
	o = l + 75093
e:
	if n != 0 {
		goto f
	}
	p = 3
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, o, p)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+479830, 4)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209296, 2)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn783(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto i
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+75274, 2)
	a = m.M
	d = ao
	goto a
c:
	q = 1
	if k&q != 0 {
		goto j
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75096, 3)
	a = m.M
	if Y != 0 {
		d = q
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn838(m, c+16, Z+479830, 4)
	a = m.M
	if aa != 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = Fn838(m, c+16, ab+209296, 2)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+48))
	af = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ag = Fn783(m, ae, af, c+16, ad+521756)
	a = m.M
	if ag != 0 {
		d = g
		goto a
	}
	ah = m.G1
	ai = Fn838(m, c+16, ah+75099, 2)
	a = m.M
	if ai == 0 {
		goto h
	}
	d = 1
	goto a
d:
	o = l + 208540
	goto e
f:
	p = 2
	goto g
i:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+208578, 1)
	a = m.M
	d = at
	goto a
}
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, c, h, e, t, j, u, v, w, x, k, y, z, A, l int32
	var b, B, f, n, C, o, p, q, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, r, W, X, Y, Z, aa int32
	var g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, d int32
	var aw int64
	i = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	h = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 12
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, h+62277, j)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	x = m.G2
	k = x + 167
	y = Fn302(m, c+8, h+49719, 4, e+j, k)
	a = m.M
	z = Fn302(m, y, h+43019, 6, e+16, k)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if A == i {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if B&128 != 0 {
		goto c
	}
	f = 1
	n = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	o = l & f
	if o != 0 {
		goto d
	}
	p = n + 75093
e:
	if o != 0 {
		goto f
	}
	q = 3
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, p, q)
	a = m.M
	if F != 0 {
		d = f
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+479830, 4)
	a = m.M
	if K != 0 {
		d = f
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+209296, 2)
	a = m.M
	if Q != 0 {
		d = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = Fn783(m, R, S, T, U)
	a = m.M
	if V != 0 {
		d = f
		goto a
	}
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if al&128 != 0 {
		goto i
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+75274, 2)
	a = m.M
	d = aq
	goto a
c:
	r = 1
	if l&r != 0 {
		goto j
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+75096, 3)
	a = m.M
	if aa != 0 {
		d = r
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	ac = Fn838(m, c+16, ab+479830, 4)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = m.G1
	ae = Fn838(m, c+16, ad+209296, 2)
	a = m.M
	if ae != 0 {
		d = g
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = Fn783(m, ag, ah, c+16, af+521756)
	a = m.M
	if ai != 0 {
		d = g
		goto a
	}
	aj = m.G1
	ak = Fn838(m, c+16, aj+75099, 2)
	a = m.M
	if ak == 0 {
		goto h
	}
	d = 1
	goto a
d:
	p = n + 208540
	goto e
f:
	q = 2
	goto g
i:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+208578, 1)
	a = m.M
	d = av
	goto a
}
func Fn1514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, r, s, f, t, g, C, D, u, E, F, d, G, H int32
	var I, J, K, e, L, h, i, j, N, O, k, v, l, P, Q, R int32
	var S, T, U, V, n, o, p, W, X, q, w, x, Y, Z, aa, ab int32
	var ac, ad, ae, c int32
	var y, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, B+66632, 2)
	a = m.M
	if C != 0 {
		c = s
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto d
	}
	u = 1
	E = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, E+75101, u)
	a = m.M
	if F != 0 {
		c = u
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	if d&8388608 == 0 {
		n = d
		goto b
	}
	if d&134217728 == 0 {
		goto e
	}
	n = d | 16777216
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n | 8388608
	o = r
	p = 9
f:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+p+-2))) = uint8(X)
	q = p + -1
	w = int32(uint32(o) >> 4)
	if w != 0 {
		o = w
		p = q
		goto f
	}
	x = 1
	Y = m.G1
	Z = Fn786(m, l1, x, Y+476257, 2, b+24+q+-1, 9-q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	if Z != 0 {
		c = x
		goto a
	}
g:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+209096, 1)
	a = m.M
	c = ae
a:
	m.G0 = b + 48
	return c
d:
	H = m.G1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75102, 2)
	a = m.M
	if I != 0 {
		c = s
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	e = base.I32_wrap_i64(z)
	if e&8388608 == 0 {
		h = e
		goto c
	}
	if e&134217728 == 0 {
		goto h
	}
	h = e | 16777216
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h | 8388608
	i = r
	j = 9
i:
	N = m.G1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+477012+i&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+j+-2))) = uint8(O)
	k = j + -1
	v = int32(uint32(i) >> 4)
	if v != 0 {
		i = v
		j = k
		goto i
	}
	l = 1
	P = m.G1
	Q = Fn786(m, b+24, l, P+476257, 2, b+40+k+-1, 9-k)
	a = m.M
	if Q != 0 {
		c = l
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75099, 2)
	a = m.M
	if V != 0 {
		c = l
		goto a
	}
	goto g
e:
	G = 10
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(G)
	n = d | 150994944
	goto b
h:
	L = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(L)
	h = e | 150994944
	goto c
}
func Fn1538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, v, l, e, n, g, w, x, j, y, z, f, h, o int32
	var A, B, C, D, E, F, k, d, i, p, q, G, H, I, J, K int32
	var L, r, s, N, O, P, Q, R, S, T, c int32
	var U int64
	t = m.G0
	b = t - 96
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == -1 {
		goto b
	}
	v = m.G1
	l = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	w = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, v+473920, 4)
	a = m.M
	if w != 0 {
		c = l
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto c
	}
	j = 1
	y = m.G1
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, y+75101, j)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f + 516180
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f + 517476
	h = f + 517460
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 28
	o = 6
	A = Fn945(m, l1, f+65324, 19, f+517492, o, b+44, o)
	a = m.M
	if A != 0 {
		c = j
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = D
	s = B
d:
	N = m.G1
	O = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, s, N+209096, 1)
	a = m.M
	c = O
a:
	m.G0 = b + 96
	return c
b:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+473916, 4)
	a = m.M
	c = T
	goto a
c:
	E = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, E+75102, 2)
	a = m.M
	if F != 0 {
		c = l
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 521756
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d + 516180
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 517476
	i = d + 517460
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 20
	p = 92
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + p
	q = 6
	G = Fn945(m, b+28, d+65324, 19, d+517492, q, b+44, q)
	a = m.M
	if G != 0 {
		c = k
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+75099, 2)
	a = m.M
	if L != 0 {
		c = k
		goto a
	}
	r = g
	s = e
	goto d
}
func Fn1545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, g, y, h, z, A, i, B, C, D, E, F, G, H int32
	var I, J, K, L, N, j, k, O, l, n, P, Q, R, S, T, e int32
	var U, V, W, X, o, p, q, r, Y, Z, aa, c, ab, ac, s, ad int32
	var t, u, v, d, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f int32
	var ap int64
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, x+66941, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if z != 0 {
		c = 1
	} else {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if A&128 != 0 {
			S = m.G1
			T = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, S+75096, 3)
			a = m.M
			if T != 0 {
				c = 1
			} else {
				ap = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				U = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				V = Fn838(m, b+16, U+66954, 2)
				a = m.M
				if V != 0 {
					c = e
				} else {
					W = m.G1
					X = Fn838(m, b+16, W+209296, 2)
					a = m.M
					if X != 0 {
						c = e
					} else {
						o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
						p = m.G1
						if o != 0 {
							q = p + 65609
						} else {
							q = p + 65605
						}
						if o != 0 {
							r = 6
						} else {
							r = 4
						}
						Y = Fn838(m, b+16, q, r)
						a = m.M
						if Y != 0 {
							c = e
						} else {
							Z = m.G1
							aa = Fn838(m, b+16, Z+75099, 2)
							a = m.M
							c = aa
						}
					}
				}
			}
		} else {
			i = 1
			B = m.G1
			C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, B+75093, 3)
			a = m.M
			if C != 0 {
				c = i
			} else {
				D = m.G1
				E = *(*int32)(unsafe.Add(a, uint32(l1)))
				F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				G = *(*int32)(unsafe.Add(a, uint32(F)+12))
				H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+66954, 2)
				a = m.M
				if H != 0 {
					c = i
				} else {
					I = m.G1
					J = *(*int32)(unsafe.Add(a, uint32(l1)))
					K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					L = *(*int32)(unsafe.Add(a, uint32(K)+12))
					N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209296, 2)
					a = m.M
					if N != 0 {
						c = i
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
						k = m.G1
						O = *(*int32)(unsafe.Add(a, uint32(l1)))
						if j != 0 {
							l = k + 65609
						} else {
							l = k + 65605
						}
						if j != 0 {
							n = 6
						} else {
							n = 4
						}
						P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
						R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, l, n)
						a = m.M
						c = R
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ab = m.G2
	ac = m.G1
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
	ad = Fn302(m, b+8, ac+66956, 10, b+4, ab+266)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	v = t | u
	if t != s {
		f = v
	} else {
		if u&1 != 0 {
			f = v
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(ad)))
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if ae&128 != 0 {
				ak = m.G1
				al = *(*int32)(unsafe.Add(a, uint32(d)))
				am = *(*int32)(unsafe.Add(a, uint32(d)+4))
				an = *(*int32)(unsafe.Add(a, uint32(am)+12))
				ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208578, 1)
				a = m.M
				f = ao
			} else {
				af = m.G1
				ag = *(*int32)(unsafe.Add(a, uint32(d)))
				ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
				aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75274, 2)
				a = m.M
				f = aj
			}
		}
	}
	m.G0 = b + 32
	return f & 1
}
func Fn1582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, x, o, f, p, i, y, j, g, z, A, k, q, B int32
	var C, D, E, F, r, l, G, s, H, I, J, K, L, N, O, t int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, c int32
	var ac, n int64
	var d, u, e, v float64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	if ac != 1 {
		goto e
	}
	x = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, x+473920, 4)
	a = m.M
	if y != 0 {
		c = o
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&8388608 != 0 {
		goto f
	}
	g = 1
	z = m.G1
	A = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, z+75101, g)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	k = j & 2097152
	d = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if j&268435456 != 0 {
		goto g
	}
	u = base.F64_abs(d)
	if base.F64_ge(u, float64(1e+16)) != 0 {
		goto h
	}
	if base.F64_ne(d, float64(0))&base.F64_lt(u, float64(0.0001)) == 0 {
		goto i
	}
h:
	q = 0
	B = Fn1521(m, l1, d, base.B2i32(k != q))
	a = m.M
	if B == q {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	c = 1
	goto a
b:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+209096, 1)
	a = m.M
	c = ab
	goto a
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	W = Fn1012(m, l1, d, base.B2i32(k != 0), V)
	a = m.M
	if W != 0 {
		c = g
		goto a
	}
	goto b
e:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+473916, 4)
	a = m.M
	c = U
	goto a
i:
	t = 1
	P = Fn806(m, l1, d, base.B2i32(k != 0), t)
	a = m.M
	if P != 0 {
		c = t
		goto a
	}
	goto b
f:
	C = m.G1
	D = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, C+75102, 2)
	a = m.M
	if D != 0 {
		c = o
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 521756
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	r = base.I32_wrap_i64(n)
	l = r & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if r&268435456 != 0 {
		goto j
	}
	v = base.F64_abs(e)
	if base.F64_ge(v, float64(1e+16)) != 0 {
		goto k
	}
	if base.F64_ne(e, float64(0))&base.F64_lt(v, float64(0.0001)) == 0 {
		goto l
	}
k:
	G = Fn1521(m, b+16, e, base.B2i32(l != 0))
	a = m.M
	if G != 0 {
		goto c
	}
d:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+75099, 2)
	a = m.M
	if O == 0 {
		goto b
	}
	c = 1
	goto a
j:
	I = Fn1012(m, b+16, e, base.B2i32(l != 0), base.I32_wrap_i64(int64(uint64(n)>>48)))
	a = m.M
	if I != 0 {
		goto c
	}
	goto d
l:
	s = 0
	H = Fn806(m, b+16, e, base.B2i32(l != s), 1)
	a = m.M
	if H == s {
		goto d
	}
	goto c
	goto c
}
func Fn1583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, n, f, o, h, x, i, g, y, z, j, p, A, B int32
	var C, D, E, q, k, F, r, G, H, I, J, K, L, N, s, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, c int32
	var ab, l int64
	var d, t, e, u float64
	v = m.G0
	b = v - 32
	m.G0 = b
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	if ab != 1 {
		goto e
	}
	w = m.G1
	n = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, w+473920, 4)
	a = m.M
	if x != 0 {
		c = n
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&8388608 != 0 {
		goto f
	}
	g = 1
	y = m.G1
	z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, y+75101, g)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = i & 2097152
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if i&268435456 != 0 {
		goto g
	}
	t = base.F64_abs(d)
	if base.F64_ge(t, float64(1e+16)) != 0 {
		goto h
	}
	if base.F64_ne(d, float64(0))&base.F64_lt(t, float64(0.0001)) == 0 {
		goto i
	}
h:
	p = 0
	A = Fn1521(m, l1, d, base.B2i32(j != p))
	a = m.M
	if A == p {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	c = 1
	goto a
b:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+209096, 1)
	a = m.M
	c = aa
	goto a
g:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	V = Fn1012(m, l1, d, base.B2i32(j != 0), U)
	a = m.M
	if V != 0 {
		c = g
		goto a
	}
	goto b
e:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+473916, 4)
	a = m.M
	c = T
	goto a
i:
	s = 1
	O = Fn806(m, l1, d, base.B2i32(j != 0), s)
	a = m.M
	if O != 0 {
		c = s
		goto a
	}
	goto b
f:
	B = m.G1
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, B+75102, 2)
	a = m.M
	if C != 0 {
		c = n
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 521756
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	q = base.I32_wrap_i64(l)
	k = q & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if q&268435456 != 0 {
		goto j
	}
	u = base.F64_abs(e)
	if base.F64_ge(u, float64(1e+16)) != 0 {
		goto k
	}
	if base.F64_ne(e, float64(0))&base.F64_lt(u, float64(0.0001)) == 0 {
		goto l
	}
k:
	F = Fn1521(m, b+16, e, base.B2i32(k != 0))
	a = m.M
	if F != 0 {
		goto c
	}
d:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+75099, 2)
	a = m.M
	if N == 0 {
		goto b
	}
	c = 1
	goto a
j:
	H = Fn1012(m, b+16, e, base.B2i32(k != 0), base.I32_wrap_i64(int64(uint64(l)>>48)))
	a = m.M
	if H != 0 {
		goto c
	}
	goto d
l:
	r = 0
	G = Fn806(m, b+16, e, base.B2i32(k != r), 1)
	a = m.M
	if G == r {
		goto d
	}
	goto c
	goto c
}
func Fn1585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, Y, Z, D, f, E, h, aa, ab, k, ac, ad, ae, af, ag int32
	var ah, ai, aj, l, ak, al, am, an, ao, ap, aq, F, G, ar, as, at int32
	var H, g, I, i, au, av, n, aw, ax, ay, d, J, K, az, o, aA int32
	var aB, p, aC, aD, q, aE, aF, r, aG, aH, s, aI, aJ, aK, aL, aM int32
	var t, aN, L, j, aO, e, N, O, aP, u, aQ, aR, v, aS, aT, w int32
	var aU, aV, x, aW, aX, y, aY, aZ, a0, a1, a2, P, Q, a3, a4, c int32
	var a5, R, a6, z, S, A, T, a7, U, a8, B, V, C, W int64
	X = m.G0
	b = X - 48
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == -1 {
		goto d
	}
	Z = m.G1
	D = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, Z+68340, 3)
	a = m.M
	if aa != 0 {
		c = D
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ab&128 != 0 {
		goto e
	}
	k = 1
	ac = m.G1
	ad = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ac+75101, k)
	a = m.M
	if ad != 0 {
		c = k
		goto a
	}
	ae = Fn756(m, l0, l1)
	a = m.M
	if ae != 0 {
		c = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = ah
	G = af
f:
	ar = m.G1
	as = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, G, ar+209096, 1)
	a = m.M
	c = as
a:
	m.G0 = b + 48
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	at = m.G1
	H = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(I)+12))
	au = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, at+68337, 3)
	a = m.M
	if au != 0 {
		c = H
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if av&128 != 0 {
		goto g
	}
	n = 1
	aw = m.G1
	ax = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, aw+75101, n)
	a = m.M
	if ax != 0 {
		c = n
		goto a
	}
	ay = m.G0
	d = ay - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K&33554432 != 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(J)))
	if K&67108864 != 0 {
		goto i
	}
	az = Fn911(m, R, l1)
	a = m.M
	s = az
b:
	m.G0 = d + 16
	if s != 0 {
		c = n
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	P = aK
	Q = aI
j:
	a3 = m.G1
	a4 = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, a3+209096, 1)
	a = m.M
	c = a4
	goto a
e:
	ai = m.G1
	aj = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, ai+75102, 2)
	a = m.M
	if aj != 0 {
		c = D
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 521756
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	al = Fn756(m, l0, b+32)
	a = m.M
	if al != 0 {
		c = l
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+75099, 2)
	a = m.M
	if aq != 0 {
		c = l
		goto a
	}
	F = h
	G = f
	goto f
g:
	aL = m.G1
	aM = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, aL+75102, 2)
	a = m.M
	if aM != 0 {
		c = H
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 521756
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	L = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + L
	j = b + 32
	aO = m.G0
	e = aO - L
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O&33554432 != 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(N)))
	if O&67108864 != 0 {
		goto l
	}
	aP = Fn911(m, U, j)
	a = m.M
	y = aP
c:
	m.G0 = e + 16
	if y != 0 {
		c = t
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+75099, 2)
	a = m.M
	if a2 != 0 {
		c = t
		goto a
	}
	P = i
	Q = g
	goto j
i:
	q = 17
	A = R
m:
	aE = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+85823+base.I32_wrap_i64(A)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+q+-2))) = uint8(aF)
	r = q + -1
	T = int64(uint64(A) >> 4)
	if T != 0 {
		q = r
		A = T
		goto m
	}
	aG = m.G1
	aH = Fn786(m, l1, 1, aG+476257, 2, d+r+-1, 17-r)
	a = m.M
	s = aH
	goto b
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(J)))
	o = 17
	z = a6
n:
	aA = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+477012+base.I32_wrap_i64(z)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+o+-2))) = uint8(aB)
	p = o + -1
	S = int64(uint64(z) >> 4)
	if S != 0 {
		o = p
		z = S
		goto n
	}
	aC = m.G1
	aD = Fn786(m, l1, 1, aC+476257, 2, d+p+-1, 17-p)
	a = m.M
	s = aD
	goto b
l:
	w = 17
	C = U
o:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+85823+base.I32_wrap_i64(C)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+w+-2))) = uint8(aV)
	x = w + -1
	W = int64(uint64(C) >> 4)
	if W != 0 {
		w = x
		C = W
		goto o
	}
	aW = m.G1
	aX = Fn786(m, j, 1, aW+476257, 2, e+x+-1, 17-x)
	a = m.M
	y = aX
	goto c
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(N)))
	u = 17
	B = a8
p:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+477012+base.I32_wrap_i64(B)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(aR)
	v = u + -1
	V = int64(uint64(B) >> 4)
	if V != 0 {
		u = v
		B = V
		goto p
	}
	aS = m.G1
	aT = Fn786(m, j, 1, aS+476257, 2, e+v+-1, 17-v)
	a = m.M
	y = aT
	goto c
}
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, u, h, v, i, w, x, j, y, z, A, B, C, D int32
	var E, F, G, H, I, J, k, K, L, l, N, O, P, Q, R, S int32
	var T, e, U, V, W, X, n, Y, o, Z, aa, ab, ac, ad, c, ae int32
	var af, p, ag, q, r, s, d, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, f int32
	var as int64
	t = m.G0
	b = t - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, u+65361, 19)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if w != 0 {
		c = 1
	} else {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if x&128 != 0 {
			S = m.G1
			T = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, S+75096, 3)
			a = m.M
			if T != 0 {
				c = 1
			} else {
				as = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				U = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				V = Fn838(m, b+16, U+65380, 11)
				a = m.M
				if V != 0 {
					c = e
				} else {
					W = m.G1
					X = Fn838(m, b+16, W+209296, 2)
					a = m.M
					if X != 0 {
						c = e
					} else {
						n = m.G1
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
						o = (Y + -1) & 255
						Z = *(*int32)(unsafe.Add(a, uint32(n+597508+o<<2)))
						aa = int32(*(*uint8)(unsafe.Add(a, uint32(n+490076+o))))
						ab = Fn838(m, b+16, Z, aa)
						a = m.M
						if ab != 0 {
							c = e
						} else {
							ac = m.G1
							ad = Fn838(m, b+16, ac+75099, 2)
							a = m.M
							c = ad
						}
					}
				}
			}
		} else {
			j = 1
			y = m.G1
			z = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, y+75093, 3)
			a = m.M
			if z != 0 {
				c = j
			} else {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+65380, 11)
				a = m.M
				if E != 0 {
					c = j
				} else {
					F = m.G1
					G = *(*int32)(unsafe.Add(a, uint32(l1)))
					H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					I = *(*int32)(unsafe.Add(a, uint32(H)+12))
					J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+209296, 2)
					a = m.M
					if J != 0 {
						c = j
					} else {
						k = m.G1
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
						l = (L + -1) & 255
						N = *(*int32)(unsafe.Add(a, uint32(k+597496+l<<2)))
						O = int32(*(*uint8)(unsafe.Add(a, uint32(k+490072+l))))
						P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
						R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, K, N, O)
						a = m.M
						c = R
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ae = m.G2
	af = m.G1
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
	ag = Fn302(m, b+8, af+65391, 11, b+4, ae+112)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	s = q | r
	if q != p {
		f = s
	} else {
		if r&1 != 0 {
			f = s
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(ag)))
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if ah&128 != 0 {
				an = m.G1
				ao = *(*int32)(unsafe.Add(a, uint32(d)))
				ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
				ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208578, 1)
				a = m.M
				f = ar
			} else {
				ai = m.G1
				aj = *(*int32)(unsafe.Add(a, uint32(d)))
				ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
				al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
				am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75274, 2)
				a = m.M
				f = am
			}
		}
	}
	m.G0 = b + 32
	return f & 1
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var av, e, z, r, A, B, C, D, l, s, n, E, F, h, aw, G int32
	var o, H, ax, ay, I, J, K, L, p, N, az, aA, t, O, u, aB int32
	var aC, aD, aE, P, Q, b, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, c, d, aF, aG, aH, aI, q, i, ac, aJ, aK, g, ad, ae, aL int32
	var af, aM, ag, ah, aN int32
	var ai, aj, aO float64
	var f, v, aP, ak, al, am, w, j, an, ao, k, ap, aq, aQ, ar, x int64
	var aR, aS, as, at, y, au int64
	av = m.G0
	e = av - 48
	m.G0 = e
	if base.F64_ne(l2, l2) != 0 {
		goto h
	}
	ai = base.F64_floor(l2)
	if l3&255 == 2 {
		goto i
	}
	z = l3
j:
	r = z & 255
	if r == 1 {
		goto k
	}
	aj = float64(1e+06)
l:
	aO = m.Env.Round(m, base.F64_mul(base.F64_sub(l2, ai), aj))
	a = m.M
	f = base.I64_trunc_sat_f64_s(ai)
	switch r {
	default:
		l = r
		j = f
	case 1:
		goto m
	case 2:
		goto n
	}
c:
	s = 39
	n = l + base.I32_trunc_sat_f64_u(aO)
	if uint32(n) < uint32(l) {
		i = s
		goto b
	}
	if 1000000 <= uint32(n) {
		goto o
	}
	k = j
	F = n
p:
	h = e + 8
	if k < -62167219200 {
		goto q
	}
	if 253402300799 < k {
		goto r
	}
	ap = k + 62167219200
	aq = base.I64_div_u_s(ap, int64(31536000))
	aQ = base.I64_div_u_s(ap, int64(86400))
	if k < -62135683200 {
		as = 0
		goto s
	}
	ar = -1
	x = aq + ar
	aR = base.I64_div_u_s(x, int64(100))
	aS = base.I64_div_u_s(x, int64(400))
	as = int64(uint64(x)>>2) - aR + aS ^ ar
s:
	aw = base.I32_rem_u_s(base.I32_wrap_i64(aQ), int32(365))
	G = base.I32_wrap_i64(as + base.I64_extend_i32_u(aw))
	o = base.I32_wrap_i64(aq)
	H = o & 65535
	ax = base.I32_rem_u_s(H, int32(100))
	if ax == 0 {
		goto t
	}
	I = o & 3
u:
	J = G + 1
	if 32767 <= uint32(G&65535) {
		goto v
	}
	P = base.B2i32(I == 0)
	Q = o
	b = J
w:
	if P != 0 {
		goto x
	}
	R = b & 65535
	if uint32(R) < 32 {
		goto y
	}
	if uint32(R) < 60 {
		goto z
	}
	S = b & 65535
	if uint32(S) < 91 {
		goto A
	}
	if uint32(S) < 121 {
		goto B
	}
	T = b & 65535
	if uint32(T) < 152 {
		goto C
	}
	if uint32(T) < 182 {
		goto D
	}
	U = b & 65535
	if uint32(U) < 213 {
		goto E
	}
	if uint32(U) < 244 {
		goto F
	}
	V = b & 65535
	if uint32(V) < 274 {
		goto G
	}
	if uint32(V) < 305 {
		goto H
	}
	if uint32(b&65535) < 335 {
		goto I
	}
	c = 786432
	d = b + -78
a:
	at = 86400
	y = base.I64_rem_s(k, at)
	if y < 0 {
		goto J
	}
	au = y
K:
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(au)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d<<24 | c | Q&65535
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aF)
d:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aG == 0 {
		goto L
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	i = aH
b:
	ac = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ac+598000+i<<2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac+490244+i))))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
N:
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = e + 48
	return
M:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	af = 60
	aM = base.I32_rem_u_s(q, af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aM)
	ag = 3600
	ah = base.I32_div_u_s(q, ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ah)
	aN = base.I32_div_u_s((q-ah*ag)&65535, af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aN)
	goto e
L:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(q) <= 86399 {
		goto O
	}
	i = s
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 24
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -2147483575
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aI + 41866
	Fn1265(m, l0, e+8, l1)
	a = m.M
	goto e
i:
	z = base.F64_gt(base.F64_abs(l2), float64(2e+10))
	goto j
k:
	aj = float64(1000)
	goto l
n:
	if -1 < f {
		ak = f
		goto f
	}
	if f != int64(-9223372036854775807-1) {
		goto P
	}
	i = 37
	goto b
m:
	v = base.I64_rem_s(f, int64(1000))
	A = base.I32_wrap_i64(v) * 1000
	if v < 0 {
		goto Q
	}
	B = A
R:
	aP = base.I64_div_s(f, int64(1000))
	l = B
	j = v>>63 + aP
	goto c
Q:
	B = A + 1000000
	goto R
f:
	if uint64(ak) < 20000000001 {
		l = 0
		j = f
		goto c
	}
	al = 1000
	am = base.I64_div_s(f, al)
	w = f - am*al
	C = base.I32_wrap_i64(w) * 1000
	if w < 0 {
		goto S
	}
	D = C
T:
	l = D
	j = w>>63 + am
	goto c
P:
	ak = 0 - f
	goto f
S:
	D = C + 1000000
	goto T
o:
	E = base.I32_div_u_s(n, int32(1000000))
	an = base.I64_extend_i32_u(E)
	ao = j + an
	if base.B2i32(an < 0)^base.B2i32(ao < j) != 0 {
		i = s
		goto b
	}
	k = ao
	F = n - E*1000000
	goto p
r:
	aD = 38
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aD)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aE)
	goto d
q:
	aB = 37
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aB)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aC)
	goto d
t:
	ay = base.I32_rem_u_s(H, int32(400))
	I = ay
	goto u
v:
	K = o
	L = J
U:
	p = K + -1
	N = p & 65535
	az = base.I32_rem_u_s(N, int32(100))
	if az == 0 {
		goto V
	}
	t = p & 3
W:
	if t != 0 {
		goto X
	}
	O = 366
Y:
	u = base.I32_extend16_s(O + L)
	if u < 1 {
		K = p
		L = u
		goto U
	}
	P = base.B2i32(t == 0)
	Q = p
	b = u
	goto w
V:
	aA = base.I32_rem_u_s(N, int32(400))
	t = aA
	goto W
X:
	O = 365
	goto Y
Z:
	c = 655360
	d = b + -18
	goto a
aa:
	c = 589824
	d = b + 12
	goto a
ab:
	c = 524288
	d = b + 43
	goto a
ac:
	c = 458752
	d = b + 74
	goto a
ad:
	c = 393216
	d = b + 104
	goto a
ae:
	c = 327680
	d = b + -121
	goto a
af:
	c = 262144
	d = b + -91
	goto a
ag:
	c = 196608
	d = b + -60
	goto a
ah:
	c = 131072
	d = b + -31
	goto a
ai:
	c = 65536
	d = b
	goto a
H:
	c = 655360
	d = b + -17
	goto a
G:
	c = 589824
	d = b + 13
	goto a
F:
	c = 524288
	d = b + 44
	goto a
E:
	c = 458752
	d = b + 75
	goto a
D:
	c = 393216
	d = b + 105
	goto a
C:
	c = 327680
	d = b + -120
	goto a
B:
	c = 262144
	d = b + -90
	goto a
A:
	c = 196608
	d = b + -59
	goto a
z:
	c = 131072
	d = b + -31
	goto a
y:
	c = 65536
	d = b
	goto a
g:
	c = 720896
	d = ab
	goto a
x:
	W = b & 65535
	if uint32(W) < 32 {
		goto ai
	}
	if uint32(W) < 61 {
		goto ah
	}
	X = b & 65535
	if uint32(X) < 92 {
		goto ag
	}
	if uint32(X) < 122 {
		goto af
	}
	Y = b & 65535
	if uint32(Y) < 153 {
		goto ae
	}
	if uint32(Y) < 183 {
		goto ad
	}
	Z = b & 65535
	if uint32(Z) < 214 {
		goto ac
	}
	if uint32(Z) < 245 {
		goto ab
	}
	aa = b & 65535
	if uint32(aa) < 275 {
		goto aa
	}
	if uint32(aa) < 306 {
		goto Z
	}
	if uint32(b&65535) < 336 {
		goto aj
	}
	c = 786432
	d = b + -79
	goto a
I:
	ab = b + -48
	goto g
aj:
	ab = b + -49
	goto g
J:
	au = y + at
	goto K
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, B, e, aa, a0, a1, ab, a2, a3, a4, ac, a5, a6, ad, a7 int32
	var a8, ae, af, t, ag, a9, ba, ah, bb, ai, aj, bc, bd, ak, al, be int32
	var bf, am, C, an, u, bg, D, ao, ap, bh, v, E, g, bi, aq, F int32
	var G, bj, ar, H, I, bk, as, J, K, bl, at, L, N, bm, au, av int32
	var O, bn, aw, h, bo, w, f, bp, ax, P, bq, ay, Q, br, az, R int32
	var bs, aA, S, bt, aB, T, x, bu, aC, y, c, d, z, A, U, aD int32
	var aE, k, l, n, o, p, aF, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, q, bG, bH, bI, bJ, bK, bL, bM, r, aG, i, aH, s, bN int32
	var bO, bP, aI, bQ, bR, aJ, aK, j, bS, aL, bT, aM, bU, aN, bV, V int32
	var aO, W, bW, aP, aQ, aR, X, aS, bX, aT, bY, aU, aV, aW, bZ, b0 int32
	var b1, Y, Z, aX, aY, b2 int32
	aZ = m.G0
	b = aZ - 16
	m.G0 = b
	B = l2 - l3
	if uint32(B) < 5 {
		goto m
	}
	e = l1 + l3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((aa+-48)&255) < 10 {
		goto n
	}
	a0 = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
b:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 1 {
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bI)
c:
	m.G0 = b + 16
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bG)
	goto b
p:
	bE = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bE)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bF)
	goto b
q:
	bC = 22
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bC)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	goto b
r:
	bA = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bA)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bB)
	goto b
m:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(by)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bz)
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if !(uint32((ab+-48)&255) < 10) {
		a2 = 9
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
		a3 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if a4 != 58 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if !(uint32((ac+-48)&255) < 10) {
		a5 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a5)
		a6 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if !(uint32((ad+-48)&255) < 10) {
		a7 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
		a8 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
		goto b
	}
	ae = ab + aa*10
	if 39 < uint32(ae&255) {
		goto q
	}
	af = ad + ac*10
	if 75 < uint32(af&255) {
		goto s
	}
	t = l3 + 5
	if uint32(t) < uint32(l2) {
		goto t
	}
	ag = 0
	n = t
	o = ag
	p = ag
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	aF = -16
	bv = af + aF
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bv)
	bw = ae + aF
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bx)
	goto b
t:
	ah = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if bb != 58 {
		n = t
		o = ah
		p = ah
		goto f
	}
	ai = l3 + 6
	if uint32(l2) <= uint32(ai) {
		goto u
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	if uint32((aj+-48)&255) < 10 {
		goto v
	}
u:
	bc = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bc)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bd)
	goto b
s:
	a9 = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a9)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	goto b
v:
	ak = l3 + 7
	if uint32(l2) <= uint32(ak) {
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	if uint32((al+-48)&255) < 10 {
		goto x
	}
w:
	be = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bf)
	goto b
x:
	am = al + aj*10
	if 75 < uint32(am&255) {
		goto p
	}
	C = am + -16
	an = 0
	u = l3 + 8
	if uint32(l2) <= uint32(u) {
		n = u
		o = an
		p = C
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if bg&253 != 44 {
		n = u
		o = an
		p = C
		goto f
	}
	D = l3 + 9
	if l4&1 == 0 {
		goto y
	}
	ao = 26
	ap = l2 + -9
	if ap == l3 {
		q = ao
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	v = (bh + -48) & 255
	if 9 < uint32(v) {
		q = ao
		goto d
	}
	E = 1
	g = ap - l3
	if g == E {
		c = E
		d = v
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aq = (bi + -48) & 255
	if 9 < uint32(aq) {
		c = E
		d = v
		goto a
	}
	F = v*10 + aq
	G = 2
	if g == G {
		c = G
		d = F
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	ar = (bj + -48) & 255
	if 9 < uint32(ar) {
		c = G
		d = F
		goto a
	}
	H = F*10 + ar
	I = 3
	if g == I {
		c = I
		d = H
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	as = (bk + -48) & 255
	if 9 < uint32(as) {
		c = I
		d = H
		goto a
	}
	J = H*10 + as
	K = 4
	if g == K {
		c = K
		d = J
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	at = (bl + -48) & 255
	if 9 < uint32(at) {
		c = K
		d = J
		goto a
	}
	L = J*10 + at
	N = 5
	if g == N {
		c = N
		d = L
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	au = (bm + -48) & 255
	if 9 < uint32(au) {
		c = N
		d = L
		goto a
	}
	av = L*10 + au
	O = 6
	if g == O {
		k = O
		l = av
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if 10 <= uint32((bn+-48)&255) {
		k = O
		l = av
		goto e
	}
	q = 25
	goto d
e:
	n = k + l3 + 9
	o = l
	p = C
	goto f
a:
	z = 10
	A = 6 - c
	U = 1
z:
	if A&1 == 0 {
		aE = U
		goto A
	}
	aD = U * z
	if A == 1 {
		goto B
	}
	aE = aD
A:
	z = z * z
	A = int32(uint32(A) >> 1)
	U = aE
	goto z
y:
	aw = 26
	if uint32(l2) <= uint32(D) {
		q = aw
		goto d
	}
	h = l1 + D
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = (bo + -48) & 255
	if 9 < uint32(w) {
		q = aw
		goto d
	}
	f = B + -9
	if f == 1 {
		c = 1
		d = w
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	ax = (bp + -48) & 255
	if !(uint32(ax) <= 9) {
		c = 1
		d = w
		goto a
	}
	P = w*10 + ax
	if f == 2 {
		c = 2
		d = P
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ay = (bq + -48) & 255
	if !(uint32(ay) <= 9) {
		c = 2
		d = P
		goto a
	}
	Q = P*10 + ay
	if f == 3 {
		c = 3
		d = Q
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	az = (br + -48) & 255
	if !(uint32(az) <= 9) {
		c = 3
		d = Q
		goto a
	}
	R = Q*10 + az
	if f == 4 {
		c = 4
		d = R
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	aA = (bs + -48) & 255
	if !(uint32(aA) <= 9) {
		c = 4
		d = R
		goto a
	}
	S = R*10 + aA
	if f == 5 {
		c = 5
		d = S
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	aB = (bt + -48) & 255
	if !(uint32(aB) <= 9) {
		c = 5
		d = S
		goto a
	}
	T = S*10 + aB
	if f == 6 {
		k = 6
		l = T
		goto e
	}
	x = 15
C:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	if 9 < uint32((bu+-48)&255) {
		goto D
	}
	aC = x + 1
	if B != aC {
		x = aC
		goto C
	}
	y = f
E:
	if 6 <= uint32(y) {
		k = y
		l = T
		goto e
	}
	c = y
	d = T
	goto a
D:
	y = x + -9
	goto E
B:
	k = c
	l = aD * d
	goto e
o:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) < uint32(l2) {
		goto F
	}
	aX = 0
	aY = l3
G:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b2)
	goto c
F:
	aG = 1
	i = r + aG
	aH = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if 121 < s {
		goto I
	}
	switch s + -43 {
	case 0:
		aK = aG
		j = i
		goto i
	case 1:
		goto j
	case 2:
		aJ = i
		goto k
	default:
	}
	if s == 90 {
		Y = aH
		Z = i
		goto g
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bN = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bN)
	goto c
g:
	if uint32(Z) < uint32(l2) {
		goto H
	}
	aX = 1
	aY = Y
	goto G
i:
	if uint32(l2) <= uint32(j) {
		goto J
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	aL = (bS + -48) & 255
	if uint32(aL) < 10 {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bT = 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bT)
	goto c
k:
	aK = -1
	j = aJ
	goto i
L:
	if uint32(l2) <= uint32(i) {
		goto M
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if bO == 136 {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bP = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bP)
	goto c
I:
	if s == 226 {
		goto L
	}
	if s != 122 {
		goto j
	}
	Y = aH
	Z = i
	goto g
N:
	aI = r + 2
	if uint32(l2) <= uint32(aI) {
		goto O
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if bQ == 146 {
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bR = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	goto c
P:
	aJ = r + 3
	goto k
K:
	aM = j + 1
	if uint32(l2) <= uint32(aM) {
		goto Q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	aN = (bU + -48) & 255
	if uint32(aN) < 10 {
		goto R
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bV = 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bV)
	goto c
R:
	V = j + 2
	if uint32(l2) <= uint32(V) {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	if aO != 58 {
		goto S
	}
	W = j + 3
	if uint32(l2) <= uint32(W) {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+W))))
	aP = bW + -48
	if uint32(aP&255) < 10 {
		aR = aP
		X = W
		goto l
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b1 = 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b1)
	goto c
l:
	aS = X + 1
	if uint32(l2) <= uint32(aS) {
		goto T
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	aT = bX + -48
	if uint32(aT&255) < 10 {
		goto U
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bY = 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bY)
	goto c
S:
	aQ = aO + -48
	if 10 <= uint32(aQ&255) {
		goto h
	}
	aR = aQ
	X = V
	goto l
U:
	aU = 255
	aV = aT&aU*60 + aR&aU*600
	if 3599 < uint32(aV) {
		goto V
	}
	aW = (aN*3600 + aL*36000 + aV) * aK
	if uint32(aW+-86400) < 4294794497 {
		goto W
	}
	Y = aW
	Z = X + 2
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b0 = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b0)
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bZ = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bZ)
	goto c
}
func Fn1798(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, c, j, k, l, n, o, K, p, q, r, s, t, L, u, g int32
	var v, w, x, N, O, y, z, A, B, d, P, e, h, C, Q, R int32
	var S, D, E, b int32
	var F, G, H, i, I, T, f int64
	J = m.G0
	c = J - 48
	m.G0 = c
	j = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k < 0 {
		goto c
	}
	l = j
d:
	switch l {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if G == 1 {
		goto h
	}
	p = 2
i:
	if G == 0 {
		goto j
	}
	q = p
k:
	b = q
a:
	m.G0 = c + 48
	return b
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn812(m, c+8, N)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 0 {
		goto l
	}
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == y {
		goto m
	}
	A = 2
n:
	if z != 0 {
		goto o
	}
	B = 0
p:
	b = B
	goto a
b:
	b = 0
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto b
	}
	s = 2
	t = r << (uint(s) % 32)
	if uint32(t+-9) < 4294967291 {
		b = s
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 3
	H = 0
	g = L
	v = (int32(uint32(t+-4)>>2) + 1) & u << (uint(u) % 32)
	i = H
	I = H
r:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	f = T<<(uint(i)%64) + I
	w = v + -8
	if w != 0 {
		g = g + 4
		v = w
		i = i + 32
		I = f
		goto r
	}
	if 255 < uint64(f) {
		b = 2
		goto a
	}
	if f == 0 {
		goto b
	}
	if f == 1 {
		goto s
	}
	x = 2
t:
	b = x
	goto a
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch K {
	default:
		b = j
		goto a
	case 1:
		goto b
	case 2:
		goto q
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if F == 1 {
		goto u
	}
	n = 2
v:
	if F == 0 {
		goto w
	}
	o = n
x:
	b = o
	goto a
c:
	l = k ^ -2147483648
	goto d
u:
	n = 1
	goto v
w:
	o = 0
	goto x
h:
	p = 1
	goto i
j:
	q = 0
	goto k
s:
	x = 1
	goto t
l:
	d = 2
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 0 {
		goto z
	}
	m.T0[C].(func(*base.Module, int32))(m, h)
	a = m.M
z:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		b = d
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
	b = d
	goto a
m:
	A = y
	goto n
o:
	B = A
	goto p
y:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	if !(0 < S) {
		Fn224(m, e)
		a = m.M
		b = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		b = d
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = d
	goto a
}
func Fn1821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, i, C, p, D, E, F, G, q, r, d, j, s, t, e int32
	var u, H, k, v, I, l, J, K, L, w, N, n, f, O, P, Q int32
	var R, S, g, x, T, y, c, U, h, o, z, A int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	B = m.G0
	b = B - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 43654
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 55050
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 127
	if C != 2 {
		goto d
	}
	D = m.G1
	q = D + 604392
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		t = j
		goto f
	}
	s = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = s
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		k = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H
g:
	if 1073741823 < k {
		goto b
	}
	v = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if e != I {
		o = 0
		goto c
	}
	l = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = V
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 127
	if J != 2 {
		goto h
	}
	w = l + 503708
i:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_GetAttr(m, r, N)
	a = m.M
	if n != 0 {
		o = n
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto j
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	if Q == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if P == S {
		goto l
	}
	g = b + 88
	x = 0
	T = m.G0
	y = 48
	c = T - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Z
	m.G0 = c + y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = b + 88
	aa = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn437(m, b+24)
	a = m.M
	o = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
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
a:
	m.G0 = b + 128
	return
l:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	E = m.G1
	Fn450(m, b+24, E+604388, b+68)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = G
	goto e
h:
	K = m.G1
	L = Fn272(m, K+503704, b+24)
	a = m.M
	w = L
	goto i
j:
	Fn189(m, b+88)
	a = m.M
	goto m
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, p, d, h, l, N, u, q, O, v, P, b, c, j, w, Q int32
	var R, S, T, x, e, f, g, k, y, z, r, A, B, C, D, E int32
	var F, G, U, H, I, J, K, s, i, L, V, W, X, Y, o, n int32
	t = 0
	p = l1 + l2
	if l2 != 0 {
		goto g
	}
	e = l1
	f = t
	g = 0
b:
	if e == p {
		o = f
		n = g
		goto e
	}
	k = p
h:
	y = -1
	z = k + y
	r = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if y < r {
		s = z
		i = r
		goto i
	}
	A = k + -2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.I32_extend8_s(B)
	if C < -64 {
		goto j
	}
	J = A
	K = B & 31
k:
	s = J
	i = K<<6 | r&63
i:
	if uint32(i+-9) < 5 {
		goto c
	}
	if i == 32 {
		goto c
	}
	if uint32(i) < 133 {
		goto a
	}
	L = int32(uint32(i) >> 8)
	switch L + -22 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto a
	case 10:
		goto m
	case 26:
		goto n
	default:
	}
	if L != 0 {
		goto a
	}
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+462138+i&255))))
	if Y&1 == 0 {
		goto a
	}
c:
	if e != s {
		k = s
		goto h
	}
	o = f
	n = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o - n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 + n
	return
g:
	d = l1
	h = t
o:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if l <= -1 {
		goto p
	}
	b = d + 1
	c = l & 255
f:
	j = b - d + h
	if uint32(c+-9) < 5 {
		goto d
	}
	if c == 32 {
		goto d
	}
	if uint32(c) < 133 {
		e = b
		f = j
		g = h
		goto b
	}
	w = int32(uint32(c) >> 8)
	switch w + -22 {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		e = b
		f = j
		g = h
		goto b
	case 10:
		goto r
	case 26:
		goto s
	default:
	}
	if w != 0 {
		e = b
		f = j
		g = h
		goto b
	}
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+462138+c&255))))
	if R&1 == 0 {
		e = b
		f = j
		g = h
		goto b
	}
d:
	if b != p {
		d = b
		h = j
		goto o
	}
	x = 0
	o = x
	n = x
	goto e
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	u = N & 63
	q = l & 31
	if !(4294967263 < uint32(l)) {
		b = d + 2
		c = q<<6 | u
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	v = u<<6 | O&63
	if !(4294967280 <= uint32(l)) {
		b = d + 3
		c = v | q<<12
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	b = d + 4
	c = v<<6 | P&63 | q<<18&1835008
	goto f
r:
	S = m.G1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+462138+c&255))))
	if T&2 == 0 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
s:
	if c != 12288 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
q:
	if c != 5760 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
t:
	o = f - e + k
	n = g
	goto e
j:
	D = k + -3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = base.I32_extend8_s(E)
	if F < -64 {
		goto u
	}
	H = D
	I = E & 15
v:
	J = H
	K = I<<6 | C&63
	goto k
u:
	G = k + -4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = G
	I = U&7<<6 | F&63
	goto v
a:
	goto t
m:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+462138+i&255))))
	if W&2 != 0 {
		goto c
	}
	goto a
n:
	if i == 12288 {
		goto c
	}
	goto a
l:
	if i == 5760 {
		goto c
	}
	goto a
	goto a
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, e, c, aB, aC, aj, aD, aE, aF, aw, aG, ak, aH, ax, aY int32
	var aZ, a0, aI, aJ, a1, al, a2, aK, aL, a3, a4, a5 int32
	var a6, aM, a7, a8, ay, aN, aO, a9, ba, bb, bc, am, an, ae, af, u int64
	var v, w, x, y, z, A, ag, ah, n, bd, be, bf, f, B, C, D int64
	var E, F, G, H, bg, bh, g, o, bi, aP, bj, h, I, J, K, L int64
	var N, O, P, aQ, bk, i, p, aR, aS, bl, j, Q, R, S, T, U int64
	var V, W, bm, k, q, aT, t, ai, ao, ap, aq, ar, as, at, au, r int64
	var l, X, Y, Z, aa, ab, ac, ad, d, s, az, aA, aU, aV, av, aW int64
	var bn int64
	_ = a4
	aX = m.G0
	b = aX - 32
	m.G0 = b
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = (aM + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto d
	}
	if 1 < uint32(c) {
		goto e
	}
	aN = 0
	if c != 1 {
		am = aN
		an = aN
		goto b
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = aO
	an = aO
b:
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	af = ae ^ am
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ah = ag ^ an
	n = (af<<(uint(u)%64) | af&v<<(uint(w)%64) | (af&x<<(uint(y)%64) | af&z<<(uint(A)%64)) | (int64(uint64(ae)>>(uint(A)%64))&z | int64(uint64(ae)>>(uint(y)%64))&x | (int64(uint64(ae)>>(uint(w)%64))&v | int64(uint64(ae)>>(uint(u)%64))))) * (ah ^ -1)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(bd+ay)^(ah<<(uint(u)%64)|ah&v<<(uint(w)%64)|(ah&x<<(uint(y)%64)|ah&z<<(uint(A)%64))|(int64(uint64(ag)>>(uint(A)%64))&z|int64(uint64(ag)>>(uint(y)%64))&x|(int64(uint64(ag)>>(uint(w)%64))&v|int64(uint64(ag)>>(uint(u)%64)))))*af, int64(23))
c:
	ai = t ^ 255
	ao = 56
	ap = 65280
	aq = 40
	ar = 16711680
	as = 24
	at = 4278190080
	au = 8
	r = (ai<<(uint(ao)%64) | ai&ap<<(uint(aq)%64) | (ai&ar<<(uint(as)%64) | ai&at<<(uint(au)%64)) | (int64(uint64(t)>>(uint(au)%64))&at | int64(uint64(t)>>(uint(as)%64))&ar | (int64(uint64(t)>>(uint(aq)%64))&ap | int64(uint64(t)>>(uint(ao)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(ao)%64) | r&ap<<(uint(aq)%64) | (r&ar<<(uint(as)%64) | r&at<<(uint(au)%64)) | (int64(uint64(r)>>(uint(au)%64))&at | int64(uint64(r)>>(uint(as)%64))&ar | (int64(uint64(r)>>(uint(aq)%64))&ap | int64(uint64(r)>>(uint(ao)%64)))) ^ ai*3278503208170049880
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (l ^ -1)
	az = base.I64_rotl((l<<(uint(X)%64)|l&Y<<(uint(Z)%64)|(l&aa<<(uint(ab)%64)|l&ac<<(uint(ad)%64))|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64))&aa|(int64(uint64(l)>>(uint(Z)%64))&Y|int64(uint64(l)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = aw & base.I32_wrap_i64(az)
	aH = 0
f:
	aA = *(*int64)(unsafe.Add(a, uint32(aG+ak)))
	aU = aA ^ int64(uint64(az)>>25)&127*72340172838076673
	aV = (aU ^ -1) & (aU + -72340172838076673) & -9187201950435737472
	if aV == 0 {
		goto g
	}
	av = aV
h:
	ax = aG + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(av)))>>3)+ak)&aw)*136
	aY = *(*int32)(unsafe.Add(a, uint32(ax+-128)))
	if aY != c {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ax+-132)))
	a0 = m.Env.Memcmp(m, aZ, e, c)
	a = m.M
	if a0 == 0 {
		goto j
	}
i:
	aW = (av + -1) & av
	if aW != 0 {
		av = aW
		goto h
	}
g:
	if aA&(aA<<1)&-9187201950435737472 != 0 {
		goto k
	}
	aI = aH + 8
	ak = (ak + aI) & aw
	aH = aI
	goto f
d:
	if 16 < uint32(c) {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = *(*int64)(unsafe.Add(a, uint32(e)))
	f = be ^ bf
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(e+c+-8)))
	g = bg ^ bh
	o = (f<<(uint(B)%64) | f&C<<(uint(D)%64) | (f&E<<(uint(F)%64) | f&G<<(uint(H)%64)) | (int64(uint64(f)>>(uint(H)%64))&G | int64(uint64(f)>>(uint(F)%64))&E | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))))) * (g ^ -1)
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bi+ay)^(g<<(uint(B)%64)|g&C<<(uint(D)%64)|(g&E<<(uint(F)%64)|g&G<<(uint(H)%64))|(int64(uint64(g)>>(uint(H)%64))&G|int64(uint64(g)>>(uint(F)%64))&E|(int64(uint64(g)>>(uint(D)%64))&C|int64(uint64(g)>>(uint(B)%64)))))*f, int64(23))
	goto c
e:
	aB = e + c
	if !(3 < uint32(c)) {
		a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aB+-1))))
		ba = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
		am = ba
		an = a9
		goto b
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(aB+-4))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	am = bc
	an = bb
	goto b
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	aC = e + c + -16
	bj = *(*int64)(unsafe.Add(a, uint32(aC)))
	h = aP ^ bj
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	i = aQ ^ bk
	p = (h<<(uint(I)%64) | h&J<<(uint(K)%64) | (h&L<<(uint(N)%64) | h&O<<(uint(P)%64)) | (int64(uint64(h)>>(uint(P)%64))&O | int64(uint64(h)>>(uint(N)%64))&L | (int64(uint64(h)>>(uint(K)%64))&J | int64(uint64(h)>>(uint(I)%64))))) * (i ^ -1)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = e
	aD = c
	aS = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(aR+ay)^(i<<(uint(I)%64)|i&J<<(uint(K)%64)|(i&L<<(uint(N)%64)|i&O<<(uint(P)%64))|(int64(uint64(i)>>(uint(P)%64))&O|int64(uint64(i)>>(uint(N)%64))&L|(int64(uint64(i)>>(uint(K)%64))&J|int64(uint64(i)>>(uint(I)%64)))))*h, int64(23))
m:
	bl = *(*int64)(unsafe.Add(a, uint32(aj)))
	j = aP ^ bl
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bm = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	k = aQ ^ bm
	q = (j<<(uint(Q)%64) | j&R<<(uint(S)%64) | (j&T<<(uint(U)%64) | j&V<<(uint(W)%64)) | (int64(uint64(j)>>(uint(W)%64))&V | int64(uint64(j)>>(uint(U)%64))&T | (int64(uint64(j)>>(uint(S)%64))&R | int64(uint64(j)>>(uint(Q)%64))))) * (k ^ -1)
	aT = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(aS+aR)^(k<<(uint(Q)%64)|k&R<<(uint(S)%64)|(k&T<<(uint(U)%64)|k&V<<(uint(W)%64))|(int64(uint64(k)>>(uint(W)%64))&V|int64(uint64(k)>>(uint(U)%64))&T|(int64(uint64(k)>>(uint(S)%64))&R|int64(uint64(k)>>(uint(Q)%64)))))*j, int64(23))
	aE = 16
	aF = aD + -16
	if uint32(aE) < uint32(aF) {
		aj = aj + aE
		aD = aF
		aS = aT
		goto m
	}
	t = aT
	goto c
a:
	m.G0 = b + 32
	return
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 0 {
		goto n
	}
	a4 = Fn1860(m, l1, l1+16)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a5
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	goto a
j:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	a1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[1])))
	if !(aJ < a2) {
		Fn224(m, al)
		a = m.M
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto a
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var q, t, p, u, v, w, y, z int32
	var A, j, b, c, d, e, f, g, h, l, i, k, n, r, s, x int64
	var o, B int64
	_ = z
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	j = A ^ l2
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	l = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * -6364136223846793006
	i = l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64)))) ^ j*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	n = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	r = base.I64_rotl(n<<(uint(b)%64)|n&c<<(uint(d)%64)|(n&e<<(uint(f)%64)|n&g<<(uint(h)%64))|(int64(uint64(n)>>(uint(h)%64))&g|int64(uint64(n)>>(uint(f)%64))&e|(int64(uint64(n)>>(uint(d)%64))&c|int64(uint64(n)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = q & base.I32_wrap_i64(r)
	u = 0
b:
	s = *(*int64)(unsafe.Add(a, uint32(t+p)))
	x = s ^ int64(uint64(r)>>25)&127*72340172838076673
	o = (x ^ -1) & (x + -72340172838076673) & -9187201950435737472
c:
	if o == 0 {
		goto d
	}
	v = t - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(o)))>>3)+p)&q<<7
	B = *(*int64)(unsafe.Add(a, uint32(v+-128)))
	if B != l2 {
		o = (o + -1) & o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto e
	}
	z = Fn1861(m, l1, l1+16)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
d:
	if s&(s<<1)&-9187201950435737472 != 0 {
		goto a
	}
	w = u + 8
	p = (p + w) & q
	u = w
	goto b
	goto a
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, r, F, k, d, G, H, I, J, K, e, s, L, t int32
	var c, N, f, u, g, O, P, v, l, w, h, n, x, o, p, y int32
	var Q, R, S, q, i, z, T, A, U, V, B, C, j, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	D = m.G0
	b = D - 128
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = m.Env.PyObject_CallOneArg(m, F, l2)
	a = m.M
	if k != 0 {
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto j
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if I == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if H == K {
		goto l
	}
	e = b + 88
	s = 0
	L = m.G0
	t = 48
	c = L - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	m.G0 = c + t
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
d:
	if k != 0 {
		goto m
	}
	j = b + 88
	ab = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn2039(m, l0, b+48, l2)
	a = m.M
o:
	m.G0 = b + 128
	return
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto e
a:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if i == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2038(m, b+8, U, b+48)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto e
	}
	goto n
l:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	q = S
	goto a
r:
	Q = m.G1
	R = m.G1
	Fn217(m, R+206009, 145, Q+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if f == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u < 1073741824 {
		l = f
		w = u
		goto g
	}
	h = f
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
t:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o != 0 {
		goto u
	}
	q = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	h = l
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		h = 0
		goto b
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if P <= 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		h = g
		goto b
	}
	l = g
	w = v
	goto g
u:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y < 1073741824 {
		goto q
	}
	q = p
	goto a
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, i, o, j, A, B, C, D, p, e, g, E, F, G, q int32
	var H, I, J, K, c, r, L, f, h, s, t, N, O, u, k, P int32
	var l, v, Q, n, R, d, w, x, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, y int64
	z = m.G0
	b = z - 288
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	if o < 0 {
		goto b
	}
	j = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn2040(m, b+8, j+40663, 17, i, l3, A, B)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))))
	if C != 3 {
		goto c
	}
	q = j + 513112
d:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = m.G8
	Fn222(m, b+240, I, H)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if J == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn2042(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ae
	K = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
a:
	m.G0 = b + 288
	return
f:
	n = m.G1
	R = m.G0
	d = R - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 206318
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 495316
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 287
	w = m.G2
	y = 32
	x = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(w+28)<<(uint(y)%64) | base.I64_extend_i32_u(d+x)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(w+x)<<(uint(y)%64) | base.I64_extend_i32_u(d)
	S = m.G1
	Fn217(m, S+3518, d+16, n+494192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G1
	Fn225(m, b+248, Q+40663, 17)
	a = m.M
	goto b
c:
	D = m.G0
	p = 16
	e = D - p
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + 513692
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 67804
	E = m.G2
	Fn196(m, b+240, g+513072, E+298, g+40663, 17, e+4)
	a = m.M
	m.G0 = e + p
	F = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if F != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+244))
	q = G
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	r = 8
	base.MemoryCopy(m, c+r, b+r, int32(200))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	Fn2043(m, l0, l1, b+240, l2, l3)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+208))
	f = L
h:
	if f == -1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if h == f {
		goto i
	}
	s = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = s
	if h != f {
		f = h
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(N)
	af = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
	O = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = O + -1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	k = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		l = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	l = P
l:
	if 1073741823 < l {
		goto a
	}
	v = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	s = f + 1
	goto j
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, d, H, e, h, p, I, j, k, i, J, q, K, r, s int32
	var t, L, N, u, v, l, f, O, g, P, w, n, c, x, y, Q int32
	var R, o, z, S, A, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, B, C, D, E, F int64
	G = m.G0
	b = G - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	e = H
b:
	if e == 0 {
		goto a
	}
	if e <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == e {
		goto d
	}
	p = h
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if h != e {
		e = h
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if I != 3 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if r == -1 {
		goto f
	}
	s = 8
g:
	t = r + s
	L = Fn340(m, k, q, t)
	a = m.M
	if L == 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+136)))
	u = N + 1
	v = 255
	if uint32(u) < uint32(v) {
		goto i
	}
	l = v
j:
	*(*uint8)(unsafe.Add(a, uint32(k)+136)) = uint8(l)
	if uint32(l) <= 49 {
		goto k
	}
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	w = O
l:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	y = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + -1
	if A != 1 {
		goto p
	}
	Fn1376(m, d)
	a = m.M
p:
	m.G0 = b + 96
	return
m:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = m.G1
	W = m.G1
	Fn296(m, W+76155, 43, V+494464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G1
	U = m.G1
	Fn217(m, U+69174, 41, T+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = e + 1
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn1889(m, l0, Q+8, R, j)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(j+20)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+136)))
	S = z - base.B2i32(z != 0)
	*(*uint8)(unsafe.Add(a, uint32(o)+136)) = uint8(S)
	Fn413(m, o, q, t)
	a = m.M
	goto o
h:
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	w = P
	goto l
f:
	s = 0
	goto g
i:
	l = u
	goto j
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, e, y, z, A, f, B, C, D, E, j, F, G, H, I int32
	var J, n, i, g, c, o, p, h, k, l, K, d, q, L int32
	var N, r, s, t, u, v, O, P, Q, R, w int64
	x = m.G0
	b = x - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = m.G14
	if y == z {
		goto d
	}
	A = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f {
		goto a
	}
	B = m.G14
	*(*int32)(unsafe.Add(a, uint32(B))) = f + 1
	if f == 1073741823 {
		goto a
	}
	C = m.G14
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	if f != 0 {
		goto a
	}
	D = m.G14
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a:
	E = Fn445(m, e)
	a = m.M
	if E != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 59405
	F = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if F != 2 {
		goto f
	}
	G = m.G1
	n = G + 604712
g:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g + 1
	if g == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	p = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	h = m.G1
	r = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 112
	return
h:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	k = m.G1
	l = 8
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 492608
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + l
	q = m.G2
	w = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(q+28)<<(uint(w)%64) | base.I64_extend_i32_u(d+l)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(q+l)<<(uint(w)%64) | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3518, d+16, k+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto c
f:
	H = m.G1
	Fn446(m, b+56, H+604708, b+8)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = J
	goto g
}
func Fn1954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, e, h, A, B, f, C, D, E, F, i, G, c, n, o int32
	var g, H, j, I, J, K, L, N, p, k, q, l, O, d, r, s int32
	var P int32
	var Q, t, u, v, w, x, R, S, T, U, y int64
	z = m.G0
	b = z - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = m.G14
	if h == A {
		goto c
	}
	B = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f {
		i = h
		goto a
	}
	C = m.G14
	*(*int32)(unsafe.Add(a, uint32(C))) = f + 1
	if f == 1073741823 {
		i = h
		goto a
	}
	D = m.G14
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	if f != 0 {
		i = h
		goto a
	}
	E = m.G14
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = F
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if G&32 != 0 {
		goto d
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	o = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	g = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 112
	return
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	l = m.G1
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 492608
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 56
	r = m.G2
	y = 32
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(r+28)<<(uint(y)%64) | base.I64_extend_i32_u(d+s)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(r+s)<<(uint(y)%64) | base.I64_extend_i32_u(d)
	P = m.G1
	Fn217(m, P+3518, d+16, l+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = Fn445(m, e)
	a = m.M
	if H != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 59405
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 111
	if I != 2 {
		goto i
	}
	J = m.G1
	p = J + 604712
j:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
k:
	Fn1982(m, l0, e, k)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto b
i:
	K = m.G1
	Fn446(m, b+8, K+604708, b+56)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = N
	goto j
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, n, z, A, B, C, D, E, e, F, g, i, o int32
	var p, q, r, G, H, I, f, J, h, j, k, c, s, K, l, L int32
	var d, t, u, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, v int64
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn2047(m, b+24, x, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto d
	}
	Fn1259(m, b+24)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == -2 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2082(m, l0, l1, E)
	a = m.M
a:
	m.G0 = b + 128
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn1889(m, l0, A+8, l3, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2339(m, b+80, l0, C)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e != 0 {
		goto g
	}
	i = 1
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = m.Env.PyObject_Str(m, p)
	a = m.M
	if q != 0 {
		goto h
	}
	Fn239(m, b+88)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	r = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = m.G1
	H = Fn422(m, p, b+24, b+12, G+517956)
	a = m.M
	if H != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f != 0 {
		goto k
	}
	j = 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = Y
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = m.G1
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(d)
	N = m.G1
	Fn217(m, N+3518, d+16, l+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = m.Env.Malloc(m, e)
	a = m.M
	if g == 0 {
		goto o
	}
	if e == 0 {
		i = g
		goto b
	}
	base.MemoryCopy(m, g, F, e)
	i = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = o
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	h = m.Env.Malloc(m, f)
	a = m.M
	if h == 0 {
		goto n
	}
	if f == 0 {
		j = h
		goto c
	}
	base.MemoryCopy(m, h, J, f)
	j = h
	goto c
}
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, d, H, I, J, K, L, N, O, g, o, P, Q, R, S, T int32
	var p, w, U, x, e, V, h, q, W, X, Y, Z, aa, r, y, ab int32
	var z, f, ac, ad, ae, i, s, af, j, u, A, ag, l, ah, ai, B int32
	var C, t, aj, k, v, D, ak, n, al, am, E, F, b, c int32
	var an, ao, ap, aq, ar, as, at, au int64
	G = m.G0
	d = G - 96
	m.G0 = d
	switch l1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	i = ae
b:
	b = 1
	c = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = d + 96
	return
j:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	aj = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aj == t {
		b = t
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+80))
	v = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if v == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == 0 {
		goto m
	}
	m.T0[D].(func(*base.Module, int32))(m, v)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak == 0 {
		b = t
		c = h
		goto a
	}
	m.Env.Free(m, v)
	a = m.M
	b = t
	c = h
	goto a
n:
	Fn189(m, d+56)
	a = m.M
	goto c
d:
	s = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if af == s {
		b = s
		c = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+40))
	u = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if u == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 0 {
		goto p
	}
	m.T0[A].(func(*base.Module, int32))(m, u)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ag == 0 {
		b = s
		c = g
		goto a
	}
	m.Env.Free(m, u)
	a = m.M
	b = s
	c = g
	goto a
q:
	Fn189(m, d+16)
	a = m.M
	goto d
i:
	h = m.Env.PyObject_Size(m, l2)
	a = m.M
	if -1 < h {
		i = h
		goto b
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto n
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	if Y == 2 {
		goto r
	}
	Fn187(m, d+95)
	a = m.M
r:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if X == aa {
		goto j
	}
	r = d + 56
	y = 0
	ab = m.G0
	z = 48
	f = ab - z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(y)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ac)
	Fn3039(m, f+36, f+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = au
	m.G0 = f + z
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = m.Env.PyObject_Size(m, O)
	a = m.M
	if -1 < g {
		i = g
		goto b
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto q
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	if R == 2 {
		goto s
	}
	Fn187(m, d+95)
	a = m.M
s:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if Q == T {
		goto k
	}
	p = d + 16
	w = 0
	U = m.G0
	x = 48
	e = U - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(w)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(V)
	Fn3039(m, e+36, e+47)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aq
	m.G0 = e + x
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = N
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = K
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	i = I
	goto b
o:
	l = 0
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	if !(l < ai) {
		Fn224(m, j)
		a = m.M
		b = l
		c = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		b = l
		c = g
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		b = l
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = l
	c = g
	goto a
l:
	n = 0
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	if !(n < am) {
		Fn224(m, k)
		a = m.M
		b = n
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		b = n
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		b = n
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = n
	c = h
	goto a
}
func Fn1998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, i, n, u, v, w, x, O, c, o, y, z, P, Q, R, S int32
	var A, T, U, p, k, V, W, B, q, C, r, D, X, Y, Z, l int32
	var g, E, s, b, F, G, aa, t, h, H, ab, j, ac, ad, I, J int32
	var d, e, f, K, L int32
	N = m.G0
	i = N - 48
	m.G0 = i
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(u) < uint32(w) {
		goto c
	}
	x = w
d:
	if uint32(x) <= uint32(n) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = *(*int32)(unsafe.Add(a, uint32(O+n<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		z = o
		goto f
	}
	y = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&4 != 0 {
		goto g
	}
	S = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < A {
		p = z
		goto h
	}
	T = m.G16
	*(*int32)(unsafe.Add(a, uint32(T))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	p = U
h:
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
i:
	k = m.Env.Malloc(m, int32(8))
	a = m.M
	if k == 0 {
		goto j
	}
	V = m.G16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	W = m.G1
	l = k
	g = W + 526372
	E = 0
k:
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
m:
	G = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 50
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa + 43136
	t = 0
	h = 1
	if E != 0 {
		d = b
		e = h
		f = t
		goto a
	}
	if l == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		goto o
	}
	m.T0[H].(func(*base.Module, int32))(m, l)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab == 0 {
		d = b
		e = h
		f = t
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
	d = b
	e = h
	f = t
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
p:
	m.G0 = i + 48
	return
l:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto p
c:
	x = u
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if B != 2 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
s:
	d = r
	e = q
	f = -1
	goto a
q:
	Fn586(m, i+16, B, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+36))
	l = Z
	g = Y
	E = base.B2i32(X == 0)
	goto k
n:
	j = 0
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	if !(j < ad) {
		Fn224(m, g)
		a = m.M
		d = b
		e = h
		f = j
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		d = b
		e = h
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		d = b
		e = h
		f = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	e = h
	f = j
	goto a
}
func Fn2044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, A, g, B, h, d, C, i, j, D, k, b, E, F, G int32
	var l, H, n, e, I, o, p, J, q, c, K, L, N, r, O, s int32
	var f, P, t, u, Q, v, w, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if z&4 != 0 {
		goto b
	}
	A = m.G16
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g {
		goto c
	}
	B = m.G16
	*(*int32)(unsafe.Add(a, uint32(B))) = g + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
d:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto e
	}
	C = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D + 526372
	return
f:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != 2 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if F&4 != 0 {
		goto i
	}
	G = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l {
		goto j
	}
	H = m.G16
	*(*int32)(unsafe.Add(a, uint32(H))) = l + 1
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
k:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526372
	return
a:
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	Fn586(m, l0+8, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if L&32 != 0 {
		goto l
	}
	N = m.G14
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < r {
		goto o
	}
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(O))) = r + 1
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
p:
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto f
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q + 526372
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, l, z, A, B, C, D, d, E, f, h, n, o int32
	var p, q, F, G, H, e, I, g, i, j, r, s, J, k, K, c int32
	var t, u, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, v int64
	w = m.G0
	b = w - 144
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn2047(m, b+24, x, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto d
	}
	Fn1259(m, b+24)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == -2 {
		goto f
	}
	Fn2229(m, l0, l1, l3)
	a = m.M
a:
	m.G0 = b + 144
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn1871(m, l0, A+8, l3, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn2339(m, b+64, l0, C)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if d != 0 {
		goto g
	}
	h = 1
b:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = m.Env.PyObject_Str(m, o)
	a = m.M
	if p != 0 {
		goto h
	}
	Fn239(m, b+72)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	q = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	F = m.G1
	G = Fn422(m, o, b+24, b+12, F+517956)
	a = m.M
	if G != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e != 0 {
		goto k
	}
	i = 1
c:
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j != 0 {
		r = b + 24
		Fn2181(m, r, l3)
		a = m.M
		s = b + 64
		Fn2182(m, s, r)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = -4294967296
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
		X = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+92)) = X
		J = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
		base.MemoryCopy(m, j, s, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		goto a
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 143
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f = m.Env.Malloc(m, d)
	a = m.M
	if f == 0 {
		goto m
	}
	if d == 0 {
		h = f
		goto b
	}
	base.MemoryCopy(m, f, E, d)
	h = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = n
	goto i
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	g = m.Env.Malloc(m, e)
	a = m.M
	if g == 0 {
		goto l
	}
	if e == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g, I, e)
	i = g
	goto c
}
func Fn2276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, i, q, G, H, I, J, K, j, r, s, k, L, N int32
	var O, t, P, Q, g, R, S, T, U, V, l, f, h, u, W, e int32
	var X, v, Y, Z, aa, w, x, ab, ac, n, ad, y, o, z, A, ae int32
	var d, af, p, ag, c, B, C, ah int32
	var ai, aj, ak, D int64
	E = m.G0
	b = E - 112
	m.G0 = b
	F = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	if i <= -1 {
		goto c
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1]))) = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))))
	if G == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	H = m.G1
	Fn232(m, b+24, H+498624, l1, l2, b+8, 2)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ai != 1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = K
	f = I
	h = J
a:
	if l != 1 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
h:
	w = 0
i:
	x = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1]))) = ab + -1
	m.G0 = b + 112
	return w
j:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = m.G1
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	B = m.G2
	D = 32
	C = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+C)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(B+C)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	ah = m.G1
	Fn217(m, ah+3518, c+16, p+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = m.G1
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A + 202213
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	if i != -1 {
		goto m
	}
	ad = m.G2
	y = 8
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(ad+y)<<32 | base.I64_extend_i32_u(o+525684)
	Fn217(m, o+3861, n+y, o+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if j != 0 {
		goto n
	}
	r = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = r
	if j != 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	L = m.G15
	if k == L {
		goto b
	}
	Fn1312(m, b+88, k)
	a = m.M
q:
	Fn2239(m, b+24, l0+8, b+20, b+88)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	w = O
	goto i
n:
	r = j
	goto o
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	l = V
	f = T
	h = U
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 4294967296
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 76
	P = Fn436(m, b+88, t+206342, 16)
	a = m.M
	if P != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	S = m.G1
	l = 1
	f = S + 526028
	h = g
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	goto q
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, h, Z, aa)
	a = m.M
	goto h
f:
	u = m.G1
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 205095
	X = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(X+v)<<32 | base.I64_extend_i32_u(e)
	Y = m.G1
	Fn217(m, Y+3861, e+v, u+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = m.G1
	Fn217(m, z+205296, 125, z+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, x, b, y, e, z, A, k, B, l, n, C, h, i, j, o int32
	var p, q, r, s, D, t, E, F, u, d, f, G, H, I, v, J int32
	var K, L, c, N, O, P, w int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	g = 0
	x = m.G0
	b = x - 544
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(g)
	y = Fn2228(m, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn2079(m, b+24, b+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	h = z
	i = 2
	j = A
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	s = b + 40 | 4
	base.MemoryCopy(m, b+292, s, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(j)
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = D
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	t = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))))
	if E != 3 {
		goto c
	}
	v = t + 509904
d:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = m.G8
	Fn222(m, b+504, K, J)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if L != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	base.MemoryCopy(m, c+28, s, int32(196))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+237)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(j)
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = N
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	w = -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 544
	return
a:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if !(k < 0) {
		B = m.G1
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
		Fn2040(m, b+40, B+40707, 17, e, l4, l, n)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(b)+40))
		h = n
		i = C
		j = l
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = m.G1
	Fn225(m, b+512, P+40707, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G0
	u = 16
	d = F - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + 511724
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 67804
	G = m.G2
	Fn196(m, b+504, f+509864, G+299, f+40707, 17, d+4)
	a = m.M
	m.G0 = d + u
	H = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if H != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+508))
	v = I
	goto d
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn2081(m, b+272)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ad
	O = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	w = 1
	goto f
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, i, G, r, H, k, d, c, s, t, l, I, J, u, h int32
	var e, v, w, n, K, f, o, x, L, y, p, N, O, P, Q, z int32
	var R, q, j, A, S, T, U, V, B, C, W, X, D, E int32
	var F, Y, Z, aa, ab, ac int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = base.I64_extend_i32_u(d) << 32
	c = r + 56
	s = k * 72
	t = 0
h:
	switch i {
	default:
	case 1:
		goto i
	case 2:
		h = g
		e = t
		goto b
	}
	if d != 0 {
		goto j
	}
	h = 1
	e = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == -1 {
		goto k
	}
	w = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n != v {
		goto d
	}
	K = m.G0
	f = K - 16
	m.G0 = f
	o = 4
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = x << 1
	if uint32(o) < uint32(y) {
		goto l
	}
	p = o
m:
	Fn259(m, f+o, x, L, p, 8, 16)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N != 1 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
e:
	Fn224(m, b)
	a = m.M
	goto a
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	switch i {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
r:
	if b == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	return
s:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	if V <= 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
t:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	S = m.G1
	T = m.G1
	Fn217(m, T+206009, 145, S+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch i {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto a
	}
w:
	goto c
i:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if J <= 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		h = g
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	h = g
	e = b
	goto b
j:
	l = m.Env.Malloc(m, d)
	a = m.M
	if l == 0 {
		goto v
	}
	if d == 0 {
		goto x
	}
	base.MemoryCopy(m, l, g, d)
x:
	h = l
	e = d
	goto b
f:
	A = s + -72
	if A != 0 {
		c = c + 72
		s = A
		t = e
		goto h
	}
	goto w
k:
	j = m.Env.Malloc(m, int32(48))
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = F | base.I64_extend_i32_u(h)
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = n + 1
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(c+z)))
	q = R + n<<(uint(z)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = F | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	goto f
l:
	p = y
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.G0 = f + 16
	goto d
q:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	if 0 < X {
		goto o
	}
	goto e
p:
	if b == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	return
}
func Fn2397(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, e, G, t, u, d, H, h, f, o, p, q, v, w, I int32
	var x, J, r, c, y, i, s, j, k, l, n, K, g, z int32
	var L, N, O, P, Q, R, S, T, A, B, C, D, E, U, V, W int64
	F = m.G0
	b = F - 192
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn297(m, b+8, G)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 2 {
		z = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2390(m, b+144, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	if f == 1073741823 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	z = g
c:
	m.G0 = b + 192
	return z
f:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == -1 {
		goto h
	}
	Fn1259(m, e)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = W
	g = 0
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn2022(m, b+80|4, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483620
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
i:
	i = m.Env.Malloc(m, int32(48))
	a = m.M
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	j = c
	k = 0
	l = s
	n = s
	goto b
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	o = *(*int32)(unsafe.Add(a, uint32(b)+156))
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		j = p
		k = h
		l = o
		n = q
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		j = p
		k = h
		l = o
		n = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = p
	k = h
	l = o
	n = q
	goto b
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, r, F, k, d, G, H, I, J, K, e, s, L, t int32
	var c, N, f, u, g, O, P, v, l, w, h, n, x, o, p, y int32
	var Q, R, S, q, i, z, T, A, U, V, B, C, j, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	D = m.G0
	b = D - 128
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = m.Env.PyObject_CallOneArg(m, F, l2)
	a = m.M
	if k != 0 {
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto j
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if I == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if H == K {
		goto l
	}
	e = b + 88
	s = 0
	L = m.G0
	t = 48
	c = L - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	m.G0 = c + t
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
d:
	if k != 0 {
		goto m
	}
	j = b + 88
	ab = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn2039(m, l0, b+48, l2)
	a = m.M
o:
	m.G0 = b + 128
	return
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto e
a:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if i == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2038(m, b+8, U, b+48)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto e
	}
	goto n
l:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	q = S
	goto a
r:
	Q = m.G1
	R = m.G1
	Fn217(m, R+206009, 145, Q+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if f == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u < 1073741824 {
		l = f
		w = u
		goto g
	}
	h = f
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
t:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o != 0 {
		goto u
	}
	q = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	h = l
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		h = 0
		goto b
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if P <= 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		h = g
		goto b
	}
	l = g
	w = v
	goto g
u:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y < 1073741824 {
		goto q
	}
	q = p
	goto a
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, d, J, e, h, q, K, i, j, L, k, l, r, s, N int32
	var t, u, v, O, P, w, x, n, f, Q, g, R, y, o, c, z int32
	var A, S, T, p, B, U, V, W, X, Y, Z, aa, C int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, D, E, F, G, H int64
	I = m.G0
	b = I - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	e = J
c:
	if e == 0 {
		goto a
	}
	if e <= -1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == e {
		goto e
	}
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if h != e {
		e = h
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if K != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k+20)))
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(j+r)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(N+r)))
	if t == -1 {
		goto h
	}
	u = 8
i:
	v = t + u
	O = Fn340(m, l, s, v)
	a = m.M
	if O == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+136)))
	w = P + 1
	x = 255
	if uint32(w) < uint32(x) {
		goto k
	}
	n = x
l:
	*(*uint8)(unsafe.Add(a, uint32(l)+136)) = uint8(n)
	if uint32(n) <= 49 {
		goto m
	}
	f = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	y = Q
n:
	o = *(*int32)(unsafe.Add(a, uint32(y+4)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	A = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + -1
	if C != 1 {
		goto q
	}
	Fn1376(m, d)
	a = m.M
q:
	m.G0 = b + 96
	return
o:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1874(m, l0, Z+8, j, aa)
	a = m.M
	goto b
a:
	X = m.G1
	Y = m.G1
	Fn296(m, Y+76155, 43, X+494464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G1
	W = m.G1
	Fn217(m, W+69174, 41, V+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = e + 1
	goto f
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn1874(m, l0, S+8, T, k)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(k+20)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+136)))
	U = B - base.B2i32(B != 0)
	*(*uint8)(unsafe.Add(a, uint32(p)+136)) = uint8(U)
	Fn413(m, p, s, v)
	a = m.M
	goto b
j:
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	y = R
	goto n
h:
	u = 0
	goto i
k:
	n = w
	goto l
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, n, z, A, B, C, D, E, e, F, g, i, o int32
	var p, q, r, G, H, I, f, J, h, j, k, c, s, K, l, L int32
	var d, t, u, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, v int64
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn2047(m, b+24, x, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto d
	}
	Fn1259(m, b+24)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == -2 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn2082(m, l0, l1, E)
	a = m.M
a:
	m.G0 = b + 128
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn1874(m, l0, A+8, l3, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2339(m, b+80, l0, C)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e != 0 {
		goto g
	}
	i = 1
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = m.Env.PyObject_Str(m, p)
	a = m.M
	if q != 0 {
		goto h
	}
	Fn239(m, b+88)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	r = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = m.G1
	H = Fn422(m, p, b+24, b+12, G+517956)
	a = m.M
	if H != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f != 0 {
		goto k
	}
	j = 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = Y
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = m.G1
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(d)
	N = m.G1
	Fn217(m, N+3518, d+16, l+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = m.Env.Malloc(m, e)
	a = m.M
	if g == 0 {
		goto o
	}
	if e == 0 {
		i = g
		goto b
	}
	base.MemoryCopy(m, g, F, e)
	i = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = o
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	h = m.Env.Malloc(m, f)
	a = m.M
	if h == 0 {
		goto n
	}
	if f == 0 {
		j = h
		goto c
	}
	base.MemoryCopy(m, h, J, f)
	j = h
	goto c
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, ay, H, d, c, I, J, K, u, k, l, i, v, L, N, O int32
	var P, n, w, o, Q, R, S, x, T, U, V, az, aA, W, e, aB int32
	var aC, X, y, p, Y, j, z, q, Z, aa, ab, ac, ad, A, r, s int32
	var ae, af, B, ag, ah, ai, aD, aE, aj, f, aF, aG, ak, al, am, C int32
	var aH, D, aI, b, aJ, aK, aL, aM, aN, aO, aP, an, g, aQ, aR, aS int32
	var aT, ao, h, aU, aV int32
	var ap, aW, aX, aq, E, ar, as, aY, aZ, at, F, au, t, av, aw, ax int64
	G = 0
	ay = m.G0
	H = 160
	d = ay - H
	m.G0 = d
	base.MemoryFill(m, d, G, H)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(c) < uint32(l2) {
		goto b
	}
	if 41 <= uint32(c) {
		goto c
	}
	I = 2
	J = 0
	K = l1
	u = J
	k = J
d:
	l = K
	i = u
	v = d + u<<2
e:
	if l == l1+l2<<(uint(I)%32) {
		ak = k
		goto a
	}
	L = 4
	N = i + 1
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = l + L
	if O == 0 {
		l = P
		i = N
		v = v + L
		goto e
	}
	n = i
	w = l0
	o = v
	Q = c << (uint(I) % 32)
	ap = 0
f:
	if 40 <= uint32(n) {
		goto g
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aq = ap + aW + aX*base.I64_extend_i32_u(O)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(aq)
	E = int64(uint64(aq) >> 32)
	R = 4
	S = Q + -4
	if S != 0 {
		n = n + 1
		w = w + R
		o = o + R
		Q = S
		ap = E
		goto f
	}
	if E == 0 {
		T = c
		goto h
	}
	x = i + c
	if 40 <= uint32(x) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+x<<2))) = base.I32_wrap_i64(E)
	T = c + 1
h:
	U = T + i
	if uint32(U) < uint32(k) {
		goto j
	}
	V = U
k:
	K = P
	u = N
	k = V
	goto d
l:
	aS = m.G1
	aT = m.G0
	ao = 32
	h = aT - ao
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	aU = m.G2
	ax = base.I64_extend_i32_u(aU+ao) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ax | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ax | base.I64_extend_i32_u(h+12)
	aV = m.G1
	Fn217(m, aV+1375, h+16, aS+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G1
	aP = m.G0
	an = 32
	g = aP - an
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	aQ = m.G2
	aw = base.I64_extend_i32_u(aQ+an) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aw | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aw | base.I64_extend_i32_u(g+12)
	aR = m.G1
	Fn217(m, aR+1375, g+16, aO+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 0
	C = 40
	aH = m.G1
	D = aH + 521740
	aI = m.G0
	b = aI - 32
	m.G0 = b
	if uint32(C) < uint32(c) {
		goto m
	}
	aJ = m.G2
	t = base.I64_extend_i32_u(aJ+32) << 32
	if uint32(am) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	aK = m.G1
	Fn217(m, aK+1206, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = 160
	base.MemoryCopy(m, l0, d, al)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ak
	m.G0 = d + al
	return l0
b:
	X = 2
	y = G
	p = 0
	Y = l0
o:
	j = y
	z = d + y<<2
	q = Y
p:
	if q == l0+c<<(uint(X)%32) {
		ak = p
		goto a
	}
	Z = 4
	aa = j + 1
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = q + Z
	if ab == 0 {
		j = aa
		z = z + Z
		q = ac
		goto p
	}
	ad = l2 << (uint(X) % 32)
	A = l1
	r = j
	s = z
	as = 0
q:
	if 40 <= uint32(r) {
		goto l
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	at = as + aY + aZ*base.I64_extend_i32_u(ab)
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(at)
	F = int64(uint64(at) >> 32)
	ae = 4
	af = ad + -4
	if af != 0 {
		ad = af
		A = A + ae
		r = r + 1
		s = s + ae
		as = F
		goto q
	}
	if F == 0 {
		ag = l2
		goto r
	}
	B = j + l2
	if 40 <= uint32(B) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+B<<2))) = base.I32_wrap_i64(F)
	ag = l2 + 1
r:
	ah = ag + j
	if uint32(ah) < uint32(p) {
		goto t
	}
	ai = ah
u:
	y = aa
	p = ai
	Y = ac
	goto o
v:
	az = m.G1
	aA = m.G0
	W = 32
	e = aA - W
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	aB = m.G2
	ar = base.I64_extend_i32_u(aB+W) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ar | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ar | base.I64_extend_i32_u(e+12)
	aC = m.G1
	Fn217(m, aC+1375, e+16, az+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto v
j:
	V = k
	goto k
w:
	aD = m.G1
	aE = m.G0
	aj = 32
	f = aE - aj
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	aF = m.G2
	au = base.I64_extend_i32_u(aF+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = au | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au | base.I64_extend_i32_u(f+12)
	aG = m.G1
	Fn217(m, aG+1375, f+16, aD+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto w
t:
	ai = p
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	aN = m.G1
	Fn217(m, aN+1881, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aL = m.G2
	av = base.I64_extend_i32_u(aL+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av | base.I64_extend_i32_u(b+8)
	aM = m.G1
	Fn217(m, aM+1881, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, j, O, P, b, q, Q, k, R, l, r, h, s, t, u, v int32
	var S, n, w, x, T, U, y, z, A, V, B, W, e, o, C, X int32
	var D, E, F, Y, f, Z, G, aa, ab, ac, H, ad, c, ae, I, af int32
	var d, ag, p, ah, i, ai, J, K, aj, g, ak, L, al, am int32
	var an int64
	N = m.G0
	j = N - 16
	m.G0 = j
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch O {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	}
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if b == q {
		goto e
	}
	Q = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if 2 < uint32(k) {
		goto f
	}
	R = Fn3018(m, k)
	a = m.M
	h = R
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s + -1
	an = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if s != 1 {
		goto h
	}
	Fn3019(m, h)
	a = m.M
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(t)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if t == u {
		goto i
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if S != 1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = Fn439(m)
	a = m.M
	if w == 0 {
		z = n
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n+4)))
	U = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, w, T, U)
	a = m.M
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto l
	}
	z = y
k:
	if x == 2 {
		goto m
	}
	m.Env.PyGILState_Release(m, x)
	a = m.M
m:
	A = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	B = V + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1]))) = B
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 0 {
		goto o
	}
	m.T0[C].(func(*base.Module, int32))(m, o)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	am = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
d:
	m.G0 = j + 16
	return
l:
	K = m.G1
	aj = m.G0
	g = aj - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 50
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 205182
	ak = m.G2
	L = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(ak+L)<<32 | base.I64_extend_i32_u(g)
	al = m.G1
	Fn217(m, al+3861, g+L, K+525868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = m.G1
	ah = m.G0
	i = ah - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p + 38903
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j + 15
	ai = m.G1
	J = ai + 595032
	Fn781(m, 0, i+8, J, i+12, J, p+474670, 65, p+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G1
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I + 204284
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I + 525508
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G1
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H + 204326
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H + 525508
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G1
	ac = m.G1
	Fn296(m, ac+76155, 43, ab+525476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = k + -8
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	if r <= -1 {
		goto p
	}
	h = l
	goto g
j:
	F = m.G1
	Y = m.G0
	f = Y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 204415
	Z = m.G2
	G = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(Z+G)<<32 | base.I64_extend_i32_u(f)
	aa = m.G1
	Fn217(m, aa+3861, f+G, F+525492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if !(0 < B) {
		Fn224(m, e)
		a = m.M
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, s, t, bo, c, L, ax, ay, bp, az, aA, N, O, bq, br, bs int32
	var bt, bu, u, q, P, bv, bw, d, aB, bx, e, Q, aC, aD, by, aE int32
	var aF, R, S, bz, bA, bB, bC, bD, bE, bF, T, v, w, x, U, V int32
	var y, z, bG, f, W, aG, aH, bH, aI, aJ, X, Y, bI, bJ, bK, bL int32
	var bM, aK, aL, aM, bN, A, Z, o, bO, B, bP, g, aa, aN, aO, bQ int32
	var aP, aQ, ab, ac, bR, bS, bT, bU, aR, bV, bW, b, bX, C, bY, h int32
	var ad, aS, aT, bZ, aU, aV, ae, af, b0, b1, b2, b3, aW, b4, b5, aX int32
	var aY, b6, i, ag, aZ, a0, b7, a1, a2, ah, ai, b8, b9, ca, cb, cc int32
	var aj, a3, a4, a5, cd, ce, p, a6, a7, D, cf, j, ak, a8, a9, cg int32
	var ba, bb, al, am, ch, ci, cj, ck, cl, cm, E, F, cn, r, co, k int32
	var bc, cp, l, an, bd, be, cq, bf, bg, ao, ap, cr, cs, ct, cu, cv int32
	var cw, cx, G, H, aq, ar, as, I, J, K, cy, n, at, bh, bi, cz int32
	var bj, bk, au, av, cA, cB, cC, cD, cE, bl, bm, cF, bn int32
	if l2 == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != s {
		u = aw
		goto c
	}
	t = 1
	bo = m.G0
	c = bo - 16
	m.G0 = c
	L = t + s
	if uint32(t) <= uint32(L) {
		goto n
	}
	ax = 0
	Fn257(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = 39
	*(*uint8)(unsafe.Add(a, uint32(P+s))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u-q) < uint32(d) {
		goto o
	}
	if d != 0 {
		T = u
		v = q
		w = P
		goto d
	}
	x = u
	U = q
	V = P
e:
	y = U + d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if x != y {
		aK = V
		goto f
	}
	z = 1
	bG = m.G0
	f = bG - 16
	m.G0 = f
	W = z + x
	if uint32(z) <= uint32(W) {
		goto p
	}
	aG = 0
	Fn257(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = bu
	goto c
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = 8
	aA = ay << 1
	if uint32(L) < uint32(aA) {
		goto r
	}
	N = L
s:
	if uint32(N) < uint32(az) {
		goto t
	}
	O = N
u:
	Fn3040(m, c+4, ay, bp, O, t, t)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq != 1 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = aA
	goto s
t:
	O = az
	goto u
v:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt
	m.G0 = c + 16
	goto q
d:
	if d == 0 {
		x = T
		U = v
		V = w
		goto e
	}
	base.MemoryCopy(m, w+v, bw, d)
	x = T
	U = v
	V = w
	goto e
o:
	aB = 1
	bx = m.G0
	e = bx - 16
	m.G0 = e
	Q = d + q
	if uint32(d) <= uint32(Q) {
		goto w
	}
	aC = 0
	Fn257(m, aC, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = bD
	v = bF
	w = bE
	goto d
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 8
	aF = aD << 1
	if uint32(Q) < uint32(aF) {
		goto y
	}
	R = Q
z:
	if uint32(R) < uint32(aE) {
		goto A
	}
	S = R
B:
	Fn3040(m, e+4, aD, by, S, aB, aB)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != 1 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	R = aF
	goto z
A:
	S = aE
	goto B
C:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	m.G0 = e + 16
	goto x
f:
	aL = 1
	aM = y + aL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	bN = 39
	*(*uint8)(unsafe.Add(a, uint32(aK+y))) = uint8(bN)
	if l2 == aL {
		goto a
	}
	A = l1 + 8
	Z = l2 + -2
	o = aM
D:
	if 2 < uint32(l2) {
		goto E
	}
	b = o
F:
	if Z == 0 {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX != b {
		goto g
	}
	C = 1
	bY = m.G0
	h = bY - 16
	m.G0 = h
	ad = C + b
	if uint32(C) <= uint32(ad) {
		goto H
	}
	aS = 0
	Fn257(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = bM
	goto f
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = 8
	aJ = aH << 1
	if uint32(W) < uint32(aJ) {
		goto J
	}
	X = W
K:
	if uint32(X) < uint32(aI) {
		goto L
	}
	Y = X
M:
	Fn3040(m, f+4, aH, bH, Y, z, z)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bI != 1 {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bJ, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	X = aJ
	goto K
L:
	Y = aI
	goto M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	m.G0 = f + 16
	goto I
E:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != o {
		goto h
	}
	B = 1
	bP = m.G0
	g = bP - 16
	m.G0 = g
	aa = B + o
	if uint32(B) <= uint32(aa) {
		goto O
	}
	aN = 0
	Fn257(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = 44
	*(*uint8)(unsafe.Add(a, uint32(bV+o))) = uint8(bW)
	b = aR
	goto F
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = 8
	aQ = aO << 1
	if uint32(aa) < uint32(aQ) {
		goto P
	}
	ab = aa
Q:
	if uint32(ab) < uint32(aP) {
		goto R
	}
	ac = ab
S:
	Fn3040(m, g+4, aO, bQ, ac, B, B)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bR != 1 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ab = aQ
	goto Q
R:
	ac = aP
	goto S
T:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	m.G0 = g + 16
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 != p {
		E = a6
		F = a7
		goto j
	}
	D = 1
	cf = m.G0
	j = cf - 16
	m.G0 = j
	ak = D + p
	if uint32(D) <= uint32(ak) {
		goto U
	}
	a8 = 0
	Fn257(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 < uint32(b5-b) {
		aj = b
		goto k
	}
	aX = 5
	aY = 1
	b6 = m.G0
	i = b6 - 16
	m.G0 = i
	ag = aX + b
	if uint32(aX) <= uint32(ag) {
		goto V
	}
	aZ = 0
	Fn257(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = 32
	*(*uint8)(unsafe.Add(a, uint32(aW+b))) = uint8(b4)
	p = b + 1
	a6 = aW
	goto i
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = 8
	aV = aT << 1
	if uint32(ad) < uint32(aV) {
		goto W
	}
	ae = ad
X:
	if uint32(ae) < uint32(aU) {
		goto Y
	}
	af = ae
Z:
	Fn3040(m, h+4, aT, bZ, af, C, C)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b0 != 1 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, b1, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ae = aV
	goto X
Y:
	af = aU
	goto Z
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	m.G0 = h + 16
	goto g
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = a3 + aj
	a5 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(ce)
	p = aj + 5
	a6 = a3
	goto i
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = cc
	goto k
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(ag) < uint32(a2) {
		goto ac
	}
	ah = ag
ad:
	if uint32(ah) < uint32(a1) {
		goto ae
	}
	ai = ah
af:
	Fn3040(m, i+4, a0, b7, ai, aY, aY)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b8 != 1 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, b9, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ah = a2
	goto ad
ae:
	ai = a1
	goto af
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	m.G0 = i + 16
	goto ab
j:
	cn = 39
	*(*uint8)(unsafe.Add(a, uint32(E+p))) = uint8(cn)
	r = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	k = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if uint32(k) <= uint32(F-r) {
		goto ah
	}
	bc = 1
	cp = m.G0
	l = cp - 16
	m.G0 = l
	an = k + r
	if uint32(k) <= uint32(an) {
		goto ai
	}
	bd = 0
	Fn257(m, bd, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = cl
	F = cm
	goto j
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = 8
	bb = a9 << 1
	if uint32(ak) < uint32(bb) {
		goto ak
	}
	al = ak
al:
	if uint32(al) < uint32(ba) {
		goto am
	}
	am = al
an:
	Fn3040(m, j+4, a9, cg, am, D, D)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ch != 1 {
		goto ao
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, ci, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	al = bb
	goto al
am:
	am = ba
	goto an
ao:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	m.G0 = j + 16
	goto aj
b:
	J = as + k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	if I != J {
		bl = ar
		goto l
	}
	K = 1
	cy = m.G0
	n = cy - 16
	m.G0 = n
	at = K + I
	if uint32(K) <= uint32(at) {
		goto ap
	}
	bh = 0
	Fn257(m, bh, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if k == 0 {
		ar = G
		as = H
		I = aq
		goto b
	}
	base.MemoryCopy(m, G+H, co, k)
	ar = G
	as = H
	I = aq
	goto b
ah:
	if k == 0 {
		ar = E
		as = r
		I = F
		goto b
	}
	G = E
	H = r
	aq = F
	goto m
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = cw
	H = cx
	aq = cv
	goto m
ai:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = 8
	bg = be << 1
	if uint32(an) < uint32(bg) {
		goto ar
	}
	ao = an
as:
	if uint32(ao) < uint32(bf) {
		goto at
	}
	ap = ao
au:
	Fn3040(m, l+4, be, cq, ap, bc, bc)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cr != 1 {
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ao = bg
	goto as
at:
	ap = bf
	goto au
av:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu
	m.G0 = l + 16
	goto aq
l:
	bm = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	cF = 39
	*(*uint8)(unsafe.Add(a, uint32(bl+J))) = uint8(cF)
	bn = A + 8
	if bn != l1+l2<<3 {
		A = bn
		Z = Z + -1
		o = bm
		goto D
	}
	goto a
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = cE
	goto l
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = 8
	bk = bi << 1
	if uint32(at) < uint32(bk) {
		goto ax
	}
	au = at
ay:
	if uint32(au) < uint32(bj) {
		goto az
	}
	av = au
aA:
	Fn3040(m, n+4, bi, cz, av, K, K)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cA != 1 {
		goto aB
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	au = bk
	goto ay
az:
	av = bj
	goto aA
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	m.G0 = n + 16
	goto aw
}
func Fn3273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, Q, b, e, f, R, S, T, U, V, W, X, s, j, o, Y int32
	var t, u, v, Z, aa, w, x, ab, ac, g, k, y, z, ad, ae, af int32
	var ag, A, p, B, ah, ai, aj, C, l, h, D, E, ak, F, al, G int32
	var H, I, n, J, K, am, L, an, N, O, q, i, r, ao, P, c int32
	d = l0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Q {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 4:
		goto l
	case 5:
		v = 4
		goto e
	case 6, 7:
		goto m
	}
c:
	c = 0
a:
	return c
b:
	return 1
d:
	if e == i {
		goto c
	}
	r = 0
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+i+r))))
	if ao == l1&255 {
		goto b
	}
	P = r + 1
	if e-i != P {
		r = P
		goto n
	}
	c = 0
	goto a
f:
	I = l1 & 255 * 16843009
	n = G
o:
	J = 16843008
	K = b + n
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	L = am ^ I
	an = *(*int32)(unsafe.Add(a, uint32(K+4)))
	N = an ^ I
	O = -2139062144
	if (J-L|L)&(J-N|N)&O != O {
		i = n
		goto d
	}
	q = n + 8
	if uint32(q) <= uint32(H) {
		n = q
		goto o
	}
	i = q
	goto d
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = l1 & 255
	l = ai << 1
	h = aj
g:
	if l == 0 {
		goto c
	}
	D = l + -2
	E = h + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(C) < uint32(ak) {
		l = D
		h = E
		goto g
	}
	F = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	if uint32(C) <= uint32(al&255) {
		c = F
		goto a
	}
	l = D
	h = E
	goto g
q:
	G = 0
	H = e + -8
	goto f
m:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = ag + -28
	p = af * 28
r:
	if p == 0 {
		goto c
	}
	B = A + 28
	ah = Fn3273(m, B, l1)
	a = m.M
	if ah == 0 {
		A = B
		p = p + -28
		goto r
	}
	return 1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto p
	}
	w = 1
	if base.I32_extend8_s(l1) < 0 {
		c = w
		goto a
	}
	x = l1 & 255
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ac
	k = ab << 3
h:
	if k == 0 {
		goto c
	}
	y = k + -8
	z = g + 8
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(x) < uint32(ad) {
		g = z
		k = y
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(x) <= uint32(ae) {
		c = w
		goto a
	}
	g = z
	k = y
	goto h
e:
	Z = *(*int32)(unsafe.Add(a, uint32(d+v)))
	d = Z
	goto i
l:
	v = 12
	goto e
j:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 7 < uint32(e) {
		goto s
	}
	f = 0
	if e == f {
		c = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == l1&255 {
		goto b
	}
	if e == 1 {
		c = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == l1&255 {
		goto b
	}
	if e == 2 {
		c = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T == l1&255 {
		goto b
	}
	if e == 3 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U == l1&255 {
		goto b
	}
	if e == 4 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V == l1&255 {
		goto b
	}
	if e == 5 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W == l1&255 {
		goto b
	}
	if e == 6 {
		c = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if X != l1&255 {
		c = f
		goto a
	}
	goto b
s:
	s = (b + 3) & -4
	if s == b {
		goto q
	}
	j = s - b
	o = 0
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	if Y == l1&255 {
		goto b
	}
	t = o + 1
	if j != t {
		o = t
		goto t
	}
	u = e + -8
	if uint32(u) < uint32(j) {
		i = j
		goto d
	}
	G = j
	H = u
	goto f
}
func Fn3279(m *base.Module, l0 int32) {
	a := m.M
	var i, N, b, j, d, k, s, l, f, n, t, u, o, p, q, v int32
	var O, P, w, x, Q, R, r, S, c, y, z, T, A, U, g, B int32
	var C, D, E, V, h, F, G, H, I, e int32
	var J, K, L, W, X, Y, Z, aa int64
	i = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn3295(m, b, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == i {
		goto c
	}
	k = d << 3
	s = d << 1
	l = i
	f = 0
d:
	if d == f {
		goto e
	}
	n = j + l
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = n + 4
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	p = o + s
	if uint32(p) < uint32(o) {
		goto a
	}
	if 2147483646 < uint32(p) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	q = t + s
	if 2147483646 < uint32(q) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	v = l + 8
	if k != v {
		l = v
		f = f + 1
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(O) <= uint32(d) {
		goto b
	}
	if d != 0 {
		goto g
	}
h:
	m.Env.Free(m, j)
	a = m.M
	A = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(U) <= uint32(g) {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto k
	}
	m.Env.Free(m, B)
	a = m.M
	E = 8
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(V) <= uint32(h) {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto n
	}
	m.Env.Free(m, F)
	a = m.M
	I = 4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
m:
	e = m.Env.Malloc(m, int32(48))
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
q:
	m.G0 = b + 48
	return
p:
	Fn2746(m, 48, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(q)
	r = m.G1
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 530792
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 40
	y = m.G2
	L = 32
	z = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(L)%64) | base.I64_extend_i32_u(c+z)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+z)<<(uint(L)%64) | base.I64_extend_i32_u(c)
	T = m.G1
	Fn217(m, T+3518, c+16, r+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G1
	R = m.G1
	Fn296(m, R+76155, 43, Q+528856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	x = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(int32(uint32(o-t)>>(uint(x)%32)) + x)
	Fn3296(m, b)
	a = m.M
	goto q
g:
	w = m.Env.Realloc(m, j, k)
	a = m.M
	if w != 0 {
		A = w
		goto i
	}
	Fn194(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) < uint32(P) {
		goto h
	}
	goto b
k:
	C = g << 5
	D = m.Env.Realloc(m, B, C)
	a = m.M
	if D != 0 {
		E = D
		goto l
	}
	Fn194(m, 8, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = h * 12
	H = m.Env.Realloc(m, F, G)
	a = m.M
	if H != 0 {
		I = H
		goto o
	}
	Fn194(m, 4, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, Y, b, w, x, y, h, z, Z, aa, d, f, A, g, B, i int32
	var C, D, ab, ac, E, j, k, F, ad, l, G, H, c, I, ae, e int32
	var n, J, o, K, af, L, p, q, ag, ah, ai, aj, N, r, O, P int32
	var Q, R, S, T, ak, s, t, u, U, al, V, W, am, an, X int32
	var ao, ap, aq, ar int64
	v = 0
	Y = m.G0
	b = Y - 400
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	x = *(*int32)(unsafe.Add(a, uint32(w)+324))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y < v {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(w)+324))
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z == 0 {
		d = v
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+z<<3+-4)))
	d = aa
d:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto e
	}
	g = 4
	B = 0
f:
	if uint32(d) < 2 {
		goto g
	}
	i = f + -4
	if i == 0 {
		goto h
	}
	base.MemoryFill(m, g, int32(0), i)
h:
	C = i + g
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
j:
	D = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if ab == D {
		U = D
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+324))
	j = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if j != 0 {
		goto l
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	U = s
k:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao^2|ap == 0 {
		V = 2
		goto m
	}
	Fn3322(m, b+16, l1)
	a = m.M
	Fn3322(m, b+208, l1+656)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V = al
m:
	W = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = aq
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = am
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	ar = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = ar
	an = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = an
	m.G0 = b + 400
	return
n:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = m.G1
	Fn217(m, X+201954, 35, X+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = m.Env.Malloc(m, f)
	a = m.M
	if A == 0 {
		goto n
	}
	g = A
	B = d
	goto f
g:
	if d == 0 {
		goto j
	}
	C = g
	goto i
l:
	F = 0
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ad+j<<3+-4)))
	G = j << 1
	H = l - G
	if uint32(l) < uint32(H) {
		goto o
	}
	c = H
p:
	if uint32(G) < uint32(l) {
		goto q
	}
	s = F
	t = 0
	u = c
	goto b
o:
	c = F
	goto p
q:
	I = 4
	ae = m.G0
	e = ae - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto r
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = 2
	P = N + r<<(uint(O)%32)
	if uint32(c) < uint32(O) {
		S = r
		T = P
		goto t
	}
	Q = c<<2 + -4
	if Q == 0 {
		goto u
	}
	base.MemoryFill(m, P, int32(0), Q)
u:
	R = r + c
	S = R + -1
	T = N + R<<2 + -4
t:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ak
	t = S + 1
	u = c
	goto b
r:
	o = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = K << 1
	if uint32(n) < uint32(L) {
		goto v
	}
	p = n
w:
	if uint32(p) < uint32(o) {
		goto x
	}
	q = p
y:
	Fn3157(m, e+o, K, af, q, I, I)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p = L
	goto w
x:
	q = o
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	m.G0 = e + 16
	goto s
}
func Fn3443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, v, w, x, h, y, Y, Z, d, f, z, g, A, i, B int32
	var C, aa, ab, D, j, k, E, ac, l, F, G, c, H, ad, e, n int32
	var I, o, J, ae, K, p, q, af, ag, ah, ai, L, r, N, O, P int32
	var Q, R, S, aj, s, t, u, T, ak, U, V, al, am, W int32
	var an, ao, ap, aq int64
	X = m.G0
	b = X - 400
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aa == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(ab)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an^2|ao == 0 {
		U = 2
		goto n
	}
	Fn3322(m, b+16, l1)
	a = m.M
	Fn3322(m, b+208, l1+656)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U = ak
n:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ap
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = al
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	aq = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = aq
	am = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = am
	m.G0 = b + 400
	return
o:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	W = m.G1
	Fn217(m, W+201954, 35, W+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+y<<3+-4)))
	d = Z
	goto e
f:
	z = m.Env.Malloc(m, f)
	a = m.M
	if z == 0 {
		goto o
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ac+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto p
	}
	c = G
q:
	if uint32(F) < uint32(l) {
		goto r
	}
	s = E
	t = 0
	u = c
	goto b
p:
	c = E
	goto q
r:
	H = 4
	ad = m.G0
	e = ad - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto s
	}
	I = 0
	Fn257(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto u
	}
	P = c<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aj
	t = R + 1
	u = c
	goto b
s:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto w
	}
	p = n
x:
	if uint32(p) < uint32(o) {
		goto y
	}
	q = p
z:
	Fn3157(m, e+o, J, ae, q, H, H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 1 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	p = K
	goto x
y:
	q = o
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	m.G0 = e + 16
	goto t
}
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, c, aq, B, C, ar, f, Q, as, at, au, D, R, av, S int32
	var q, g, T, U, aw, ax, ay, V, W, az, aA, d, h, aB, X, E int32
	var aC, Y, aD, i, j, r, k, Z, aa, aE, aF, l, s, ab, aG, n int32
	var t, aH, u, F, aI, v, w, G, H, o, p, aJ, ac, x, y, aK int32
	var ad, z, A, I, J, ae, aL, aM, aN, af, K, ag, aO, L, N, ah int32
	var ai, O, aj, aP, aQ, aR, aS, ak, al, am, an, P, ao, aT, aU, aV int32
	var aW, e int32
	ap = m.G0
	b = ap - 16
	m.G0 = b
	c = l0
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aq {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 4:
		goto r
	case 5:
		ae = 4
		goto e
	case 6, 7:
		goto s
	}
t:
	e = 1
a:
	m.G0 = b + 16
	return e
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn3216(m, b, an+4)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV == 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, aW)
	a = m.M
u:
	e = base.B2i32(aU == 0)
	goto a
g:
	am = ak
	an = s
	P = al
	ao = l1
	goto f
h:
	ak = F
	al = t
	goto g
i:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	Fn3219(m, b, ai+4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if aR == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, aS)
	a = m.M
v:
	e = base.B2i32(aQ == 0)
	goto a
c:
	ah = l1
	ai = s
	O = L
	aj = N
	goto i
w:
	Fn194(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn194(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = aN + -28
	K = aM * 28
A:
	if K == 0 {
		goto t
	}
	ag = af + 28
	aO = Fn3453(m, ag, l1)
	a = m.M
	if aO != 0 {
		af = ag
		K = K + -28
		goto A
	}
	e = 0
	goto a
e:
	aL = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	c = aL
	goto o
r:
	ae = 12
	goto e
q:
	s = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != 1 {
		goto B
	}
	if ab != 0 {
		goto C
	}
	e = 0
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = m.G0
	f = ar - 16
	m.G0 = f
	Q = 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as != Q {
		goto D
	}
	if C == 0 {
		l = Q
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = B
E:
	R = D + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	S = av & 255
	q = at << 1
	g = au
j:
	if q == 0 {
		goto F
	}
	T = q + -2
	U = g + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(S) < uint32(aw) {
		q = T
		g = U
		goto j
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ax&255) < uint32(S) {
		q = T
		g = U
		goto j
	}
k:
	l = 0
b:
	m.G0 = f + 16
	e = l
	goto a
D:
	Fn459(m, f+4, B, C)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ay != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if V != 0 {
		goto G
	}
	l = 1
	goto b
F:
	if R == B+C {
		l = 1
		goto b
	}
	D = R
	goto E
G:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = W
H:
	h = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if h <= -1 {
		goto I
	}
	i = d + 1
	j = h & 255
d:
	r = aA << 3
	k = az
l:
	if r == 0 {
		goto J
	}
	Z = r + -8
	aa = k + 8
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(j) < uint32(aE) {
		r = Z
		k = aa
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(aF) < uint32(j) {
		r = Z
		k = aa
		goto l
	}
	goto k
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	X = aB & 63
	E = h & 31
	if !(4294967263 < uint32(h)) {
		i = d + 2
		j = E<<6 | X
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Y = X<<6 | aC&63
	if !(4294967280 <= uint32(h)) {
		i = d + 3
		j = Y | E<<12
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	i = d + 4
	j = Y<<6 | aD&63 | E<<18&1835008
	goto d
J:
	if i == W+V {
		l = 1
		goto b
	}
	d = i
	goto H
C:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(o) <= uint32(p) {
		goto K
	}
	if p != 0 {
		goto L
	}
	L = 0
	N = 1
	goto c
B:
	if ab != 0 {
		e = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(n) <= uint32(t) {
		goto M
	}
	if t != 0 {
		goto N
	}
	ak = 4
	al = 0
	goto g
M:
	if n != 0 {
		goto O
	}
	G = 4
	H = 0
m:
	am = G
	an = l1
	P = H
	ao = s
	goto f
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = t << 3
	F = Fn252(m, u, 4)
	a = m.M
	if F == 0 {
		goto z
	}
	if u == 0 {
		goto h
	}
	base.MemoryCopy(m, F, aH, u)
	goto h
O:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = n << 3
	w = Fn252(m, v, 4)
	a = m.M
	if w == 0 {
		goto y
	}
	if v == 0 {
		G = w
		H = n
		goto m
	}
	base.MemoryCopy(m, w, aI, v)
	G = w
	H = n
	goto m
K:
	if o != 0 {
		goto P
	}
	I = 0
	J = 1
n:
	ah = s
	ai = l1
	O = I
	aj = J
	goto i
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = 1
	x = p << (uint(ac) % 32)
	y = Fn252(m, x, ac)
	a = m.M
	if y == 0 {
		goto x
	}
	if x == 0 {
		L = p
		N = y
		goto c
	}
	base.MemoryCopy(m, y, aJ, x)
	L = p
	N = y
	goto c
P:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = 1
	z = o << (uint(ad) % 32)
	A = Fn252(m, z, ad)
	a = m.M
	if A == 0 {
		goto w
	}
	if z == 0 {
		I = o
		J = A
		goto n
	}
	base.MemoryCopy(m, A, aK, z)
	I = o
	J = A
	goto n
}
func Fn3464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, c, i, g, f, v, w, j, k, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, d, h, l, n, o int32
	var p, O, P, Q, R, S, T, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, r int32
	var s int64
	t = m.G0
	b = t - 32
	m.G0 = b
	u = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, u+476292, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = w & 8388608
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		d = i
		goto a
	}
	if j == 0 {
		goto f
	}
	k = 1
	x = m.G1
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, x+208868, k)
	a = m.M
	if y != 0 {
		d = k
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto g
	}
	C = m.G1
	D = Fn436(m, b+16, C+85884, 5)
	a = m.M
	if D == 0 {
		goto d
	}
h:
	d = 1
a:
	h = 1
	l = d
i:
	n = 1
	o = h + n
	if l&n != 0 {
		goto b
	}
	p = l0 + h
	if j != 0 {
		goto j
	}
	O = m.G1
	P = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, O+208540, 2)
	a = m.M
	if P != 0 {
		e = 1
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q != 0 {
		goto k
	}
	R = m.G1
	S = Fn436(m, l1, R+85884, 5)
	a = m.M
	e = S
c:
	if o != 256 {
		h = o
		l = e
		goto i
	}
	if e != 0 {
		r = 1
		goto l
	}
	ad = m.G1
	ae = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, ad+476293, 1)
	a = m.M
	r = ae
l:
	m.G0 = b + 32
	return r
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 0 {
		goto m
	}
	J = m.G1
	K = Fn436(m, l1, J+85884, 5)
	a = m.M
	d = K
	goto a
d:
	G = m.G1
	H = Fn838(m, b, G+75099, 2)
	a = m.M
	d = H
	goto a
g:
	E = m.G1
	F = Fn436(m, b+16, E+85889, 4)
	a = m.M
	if F != 0 {
		goto h
	}
	goto d
m:
	L = m.G1
	N = Fn436(m, l1, L+85889, 4)
	a = m.M
	d = N
	goto a
e:
	ab = m.G1
	ac = Fn838(m, b, ab+75099, 2)
	a = m.M
	e = ac
	goto c
b:
	e = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 521756
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if W != q {
		goto n
	}
	X = m.G1
	Y = Fn436(m, b+16, X+85889, 4)
	a = m.M
	if Y != 0 {
		goto b
	}
	goto e
k:
	T = m.G1
	U = Fn436(m, l1, T+85889, 4)
	a = m.M
	e = U
	goto c
n:
	Z = m.G1
	aa = Fn436(m, b+16, Z+85884, 5)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, v, w, x, h, y, Y, Z, d, f, z, g, A, i, B int32
	var C, aa, ab, D, j, k, E, ac, l, F, G, c, H, ad, e, n int32
	var I, o, J, ae, K, p, q, af, ag, ah, ai, L, r, N, O, P int32
	var Q, R, S, aj, s, t, u, T, ak, U, V, al, am, W int32
	var an, ao, ap, aq int64
	X = m.G0
	b = X - 400
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aa == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(ab)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an^2|ao == 0 {
		U = 2
		goto n
	}
	Fn3322(m, b+16, l1)
	a = m.M
	Fn3322(m, b+208, l1+656)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U = ak
n:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ap
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = al
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	aq = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = aq
	am = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = am
	m.G0 = b + 400
	return
o:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	W = m.G1
	Fn217(m, W+201954, 35, W+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+y<<3+-4)))
	d = Z
	goto e
f:
	z = m.Env.Malloc(m, f)
	a = m.M
	if z == 0 {
		goto o
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ac+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto p
	}
	c = G
q:
	if uint32(F) < uint32(l) {
		goto r
	}
	s = E
	t = 0
	u = c
	goto b
p:
	c = E
	goto q
r:
	H = 4
	ad = m.G0
	e = ad - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto s
	}
	I = 0
	Fn257(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto u
	}
	P = c<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aj
	t = R + 1
	u = c
	goto b
s:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto w
	}
	p = n
x:
	if uint32(p) < uint32(o) {
		goto y
	}
	q = p
z:
	Fn3157(m, e+o, J, ae, q, H, H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 1 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	p = K
	goto x
y:
	q = o
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	m.G0 = e + 16
	goto t
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, d, x, U, V, y, W, X, z, Y, b, u, v, f, A, c int32
	var g, h, B, C, i, j, D, E, k, l, F, G, n, o, H, I int32
	var p, q, J, K, r, s, L, N, Z, aa, O, ab, P, Q, R, S int32
	var ac, e, ad, t, w, ae, af int32
	var ag, ah, ai, aj, ak int64
	T = m.G0
	d = T - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if U != 0 {
		goto f
	}
	V = m.G1
	y = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch W {
	default:
		b = V + 225505
		u = 0
		v = y
		f = y
	case 1:
		goto g
	case 2:
		goto h
	}
b:
	A = f << 1
	c = m.Env.Malloc(m, A)
	a = m.M
	if c == 0 {
		goto i
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(h) < uint32(g) {
		goto j
	}
	B = h
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(B)
	if uint32(g) < uint32(h) {
		goto l
	}
	C = h
m:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if v != 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if uint32(j) < uint32(i) {
		goto n
	}
	D = j
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(D)
	if uint32(i) < uint32(j) {
		goto p
	}
	E = j
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(E)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if uint32(l) < uint32(k) {
		goto r
	}
	F = l
s:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(F)
	if uint32(k) < uint32(l) {
		goto t
	}
	G = l
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if uint32(o) < uint32(n) {
		goto v
	}
	H = o
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(H)
	if uint32(n) < uint32(o) {
		goto x
	}
	I = o
y:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(I)
	if u != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if uint32(q) < uint32(p) {
		goto z
	}
	J = q
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(J)
	if uint32(p) < uint32(q) {
		goto B
	}
	K = q
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(K)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if uint32(s) < uint32(r) {
		goto D
	}
	L = s
E:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(L)
	if uint32(r) < uint32(s) {
		goto F
	}
	N = s
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
c:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn3212(m, d)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if aa != 0 {
		goto H
	}
I:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+23)))
	if ab == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto a
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = -1
	ac = int32(*(*int8)(unsafe.Add(a, uint32(R+P<<(uint(Q)%32)+S))))
	if S < ac {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		w = Q
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = m.Env.Malloc(m, e)
	a = m.M
	if t == 0 {
		goto J
	}
	if e == 0 {
		w = t
		goto d
	}
	base.MemoryCopy(m, t, ad, e)
	w = t
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ai
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == 0 {
		goto e
	}
	m.Env.Free(m, R)
	a = m.M
e:
	m.G0 = d + 16
	return
H:
	Fn3709(m, d)
	a = m.M
	goto I
i:
	Fn194(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G1
	Fn217(m, O+225259, 83, O+571476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = m.G1
	b = Y + 225535
	u = 1
	v = 0
	f = 4
	goto b
g:
	X = m.G1
	z = 0
	b = X + 225521
	u = z
	v = z
	f = 6
	goto b
j:
	B = g
	goto k
l:
	C = g
	goto m
n:
	D = i
	goto o
p:
	E = i
	goto q
r:
	F = k
	goto s
t:
	G = k
	goto u
v:
	H = n
	goto w
x:
	I = n
	goto y
z:
	J = p
	goto A
B:
	K = p
	goto C
D:
	L = r
	goto E
F:
	N = r
	goto G
a:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
J:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3709(m *base.Module, l0 int32) {
	a := m.M
	var aB, n, b, aC, aD, f, w, N, aE, O, x, P, aF, aG, aH, aI int32
	var Q, aJ, aK, y, R, aL, aM, aN, g, z, S, aO, T, A, U, aP int32
	var aQ, aR, aS, aT, B, V, W, X, aU, C, o, Y, D, p, r, k int32
	var aV, aW, Z, c, aX, aY, aa, ab, q, ac, ad, s, t, ae, af, aZ int32
	var a0, h, E, ag, a1, ah, F, ai, a2, a3, a4, a5, a6, u, aj, ak int32
	var a7, a8, a9, ba, bb, bc, al, d, bd, be, v, i, G, am, an, bf int32
	var bg, bh, j, H, ao, bi, ap, I, aq, bj, bk, bl, bm, bn, J, ar int32
	var as, bo, bp, bq, at, e, br, bs, K, l, au, av, L, bt, aw, ax int32
	var bu, bv int32
	var ay, az, aA int64
	aB = m.G0
	n = aB - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 0 {
		goto b
	}
	aD = m.G0
	f = aD - 16
	m.G0 = f
	w = 4
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = N << 1
	if uint32(w) < uint32(O) {
		goto i
	}
	x = w
j:
	P = 1
	Fn3691(m, f+w, N, aE, x, P, 2)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF != P {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aG, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = n + 16
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != 0 {
		goto l
	}
	C = y
	o = b
m:
	if b == 1 {
		v = C
		i = o
		goto c
	}
	Y = 0
	D = C
	p = Y
	r = Y
n:
	k = o + p
	if uint32(p) < uint32(k) {
		goto o
	}
	aV = m.G1
	aW = m.G0
	Z = 32
	c = aW - Z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aX = m.G2
	ay = base.I64_extend_i32_u(aX+Z) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay | base.I64_extend_i32_u(c+12)
	aY = m.G1
	Fn217(m, aY+1375, c+16, aV+534556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = 65280
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(aK)
	goto a
i:
	x = O
	goto j
k:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	m.G0 = f + 16
	goto b
l:
	aL = R + -1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != aM {
		B = y
		goto d
	}
	aN = m.G0
	g = aN - 16
	m.G0 = g
	z = 4
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = S << 1
	if uint32(z) < uint32(T) {
		goto p
	}
	A = z
q:
	U = 1
	Fn3691(m, g+z, S, aO, A, U, 2)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aP != U {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	W = b + V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	X = B + b<<(uint(V)%32)
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(aL)
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aU)
	C = B
	o = W
	goto m
s:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = aT
	goto d
p:
	A = T
	goto q
r:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	m.G0 = g + 16
	goto s
c:
	G = b + -1
	if uint32(i) <= uint32(G) {
		goto t
	}
	am = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v+G<<(uint(am)%32)+am))))
	if an == 255 {
		K = v
		l = i
		goto e
	}
	bf = an + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != bg {
		J = v
		goto f
	}
	bh = m.G0
	j = bh - 16
	m.G0 = j
	H = 4
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = ao << 1
	if uint32(H) < uint32(ap) {
		goto u
	}
	I = H
v:
	aq = 1
	Fn3691(m, j+H, ao, bi, I, aq, 2)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bj != aq {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v = u
	i = o + q
	goto c
y:
	bb = m.G1
	bc = m.G0
	al = 32
	d = bc - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	bd = m.G2
	az = base.I64_extend_i32_u(bd+al) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az | base.I64_extend_i32_u(d+12)
	be = m.G1
	Fn217(m, be+1375, d+16, bb+534572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a9 = m.G1
	ba = m.G1
	Fn296(m, ba+76155, 43, a9+593876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a7 = m.G1
	a8 = m.G1
	Fn296(m, a8+76155, 43, a7+593892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = D + r
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	if ab == 255 {
		goto B
	}
	q = p + 1
	if uint32(k) <= uint32(q) {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	if ac == 0 {
		goto z
	}
	ad = 255
	s = (ab + 1) & ad
	t = (ac + -1) & ad
	if uint32(t) < uint32(s) {
		goto C
	}
	ae = t
D:
	if uint32(s) < uint32(t) {
		goto E
	}
	af = t
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != aZ {
		u = D
		goto g
	}
	a0 = m.G0
	h = a0 - 16
	m.G0 = h
	E = 4
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = ag << 1
	if uint32(E) < uint32(ah) {
		goto G
	}
	F = E
H:
	ai = 1
	Fn3691(m, h+E, ag, a1, F, ai, 2)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a2 != ai {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a3, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto A
C:
	ae = s
	goto D
E:
	af = s
	goto F
g:
	aj = u + o<<1 + r
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(af)
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + ak
	*(*uint8)(unsafe.Add(a, uint32(aj+ak))) = uint8(ae)
	if b+-1 == q {
		goto x
	}
	D = u
	p = q
	r = r + 2
	goto n
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = a6
	goto g
G:
	F = ah
	goto H
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	m.G0 = h + 16
	goto J
e:
	if uint32(l) < uint32(b) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l == b {
		goto a
	}
	au = l - b
	av = au << 1
	if av == 0 {
		goto L
	}
	base.MemoryCopy(m, K, K+b<<1, av)
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	goto a
t:
	bp = m.G1
	bq = m.G0
	at = 32
	e = bq - at
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	br = m.G2
	aA = base.I64_extend_i32_u(br+at) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA | base.I64_extend_i32_u(e+12)
	bs = m.G1
	Fn217(m, bs+1375, e+16, bp+534540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = 1
	as = J + i<<(uint(ar)%32)
	bo = 255
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bf)
	K = J
	l = i + ar
	goto e
M:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = bn
	goto f
u:
	I = ap
	goto v
w:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	m.G0 = j + 16
	goto M
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	L = n + 4
	bt = m.G1
	aw = bt + 534252
	ax = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if bu != 1 {
		goto N
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	Fn241(m, ax, bv, l, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn241(m, 0, ax, l, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, c, g, U, i, V, W, q, X, D, E, r, F, s, G, H int32
	var Y, t, j, Z, b, f, aa, u, I, ab, J, K, ac, ad, ae, k int32
	var af, ag, ah, v, ai, l, w, L, h, x, N, y, O, aj, P, n int32
	var o, p, d, z, Q, ak, A, R, al, am, e, S, an, ao int32
	var ap, B, aq, ar, C int64
	T = m.G0
	c = T - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 1 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if V != W {
		goto c
	}
	q = m.Env.Malloc(m, int32(1))
	a = m.M
	if q == 0 {
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(X)
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
j:
	Fn3230(m, l0, c+4)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.Env.Free(m, ao)
	a = m.M
d:
	m.G0 = c + 32
	return
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = m.Env.Malloc(m, int32(52))
	a = m.M
	if e != 0 {
		goto l
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.Malloc(m, int32(52))
	a = m.M
	if d != 0 {
		goto m
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = 1
	Fn2746(m, P, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = 1
	O = -1
	aj = int32(*(*int8)(unsafe.Add(a, uint32(i+g<<(uint(y)%32)+O))))
	n = y
	o = y
	p = base.B2i32(O < aj)
	goto a
n:
	l = 1
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(w) < 128 {
		h = l
		goto f
	}
	if uint32(w) < 2048 {
		h = 2
		goto f
	}
	if uint32(w) < 65536 {
		goto o
	}
	L = 4
p:
	h = L
f:
	x = *(*int32)(unsafe.Add(a, uint32(j+g<<3+-4)))
	if 128 <= uint32(x) {
		goto q
	}
	n = h
	o = 1
	p = l
	goto a
h:
	t = c + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = m.G0
	b = Z - 48
	m.G0 = b
	if g != 1 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == aa {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
t:
	m.G0 = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == -1 {
		goto n
	}
	goto j
g:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(E)
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	Fn3212(m, c+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s == r {
		A = r
		R = E
		goto e
	}
	G = 1
	H = -1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(F+s<<(uint(G)%32)+H))))
	A = G
	R = base.B2i32(H < Y)
	goto e
u:
	v = m.G1
	Fn223(m, v+461777, 55, b+47, v+594460, v+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(f) < 128 {
		goto v
	}
	u = f&63 | -128
	I = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(u)
	ab = I | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ab)
	k = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 594436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	ag = Fn436(m, b+28, b+12, k)
	a = m.M
	if ag != 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = ap
	goto t
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	k = 1
	goto b
w:
	J = int32(uint32(f) >> 12)
	K = I&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
		ac = J | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ac)
		k = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(K)
	ad = J&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ad)
	ae = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ae)
	k = 4
	goto b
o:
	L = 3
	goto p
q:
	if uint32(x) < 2048 {
		n = h
		o = 2
		p = l
		goto a
	}
	if uint32(x) < 65536 {
		goto x
	}
	N = 4
y:
	n = h
	o = N
	p = l
	goto a
x:
	N = 3
	goto y
m:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = B
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = B
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Q
	*(*uint16)(unsafe.Add(a, uint32(d)+49)) = uint16(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ar
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	goto d
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = C
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	*(*uint16)(unsafe.Add(a, uint32(e)+49)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto k
}
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, j, f, I, W, J, aC, aD, aE, X, aF, Y, s, x, Z, aa int32
	var d, t, k, K, ab, y, aG, aH, ac, n, aI, aJ, aK, aL, ad, o int32
	var aM, aN, aO, L, ae, N, af, aP, aQ, aR, aS, ag, aT, aU, ah, p int32
	var aV, aW, q, ai, aX, aY, aj, r, aZ, a0, z, a1, A, a2, b, a3 int32
	var a4, a5, a6, a7, a8, a9, ak, al, e, B, g, u, am, O, h, C int32
	var D, E, an, ba, bb, P, bc, bd, Q, ao, ap, be, F, R, aq, bf int32
	var S, bg, T, bh, U, v, G, bi, ar, w, bj, V, bk, l, as, at int32
	var bl int32
	var au, av, aw, ax, H, ay, az, i, c, bm, aA int64
	aB = m.G0
	j = aB - 32
	m.G0 = j
	if l2 != 0 {
		goto m
	}
	ak = 0
	al = 1
n:
	e = 0
	B = ak
	g = al
g:
	u = j + 12
	if e == 0 {
		goto h
	}
	am = e + -7
	if uint32(e) < uint32(am) {
		goto o
	}
	O = am
p:
	h = 0
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	D = base.I32_extend8_s(C)
	if D < 0 {
		goto r
	}
	if ((g+3)&-4-g-h)&3 != 0 {
		goto s
	}
	if uint32(O) <= uint32(h) {
		v = h
		goto i
	}
	E = h
t:
	an = g + E
	ba = *(*int32)(unsafe.Add(a, uint32(an+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if (ba|bb)&-2139062144 != 0 {
		v = E
		goto i
	}
	P = E + 8
	if uint32(P) < uint32(O) {
		E = P
		goto t
	}
	v = P
i:
	if uint32(e) <= uint32(v) {
		w = v
		goto b
	}
	G = v
u:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(g+G))))
	if bi < 0 {
		w = G
		goto b
	}
	ar = G + 1
	if e != ar {
		G = ar
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
v:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bj == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = j + 32
	return
m:
	f = m.Env.Malloc(m, l2)
	a = m.M
	if f == 0 {
		goto x
	}
	if l2 == 0 {
		goto y
	}
	base.MemoryCopy(m, f, l1, l2)
y:
	I = 0
	W = 1
	if l2 == W {
		Z = I
		aa = I
		d = W
		goto z
	}
	J = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aC != 29545 {
		goto A
	}
	s = 2
	x = J
d:
	if uint32(l2) <= uint32(s) {
		ak = 2
		al = f
		goto n
	}
	Z = s
	aa = x
	d = l2
z:
	t = Z
	k = I
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	switch K + -32 {
	case 0, 13:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto k
	default:
	}
	if K != 95 {
		goto k
	}
B:
	ab = t + 1
	if uint32(ab) < uint32(d) {
		t = ab
		goto j
	}
	N = k
C:
	af = 1
	if aa&base.B2i32(N == af) == 0 {
		q = N
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 99 {
		goto D
	}
	e = af
	B = d
	g = f
	goto g
x:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aD == 21321 {
		s = 2
		x = J
		goto d
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aE == 21353 {
		s = 2
		x = J
		goto d
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	aF = base.B2i32(X == 29513)
	if X == 29513 {
		goto E
	}
	Y = 0
F:
	s = Y
	x = aF
	goto d
E:
	Y = 2
	goto F
G:
	N = L
	goto C
k:
	y = base.I32_extend8_s(K)
	if uint32((y+-65)&255) < 26 {
		goto H
	}
	if y <= -1 {
		L = k
		goto I
	}
	if uint32(d) <= uint32(k) {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(y)
K:
	L = k + 1
I:
	ae = t + 1
	if uint32(ae) < uint32(d) {
		t = ae
		k = L
		goto j
	}
	goto G
L:
	aO = y | 32
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(aO)
	goto K
J:
	aK = m.G1
	aL = m.G0
	ad = 32
	o = aL - ad
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	aM = m.G2
	av = base.I64_extend_i32_u(aM+ad) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = av | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = av | base.I64_extend_i32_u(o+12)
	aN = m.G1
	Fn217(m, aN+1375, o+16, aK+571988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if uint32(k) < uint32(d) {
		goto L
	}
	aG = m.G1
	aH = m.G0
	ac = 32
	n = aH - ac
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	aI = m.G2
	au = base.I64_extend_i32_u(aI+ac) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = au | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = au | base.I64_extend_i32_u(n+12)
	aJ = m.G1
	Fn217(m, aJ+1375, n+16, aG+572004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	z = 0
	a1 = m.G1
	A = a1 + 571972
	a2 = m.G0
	b = a2 - 32
	m.G0 = b
	if uint32(d) < uint32(z) {
		goto N
	}
	if uint32(d) < uint32(q) {
		goto O
	}
	a3 = m.G2
	H = base.I64_extend_i32_u(a3+32) << 32
	if uint32(z) <= uint32(q) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	a4 = m.G1
	Fn217(m, a4+1206, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ai = 1
	aX = m.G1
	aY = m.G0
	aj = 32
	r = aY - aj
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	aZ = m.G2
	ax = base.I64_extend_i32_u(aZ+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ax | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ax | base.I64_extend_i32_u(r+12)
	a0 = m.G1
	Fn217(m, a0+1375, r+16, aX+571940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(d) < uint32(q) {
		goto M
	}
	e = q
	B = d
	g = f
	goto g
D:
	aQ = 105
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aQ)
	if d == 1 {
		goto Q
	}
	aR = 115
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aR)
	if !(uint32(d) <= 2) {
		aS = 99
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aS)
		q = 3
		goto l
	}
	ag = 2
	aT = m.G1
	aU = m.G0
	ah = 32
	p = aU - ah
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	aV = m.G2
	aw = base.I64_extend_i32_u(aV+ah) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aw | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aw | base.I64_extend_i32_u(p+12)
	aW = m.G1
	Fn217(m, aW+1375, p+16, aT+571956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	a9 = m.G1
	Fn217(m, a9+1881, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a7 = m.G2
	az = base.I64_extend_i32_u(a7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az | base.I64_extend_i32_u(b+8)
	a8 = m.G1
	Fn217(m, a8+1881, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a5 = m.G2
	ay = base.I64_extend_i32_u(a5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay | base.I64_extend_i32_u(b+8)
	a6 = m.G1
	Fn217(m, a6+1824, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 0
	goto p
b:
	if uint32(w) < uint32(e) {
		h = w
		goto q
	}
	goto h
s:
	w = h + 1
	goto b
r:
	i = 1103806595072
	bc = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+76202+C))))
	switch bd + -2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		c = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto v
e:
	w = U + 1
	goto b
c:
	T = h + 2
	if uint32(e) <= uint32(T) {
		c = 0
		goto a
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(g+T))))
	if bh <= -65 {
		U = T
		goto e
	}
	c = 2203318222848
	goto a
U:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+ap))))
	switch C + -240 {
	case 0:
		goto V
	default:
	case 4:
		goto W
	}
	if 2 < uint32((D+15)&255) {
		c = i
		goto a
	}
	if R < -64 {
		goto f
	}
	c = i
	goto a
X:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g+ao))))
	switch C + -224 {
	case 0:
		goto Y
	default:
	case 13:
		goto Z
	}
	if uint32((D+31)&255) < 12 {
		goto aa
	}
	if D&-2 != -18 {
		c = i
		goto a
	}
	if F < -64 {
		goto c
	}
	c = i
	goto a
ab:
	be = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	if -65 < be {
		c = i
		goto a
	}
	U = Q
	goto e
T:
	ap = h + 1
	if uint32(ap) < uint32(e) {
		goto U
	}
	c = 0
	goto a
S:
	ao = h + 1
	if uint32(ao) < uint32(e) {
		goto X
	}
	c = 0
	goto a
R:
	Q = h + 1
	if uint32(Q) < uint32(e) {
		goto ab
	}
	c = 0
	goto a
Z:
	if -97 < F {
		c = i
		goto a
	}
	goto c
Y:
	if F&-32 == -96 {
		goto c
	}
	c = i
	goto a
aa:
	if F < -64 {
		goto c
	}
	c = i
	goto a
f:
	aq = h + 2
	if uint32(aq) < uint32(e) {
		goto ac
	}
	c = 0
	goto a
W:
	if -113 < R {
		c = i
		goto a
	}
	goto f
V:
	if uint32((R+112)&255) < 48 {
		goto f
	}
	c = i
	goto a
ac:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(g+aq))))
	if !(bf <= -65) {
		c = 2203318222848
		goto a
	}
	S = h + 3
	if uint32(e) <= uint32(S) {
		c = 0
		goto a
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(g+S))))
	if bg < -64 {
		U = S
		goto e
	}
	c = 3302829850624
	goto a
w:
	bm = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	V = m.G1
	bk = m.G0
	l = bk - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 475794
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V + 571908
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j + 12
	as = m.G2
	aA = 32
	at = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(as+28)<<(uint(aA)%64) | base.I64_extend_i32_u(l+at)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(as+at)<<(uint(aA)%64) | base.I64_extend_i32_u(l)
	bl = m.G1
	Fn217(m, bl+3518, l+16, V+571924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, C, e, D, b, E, F, aK, f, G, H, I, g int32
	var J, K, L, aL, h, N, O, P, i, Q, R, S, aM, j, T, U int32
	var V, k, W, X, Y, aN, l, Z, aa, ab, n, o, ac, ad, aO, p int32
	var ae, af, ag, q, ah, ai, aj, aP, r, ak, al, am, d, an, ao, ap int32
	var aQ, s, aq, ar, as, t, at, au, av, aR, u, aw, ax, ay, v, az int32
	var aA, aS, w, aB, aC, x, aD, aT, aE, aU, aV, aF, aG, aW, aH, aX int32
	var aY, aI, c, aZ, a0 int32
	var aJ int64
	y = m.G1
	z = 3
	if uint32(l2) < uint32(z) {
		goto a
	}
	A = z
b:
	B = m.Env.Memcmp(m, y+324104, l1, A)
	a = m.M
	if B != 0 {
		goto c
	}
	C = 3 - l2
d:
	if 0 < C {
		goto e
	}
	e = 135
f:
	D = e + 68
	b = y + 573060
	E = 4
	F = b + D<<(uint(E)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	f = *(*int32)(unsafe.Add(a, uint32(F+E)))
	if uint32(f) < uint32(l2) {
		goto g
	}
	G = l2
h:
	H = m.Env.Memcmp(m, aK, l1, G)
	a = m.M
	if H != 0 {
		goto i
	}
	I = f - l2
j:
	if 0 < I {
		goto k
	}
	g = D
l:
	J = g + 34
	K = 4
	L = b + J<<(uint(K)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(L+K)))
	if uint32(h) < uint32(l2) {
		goto m
	}
	N = l2
n:
	O = m.Env.Memcmp(m, aL, l1, N)
	a = m.M
	if O != 0 {
		goto o
	}
	P = h - l2
p:
	if 0 < P {
		goto q
	}
	i = J
r:
	Q = i + 17
	R = 4
	S = b + Q<<(uint(R)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	j = *(*int32)(unsafe.Add(a, uint32(S+R)))
	if uint32(j) < uint32(l2) {
		goto s
	}
	T = l2
t:
	U = m.Env.Memcmp(m, aM, l1, T)
	a = m.M
	if U != 0 {
		goto u
	}
	V = j - l2
v:
	if 0 < V {
		goto w
	}
	k = Q
x:
	W = k + 8
	X = 4
	Y = b + W<<(uint(X)%32)
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = *(*int32)(unsafe.Add(a, uint32(Y+X)))
	if uint32(l) < uint32(l2) {
		goto y
	}
	Z = l2
z:
	aa = m.Env.Memcmp(m, aN, l1, Z)
	a = m.M
	if aa != 0 {
		goto A
	}
	ab = l - l2
B:
	if 0 < ab {
		goto C
	}
	n = W
D:
	o = 4
	ac = n + o
	ad = b + ac<<(uint(o)%32)
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	if uint32(p) < uint32(l2) {
		goto E
	}
	ae = l2
F:
	af = m.Env.Memcmp(m, aO, l1, ae)
	a = m.M
	if af != 0 {
		goto G
	}
	ag = p - l2
H:
	if 0 < ag {
		goto I
	}
	q = ac
J:
	ah = q + 2
	ai = 4
	aj = b + ah<<(uint(ai)%32)
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = *(*int32)(unsafe.Add(a, uint32(aj+ai)))
	if uint32(r) < uint32(l2) {
		goto K
	}
	ak = l2
L:
	al = m.Env.Memcmp(m, aP, l1, ak)
	a = m.M
	if al != 0 {
		goto M
	}
	am = r - l2
N:
	if 0 < am {
		goto O
	}
	d = ah
P:
	an = d + 1
	ao = 4
	ap = b + an<<(uint(ao)%32)
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	s = *(*int32)(unsafe.Add(a, uint32(ap+ao)))
	if uint32(s) < uint32(l2) {
		goto Q
	}
	aq = l2
R:
	ar = m.Env.Memcmp(m, aQ, l1, aq)
	a = m.M
	if ar != 0 {
		goto S
	}
	as = s - l2
T:
	if 0 < as {
		goto U
	}
	t = an
V:
	at = t + 1
	au = 4
	av = b + at<<(uint(au)%32)
	aR = *(*int32)(unsafe.Add(a, uint32(av)))
	u = *(*int32)(unsafe.Add(a, uint32(av+au)))
	if uint32(u) < uint32(l2) {
		goto W
	}
	aw = l2
X:
	ax = m.Env.Memcmp(m, aR, l1, aw)
	a = m.M
	if ax != 0 {
		goto Y
	}
	ay = u - l2
Z:
	if 0 < ay {
		goto aa
	}
	v = at
ab:
	az = 4
	aA = b + v<<(uint(az)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = *(*int32)(unsafe.Add(a, uint32(aA+az)))
	if uint32(w) < uint32(l2) {
		goto ac
	}
	aB = l2
ad:
	aC = m.Env.Memcmp(m, aS, l1, aB)
	a = m.M
	if aC != 0 {
		goto ae
	}
	x = w - l2
af:
	if x != 0 {
		aF = d
		aG = 0
		goto ag
	}
	aD = int32(uint32(x)>>31) + v
	if 270 < uint32(aD) {
		goto ah
	}
	aT = m.G1
	aE = aT + 573060 + aD<<4
	aU = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = aU
	aG = aV
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	return
a:
	A = l2
	goto b
c:
	C = B
	goto d
e:
	e = 0
	goto f
g:
	G = f
	goto h
i:
	I = H
	goto j
k:
	g = e
	goto l
m:
	N = h
	goto n
o:
	P = O
	goto p
q:
	i = g
	goto r
s:
	T = j
	goto t
u:
	V = U
	goto v
w:
	k = i
	goto x
y:
	Z = l
	goto z
A:
	ab = aa
	goto B
C:
	n = k
	goto D
E:
	ae = p
	goto F
G:
	ag = af
	goto H
I:
	q = n
	goto J
K:
	ak = r
	goto L
M:
	am = al
	goto N
O:
	d = q
	goto P
Q:
	aq = s
	goto R
S:
	as = ar
	goto T
U:
	t = d
	goto V
ah:
	aH = 271
	aX = m.G1
	aY = m.G0
	aI = 32
	c = aY - aI
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	aZ = m.G2
	aJ = base.I64_extend_i32_u(aZ+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aJ | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ | base.I64_extend_i32_u(c+12)
	a0 = m.G1
	Fn217(m, a0+1375, c+16, aX+577396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aw = u
	goto X
Y:
	ay = ax
	goto Z
aa:
	v = t
	goto ab
ac:
	aB = w
	goto ad
ae:
	x = aC
	goto af
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, r, D, E, F, G, s, t, H, c, I, ay, u, J, K int32
	var L, v, N, O, P, az, w, Q, R, S, x, T, U, V, aA, y int32
	var W, X, Y, z, Z, aa, ab, aB, A, ac, ad, ae, d, af, e, aC int32
	var B, ag, aD, ah, f, ai, g, aj, h, ak, i, al, j, k, l, am int32
	var an, ao, n, o, ap, aq, C, ar, as, at, au, p, q, av, aw, aE int32
	var aF int32
	var aG, aH int64
	ax = m.G0
	b = ax - 16
	m.G0 = b
	r = 9
	D = m.G1
	if uint32(l2) < uint32(r) {
		goto b
	}
	E = r
c:
	F = m.Env.Memcmp(m, D+330938, l1, E)
	a = m.M
	if F != 0 {
		goto d
	}
	G = 9 - l2
e:
	if 0 < G {
		goto f
	}
	s = r
g:
	t = 4
	H = s | t
	c = D + 589604
	I = c + H<<(uint(t)%32)
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	u = *(*int32)(unsafe.Add(a, uint32(I+t)))
	if uint32(u) < uint32(l2) {
		goto h
	}
	J = l2
i:
	K = m.Env.Memcmp(m, ay, l1, J)
	a = m.M
	if K != 0 {
		goto j
	}
	L = u - l2
k:
	if 0 < L {
		goto l
	}
	v = H
m:
	N = v | 2
	O = 4
	P = c + N<<(uint(O)%32)
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	w = *(*int32)(unsafe.Add(a, uint32(P+O)))
	if uint32(w) < uint32(l2) {
		goto n
	}
	Q = l2
o:
	R = m.Env.Memcmp(m, az, l1, Q)
	a = m.M
	if R != 0 {
		goto p
	}
	S = w - l2
q:
	if 0 < S {
		goto r
	}
	x = N
s:
	T = x + 1
	U = 4
	V = c + T<<(uint(U)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	y = *(*int32)(unsafe.Add(a, uint32(V+U)))
	if uint32(y) < uint32(l2) {
		goto t
	}
	W = l2
u:
	X = m.Env.Memcmp(m, aA, l1, W)
	a = m.M
	if X != 0 {
		goto v
	}
	Y = y - l2
w:
	if 0 < Y {
		goto x
	}
	z = T
y:
	Z = z + 1
	aa = 4
	ab = c + Z<<(uint(aa)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	if uint32(A) < uint32(l2) {
		goto z
	}
	ac = l2
A:
	ad = m.Env.Memcmp(m, aB, l1, ac)
	a = m.M
	if ad != 0 {
		goto B
	}
	ae = A - l2
C:
	if 0 < ae {
		goto D
	}
	d = Z
E:
	af = 4
	e = c + d<<(uint(af)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e+af)))
	if uint32(B) < uint32(l2) {
		goto F
	}
	ag = l2
G:
	aD = m.Env.Memcmp(m, aC, l1, ag)
	a = m.M
	if B != l2 {
		goto a
	}
	if aD != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = f << 3
	g = m.Env.Malloc(m, ai)
	a = m.M
	if g == 0 {
		goto H
	}
	if int32(1)<<(uint(d)%32)&180486 != 0 {
		ar = 0
		goto I
	}
	aj = 0
	h = aj
	ak = aj
J:
	i = g + h
	al = 4
	j = ah + h
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(j+al)))
	if uint32(l) < uint32(k) {
		goto K
	}
	am = l
L:
	*(*int32)(unsafe.Add(a, uint32(i+al))) = am
	if uint32(k) < uint32(l) {
		goto M
	}
	an = l
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 12
	n = *(*int32)(unsafe.Add(a, uint32(j+8)))
	o = *(*int32)(unsafe.Add(a, uint32(j+ao)))
	if uint32(o) < uint32(n) {
		goto O
	}
	ap = o
P:
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = ap
	if uint32(n) < uint32(o) {
		goto Q
	}
	aq = o
R:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aq
	C = ak + 2
	if f&-2 != C {
		h = h + 16
		ak = C
		goto J
	}
	if int32(1)<<(uint(d)%32)&76864 != 0 {
		goto S
	}
	ar = C
I:
	as = ar << 3
	at = g + as
	au = ah + as
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	q = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if uint32(q) < uint32(p) {
		goto T
	}
	av = q
U:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = av
	if uint32(p) < uint32(q) {
		goto V
	}
	aw = q
W:
	*(*int32)(unsafe.Add(a, uint32(at))) = aw
S:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn3211(m, b)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
X:
	m.G0 = b + 16
	return
b:
	E = l2
	goto c
d:
	G = F
	goto e
f:
	s = 0
	goto g
h:
	J = u
	goto i
j:
	L = K
	goto k
l:
	v = s
	goto m
n:
	Q = w
	goto o
p:
	S = R
	goto q
r:
	x = v
	goto s
t:
	W = y
	goto u
v:
	Y = X
	goto w
x:
	z = x
	goto y
z:
	ac = A
	goto A
B:
	ae = ad
	goto C
D:
	d = z
	goto E
F:
	ag = B
	goto G
H:
	Fn194(m, 4, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aF)
	goto X
K:
	am = k
	goto L
M:
	an = k
	goto N
O:
	ap = n
	goto P
Q:
	aq = n
	goto R
T:
	av = p
	goto U
V:
	aw = p
	goto W
}
func Fn3779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a0, B, j, a1, a2, k, s, P, a3, d, a4, C, t, a5, ai, Q int32
	var a6, aj, a7, ak, a8, D, a9, ba, l, u, R, bb, e, bc, E, v int32
	var bd, al, S, be, am, bf, an, bg, F, bh, c, ao, n, ap, o, aq int32
	var T, bi, ar, bj, bk, as, at, U, au, V, f, W, bl, av, bm, G int32
	var bn, bo, p, w, X, bp, g, bq, H, x, br, aw, Y, bs, ax, bt int32
	var ay, bu, I, bv, bw, q, y, Z, bx, h, by, J, z, bz, az, aa int32
	var bA, aA, bB, aB, bC, K, bD, bE, aC, aD, L, N, i, bF, bG, ab int32
	var aE, aF, bH, aG, aH, aI, O, ac, ad, aJ, aK, aL, aM, aN, ae, af int32
	var aO, aP, bI, aQ, aR, aS, ag, aT, bJ, aU, A, ah, bK, b, aV, aW int32
	var bL, aX, bM, r, bN, aY, bO, bP int32
	var bQ, bR, aZ int64
	a0 = m.G0
	B = a0 - 16
	m.G0 = B
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+101)))
	if a1 == 0 {
		goto s
	}
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(a3)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	if d == 0 {
		goto e
	}
	if uint32(d) < uint32(s) {
		goto t
	}
	if d == s {
		goto e
	}
u:
	a9 = m.G1
	Fn258(m, P, s, d, s, a9+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if uint32(i) < uint32(c) {
		goto c
	}
	if uint32(L) < uint32(i) {
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(j)+84))
	if c == L {
		goto n
	}
	if c == 0 {
		goto v
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(N+c))))
	if bF <= -65 {
		goto c
	}
v:
	if i == L {
		goto n
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(N+i))))
	if bG <= -65 {
		goto c
	}
n:
	ab = N + c
	aE = i - c
	switch aE {
	case 0:
		A = 0
		goto a
	case 1:
		goto w
	default:
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aG = bH
x:
	aH = base.B2i32(aG&255 == 43)
	aI = ab + aH
	O = aE - aH
	if uint32(O) < 9 {
		goto y
	}
	ac = aI
	ad = 0
	aJ = O
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 536870911 < uint32(ad) {
		goto A
	}
	aL = aK + -48
	if 8 <= uint32(aL) {
		goto B
	}
	aM = aL | ad<<3
	aN = aJ + -1
	if aN == 0 {
		ag = aM
		goto o
	}
	ac = ac + 1
	ad = aM
	aJ = aN
	goto z
p:
	aD = m.G1
	Fn217(m, aD+211661, 117, aD+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = m.G1
	Fn217(m, aC+211624, 75, aC+535468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(D) < 48 {
		goto p
	}
	ba = m.G0
	l = ba - 16
	m.G0 = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(u) {
		goto D
	}
	if e == u {
		goto f
	}
E:
	bh = m.G1
	Fn258(m, R, u, e, u, bh+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == s {
		goto F
	}
	C = P + d
	t = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if t <= -1 {
		goto G
	}
	D = t & 255
g:
	m.G0 = k + 16
	goto C
t:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(P+d))))
	if a4 < -64 {
		goto u
	}
	goto e
H:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	D = aj<<6 | a8&63 | Q<<18&1835008
	goto g
F:
	a7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(a7+32)<<32 | base.I64_extend_i32_u(k+4)
	ak = m.G1
	Fn217(m, ak+1099, k+8, ak+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ai = a5 & 63
	Q = t & 31
	if !(4294967263 < uint32(t)) {
		D = Q<<6 | ai
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	aj = ai<<6 | a6&63
	if 4294967280 <= uint32(t) {
		goto H
	}
	D = aj | Q<<12
	goto g
I:
	if 56 <= uint32(F) {
		goto p
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+84))
	c = *(*int32)(unsafe.Add(a, uint32(j)+80))
J:
	ao = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == o {
		G = ao
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+88))
	T = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bi = Fn3196(m, l1)
	a = m.M
	if bi != 10 {
		goto K
	}
	if T == -1 {
		goto L
	}
	ar = 1
	as = ar
	at = T + ar
M:
	U = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(U) {
		goto N
	}
	V = 1
q:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = at
	f = V + ap
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = f
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto h
	}
	if uint32(f) < uint32(o) {
		goto O
	}
	if f == o {
		goto h
	}
P:
	bn = m.G1
	Fn258(m, W, o, f, o, bn+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e == u {
		goto Q
	}
	E = R + e
	v = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if v <= -1 {
		goto R
	}
	F = v & 255
i:
	m.G0 = l + 16
	goto I
D:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(R+e))))
	if bc < -64 {
		goto E
	}
	goto f
S:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	F = am<<6 | bg&63 | S<<18&1835008
	goto i
Q:
	bf = m.G2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(bf+32)<<32 | base.I64_extend_i32_u(l+4)
	an = m.G1
	Fn217(m, an+1099, l+8, an+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	al = bd & 63
	S = v & 31
	if !(4294967263 < uint32(v)) {
		F = S<<6 | al
		goto i
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	am = al<<6 | be&63
	if 4294967280 <= uint32(v) {
		goto S
	}
	F = am | S<<12
	goto i
T:
	if G == 0 {
		goto b
	}
	bo = m.G0
	p = bo - 16
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(bp)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	if g == 0 {
		goto j
	}
	if uint32(g) < uint32(w) {
		goto U
	}
	if g == w {
		goto j
	}
V:
	bv = m.G1
	Fn258(m, X, w, g, w, bv+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto T
L:
	bk = m.G1
	Fn247(m, bk+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if aq != -1 {
		as = aq + 1
		at = T
		goto M
	}
	bj = m.G1
	Fn247(m, bj+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if !(2048 <= uint32(U)) {
		V = 2
		goto q
	}
	if uint32(U) < 65536 {
		goto W
	}
	au = 4
X:
	V = au
	goto q
W:
	au = 3
	goto X
h:
	if f == o {
		G = ao
		goto d
	}
	av = 1
	bm = int32(*(*int8)(unsafe.Add(a, uint32(W+f))))
	if -1 < bm {
		G = av
		goto d
	}
	G = av
	goto d
O:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(W+f))))
	if bl < -64 {
		goto P
	}
	goto h
Y:
	if uint32(I) < 48 {
		goto b
	}
	bw = m.G0
	q = bw - 16
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bx)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	if h == 0 {
		goto k
	}
	if uint32(h) < uint32(y) {
		goto Z
	}
	if h == y {
		goto k
	}
aa:
	bD = m.G1
	Fn258(m, Z, y, h, y, bD+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if g == w {
		goto ab
	}
	H = X + g
	x = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if x <= -1 {
		goto ac
	}
	I = x & 255
l:
	m.G0 = p + 16
	goto Y
U:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(X+g))))
	if bq < -64 {
		goto V
	}
	goto j
ad:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	I = ax<<6 | bu&63 | Y<<18&1835008
	goto l
ab:
	bt = m.G2
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(bt+32)<<32 | base.I64_extend_i32_u(p+4)
	ay = m.G1
	Fn217(m, ay+1099, p+8, ay+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	aw = br & 63
	Y = x & 31
	if !(4294967263 < uint32(x)) {
		I = Y<<6 | aw
		goto l
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	ax = aw<<6 | bs&63
	if 4294967280 <= uint32(x) {
		goto ad
	}
	I = ax | Y<<12
	goto l
ae:
	if 55 < uint32(K) {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if uint32(bE-c) < 3 {
		goto J
	}
	goto b
k:
	if h == y {
		goto af
	}
	J = Z + h
	z = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if z <= -1 {
		goto ag
	}
	K = z & 255
m:
	m.G0 = q + 16
	goto ae
Z:
	by = int32(*(*int8)(unsafe.Add(a, uint32(Z+h))))
	if by < -64 {
		goto aa
	}
	goto k
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	K = aA<<6 | bC&63 | aa<<18&1835008
	goto m
af:
	bB = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bB+32)<<32 | base.I64_extend_i32_u(q+4)
	aB = m.G1
	Fn217(m, aB+1099, q+8, aB+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	az = bz & 63
	aa = z & 31
	if !(4294967263 < uint32(z)) {
		K = aa<<6 | az
		goto m
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	aA = az<<6 | bA&63
	if 4294967280 <= uint32(z) {
		goto ah
	}
	K = aA | aa<<12
	goto m
c:
	bP = m.G1
	Fn2784(m, N, L, c, i, bP+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aX = m.G1
	bM = m.G0
	r = bM - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 211719
	bN = m.G2
	aY = 8
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(bN+aY)<<32 | base.I64_extend_i32_u(r)
	bO = m.G1
	Fn217(m, bO+3861, r+aY, aX+535516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(A)
	ah = m.G1
	bK = m.G0
	b = bK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 211739
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 535532
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + 15
	aV = m.G2
	aZ = 32
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(aV+28)<<(uint(aZ)%64) | base.I64_extend_i32_u(b+aW)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(aV+aW)<<(uint(aZ)%64) | base.I64_extend_i32_u(b)
	bL = m.G1
	Fn217(m, bL+3518, b+16, ah+535548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch aF + -43 {
	case 0, 2:
		A = 1
		goto a
	default:
		aG = aF
		goto x
	}
A:
	if aK&248 == 48 {
		goto aj
	}
	aU = 1
ak:
	A = aU
	goto a
r:
	bJ = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = B + 16
	return
o:
	if uint32(ag^55296+-1114112) < 4293855232 {
		goto ai
	}
	aT = ag
	goto r
y:
	ae = 0
	if O == ae {
		aT = ae
		goto r
	}
	af = aI
	aO = ae
	aP = O
al:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aQ = bI + -48
	if 7 < uint32(aQ) {
		A = 1
		goto a
	}
	aR = aQ | aO<<3
	aS = aP + -1
	if aS != 0 {
		af = af + 1
		aO = aR
		aP = aS
		goto al
	}
	ag = aR
	goto o
B:
	A = 1
	goto a
aj:
	aU = 2
	goto ak
}
func Fn3903(m *base.Module) {
	a := m.M
	var Q, f, v, w, R, S, T, d, i, g, x, U, V, y, z, p int32
	var W, X, Y, Z, aa, A, q, B, ab, e, j, h, C, ac, ad, D int32
	var E, r, ae, af, ag, ah, ai, F, s, G, t, aj, ak, al, k, am int32
	var b, an, ao, ap, aq, ar, as, at, au, l, av, c, aw, ax, ay, az int32
	var aA, aB, aC, H, I, aD, J, K, aE, u, aF int32
	var n, L, N, o, O, P int64
	Q = m.G0
	f = Q - 16
	m.G0 = f
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51]))) = w + 1
	if w < 0 {
		goto e
	}
	R = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[52]))))
	if S == 0 {
		goto f
	}
	T = m.G1
	d = 50
	i = T + 474836
g:
	g = m.Env.Write(m, int32(2), i, d)
	a = m.M
	if g != -1 {
		goto h
	}
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	V = m.G45
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	if U == x+595316 {
		goto i
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53]))) = z + 595316
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if Z != 0 {
		q = d
		B = i
		goto b
	}
	J = f
	K = y
j:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != 3 {
		goto a
	}
	u = K
k:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.T0[aF].(func(*base.Module, int32))(m, u)
	a = m.M
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aD != 3 {
		goto a
	}
	u = I
	goto k
l:
	au = m.G1
	l = au + 595816
	av = m.G0
	c = av - 32
	m.G0 = c
	if uint32(e) < uint32(h) {
		goto m
	}
	if uint32(e) < uint32(e) {
		goto n
	}
	aw = m.G2
	o = base.I64_extend_i32_u(aw+32) << 32
	if uint32(h) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o | base.I64_extend_i32_u(c+8)
	ax = m.G1
	Fn217(m, ax+1206, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	al = m.G1
	k = al + 595816
	am = m.G0
	b = am - 32
	m.G0 = b
	if uint32(d) < uint32(g) {
		goto q
	}
	if uint32(d) < uint32(d) {
		goto r
	}
	an = m.G2
	n = base.I64_extend_i32_u(an+32) << 32
	if uint32(g) <= uint32(d) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	ao = m.G1
	Fn217(m, ao+1206, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = m.G1
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[52]))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54]))) = ak + 1
	Fn3020(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G1
	e = 22
	j = ab + 474814
t:
	h = m.Env.Write(m, int32(2), j, e)
	a = m.M
	if h != -1 {
		goto u
	}
	C = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	ad = m.G45
	D = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac == C+595316 {
		goto v
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53]))) = E + 595316
v:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(r)
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ah != 0 {
		s = e
		G = j
		goto d
	}
	H = f + 8
	I = D
	goto c
b:
	if q != 0 {
		d = q
		i = B
		goto g
	}
	goto a
h:
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aa)
	A = m.G1
	if g == 0 {
		J = A + 595616
		K = A + 595604
		goto j
	}
	if uint32(d) < uint32(g) {
		goto p
	}
	q = d - g
	B = i + g
	goto b
d:
	if s != 0 {
		e = s
		j = G
		goto t
	}
	goto a
u:
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ai)
	F = m.G1
	if h == 0 {
		H = F + 595616
		I = F + 595604
		goto c
	}
	if uint32(e) < uint32(h) {
		goto l
	}
	s = e - h
	G = j + h
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	at = m.G1
	Fn217(m, at+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ar = m.G2
	N = base.I64_extend_i32_u(ar+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	as = m.G1
	Fn217(m, as+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ap = m.G2
	L = base.I64_extend_i32_u(ap+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	aq = m.G1
	Fn217(m, aq+1824, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o | base.I64_extend_i32_u(c+8)
	aC = m.G1
	Fn217(m, aC+1881, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aA = m.G2
	P = base.I64_extend_i32_u(aA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	aB = m.G1
	Fn217(m, aB+1881, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ay = m.G2
	O = base.I64_extend_i32_u(ay+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	az = m.G1
	Fn217(m, az+1824, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, c, p, x, L, y, z, N, O, P, h, Q, g, R, d int32
	var i, e, A, S, T, B, C, q, U, V, W, X, Y, Z, j, D int32
	var aa, k, ab, b, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al, am int32
	var E, r, s, an, n, t, ao, F, ap, G, aq, u int32
	var o, H, I, v, J, w int64
	f = l1
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto e
	}
	p = f&63 | -128
	x = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(p)
	L = x | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(L)
	h = 2
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	d = h
	i = c + 4
h:
	e = m.Env.Write(m, int32(2), i, d)
	a = m.M
	if e != -1 {
		goto i
	}
	A = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	T = m.G45
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == A+595316 {
		goto j
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))) = C + 595316
j:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if X != 0 {
		j = d
		D = i
		goto c
	}
	E = c + 8
k:
	v = *(*int64)(unsafe.Add(a, uint32(E)))
	J = v & 4294967040
	r = base.I32_wrap_i64(int64(uint64(v) >> 32))
	s = base.I32_wrap_i64(v)
	if s&255 != 0 {
		n = s
		t = r
		w = J
		goto b
	}
	if r != 8 {
		n = s
		t = r
		w = J
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an + 1
	u = 0
d:
	m.G0 = c + 16
	return u
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	h = 1
	goto a
f:
	y = int32(uint32(f) >> 12)
	z = x&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(z)
		N = y | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(N)
		h = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(z)
	O = y&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(O)
	P = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(P)
	h = 4
	goto a
b:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ao + 1
	F = 255
	if n&F != F {
		goto l
	}
	u = 0
	goto d
g:
	aj = m.G1
	ak = m.G0
	l = ak - 16
	m.G0 = l
	al = m.G2
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(al+68)<<32 | base.I64_extend_i32_u(l+15)
	am = m.G1
	Fn217(m, am+3861, l, aj+595800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = m.G1
	k = aa + 595816
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto n
	}
	if uint32(d) < uint32(d) {
		goto o
	}
	ac = m.G2
	o = base.I64_extend_i32_u(ac+32) << 32
	if uint32(e) <= uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1206, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	n = 255
	t = j
	w = 0
	goto b
c:
	if j != 0 {
		d = j
		i = D
		goto h
	}
	goto q
i:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	Z = m.G1
	if e == 0 {
		E = Z + 595616
		goto k
	}
	if uint32(d) < uint32(e) {
		goto m
	}
	j = d - e
	D = i + e
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	ai = m.G1
	Fn217(m, ai+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ag = m.G2
	I = base.I64_extend_i32_u(ag+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+8)
	ah = m.G1
	Fn217(m, ah+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ae = m.G2
	H = base.I64_extend_i32_u(ae+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	af = m.G1
	Fn217(m, af+1824, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ap != 3 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.T0[aq].(func(*base.Module, int32))(m, G)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(t)<<32 | w | base.I64_extend_i32_u(n)&255
	u = 1
	goto d
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, H, y, v, I, z, J, e, i, A, o, u, c, p, K int32
	var B, w, L, C, N, f, j, q, g, d, r, O, D, x, P, E int32
	var Q, s, k, t, l, F, G, h int32
	if l0 == l1 {
		A = l0
		goto h
	}
	b = l0
i:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if n <= -1 {
		goto j
	}
	e = b + 1
	i = n & 255
b:
	if 13 < uint32(i) {
		o = e
		u = i
		goto g
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		o = e
		u = i
		goto g
	}
	if e != l1 {
		b = e
		goto i
	}
	A = e
h:
	o = A
	u = -1
g:
	if o == l1 {
		q = o
		g = -1
		goto c
	}
	c = o
k:
	p = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if p <= -1 {
		goto l
	}
	f = c + 1
	j = p & 255
d:
	if 13 < uint32(j) {
		q = f
		g = j
		goto c
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		q = f
		g = j
		goto c
	}
	if f != l1 {
		c = f
		goto k
	}
	q = f
	g = -1
c:
	if q == l1 {
		t = -1
		goto e
	}
	d = q
m:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto n
	}
	s = d + 1
	k = r & 255
f:
	if 13 < uint32(k) {
		t = k
		goto e
	}
	if int32(1)<<(uint(k)%32)&9728 == 0 {
		t = k
		goto e
	}
	if s != l1 {
		d = s
		goto m
	}
	t = -1
e:
	l = 0
	if u == -1 {
		h = l
		goto a
	}
	if g == -1 {
		h = l
		goto a
	}
	F = u&-33 + -65
	if t == -1 {
		goto o
	}
	if 26 <= uint32(F) {
		h = l
		goto a
	}
	if g == 124 {
		goto p
	}
	if g != 58 {
		h = l
		goto a
	}
p:
	G = t + -35
	if 58 <= uint32(G) {
		h = l
		goto a
	}
	h = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
a:
	return h & 1
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = H & 63
	v = n & 31
	if !(4294967263 < uint32(n)) {
		e = b + 2
		i = v<<6 | y
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = y<<6 | I&63
	if !(4294967280 <= uint32(n)) {
		e = b + 3
		i = z | v<<12
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	e = b + 4
	i = z<<6 | J&63 | v<<18&1835008
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	B = K & 63
	w = p & 31
	if !(4294967263 < uint32(p)) {
		f = c + 2
		j = w<<6 | B
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	C = B<<6 | L&63
	if !(4294967280 <= uint32(p)) {
		f = c + 3
		j = C | w<<12
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	f = c + 4
	j = C<<6 | N&63 | w<<18&1835008
	goto d
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	D = O & 63
	x = r & 31
	if !(4294967263 < uint32(r)) {
		s = d + 2
		k = x<<6 | D
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = D<<6 | P&63
	if !(4294967280 <= uint32(r)) {
		s = d + 3
		k = E | x<<12
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	s = d + 4
	k = E<<6 | Q&63 | x<<18&1835008
	goto f
o:
	if 25 < uint32(F) {
		h = l
		goto a
	}
	h = base.B2i32(g == 58) | base.B2i32(g == 124)
	goto a
}
