//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p53"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, g, o, p, h, c, e, q, r, s, i, t, u, d, j int32
	var k, v, w int32
	var x, y, z, A, l, B, C, D, E, F, G, H, I, J, K, f int64
	n = m.G0
	b = n - 80
	m.G0 = b
	g = m.G1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
	if o != 3 {
		goto c
	}
	i = g + 508956
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	d = m.Env.PyUnicode_FromStringAndSize(m, t+41686, int32(22))
	a = m.M
	if d == 0 {
		goto e
	}
	Fn166(m, b, l1, d, u)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	l = 1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	if B != l {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	f = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 80
	return
e:
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	goto a
c:
	p = m.G0
	h = 16
	c = p - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 509876
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 508900
	q = m.G2
	Fn196(m, b+40, e+508916, q+36, e+41686, 22, c+4)
	a = m.M
	m.G0 = c + h
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = s
	goto d
f:
	w = m.G1
	Fn183(m, b+40, w+500528, l1)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if G == 1 {
		H = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		f = 1
		goto b
	}
	f = 0
	goto b
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var v, b, g, w, c, x, o, y, z, A, B, C, D, p, E, F int32
	var G, q, H, l, I, J, K, L, n, h, N, d, O, P, Q, R int32
	var S, T, U, V, r, W, X, Y, Z, aa, ab, i, ac, s, ad, t int32
	var ae, j, af, e, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, f int32
	var aq, k int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	v = m.G0
	b = v - 160
	m.G0 = b
	g = b + 8
	w = m.G0
	c = w - 16
	m.G0 = c
	switch l4 + -7 {
	case 0:
		goto k
	default:
	case 5:
		goto l
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	D = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(D+p)<<32 | base.I64_extend_i32_u(c)
	E = m.G1
	Fn975(m, b+16, E+34177, c+p)
	a = m.M
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
a:
	m.G0 = c + 16
	q = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != q {
		goto m
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	k = q
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = b + 160
	return
n:
	G = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	goto a
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l3+8))))
	if ar^7162257679030446445|(as^1935961711) == 0 {
		goto n
	}
	goto h
k:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = l3 + 3
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if x^946828137|(y^825243192) == 0 {
		z = 0
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if A^1868785011|(B^1935961711) != 0 {
		goto h
	}
	C = 256
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	goto a
o:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l != 0 {
		n = l
		goto c
	}
	switch l2 + -5 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	aa = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(aa+8)<<32 | base.I64_extend_i32_u(b+128)
	ab = m.G1
	Fn214(m, b+148, ab+34010, b+136)
	a = m.M
	i = m.Env.Malloc(m, int32(12))
	a = m.M
	if i == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(i))) = ax
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad + 493616
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	k = t
	goto b
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	k = 0
	goto b
j:
	aA = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	k = 1
	goto b
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	j = b + 88
	af = m.G0
	e = af - 16
	m.G0 = e
	switch l8 + -4 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l8
	*(*int32)(unsafe.Add(a, uint32(e))) = l7
	al = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(al+u)<<32 | base.I64_extend_i32_u(e)
	am = m.G1
	Fn975(m, b+96, am+34089, e+u)
	a = m.M
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(an)
e:
	m.G0 = e + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ap == 0 {
		goto r
	}
	f = b + 88
	goto j
c:
	h = b + 48
	N = m.G0
	d = N - 16
	m.G0 = d
	switch l6 + -3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	V = m.G2
	r = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(V+r)<<32 | base.I64_extend_i32_u(d)
	W = m.G1
	Fn975(m, b+56, W+33930, d+r)
	a = m.M
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(X)
g:
	m.G0 = d + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if Z == 0 {
		goto s
	}
	f = b + 48
	goto j
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if K^1634692198|(L^116) != 0 {
		goto i
	}
	n = 1
	goto c
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if I^946828137|(J^825243192) != 0 {
		goto i
	}
	n = 0
	goto c
z:
	Y = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	goto g
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l5+2))))
	if (T^25960|(U^120))&65535 == 0 {
		goto z
	}
	goto f
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l5+4))))
	if Q^1702060386|(R^13366) != 0 {
		goto f
	}
	S = 256
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if O != 946238581 {
		goto f
	}
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(P)
	goto g
A:
	ao = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ao)
	goto e
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l7)))
	ak = *(*int32)(unsafe.Add(a, uint32(l7+3)))
	if aj^1769108595|(ak^1936158313) == 0 {
		goto A
	}
	goto d
v:
	ay = *(*int64)(unsafe.Add(a, uint32(l7)))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l7+8))))
	if ay^8389750308618530659|(az^115) != 0 {
		goto d
	}
	ai = 256
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ai)
	goto e
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ag != 1819047278 {
		goto d
	}
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ah)
	goto e
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, k, g, c, h, v, w, x, y, i, j, l, z, n, o int32
	var p, q, A, B, r, d, f, C, D, E, s, F, G, H, I, e int32
	var J, t, K int32
	var L, N, O, P, Q, R, S, T int64
	u = m.G0
	b = u - 80
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	p = 4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	q = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[1]))))
	if A != 3 {
		goto d
	}
	s = q + 514284
e:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = m.G9
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn222(m, b+40, H, F)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if I != 1 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	Fn422(m, b+4)
	a = m.M
g:
	m.G0 = b + 80
	return
h:
	K = m.G1
	Fn225(m, b+48, K+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G1
	Fn217(m, t+211340, 81, t+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = l2 << 2
	g = m.Env.Malloc(m, k)
	a = m.M
	if g == 0 {
		goto i
	}
	c = l1
	h = 0
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if v == 3 {
		goto k
	}
	w = Fn615(m, c)
	a = m.M
	i = w
l:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < l {
		n = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l + 1
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	n = z
m:
	*(*int32)(unsafe.Add(a, uint32(g+h))) = n
	o = h + 4
	if l2<<2 != o {
		c = c + 32
		h = o
		goto j
	}
	p = g
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if y != 0 {
		goto a
	}
	i = c + 24
	goto l
d:
	B = m.G0
	r = 16
	d = B - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + 514988
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 68004
	C = m.G2
	Fn196(m, b+40, f+514244, C+20, f+41898, 36, d+4)
	a = m.M
	m.G0 = d + r
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = E
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	Q = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = T
	Fn437(m, l0, e)
	a = m.M
	goto g
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, f, n, e, i, o, A, h, j, B, C, D, E, F, k int32
	var p, G, q, c, H, I, r, l, J, K, L, N, O, s, P, t int32
	var d, Q, u, v, w, g, x, y, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	z = m.G0
	b = z - 128
	m.G0 = b
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	n = b + 16
	e = b + 88
	i = l1
	o = l2 << 2
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	h = m.Env.PyObject_GetAttr(m, l3, A)
	a = m.M
	if h != 0 {
		goto h
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto i
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto j
	}
	Fn187(m, b+127)
	a = m.M
j:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto k
	}
	k = b + 16
	p = 0
	G = m.G0
	q = 48
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = V
	m.G0 = c + q
	g = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	m.G0 = b + 128
	return
l:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G1
	Fn167(m, R+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn189(m, b+16)
	a = m.M
	g = n
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	r = m.Env.PyDict_SetItem(m, f, I, h)
	a = m.M
	if -1 < r {
		goto d
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto m
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	if L == 2 {
		goto n
	}
	Fn187(m, b+127)
	a = m.M
n:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if K == O {
		goto l
	}
	s = 0
	P = m.G0
	t = 48
	d = P - t
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(Q)
	Fn3039(m, d+36, d+47)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	m.G0 = d + t
	aa = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if 0 <= r {
		goto o
	}
	g = b + 48
	goto c
m:
	Fn189(m, b+48)
	a = m.M
	goto d
o:
	w = o + -4
	if w != 0 {
		i = i + 4
		o = w
		goto g
	}
	goto a
	goto a
}
func Fn597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, n, K, L, o, c, e, N, O, P, p, h, q, r, s int32
	var Q, t, u, v, w, R, i, x, y, z, f, A, B, C, j, k int32
	var D, E, F, g, G, H, I, l, d, S, T, U, V int32
	J = m.G0
	b = J - 48
	m.G0 = b
	n = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if K != 3 {
		goto e
	}
	p = n + 514284
f:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == -1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = m.Env.PyUnicode_FromStringAndSize(m, w, R)
	a = m.M
	if i == 0 {
		goto i
	}
	if v == 0 {
		f = i
		goto a
	}
	m.Env.Free(m, w)
	a = m.M
	f = i
a:
	if s != 0 {
		j = s
		goto c
	}
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		j = A
		goto c
	}
	C = m.G15
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	j = C
c:
	if u == -1 {
		goto j
	}
	k = m.Env.PyUnicode_FromStringAndSize(m, t, Q)
	a = m.M
	if k == 0 {
		goto k
	}
	if u == 0 {
		g = k
		goto b
	}
	m.Env.Free(m, t)
	a = m.M
	g = k
b:
	if r != 0 {
		l = r
		goto d
	}
	G = m.G15
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		l = G
		goto d
	}
	I = m.G15
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	l = I
d:
	d = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 48
		return
	}
	V = m.G1
	Fn167(m, V+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	U = m.G1
	Fn167(m, U+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = m.G1
	Fn167(m, T+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	S = m.G1
	Fn225(m, b+16, S+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G0
	o = 16
	c = L - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 514988
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	N = m.G2
	Fn196(m, b+8, e+514244, N+20, e+41898, 36, c+4)
	a = m.M
	m.G0 = c + o
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = P
	goto f
h:
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		f = x
		goto a
	}
	z = m.G15
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	f = z
	goto a
j:
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		g = D
		goto b
	}
	F = m.G15
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	g = F
	goto b
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, b, aT, aw, ax, ah, ay, az, aA, at, aB, ai, aC, aD, aU, aV int32
	var aW, aE, aF int32
	var aX, aG, aY, aZ, au, aH, aI, a0, a1, a2, a3, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, a4, a5, a6, d, z, A, B int64
	var C, D, E, F, a7, a8, e, l, a9, aJ, ba, f, G, H, I, J int64
	var K, L, N, aK, bb, g, n, aL, aM, bc, h, O, P, Q, R, S int64
	var T, U, bd, i, o, aN, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aO, av, aP, aQ, as, aR int64
	aS = m.G0
	b = aS - 32
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT == 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	au = (aG + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto f
	}
	if 1 < uint32(l2) {
		goto g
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
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(a4+au)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
d:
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
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aO)
	aC = 0
h:
	av = *(*int64)(unsafe.Add(a, uint32(aB+ai)))
	aP = av ^ int64(uint64(aO)>>25)&127*72340172838076673
	aQ = (aP ^ -1) & (aP + -72340172838076673) & -9187201950435737472
	if aQ == 0 {
		goto b
	}
	as = aQ
i:
	aD = aB + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at)*12
	aU = *(*int32)(unsafe.Add(a, uint32(aD+-4)))
	if l2 != aU {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aD+-8)))
	aW = m.Env.Memcmp(m, l1, aV, l2)
	a = m.M
	if aW != 0 {
		goto e
	}
	aF = 1
j:
	m.G0 = b + 32
	return aF
c:
	aF = 0
	goto j
f:
	if 16 < uint32(l2) {
		goto k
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
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(a9+au)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto d
g:
	aw = l1 + l2
	if !(3 < uint32(l2)) {
		a0 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+-1))))
		a1 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a1
		ak = a0
		goto a
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(aw+-4))))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = a3
	ak = a2
	goto a
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	ax = l1 + l2 + -16
	ba = *(*int64)(unsafe.Add(a, uint32(ax)))
	f = aJ ^ ba
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	g = aK ^ bb
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	ay = l2
	aM = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aL+au)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
l:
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
	az = 16
	aA = ay + -16
	if uint32(az) < uint32(aA) {
		ah = ah + az
		ay = aA
		aM = aN
		goto l
	}
	r = aN
	goto d
b:
	if av&(av<<1)&-9187201950435737472 != 0 {
		goto c
	}
	aE = aC + 8
	ai = (ai + aE) & at
	aC = aE
	goto h
e:
	aR = (as + -1) & as
	if aR != 0 {
		as = aR
		goto i
	}
	goto b
	goto b
}
func Fn615(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, k, l, D, E, n, o, p, F, G, f, H, g, q int32
	var c, r, s, t, I, J, K, u, L, N, O, v, h, P, d, Q int32
	var w, x, R, e, i, y, z int32
	var j, A int64
	B = m.G0
	b = B - 16
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if C != k {
		goto a
	}
	l = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = 0
	E = m.Env.PyEval_SaveThread(m)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	if n == o {
		goto b
	}
	m.Env.PyEval_RestoreThread(m, E)
	a = m.M
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))))
	if F == 0 {
		goto a
	}
	Fn186(m)
	a = m.M
a:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	G = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	if 2 < uint32(f) {
		goto d
	}
	H = Fn3018(m, f)
	a = m.M
	c = H
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + -1
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if r != 1 {
		goto f
	}
	Fn3019(m, c)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	if j == A {
		goto g
	}
c:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	t = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = s
	J = m.Env.PyEval_SaveThread(m)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if K == 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Fn3032(m, l0+28, b+8)
	a = m.M
h:
	m.Env.PyEval_RestoreThread(m, J)
	a = m.M
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = I
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))))
	if L == 0 {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 1 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		m.G0 = b + 16
		return l0 + 24
	}
j:
	z = m.G1
	Fn217(m, z+211340, 81, z+525964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 8
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	i = m.G1
	y = i + 525540
	Fn784(m, 1, e+x, y, e+12, y, i+205248, 95, i+525948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = 8
	h = m.G1
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 39091
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + v
	Q = m.G1
	w = Q + 595224
	Fn784(m, 0, d+v, w, d+12, w, h+474870, 65, h+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f + -8
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	if q <= -1 {
		goto k
	}
	c = g
	goto e
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, t, g, u, n, d int32
	var v, w, c, x, o, y, z, p, A, B int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn344(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 54767
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 493680
	Fn623(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1237(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 54767
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A + 493680
	Fn623(m, l0, b)
	a = m.M
	goto a
g:
	Fn1237(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	y = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(y)
	Fn417(m, l4, j, -1)
	a = m.M
	goto a
j:
	x = m.G1
	Fn647(m, l0, l3, x+40340, 3)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	goto a
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(w) < 49 {
		goto l
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c != 0 {
		goto m
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 43110
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	B = m.G1
	Fn647(m, l0, l3, B+40340, 3)
	a = m.M
	m.Env.Free(m, c)
	a = m.M
	goto a
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, G, af, ag, H, I, ah, e, u, i, v, ai, J, K, aj int32
	var ak, L, h, N, n, al, o, O, am, w, an, ao, ap, P, aq, ar int32
	var j, Q, x, d, p, q, r, R, as, at, y, au, av, z, S, T int32
	var aw, s, A, U, ax, B, ay, C, az, D, k, t, aA, V, l, aB int32
	var aC, aD, W, X, aE, aF, Y, aG, aH, aI, aJ, aK, aL, aM, E, aN int32
	var g, Z, aa, aO int32
	var aP, f, c, F, ab, aQ, ac, aR, aS, ad int64
	ae = m.G0
	b = ae - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	j = b + 12
	if l3 == 0 {
		goto g
	}
	Q = l3 + -7
	if uint32(l3) < uint32(Q) {
		goto m
	}
	x = Q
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
	if uint32(x) <= uint32(d) {
		k = d
		goto h
	}
	r = d
r:
	R = l2 + r
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if (as|at)&-2139062144 != 0 {
		k = r
		goto h
	}
	y = r + 8
	if uint32(y) < uint32(x) {
		r = y
		goto r
	}
	k = y
h:
	if uint32(l3) <= uint32(k) {
		l = k
		goto c
	}
	t = k
s:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l2+t))))
	if aA < 0 {
		l = t
		goto c
	}
	V = t + 1
	if l3 != V {
		t = V
		goto s
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn647(m, l0, l4, aC, aD)
	a = m.M
b:
	m.G0 = b + 80
	return
i:
	E = m.G1
	aN = m.G0
	g = aN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	Z = m.G2
	ad = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ad)%64) | base.I64_extend_i32_u(g+aa)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ad)%64) | base.I64_extend_i32_u(g)
	aO = m.G1
	Fn217(m, aO+3518, g+16, E+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = b + 56
	I = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	if l3 == I {
		goto v
	}
	u = 1
	Fn255(m, e+4, 0, l3<<(uint(u)%32), u, u)
	a = m.M
v:
	i = l2
	v = -1
w:
	if v == -1 {
		goto x
	}
	L = i
	h = v
	N = -1
y:
	if uint32(h) < 128 {
		goto z
	}
	n = 2
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) <= uint32(al-o) {
		goto B
	}
	O = 1
	Fn255(m, e+4, o, n, O, O)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = am + o
	if 127 < uint32(h) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h)
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + o
	i = L
	v = N
	goto w
k:
	Fn460(m, b+56, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn647(m, l0, l4, G, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto b
	}
	m.Env.Free(m, G)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn647(m, l0, l4, P, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto b
	}
	m.Env.Free(m, P)
	a = m.M
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = aP
	m.G0 = e + 16
	goto E
x:
	if i == l2+l3 {
		goto F
	}
	ai = m.G1
	J = ai + 477204
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J+K&15))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(K)>>4)))))
	L = i + 1
	h = ak
	N = aj
	goto y
z:
	n = 1
	goto A
C:
	an = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(an)
	ao = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	goto D
m:
	x = 0
	goto n
c:
	if uint32(l) < uint32(l3) {
		d = l
		goto o
	}
	goto g
q:
	l = d + 1
	goto c
p:
	f = 1103806595072
	au = m.G1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+76402+p))))
	switch av + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto t
e:
	l = D + 1
	goto c
d:
	C = d + 2
	if uint32(l3) <= uint32(C) {
		c = 0
		goto a
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l2+C))))
	if az <= -65 {
		D = C
		goto e
	}
	c = 2203318222848
	goto a
J:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2+T))))
	switch p + -240 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	}
	if 2 < uint32((q+15)&255) {
		c = f
		goto a
	}
	if A < -64 {
		goto f
	}
	c = f
	goto a
M:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2+S))))
	switch p + -224 {
	case 0:
		goto N
	default:
	case 13:
		goto O
	}
	if uint32((q+31)&255) < 12 {
		goto P
	}
	if q&-2 != -18 {
		c = f
		goto a
	}
	if s < -64 {
		goto d
	}
	c = f
	goto a
Q:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l2+z))))
	if -65 < aw {
		c = f
		goto a
	}
	D = z
	goto e
I:
	T = d + 1
	if uint32(T) < uint32(l3) {
		goto J
	}
	c = 0
	goto a
H:
	S = d + 1
	if uint32(S) < uint32(l3) {
		goto M
	}
	c = 0
	goto a
G:
	z = d + 1
	if uint32(z) < uint32(l3) {
		goto Q
	}
	c = 0
	goto a
O:
	if -97 < s {
		c = f
		goto a
	}
	goto d
N:
	if s&-32 == -96 {
		goto d
	}
	c = f
	goto a
P:
	if s < -64 {
		goto d
	}
	c = f
	goto a
f:
	U = d + 2
	if uint32(U) < uint32(l3) {
		goto R
	}
	c = 0
	goto a
L:
	if -113 < A {
		c = f
		goto a
	}
	goto f
K:
	if uint32((A+112)&255) < 48 {
		goto f
	}
	c = f
	goto a
R:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l2+U))))
	if !(ax <= -65) {
		c = 2203318222848
		goto a
	}
	B = d + 3
	if uint32(l3) <= uint32(B) {
		c = 0
		goto a
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l2+B))))
	if ay < -64 {
		D = B
		goto e
	}
	c = 3302829850624
	goto a
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
	if F&ab == 0 {
		goto S
	}
	aQ = int64(uint64(F) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aQ)
	W = m.G2
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(W+32)<<(uint(ac)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(W+64)<<(uint(ac)%64) | base.I64_extend_i32_u(b+48)
	X = m.G1
	aE = Fn306(m, b+36, X+518148, X+594, b+56)
	a = m.M
	if aE != 0 {
		goto i
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aI+33)<<32 | base.I64_extend_i32_u(b+56)
	aJ = m.G1
	Fn214(m, b+36, aJ+3861, b+48)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, aL)
	a = m.M
T:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
S:
	aF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aF+32)<<32 | base.I64_extend_i32_u(b+24)
	Y = m.G1
	aG = Fn306(m, b+36, Y+518148, Y+643, b+56)
	a = m.M
	if aG != 0 {
		goto i
	}
	goto j
	goto j
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, t, g, u, n, d int32
	var v, w, c, x, o, y, z, p, A, B int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn344(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 54767
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 493680
	Fn623(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1230(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 54767
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A + 493680
	Fn623(m, l0, b)
	a = m.M
	goto a
g:
	Fn1230(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	y = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(y)
	Fn417(m, l4, j, -1)
	a = m.M
	goto a
j:
	x = m.G1
	Fn676(m, l0, l3, x+40340, 3)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	goto a
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(w) < 49 {
		goto l
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c != 0 {
		goto m
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 43110
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	B = m.G1
	Fn676(m, l0, l3, B+40340, 3)
	a = m.M
	m.Env.Free(m, c)
	a = m.M
	goto a
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, G, af, ag, H, I, ah, e, u, i, v, ai, J, K, aj int32
	var ak, L, h, N, n, al, o, O, am, w, an, ao, ap, P, aq, ar int32
	var j, Q, x, d, p, q, r, R, as, at, y, au, av, z, S, T int32
	var aw, s, A, U, ax, B, ay, C, az, D, k, t, aA, V, l, aB int32
	var aC, aD, W, X, aE, aF, Y, aG, aH, aI, aJ, aK, aL, aM, E, aN int32
	var g, Z, aa, aO int32
	var aP, f, c, F, ab, aQ, ac, aR, aS, ad int64
	ae = m.G0
	b = ae - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	j = b + 12
	if l3 == 0 {
		goto g
	}
	Q = l3 + -7
	if uint32(l3) < uint32(Q) {
		goto m
	}
	x = Q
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
	if uint32(x) <= uint32(d) {
		k = d
		goto h
	}
	r = d
r:
	R = l2 + r
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if (as|at)&-2139062144 != 0 {
		k = r
		goto h
	}
	y = r + 8
	if uint32(y) < uint32(x) {
		r = y
		goto r
	}
	k = y
h:
	if uint32(l3) <= uint32(k) {
		l = k
		goto c
	}
	t = k
s:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l2+t))))
	if aA < 0 {
		l = t
		goto c
	}
	V = t + 1
	if l3 != V {
		t = V
		goto s
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn676(m, l0, l4, aC, aD)
	a = m.M
b:
	m.G0 = b + 80
	return
i:
	E = m.G1
	aN = m.G0
	g = aN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	Z = m.G2
	ad = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ad)%64) | base.I64_extend_i32_u(g+aa)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ad)%64) | base.I64_extend_i32_u(g)
	aO = m.G1
	Fn217(m, aO+3518, g+16, E+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = b + 56
	I = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	if l3 == I {
		goto v
	}
	u = 1
	Fn255(m, e+4, 0, l3<<(uint(u)%32), u, u)
	a = m.M
v:
	i = l2
	v = -1
w:
	if v == -1 {
		goto x
	}
	L = i
	h = v
	N = -1
y:
	if uint32(h) < 128 {
		goto z
	}
	n = 2
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) <= uint32(al-o) {
		goto B
	}
	O = 1
	Fn255(m, e+4, o, n, O, O)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = am + o
	if 127 < uint32(h) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h)
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + o
	i = L
	v = N
	goto w
k:
	Fn460(m, b+56, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn676(m, l0, l4, G, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto b
	}
	m.Env.Free(m, G)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn676(m, l0, l4, P, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto b
	}
	m.Env.Free(m, P)
	a = m.M
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = aP
	m.G0 = e + 16
	goto E
x:
	if i == l2+l3 {
		goto F
	}
	ai = m.G1
	J = ai + 477204
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J+K&15))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(K)>>4)))))
	L = i + 1
	h = ak
	N = aj
	goto y
z:
	n = 1
	goto A
C:
	an = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(an)
	ao = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	goto D
m:
	x = 0
	goto n
c:
	if uint32(l) < uint32(l3) {
		d = l
		goto o
	}
	goto g
q:
	l = d + 1
	goto c
p:
	f = 1103806595072
	au = m.G1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+76402+p))))
	switch av + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto t
e:
	l = D + 1
	goto c
d:
	C = d + 2
	if uint32(l3) <= uint32(C) {
		c = 0
		goto a
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l2+C))))
	if az <= -65 {
		D = C
		goto e
	}
	c = 2203318222848
	goto a
J:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2+T))))
	switch p + -240 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	}
	if 2 < uint32((q+15)&255) {
		c = f
		goto a
	}
	if A < -64 {
		goto f
	}
	c = f
	goto a
M:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2+S))))
	switch p + -224 {
	case 0:
		goto N
	default:
	case 13:
		goto O
	}
	if uint32((q+31)&255) < 12 {
		goto P
	}
	if q&-2 != -18 {
		c = f
		goto a
	}
	if s < -64 {
		goto d
	}
	c = f
	goto a
Q:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l2+z))))
	if -65 < aw {
		c = f
		goto a
	}
	D = z
	goto e
I:
	T = d + 1
	if uint32(T) < uint32(l3) {
		goto J
	}
	c = 0
	goto a
H:
	S = d + 1
	if uint32(S) < uint32(l3) {
		goto M
	}
	c = 0
	goto a
G:
	z = d + 1
	if uint32(z) < uint32(l3) {
		goto Q
	}
	c = 0
	goto a
O:
	if -97 < s {
		c = f
		goto a
	}
	goto d
N:
	if s&-32 == -96 {
		goto d
	}
	c = f
	goto a
P:
	if s < -64 {
		goto d
	}
	c = f
	goto a
f:
	U = d + 2
	if uint32(U) < uint32(l3) {
		goto R
	}
	c = 0
	goto a
L:
	if -113 < A {
		c = f
		goto a
	}
	goto f
K:
	if uint32((A+112)&255) < 48 {
		goto f
	}
	c = f
	goto a
R:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l2+U))))
	if !(ax <= -65) {
		c = 2203318222848
		goto a
	}
	B = d + 3
	if uint32(l3) <= uint32(B) {
		c = 0
		goto a
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l2+B))))
	if ay < -64 {
		D = B
		goto e
	}
	c = 3302829850624
	goto a
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
	if F&ab == 0 {
		goto S
	}
	aQ = int64(uint64(F) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aQ)
	W = m.G2
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(W+32)<<(uint(ac)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(W+64)<<(uint(ac)%64) | base.I64_extend_i32_u(b+48)
	X = m.G1
	aE = Fn306(m, b+36, X+518148, X+594, b+56)
	a = m.M
	if aE != 0 {
		goto i
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aI+33)<<32 | base.I64_extend_i32_u(b+56)
	aJ = m.G1
	Fn214(m, b+36, aJ+3861, b+48)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, aL)
	a = m.M
T:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
S:
	aF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aF+32)<<32 | base.I64_extend_i32_u(b+24)
	Y = m.G1
	aG = Fn306(m, b+36, Y+518148, Y+643, b+56)
	a = m.M
	if aG != 0 {
		goto i
	}
	goto j
	goto j
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, t, g, u, n, d int32
	var v, w, c, x, o, y, z, p, A, B int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn344(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 54767
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 493680
	Fn623(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1220(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 54767
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A + 493680
	Fn623(m, l0, b)
	a = m.M
	goto a
g:
	Fn1220(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	y = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(y)
	Fn417(m, l4, j, -1)
	a = m.M
	goto a
j:
	x = m.G1
	Fn718(m, l0, l3, x+40340, 3)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	goto a
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(w) < 49 {
		goto l
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c != 0 {
		goto m
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 43110
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	B = m.G1
	Fn718(m, l0, l3, B+40340, 3)
	a = m.M
	m.Env.Free(m, c)
	a = m.M
	goto a
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, G, af, ag, H, I, ah, e, u, i, v, ai, J, K, aj int32
	var ak, L, h, N, n, al, o, O, am, w, an, ao, ap, P, aq, ar int32
	var j, Q, x, d, p, q, r, R, as, at, y, au, av, z, S, T int32
	var aw, s, A, U, ax, B, ay, C, az, D, k, t, aA, V, l, aB int32
	var aC, aD, W, X, aE, aF, Y, aG, aH, aI, aJ, aK, aL, aM, E, aN int32
	var g, Z, aa, aO int32
	var aP, f, c, F, ab, aQ, ac, aR, aS, ad int64
	ae = m.G0
	b = ae - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	j = b + 12
	if l3 == 0 {
		goto g
	}
	Q = l3 + -7
	if uint32(l3) < uint32(Q) {
		goto m
	}
	x = Q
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
	if uint32(x) <= uint32(d) {
		k = d
		goto h
	}
	r = d
r:
	R = l2 + r
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if (as|at)&-2139062144 != 0 {
		k = r
		goto h
	}
	y = r + 8
	if uint32(y) < uint32(x) {
		r = y
		goto r
	}
	k = y
h:
	if uint32(l3) <= uint32(k) {
		l = k
		goto c
	}
	t = k
s:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l2+t))))
	if aA < 0 {
		l = t
		goto c
	}
	V = t + 1
	if l3 != V {
		t = V
		goto s
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn718(m, l0, l4, aC, aD)
	a = m.M
b:
	m.G0 = b + 80
	return
i:
	E = m.G1
	aN = m.G0
	g = aN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	Z = m.G2
	ad = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ad)%64) | base.I64_extend_i32_u(g+aa)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ad)%64) | base.I64_extend_i32_u(g)
	aO = m.G1
	Fn217(m, aO+3518, g+16, E+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = b + 56
	I = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	if l3 == I {
		goto v
	}
	u = 1
	Fn255(m, e+4, 0, l3<<(uint(u)%32), u, u)
	a = m.M
v:
	i = l2
	v = -1
w:
	if v == -1 {
		goto x
	}
	L = i
	h = v
	N = -1
y:
	if uint32(h) < 128 {
		goto z
	}
	n = 2
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) <= uint32(al-o) {
		goto B
	}
	O = 1
	Fn255(m, e+4, o, n, O, O)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = am + o
	if 127 < uint32(h) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h)
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + o
	i = L
	v = N
	goto w
k:
	Fn460(m, b+56, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn718(m, l0, l4, G, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto b
	}
	m.Env.Free(m, G)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn718(m, l0, l4, P, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto b
	}
	m.Env.Free(m, P)
	a = m.M
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = aP
	m.G0 = e + 16
	goto E
x:
	if i == l2+l3 {
		goto F
	}
	ai = m.G1
	J = ai + 477204
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J+K&15))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(K)>>4)))))
	L = i + 1
	h = ak
	N = aj
	goto y
z:
	n = 1
	goto A
C:
	an = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(an)
	ao = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	goto D
m:
	x = 0
	goto n
c:
	if uint32(l) < uint32(l3) {
		d = l
		goto o
	}
	goto g
q:
	l = d + 1
	goto c
p:
	f = 1103806595072
	au = m.G1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+76402+p))))
	switch av + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto t
e:
	l = D + 1
	goto c
d:
	C = d + 2
	if uint32(l3) <= uint32(C) {
		c = 0
		goto a
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l2+C))))
	if az <= -65 {
		D = C
		goto e
	}
	c = 2203318222848
	goto a
J:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2+T))))
	switch p + -240 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	}
	if 2 < uint32((q+15)&255) {
		c = f
		goto a
	}
	if A < -64 {
		goto f
	}
	c = f
	goto a
M:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2+S))))
	switch p + -224 {
	case 0:
		goto N
	default:
	case 13:
		goto O
	}
	if uint32((q+31)&255) < 12 {
		goto P
	}
	if q&-2 != -18 {
		c = f
		goto a
	}
	if s < -64 {
		goto d
	}
	c = f
	goto a
Q:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l2+z))))
	if -65 < aw {
		c = f
		goto a
	}
	D = z
	goto e
I:
	T = d + 1
	if uint32(T) < uint32(l3) {
		goto J
	}
	c = 0
	goto a
H:
	S = d + 1
	if uint32(S) < uint32(l3) {
		goto M
	}
	c = 0
	goto a
G:
	z = d + 1
	if uint32(z) < uint32(l3) {
		goto Q
	}
	c = 0
	goto a
O:
	if -97 < s {
		c = f
		goto a
	}
	goto d
N:
	if s&-32 == -96 {
		goto d
	}
	c = f
	goto a
P:
	if s < -64 {
		goto d
	}
	c = f
	goto a
f:
	U = d + 2
	if uint32(U) < uint32(l3) {
		goto R
	}
	c = 0
	goto a
L:
	if -113 < A {
		c = f
		goto a
	}
	goto f
K:
	if uint32((A+112)&255) < 48 {
		goto f
	}
	c = f
	goto a
R:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l2+U))))
	if !(ax <= -65) {
		c = 2203318222848
		goto a
	}
	B = d + 3
	if uint32(l3) <= uint32(B) {
		c = 0
		goto a
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l2+B))))
	if ay < -64 {
		D = B
		goto e
	}
	c = 3302829850624
	goto a
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
	if F&ab == 0 {
		goto S
	}
	aQ = int64(uint64(F) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aQ)
	W = m.G2
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(W+32)<<(uint(ac)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(W+64)<<(uint(ac)%64) | base.I64_extend_i32_u(b+48)
	X = m.G1
	aE = Fn306(m, b+36, X+518148, X+594, b+56)
	a = m.M
	if aE != 0 {
		goto i
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aI+33)<<32 | base.I64_extend_i32_u(b+56)
	aJ = m.G1
	Fn214(m, b+36, aJ+3861, b+48)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, aL)
	a = m.M
T:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
S:
	aF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aF+32)<<32 | base.I64_extend_i32_u(b+24)
	Y = m.G1
	aG = Fn306(m, b+36, Y+518148, Y+643, b+56)
	a = m.M
	if aG != 0 {
		goto i
	}
	goto j
	goto j
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, t, g, u, n, d int32
	var v, w, c, x, o, y, z, p, A, B int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn344(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 54767
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 493680
	Fn623(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn763(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 54767
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A + 493680
	Fn623(m, l0, b)
	a = m.M
	goto a
g:
	Fn763(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	y = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(y)
	Fn417(m, l4, j, -1)
	a = m.M
	goto a
j:
	x = m.G1
	Fn745(m, l0, l3, x+40340, 3)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	goto a
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(w) < 49 {
		goto l
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c != 0 {
		goto m
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 43110
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	B = m.G1
	Fn745(m, l0, l3, B+40340, 3)
	a = m.M
	m.Env.Free(m, c)
	a = m.M
	goto a
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, G, af, ag, H, I, ah, e, u, i, v, ai, J, K, aj int32
	var ak, L, h, N, n, al, o, O, am, w, an, ao, ap, P, aq, ar int32
	var j, Q, x, d, p, q, r, R, as, at, y, au, av, z, S, T int32
	var aw, s, A, U, ax, B, ay, C, az, D, k, t, aA, V, l, aB int32
	var aC, aD, W, X, aE, aF, Y, aG, aH, aI, aJ, aK, aL, aM, E, aN int32
	var g, Z, aa, aO int32
	var aP, f, c, F, ab, aQ, ac, aR, aS, ad int64
	ae = m.G0
	b = ae - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	j = b + 12
	if l3 == 0 {
		goto g
	}
	Q = l3 + -7
	if uint32(l3) < uint32(Q) {
		goto m
	}
	x = Q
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
	if uint32(x) <= uint32(d) {
		k = d
		goto h
	}
	r = d
r:
	R = l2 + r
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if (as|at)&-2139062144 != 0 {
		k = r
		goto h
	}
	y = r + 8
	if uint32(y) < uint32(x) {
		r = y
		goto r
	}
	k = y
h:
	if uint32(l3) <= uint32(k) {
		l = k
		goto c
	}
	t = k
s:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l2+t))))
	if aA < 0 {
		l = t
		goto c
	}
	V = t + 1
	if l3 != V {
		t = V
		goto s
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn745(m, l0, l4, aC, aD)
	a = m.M
b:
	m.G0 = b + 80
	return
i:
	E = m.G1
	aN = m.G0
	g = aN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	Z = m.G2
	ad = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ad)%64) | base.I64_extend_i32_u(g+aa)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ad)%64) | base.I64_extend_i32_u(g)
	aO = m.G1
	Fn217(m, aO+3518, g+16, E+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = b + 56
	I = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	if l3 == I {
		goto v
	}
	u = 1
	Fn255(m, e+4, 0, l3<<(uint(u)%32), u, u)
	a = m.M
v:
	i = l2
	v = -1
w:
	if v == -1 {
		goto x
	}
	L = i
	h = v
	N = -1
y:
	if uint32(h) < 128 {
		goto z
	}
	n = 2
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) <= uint32(al-o) {
		goto B
	}
	O = 1
	Fn255(m, e+4, o, n, O, O)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = am + o
	if 127 < uint32(h) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h)
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + o
	i = L
	v = N
	goto w
k:
	Fn460(m, b+56, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn745(m, l0, l4, G, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto b
	}
	m.Env.Free(m, G)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn745(m, l0, l4, P, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto b
	}
	m.Env.Free(m, P)
	a = m.M
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = aP
	m.G0 = e + 16
	goto E
x:
	if i == l2+l3 {
		goto F
	}
	ai = m.G1
	J = ai + 477204
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J+K&15))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(K)>>4)))))
	L = i + 1
	h = ak
	N = aj
	goto y
z:
	n = 1
	goto A
C:
	an = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(an)
	ao = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	goto D
m:
	x = 0
	goto n
c:
	if uint32(l) < uint32(l3) {
		d = l
		goto o
	}
	goto g
q:
	l = d + 1
	goto c
p:
	f = 1103806595072
	au = m.G1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+76402+p))))
	switch av + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto t
e:
	l = D + 1
	goto c
d:
	C = d + 2
	if uint32(l3) <= uint32(C) {
		c = 0
		goto a
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l2+C))))
	if az <= -65 {
		D = C
		goto e
	}
	c = 2203318222848
	goto a
J:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2+T))))
	switch p + -240 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	}
	if 2 < uint32((q+15)&255) {
		c = f
		goto a
	}
	if A < -64 {
		goto f
	}
	c = f
	goto a
M:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2+S))))
	switch p + -224 {
	case 0:
		goto N
	default:
	case 13:
		goto O
	}
	if uint32((q+31)&255) < 12 {
		goto P
	}
	if q&-2 != -18 {
		c = f
		goto a
	}
	if s < -64 {
		goto d
	}
	c = f
	goto a
Q:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l2+z))))
	if -65 < aw {
		c = f
		goto a
	}
	D = z
	goto e
I:
	T = d + 1
	if uint32(T) < uint32(l3) {
		goto J
	}
	c = 0
	goto a
H:
	S = d + 1
	if uint32(S) < uint32(l3) {
		goto M
	}
	c = 0
	goto a
G:
	z = d + 1
	if uint32(z) < uint32(l3) {
		goto Q
	}
	c = 0
	goto a
O:
	if -97 < s {
		c = f
		goto a
	}
	goto d
N:
	if s&-32 == -96 {
		goto d
	}
	c = f
	goto a
P:
	if s < -64 {
		goto d
	}
	c = f
	goto a
f:
	U = d + 2
	if uint32(U) < uint32(l3) {
		goto R
	}
	c = 0
	goto a
L:
	if -113 < A {
		c = f
		goto a
	}
	goto f
K:
	if uint32((A+112)&255) < 48 {
		goto f
	}
	c = f
	goto a
R:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l2+U))))
	if !(ax <= -65) {
		c = 2203318222848
		goto a
	}
	B = d + 3
	if uint32(l3) <= uint32(B) {
		c = 0
		goto a
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l2+B))))
	if ay < -64 {
		D = B
		goto e
	}
	c = 3302829850624
	goto a
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
	if F&ab == 0 {
		goto S
	}
	aQ = int64(uint64(F) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aQ)
	W = m.G2
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(W+32)<<(uint(ac)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(W+64)<<(uint(ac)%64) | base.I64_extend_i32_u(b+48)
	X = m.G1
	aE = Fn306(m, b+36, X+518148, X+594, b+56)
	a = m.M
	if aE != 0 {
		goto i
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aI = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aI+33)<<32 | base.I64_extend_i32_u(b+56)
	aJ = m.G1
	Fn214(m, b+36, aJ+3861, b+48)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, aL)
	a = m.M
T:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
S:
	aF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aF+32)<<32 | base.I64_extend_i32_u(b+24)
	Y = m.G1
	aG = Fn306(m, b+36, Y+518148, Y+643, b+56)
	a = m.M
	if aG != 0 {
		goto i
	}
	goto j
	goto j
}
func Fn775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, j, e, f, y, z, A, B, C, g, k, D, l, c, E int32
	var n, o, p, F, G, H, q, r, I, h, i, J, d, s, t, K int32
	var u, v int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, w int64
	x = m.G0
	b = x - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
c:
	e = m.Env.PyType_GetName(m, l1)
	a = m.M
	if e != 0 {
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	if A == 2 {
		goto f
	}
	Fn187(m, b+111)
	a = m.M
f:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if z == C {
		goto g
	}
	g = b + 72
	k = 0
	D = m.G0
	l = 48
	c = D - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(k)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(E)
	Fn3039(m, c+36, c+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	m.G0 = c + l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = b + 72
	W = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn440(m, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	m.G0 = b + 112
	return
j:
	i = m.G1
	J = m.G0
	d = J - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	s = m.G2
	w = 32
	t = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(s+28)<<(uint(w)%64) | base.I64_extend_i32_u(d+t)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(s+t)<<(uint(w)%64) | base.I64_extend_i32_u(d)
	K = m.G1
	Fn217(m, K+3518, d+16, i+594668)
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
e:
	Fn189(m, b+72)
	a = m.M
	goto h
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	o = m.Env.PyObject_Str(m, e)
	a = m.M
	if o != 0 {
		goto k
	}
	Fn239(m, b+72)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	p = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	F = m.G1
	G = Fn425(m, e, b+24, b+12, F+518148)
	a = m.M
	if G != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = n
	goto l
}
func Fn799(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var ad, b, y, n, z, A, f, ae, B, C, D, d, o, p, E, F int32
	var af, G, H, I, J, K, ag, ah, L, q, N, O, ai, P, Q, R int32
	var S, aj, r, T, U, ak, al, g, h, i, V, W, am, c, s, X int32
	var Y, an, Z, aa, t, u, ao, ap, aq, ar, as, at, ab, j, v int32
	var e, k, ac, w, l, x, au int64
	ad = m.G0
	b = ad - 32
	m.G0 = b
	if l1 < 0 {
		goto c
	}
	y = 19
	n = m.Env.Malloc(m, y)
	a = m.M
	if n == 0 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19
	e = l1
	C = y
	D = n
	d = z
e:
	if uint64(e) < 1000 {
		q = 19
		l = e
		goto f
	}
	o = 19
	k = e
g:
	p = 1
	E = b + p + o
	F = -4
	af = m.G1
	G = af + 489912
	ac = 10000
	w = base.I64_div_u_s(k, ac)
	H = base.I32_wrap_i64(k - w*ac)
	I = 65535
	J = 100
	K = base.I32_div_u_s(H&I, J)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(G+K<<(uint(p)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(E+F))) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(G+(H-K*J)&I<<(uint(p)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(E+-2))) = uint16(ah)
	L = o + F
	if 9999999 < uint64(k) {
		o = L
		k = w
		goto g
	}
	q = L
	l = w
f:
	if uint64(l) <= 9 {
		r = q
		x = l
		goto h
	}
	N = 1
	O = q + -2
	ai = m.G1
	P = base.I32_wrap_i64(l)
	Q = 65535
	R = 100
	S = base.I32_div_u_s(P&Q, R)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+489912+(P-S*R)&Q<<(uint(N)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b+N+O))) = uint16(aj)
	r = O
	x = base.I64_extend_i32_u(S)
h:
	if e == 0 {
		goto i
	}
	if x == 0 {
		g = r
		goto j
	}
i:
	T = 1
	U = r + -1
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+489912+base.I32_wrap_i64(x)<<(uint(T)%32))+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+T+U))) = uint8(al)
	g = U
j:
	h = 19 - g
	if uint32(h) <= uint32(C-d) {
		goto k
	}
	i = b + 20
	V = 19
	W = 1
	am = m.G0
	c = am - 16
	m.G0 = c
	s = V + d
	if uint32(V) <= uint32(s) {
		goto l
	}
	X = 0
	Fn257(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn194(m, 1, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = 20
	f = m.Env.Malloc(m, A)
	a = m.M
	if f == 0 {
		goto m
	}
	ae = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	e = 0 - l1
	C = A
	D = f
	d = B
	goto e
a:
	au = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + h
	m.G0 = b + 32
	return
b:
	if h == 0 {
		v = j
		goto a
	}
	base.MemoryCopy(m, ab+j, b+1+g, h)
	v = j
	goto a
k:
	if g == 19 {
		v = d
		goto a
	}
	ab = D
	j = d
	goto b
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = as
	j = at
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = 8
	aa = Y << 1
	if uint32(s) < uint32(aa) {
		goto o
	}
	t = s
p:
	if uint32(t) < uint32(Z) {
		goto q
	}
	u = t
r:
	Fn259(m, c+4, Y, an, u, W, W)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao != 1 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ap, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	t = aa
	goto p
q:
	u = Z
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	m.G0 = c + 16
	goto n
}
func Fn815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, f, w, x, y, z, A, g, n, B, o, c, C int32
	var h, D, E, j, F, G, H, i, I, p, J, q, k, K, d, r int32
	var s, L, l int32
	var N, O, P, Q, R, S, T, U, V, W, t int64
	u = m.G0
	b = u - 96
	m.G0 = b
	e = m.Env.PyLong_AsLong(m, l1)
	a = m.M
	if e != -1 {
		goto c
	}
	v = m.G1
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f != 0 {
		goto d
	}
	j = v + 85979
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	G = Fn439(m, b+76, j, 38)
	a = m.M
	if G != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	i = m.Env.Malloc(m, int32(12))
	a = m.M
	if i == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526548
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	l = q
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = b + 96
	return
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = m.G1
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 526252
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	r = m.G2
	t = 32
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(r+28)<<(uint(t)%64) | base.I64_extend_i32_u(d+s)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(r+s)<<(uint(t)%64) | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3518, d+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	l = 0
	goto b
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	if 0 <= e {
		goto i
	}
	j = D + 85979
	goto a
d:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if y == 2 {
		goto j
	}
	Fn187(m, b+95)
	a = m.M
j:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if x == A {
		goto h
	}
	g = b + 32
	n = 0
	B = m.G0
	o = 48
	c = B - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(C)
	Fn3039(m, c+36, c+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	m.G0 = c + o
	h = b + 32
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	l = 1
	goto b
i:
	E = m.G1
	if uint32(e) <= 255 {
		goto g
	}
	j = E + 85941
	goto a
}
func Fn817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, f, w, x, y, z, A, g, n, B, o, c, C int32
	var h, D, E, j, F, G, H, i, I, p, J, q, k, K, d, r int32
	var s, L, l int32
	var N, O, P, Q, R, S, T, U, V, W, t int64
	u = m.G0
	b = u - 96
	m.G0 = b
	e = m.Env.PyLong_AsLong(m, l1)
	a = m.M
	if e != -1 {
		goto c
	}
	v = m.G1
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f != 0 {
		goto d
	}
	j = v + 85979
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 64
	G = Fn439(m, b+76, j, 38)
	a = m.M
	if G != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	i = m.Env.Malloc(m, int32(12))
	a = m.M
	if i == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526548
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	l = q
b:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(l)
	m.G0 = b + 96
	return
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = m.G1
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 526252
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	r = m.G2
	t = 32
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(r+28)<<(uint(t)%64) | base.I64_extend_i32_u(d+s)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(r+s)<<(uint(t)%64) | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3518, d+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(e)
	l = 0
	goto b
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	if 0 <= e {
		goto i
	}
	j = D + 85979
	goto a
d:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if y == 2 {
		goto j
	}
	Fn187(m, b+95)
	a = m.M
j:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if x == A {
		goto h
	}
	g = b + 32
	n = 0
	B = m.G0
	o = 48
	c = B - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(C)
	Fn3039(m, c+36, c+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	m.G0 = c + o
	h = b + 32
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	l = 1
	goto b
i:
	E = m.G1
	if uint32(e) <= 65535 {
		goto g
	}
	j = E + 85941
	goto a
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, c, i, V, W, j, w, X, k, x, Y, Z, l, n int32
	var aa, o, y, ab, p, z, A, e, ac, ad, q, g, B, C, D, ae int32
	var af, ag, E, r, s, F, G, ah, ai, aj, ak, al, H, am, an, ao int32
	var ap, aq, I, t, ar, f, J, as, K, at, L, N, O, au, av, aw int32
	var ax, ay, P, u, az, d, Q, R, aA, aB, aC, h, aD, aE int32
	var v, aF, aG, S int64
	T = m.G0
	b = T - 64
	m.G0 = b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if U == 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c + 12
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if V == 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(W-j) {
		k = j
		goto f
	}
	w = 1
	Fn255(m, c, j, 2, w, w)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = X
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = 2604
	*(*uint16)(unsafe.Add(a, uint32(x+k))) = uint16(Y)
	p = k + 2
	z = x
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if A == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ad
	g = p
	B = z
	C = A
h:
	if uint32(e) <= uint32(q-g) {
		E = q
		r = g
		s = B
		goto i
	}
	D = 1
	Fn255(m, c, g, e, D, D)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = af
	r = ag
	s = ae
i:
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, s+r, ac, e)
j:
	F = r + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = C + -1
	if G != 0 {
		q = E
		g = F
		B = s
		C = G
		goto h
	}
a:
	ah = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ai == 255 {
		goto k
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ak = Fn756(m, b+24, b+44)
	a = m.M
	if ak != 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	if v&255 != 3 {
		goto m
	}
	H = base.I32_wrap_i64(int64(uint64(v) >> 32))
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.T0[am].(func(*base.Module, int32))(m, H)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
b:
	m.G0 = b + 64
	return
n:
	aB = m.G1
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = m.G2
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aD+69)<<32 | base.I64_extend_i32_u(h+15)
	aE = m.G1
	Fn217(m, aE+3861, h, aB+494496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = m.G1
	az = m.G0
	d = az - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	Q = m.G2
	S = 32
	R = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(Q+28)<<(uint(S)%64) | base.I64_extend_i32_u(d+R)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(Q+R)<<(uint(S)%64) | base.I64_extend_i32_u(d)
	aA = m.G1
	Fn217(m, aA+3518, d+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G1
	Fn217(m, P+211340, 81, P+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != l {
		o = l
		goto o
	}
	n = 1
	Fn255(m, c, l, n, n, n)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = aa
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 10
	*(*uint8)(unsafe.Add(a, uint32(y+o))) = uint8(ab)
	p = o + 1
	z = y
	goto g
k:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ap != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+180))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	as = Fn318(m, I, t, b+44)
	a = m.M
	K = as & 255
	if K != 39 {
		L = K
		goto q
	}
	at = Fn319(m, I, t)
	a = m.M
	L = at & 255
q:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn726(m, l0, L, au, c, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != -1 {
		goto b
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ay)
	goto b
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, u, v, w, c, j, x, d, b, i, y, k, l, R, z, A int32
	var n, S, B, C, D, o, E, F, G, H, I, J, s, e, p, T int32
	var K, q, L, f, U, g, r, N, O, P, V, W, X, Y, Z, Q int32
	var aa, ab, t int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = h
	j = h
	x = h
h:
	if x&1 != 0 {
		t = h
		goto d
	}
	if uint32(l2) < uint32(j) {
		g = j
		goto a
	}
	d = j
i:
	b = l1 + d
	i = l2 - d
	if 7 < uint32(i) {
		goto j
	}
	if l2 != d {
		goto k
	}
	g = l2
a:
	if l2 == c {
		t = h
		goto d
	}
	r = l2
	N = g
	O = 1
	P = c
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V == 0 {
		goto m
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, v, W+85927, 4)
	a = m.M
	if Y != 0 {
		goto n
	}
m:
	if r == c {
		Q = 0
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r+-1))))
	Q = base.B2i32(Z == 10)
o:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	aa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, v, l1+c, r-c)
	a = m.M
	if ab == 0 {
		c = P
		j = N
		x = O
		goto h
	}
n:
	t = 1
d:
	return t
e:
	g = f
	goto a
b:
	L = q + d
	f = L + 1
	if uint32(l2) <= uint32(L) {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if U != 10 {
		goto f
	}
	r = f
	N = f
	O = 0
	P = f
	goto l
c:
	if i != e {
		goto p
	}
	g = l2
	goto a
g:
	o = C
q:
	E = 16843008
	F = b + o
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 168430090
	I = *(*int32)(unsafe.Add(a, uint32(F+4)))
	J = -2139062144
	if (E-(G^H)|G)&(E-(I^H)|I)&J != J {
		e = o
		goto c
	}
	s = o + 8
	if uint32(s) <= uint32(D) {
		o = s
		goto q
	}
	e = s
	goto c
r:
	C = 0
	D = i + -8
	goto g
k:
	n = 0
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if S == 10 {
		q = n
		goto b
	}
	B = n + 1
	if i != B {
		n = B
		goto s
	}
	g = l2
	goto a
j:
	y = (b + 3) & -4
	if y == b {
		goto r
	}
	k = y - b
	l = 0
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if R == 10 {
		q = l
		goto b
	}
	z = l + 1
	if k != z {
		l = z
		goto t
	}
	A = i + -8
	if uint32(A) < uint32(k) {
		e = k
		goto c
	}
	C = k
	D = A
	goto g
p:
	p = 0
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+e+p))))
	if T == 10 {
		goto v
	}
	K = p + 1
	if l2-e-d != K {
		p = K
		goto u
	}
	g = l2
	goto a
v:
	q = p + e
	goto b
f:
	if uint32(f) <= uint32(l2) {
		d = f
		goto i
	}
	goto e
	goto e
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, q, Q, r, e, R, S, s, T, f, U, d, V, t, u int32
	var i, v, W, g, w, X, x, y, z, j, k, A, l, B, n, C int32
	var D, o, E, F, G, Y, Z, H, I, J, aa, K, L, ab, c, ac int32
	var ad, p, ae, N, O, h int64
	P = m.G0
	b = P - 16
	m.G0 = b
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = r
e:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if S != R+80 {
		goto f
	}
	s = e
g:
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if f != 0 {
		goto h
	}
	t = 0
	u = T + 80
i:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if t != 0 {
		g = i
		goto b
	}
	if i == 0 {
		v = u
		goto c
	}
	g = i
b:
	if g != 0 {
		c = g
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = 8
	y = Fn845(m, X+x, b+x)
	a = m.M
	if y != 0 {
		c = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	k = j
	A = z
	l = j + 8
	p = (ad ^ -1) & -9187201950435737472
k:
	if p != 0 {
		o = k
		E = l
		h = p
		goto l
	}
	B = k
	n = l
m:
	C = n + 8
	D = B + -96
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	N = -9187201950435737472
	O = ae & N
	if O == N {
		B = D
		n = C
		goto m
	}
	o = D
	E = C
	h = O ^ -9187201950435737472
l:
	F = 3
	G = *(*int32)(unsafe.Add(a, uint32(o+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(F)%32)))*12+-8)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if Y != F {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = 8
	I = Fn845(m, Z+H, b+H)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
n:
	J = A + -1
	if J != 0 {
		k = o
		A = J
		l = E
		p = (h + -1) & h
		goto k
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if K != 0 {
		c = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if L != 0 {
		goto o
	}
	c = 0
a:
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = Q
	m.G0 = b + 16
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if w != 0 {
		e = w
		goto e
	}
	goto d
c:
	W = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = W
	goto b
p:
	if d == 0 {
		goto d
	}
	v = d
	goto c
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if V&2 != 0 {
		goto p
	}
	t = base.B2i32(d == 0)
	u = d
	goto i
h:
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if d == U+80 {
		s = f
		goto g
	}
	goto q
o:
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	c = ab
	goto a
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, s, I, h, t, d, i, e, u, J, j, k, v, l int32
	var w, x, n, y, z, o, A, p, f, K, L, B, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, c, C, D, Z, aa, E int32
	var ab, q, ac, F, G, g int64
	H = m.G0
	b = H - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	I = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	t = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, I+76401, t)
	a = m.M
	if s == 0 {
		D = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	j = h
	k = 0
	v = s
	l = h + 8
	w = u
	q = (ab ^ -1) & -9187201950435737472
d:
	if q != 0 {
		o = j
		A = l
		g = q
		goto e
	}
	x = j
	n = l
f:
	y = n + 8
	z = x + -96
	ac = *(*int64)(unsafe.Add(a, uint32(n)))
	F = -9187201950435737472
	G = ac & F
	if G == F {
		x = z
		n = y
		goto f
	}
	o = z
	A = y
	g = G ^ -9187201950435737472
e:
	p = 1
	if w&p != 0 {
		c = p
		goto a
	}
	f = o + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*12
	if J&8388608 != 0 {
		goto g
	}
	if k&1 == 0 {
		goto b
	}
	K = m.G1
	L = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, K+208740, 2)
	a = m.M
	if L == 0 {
		goto b
	}
	c = 1
a:
	C = v + -1
	if C != 0 {
		j = o
		k = p
		v = C
		l = A
		w = c
		q = (g + -1) & g
		goto d
	}
	D = c
c:
	if D != 0 {
		E = t
		goto h
	}
	Z = m.G1
	aa = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, Z+208778, 1)
	a = m.M
	E = aa
h:
	m.G0 = b + 16
	return E
b:
	W = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	X = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	Y = Fn786(m, W, X, d, i)
	a = m.M
	c = Y
	goto a
g:
	if k&1 != 0 {
		goto i
	}
	B = 1
	N = m.G1
	O = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, N+209068, B)
	a = m.M
	if O != 0 {
		c = B
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(P)
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	R = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	S = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	T = Fn786(m, R, S, b, Q+521948)
	a = m.M
	if T != 0 {
		c = 1
		goto a
	}
	U = m.G1
	V = Fn840(m, b, U+75299, 2)
	a = m.M
	c = V
	goto a
}
func Fn917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, f, d, g, e, l, s, n, t, h, u, v, w, x int32
	var y, z, i, o, A, B, C, p, D, j, E, F, G, H, I, J int32
	var K, k, L, N, O, P, Q, R, S, T, c int32
	q = m.G0
	b = q - 16
	m.G0 = b
	r = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+64550, 8)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if s == 3 {
		goto c
	}
	n = 1
	if l != 0 {
		c = n
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto d
	}
	h = 1
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75301, h)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = m.G1
	x = Fn306(m, d, g, w+64558, 17)
	a = m.M
	if x == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
b:
	S = m.G1
	T = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, S+209296, 1)
	a = m.M
	c = T
	goto a
c:
	p = 1
	if l != 0 {
		c = p
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto e
	}
	j = 1
	E = m.G1
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, E+75301, j)
	a = m.M
	if F != 0 {
		c = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = Fn786(m, G, H, d, g)
	a = m.M
	if I == 0 {
		goto b
	}
	c = j
	goto a
d:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	A = Fn306(m, b, o+521948, o+64558, 17)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	B = m.G1
	C = Fn840(m, b, B+75299, 2)
	a = m.M
	if C == 0 {
		goto b
	}
	c = i
	goto a
e:
	J = m.G1
	K = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, J+75302, 2)
	a = m.M
	if K != 0 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = Fn786(m, N, O, b, L+521948)
	a = m.M
	if P != 0 {
		c = k
		goto a
	}
	Q = m.G1
	R = Fn840(m, b, Q+75299, 2)
	a = m.M
	if R != 0 {
		c = k
		goto a
	}
	goto b
	goto b
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, b, d, j, e, k, l, f, n, o, p, q, r, g, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, h, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, c int32
	var T, U, V, W int64
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if k == 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if l&128 != 0 {
		goto d
	}
	f = 1
	n = m.G1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+75301, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if z&128 != 0 {
		goto f
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208740, 2)
	a = m.M
	if E == 0 {
		goto g
	}
	c = 1
	goto a
d:
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75302, 2)
	a = m.M
	if r != 0 {
		c = 1
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 521948
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	t = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75299, 2)
	a = m.M
	if y != 0 {
		c = g
		goto a
	}
	goto e
b:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, O+209296, 1)
	a = m.M
	c = S
	goto a
g:
	N = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, l5, l0)
	a = m.M
	if N != 0 {
		c = 1
		goto a
	}
	goto b
f:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 521948
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	G = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, l5, b+16)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+75299, 2)
	a = m.M
	if L == 0 {
		goto b
	}
	c = h
	goto a
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, x, c, y, l, z, n, A, e, B, C, D, E, F, f, o int32
	var G, p, b, H, g, d, I, J, K, q, L, r, h, N, s, t int32
	var O, P, i, u, v, j, w int32
	var Q, R, S, T, U, V, W, X int64
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, y, c+8)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z+124)<<32 | base.I64_extend_i32_u(c+4)
	n = 8
	A = m.G1
	Fn1057(m, l0+n, A+3861, c+n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&16 != 0 {
		goto f
	}
	K = m.G6
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto g
	}
	L = m.G6
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	N = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P
i:
	if 1073741823 < j {
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto e
	}
	f = c + 24
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	m.G0 = b + p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto a
j:
	Fn189(m, c+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		v = i
		goto m
	}
	u = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = v
	goto i
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, x, c, y, l, z, n, A, e, B, C, D, E, F, f, o int32
	var G, p, b, H, g, d, I, J, K, q, L, r, h, N, s, t int32
	var O, P, i, u, v, j, w int32
	var Q, R, S, T, U, V, W, X int64
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, y, c+8)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z+124)<<32 | base.I64_extend_i32_u(c+4)
	n = 8
	A = m.G1
	Fn1057(m, l0+n, A+3861, c+n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if J < 0 {
		goto f
	}
	K = m.G35
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto g
	}
	L = m.G35
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	N = m.G35
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P
i:
	if 1073741823 < j {
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto e
	}
	f = c + 24
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	m.G0 = b + p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto a
j:
	Fn189(m, c+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		v = i
		goto m
	}
	u = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = v
	goto i
}
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, x, c, y, l, z, n, A, e, B, C, D, E, F, f, o int32
	var G, p, b, H, g, d, I, J, K, q, L, r, h, N, s, t int32
	var O, P, i, u, v, j, w int32
	var Q, R, S, T, U, V, W, X int64
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, y, c+8)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z+124)<<32 | base.I64_extend_i32_u(c+4)
	n = 8
	A = m.G1
	Fn1057(m, l0+n, A+3861, c+n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if J < 0 {
		goto f
	}
	K = m.G35
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto g
	}
	L = m.G35
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	N = m.G35
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P
i:
	if 1073741823 < j {
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto e
	}
	f = c + 24
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	m.G0 = b + p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto a
j:
	Fn189(m, c+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		v = i
		goto m
	}
	u = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = v
	goto i
}
func Fn996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, Y, j, c, F, G, H, k, l, I, f, J, d, h, n, Z int32
	var y, K, o, p, aa, z, L, N, O, q, P, Q, ab, R, ac, r int32
	var S, A, B, g, s, ad, C, t, i, e, D, ae, T, u, v, U int32
	var af, ag, ah, V, W, X, E, w, x int32
	b = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if Y == b {
		goto g
	}
	w = b
	x = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(F) < uint32(c) {
		v = b
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(c) < uint32(G) {
		v = b
		goto b
	}
	H = l1 + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(H+k+-1))))
	I = l * 16843009
	f = G
	J = b
h:
	d = j + f
	h = c - f
	if 7 < uint32(h) {
		goto i
	}
	if c == f {
		t = J
		goto c
	}
	n = 0
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if Z == l {
		i = n
		goto d
	}
	y = n + 1
	if h != y {
		n = y
		goto j
	}
	t = y
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	v = t
b:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(U)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if af != U {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	X = ag
	E = ah
l:
	w = j + E
	x = X - E
	goto a
m:
	v = u
	goto b
d:
	e = f + i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	if uint32(e) < uint32(k) {
		u = i
		goto e
	}
	if uint32(F) < uint32(e) {
		u = i
		goto e
	}
	D = e - k
	ae = m.Env.Memcmp(m, j+D, H, k)
	a = m.M
	if ae != 0 {
		u = D
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	w = j + T
	x = D - T
	goto a
n:
	i = s + g
	goto d
i:
	K = (d + 3) & -4
	if K == d {
		goto o
	}
	o = K - d
	p = 0
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if aa == l {
		i = p
		goto d
	}
	z = p + 1
	if o != z {
		p = z
		goto p
	}
	L = h + -8
	if uint32(L) < uint32(o) {
		B = z
		g = o
		goto f
	}
	N = o
	O = L
q:
	q = N
r:
	P = 16843008
	Q = d + q
	ab = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ab ^ I
	ac = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	r = ac ^ I
	S = -2139062144
	if (P-R|R)&(P-r|r)&S != S {
		B = r
		g = q
		goto f
	}
	A = q + 8
	if uint32(A) <= uint32(O) {
		q = A
		goto r
	}
	B = r
	g = A
f:
	if h == g {
		t = B
		goto c
	}
	s = 0
s:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+g+s))))
	if ad == l {
		goto n
	}
	C = s + 1
	if c-g-f != C {
		s = C
		goto s
	}
	t = C
	goto c
o:
	N = 0
	O = h + -8
	goto q
e:
	if uint32(e) <= uint32(c) {
		f = e
		J = u
		goto h
	}
	goto m
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == W {
		w = b
		x = v
		goto a
	}
	X = V
	E = W
	goto l
}
func Fn1010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, x, n, y, z, g, ab, A, d, B, C, e, o, h, D int32
	var E, ac, F, G, p, H, I, J, K, L, ad, ae, N, q, f, O int32
	var af, P, Q, R, ag, r, s, S, ah, ai, i, j, k, T, U, aj int32
	var c, t, V, W, ak, X, Y, u, v, al, am, an, ao, ap, aq, Z int32
	var l, w int32
	var ar int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	if l1 < 0 {
		goto c
	}
	x = 10
	n = m.Env.Malloc(m, x)
	a = m.M
	if n == 0 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10
	d = l1
	B = x
	C = n
	e = y
e:
	if uint32(d) < 1000 {
		q = 10
		f = d
		goto f
	}
	o = 10
	h = d
g:
	D = b + 10 + o
	E = -4
	ac = m.G1
	F = ac + 489912
	G = 10000
	p = base.I32_div_u_s(h, G)
	H = h - p*G
	I = 65535
	J = 100
	K = base.I32_div_u_s(H&I, J)
	L = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(F+K<<(uint(L)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(ad)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(F+(H-K*J)&I<<(uint(L)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(D+-2))) = uint16(ae)
	N = o + E
	if 9999999 < uint32(h) {
		o = N
		h = p
		goto g
	}
	q = N
	f = p
f:
	if 9 < uint32(f) {
		goto h
	}
	r = q
	s = f
i:
	if d == 0 {
		goto j
	}
	if s == 0 {
		i = r
		goto k
	}
j:
	S = r + -1
	ah = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+489912+s<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+10+S))) = uint8(ai)
	i = S
k:
	j = 10 - i
	if uint32(j) <= uint32(B-e) {
		goto l
	}
	k = b + 20
	T = 10
	U = 1
	aj = m.G0
	c = aj - 16
	m.G0 = c
	t = T + e
	if uint32(T) <= uint32(t) {
		goto m
	}
	V = 0
	Fn257(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 11
	g = m.Env.Malloc(m, z)
	a = m.M
	if g == 0 {
		goto n
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	d = 0 - l1
	B = z
	C = g
	e = A
	goto e
h:
	O = q + -2
	af = m.G1
	P = 65535
	Q = 100
	R = base.I32_div_u_s(f&P, Q)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+489912+(f-R*Q)&P<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+10+O))) = uint16(ag)
	r = O
	s = R
	goto i
a:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + j
	m.G0 = b + 32
	return
b:
	if j == 0 {
		w = l
		goto a
	}
	base.MemoryCopy(m, Z+l, b+10+i, j)
	w = l
	goto a
l:
	if i == 10 {
		w = e
		goto a
	}
	Z = C
	l = e
	goto b
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = ap
	l = aq
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = 8
	Y = W << 1
	if uint32(t) < uint32(Y) {
		goto p
	}
	u = t
q:
	if uint32(u) < uint32(X) {
		goto r
	}
	v = u
s:
	Fn259(m, c+4, W, ak, v, U, U)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al != 1 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = Y
	goto q
r:
	v = X
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	m.G0 = c + 16
	goto o
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, x, c, y, l, z, n, A, e, B, C, D, E, F, f, o int32
	var G, p, b, H, g, d, I, J, K, q, L, r, h, N, s, t int32
	var O, P, i, u, v, j, w int32
	var Q, R, S, T, U, V, W, X int64
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, y, c+8)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z+124)<<32 | base.I64_extend_i32_u(c+4)
	n = 8
	A = m.G1
	Fn1057(m, l0+n, A+3861, c+n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&32 != 0 {
		goto f
	}
	K = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto g
	}
	L = m.G14
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P
i:
	if 1073741823 < j {
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto e
	}
	f = c + 24
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	m.G0 = b + p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto a
j:
	Fn189(m, c+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		v = i
		goto m
	}
	u = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = v
	goto i
}
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, f, q, r, s, h, t, u, v, c, w, i, j, x, y int32
	var z, k, l, A, B, g, n, o, e, d, C int32
	var D, E, F, G, H, I, J, K, L int64
	p = m.G0
	b = p - 64
	m.G0 = b
	f = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = D
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if q != 2 {
		goto c
	}
	h = f + 507636
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn962(m, b+8, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 1 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
c:
	r = m.G1
	s = Fn272(m, r+507632, b+48)
	a = m.M
	h = s
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn850(m, b+8, b+48, l2, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	C = 36
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		e = g
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	goto b
g:
	x = m.G1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))))
	if y == 3 {
		goto j
	}
	Fn406(m)
	a = m.M
j:
	z = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l <= -1 {
		goto i
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	e = B
	goto b
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, x, c, y, l, z, n, A, e, B, C, D, E, F, f, o int32
	var G, p, b, H, g, d, I, J, K, q, L, r, h, N, s, t int32
	var O, P, i, u, v, j, w int32
	var Q, R, S, T, U, V, W, X int64
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, y, c+8)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z+124)<<32 | base.I64_extend_i32_u(c+4)
	n = 8
	A = m.G1
	Fn1057(m, l0+n, A+3861, c+n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&2 != 0 {
		goto f
	}
	K = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q {
		goto g
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = q + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 526564
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	j = P
i:
	if 1073741823 < j {
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto e
	}
	f = c + 24
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	m.G0 = b + p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto a
j:
	Fn189(m, c+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		v = i
		goto m
	}
	u = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = v
	goto i
}
func Fn1124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, x, y, i, z, j, e, A, k, l, B, n, o int32
	var C, D, E, p, q, F, f, c, G, d, g, r, H, I, J, s int32
	var t, K, u int32
	var L, N, O, P, Q int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if x&32 != 0 {
		goto d
	}
	y = m.G14
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto e
	}
	z = m.G14
	*(*int32)(unsafe.Add(a, uint32(z))) = i + 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
f:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto g
	}
	A = m.G14
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 526564
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o == 0 {
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 1 {
		goto h
	}
	f = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	if L == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto j
	}
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	u = 0
k:
	m.G0 = b + 48
	return u
g:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn850(m, b, b+44, D, E)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q != 0 {
		goto b
	}
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = K
	goto k
i:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if !(0 < J) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, d, k, l, y, c, e, z, A, B, C, D, f, n, E int32
	var o, b, F, g, G, H, I, p, J, q, h, K, r, s, L, t int32
	var i, u, v, w int32
	var N, O, P, Q, R, S, T, U int64
	j = 0
	x = m.G0
	d = x - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if k < j {
		goto c
	}
	if k == 0 {
		goto d
	}
	l = 0
	y = m.G15
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != c {
		goto e
	}
	i = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	u = l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	m.G0 = d + 64
	return
g:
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
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if H&16 != 0 {
		goto i
	}
	I = m.G6
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < p {
		goto j
	}
	J = m.G6
	*(*int32)(unsafe.Add(a, uint32(J))) = p + 1
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
k:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto g
	}
	K = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L + 526564
	u = s
	goto f
c:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	if B == 2 {
		goto m
	}
	Fn187(m, d+63)
	a = m.M
m:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	if A == D {
		goto h
	}
	f = d + 24
	n = 0
	E = m.G0
	o = 48
	b = E - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn3039(m, b+36, b+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	m.G0 = b + o
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	R = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	goto a
l:
	Fn189(m, d+24)
	a = m.M
	goto n
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		i = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	i = c
	goto b
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, c, H, b, I, g, J, v, h, p, i, w, x, y, z, q int32
	var r, A, K, L, N, j, k, s, O, B, C, l, D, t, u, P int32
	var d, E, Q, n, o, e, f int32
	var F int64
	_ = I
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	g = b
f:
	if uint32(l2) < uint32(g) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l1 + 4
	if 1 < uint32(b) {
		goto h
	}
	h = v
i:
	if 1 < uint32(b) {
		goto j
	}
	p = 1
k:
	if uint32(l2) < 2 {
		goto l
	}
	if b == l2 {
		q = -1
		goto c
	}
	i = l2 * 24
	w = 0
	if uint32(l2) <= 89478485 {
		goto m
	}
	e = i
	f = w
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = c + 16
	return
d:
	e = i
	f = 4
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = n
	f = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p * 24
	t = m.G1
	u = 8
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 475994
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 492704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + u
	E = m.G2
	F = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(F)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+u)<<(uint(F)%64) | base.I64_extend_i32_u(d)
	Q = m.G1
	Fn217(m, Q+3518, d+16, t+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = m.G1
	Fn217(m, D+202760, 65, D+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = H
	goto f
h:
	h = J
	goto i
j:
	p = b
	goto k
m:
	if uint32(b) < 2 {
		goto o
	}
	if uint32(b) <= 89478485 {
		goto p
	}
	e = p * 24
	f = w
	goto a
c:
	e = b
	f = q
	goto a
l:
	x = -1
	if uint32(b) < 2 {
		q = x
		goto c
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	z = g * 24
	if z == y {
		goto q
	}
	base.MemoryCopy(m, v, h, z)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if 89478486 <= uint32(b) {
		goto n
	}
	m.Env.Free(m, h)
	a = m.M
	q = x
	goto c
r:
	l = g * 24
	if l == 0 {
		n = l
		o = j
		goto b
	}
	base.MemoryCopy(m, j, h, l)
	n = l
	o = j
	goto b
p:
	if i != 0 {
		goto s
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	s = 4
	O = m.Env.Posix_memalign(m, c+8, s, k)
	a = m.M
	if O != 0 {
		e = k
		f = s
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		e = k
		f = s
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
	n = k
	o = B
	goto b
o:
	if i != 0 {
		goto t
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = 4
	K = m.Env.Posix_memalign(m, c+8, A, r)
	a = m.M
	if K != 0 {
		e = r
		f = A
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = L
u:
	if j != 0 {
		goto r
	}
	goto d
t:
	N = m.Env.Malloc(m, i)
	a = m.M
	j = N
	goto u
s:
	C = m.Env.Realloc(m, h, i)
	a = m.M
	if C == 0 {
		goto d
	}
	n = b
	o = C
	goto b
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, c, y, g, z, d, j, A, k, e, h, f, l, i int32
	var B, C, D, n, E, F, G, o, p, H, I int32
	var q, r, J, K, s, t, u, v, L, N int64
	w = m.G0
	b = w - 144
	m.G0 = b
	Fn314(m, b, l1)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x != 1 {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(H)
		I = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(I)
	} else {
		c = b + 72
		y = m.G1
		Fn1147(m, c, b+8, y+59545, 17)
		a = m.M
		q = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(c)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r
		J = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		Fn1175(m, b, l1)
		a = m.M
		d = base.I32_wrap_i64(r)
		j = base.I32_wrap_i64(q)
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if A == 0 {
			C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(C)
			D = 256
			*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
			if j == 0 {
			} else {
				if g == 0 {
					F = m.G1
					G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
					if 0 < G {
						o = *(*int32)(unsafe.Add(a, uint32(d)))
						if 1073741823 < o {
						} else {
							p = o + -1
							*(*int32)(unsafe.Add(a, uint32(d))) = p
							if p != 0 {
							} else {
								m.Env.X_Py_Dealloc(m, d)
								a = m.M
							}
						}
					} else {
						Fn224(m, d)
						a = m.M
					}
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(d)))
					if n == 0 {
					} else {
						m.T0[n].(func(*base.Module, int32))(m, g)
						a = m.M
					}
					E = *(*int32)(unsafe.Add(a, uint32(d)+4))
					if E == 0 {
					} else {
						m.Env.Free(m, g)
						a = m.M
					}
				}
			}
		} else {
			k = 8
			e = b + 112
			h = m.G1
			Fn1147(m, e, b+k, h+59562, 20)
			a = m.M
			f = l0 + k
			s = *(*int64)(unsafe.Add(a, uint32(e)+24))
			*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
			t = *(*int64)(unsafe.Add(a, uint32(e)+16))
			*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
			u = *(*int64)(unsafe.Add(a, uint32(e)+8))
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
			v = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(f))) = v
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
			L = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b))) = L
			N = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
			l = h + 515004
			i = 2
			Fn1151(m, f, h+59586, 11, l, i, l, i, b, i)
			a = m.M
			B = 1
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
			Fn1176(m, b)
			a = m.M
		}
	}
	m.G0 = b + 144
	return
}
func Fn1211(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, g, l, A, B, d, e, n, C, h, D, E, F, o int32
	var G, p, H, q, I, J, f, K, L, r, s, N, O, i, P, t int32
	var j, u, Q, k, R, c, v, w, S int32
	var T, U, V, x int64
	y = m.G0
	b = y - 96
	m.G0 = b
	z = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if g <= -1 {
		goto a
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = g + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[5]))))
	if A == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	d = B
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if e == d {
		goto e
	}
	n = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = n
	if e != d {
		d = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	h = 8
	Fn1055(m, b, C+h)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = T
	D = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(D+h)<<32 | base.I64_extend_i32_u(b+60)
	E = m.G1
	Fn214(m, b+h|4, E+32617, b+72)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = m.Env.PyUnicode_FromStringAndSize(m, o, G)
	a = m.M
	if p == 0 {
		goto g
	}
	if F == 0 {
		goto h
	}
	m.Env.Free(m, o)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = H + -1
	r = p
i:
	s = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = N + -1
	m.G0 = b + 96
	return r
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	k = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G1
	Fn167(m, Q+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G0
	i = O - 16
	m.G0 = i
	if g != -1 {
		goto l
	}
	P = m.G2
	t = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(P+t)<<32 | base.I64_extend_i32_u(j+525876)
	Fn217(m, j+3861, i+t, j+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 4294967296
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 60
	I = Fn439(m, b+72, q+206518, 24)
	a = m.M
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	U = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	L = m.G2
	Fn190(m, f, 12, L+59)
	a = m.M
	r = 0
	goto i
e:
	n = d + 1
	goto f
l:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1270(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, c, e, i, j, f, k, l, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = h
		e = d
		for {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			if i < 1 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(c+4)))
				m.Env.Free(m, j)
				a = m.M
			}
			Fn2977(m, c+16)
			a = m.M
			f = e + -1
			if f != 0 {
				c = c + 32
				e = f
				continue
			}
			break
			break
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.Env.Free(m, l)
		a = m.M
	}
	if b == -1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + -1
		if g != 1 {
		} else {
			m.Env.Free(m, b)
			a = m.M
		}
	}
	return
}
func Fn1271(m *base.Module, l0 int32) {
	a := m.M
	var c, e, o, b, f, d, g, h, i, p, q, r, j, k, l, s int32
	var t, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		b = o + 4
		f = e
		for {
			d = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			if d < 0 {
				g = d ^ -2147483648
			} else {
				g = 3
			}
			switch g {
			case 0, 1, 2, 4:
			case 3:
				if d == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(b)))
					m.Env.Free(m, p)
					a = m.M
				}
			case 5:
				q = *(*int32)(unsafe.Add(a, uint32(b)))
				if q < 1 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(b+4)))
					m.Env.Free(m, r)
					a = m.M
				}
			case 6:
				j = *(*int32)(unsafe.Add(a, uint32(b)))
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(j))) = k + -1
				if k != 1 {
				} else {
					Fn1271(m, b)
					a = m.M
				}
			default:
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				i = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
				if i != 1 {
				} else {
					Fn1270(m, b)
					a = m.M
				}
			}
			l = f + -1
			if l != 0 {
				b = b + 16
				f = l
				continue
			}
			break
			break
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.Env.Free(m, t)
		a = m.M
	}
	if c == -1 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = n + -1
		if n != 1 {
		} else {
			m.Env.Free(m, c)
			a = m.M
		}
	}
	return
}
func Fn1341(m *base.Module, l0 int32) int32 {
	a := m.M
	var aX, c, aY, k, H, aZ, a0, a1, I, a2, b, d, e, a3, l, i int32
	var a4, n, g, o, j, J, p, K, x, y, q, L, h, r, a5, N int32
	var O, P, a6, z, a7, Q, A, R int32
	var s, a8, B, a9, C, ba, S, bb, D, bc, bd, T, U, V, be, W int64
	var X, Y, Z, aa, ab, bf, bg, bh, bi, E, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, bj, F, bk, G, bl, as int64
	var bm, at, bn, bo, bp, bq, au, av, t, aw, ax, u, ay, f, az, aA int64
	var v, aB, aC, aD, aE, w, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW int64
	_ = a4
	aX = m.G0
	c = aX - 80
	m.G0 = c
	aY = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	if k <= -1 {
		goto a
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = k + 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))))
	if aZ == 0 {
		I = k
		goto b
	}
	a0 = m.G1
	Fn186(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	I = a1 + -1
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a2
	b = c + 8
	d = c + 76
	e = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3 + e
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l != 0 {
		goto c
	}
	j = 0
d:
	J = e - j
	p = J & 7
	K = J & -8
	if uint32(K) <= uint32(j) {
		q = j
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	x = j
	E = bg
	ac = bf
	ad = bh
	ae = bi
f:
	af = *(*int64)(unsafe.Add(a, uint32(d+x)))
	ag = ad ^ af
	ah = ac + ag
	ai = E + ae
	aj = base.I64_rotl(E, int64(13)) ^ ai
	ak = ah + aj
	al = ak ^ base.I64_rotl(aj, int64(17))
	am = ah ^ base.I64_rotl(ag, int64(16))
	an = 32
	ao = am + base.I64_rotl(ai, an)
	ap = base.I64_rotl(am, int64(21)) ^ ao
	aq = base.I64_rotl(ak, an)
	ar = ao ^ af
	y = x + 8
	if uint32(y) < uint32(K) {
		x = y
		E = al
		ac = aq
		ad = ap
		ae = ar
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	q = y
e:
	L = 4
	if uint32(L) <= uint32(p) {
		goto g
	}
	h = 0
	F = 0
h:
	if uint32(p) <= uint32(h|1) {
		r = h
		G = F
		goto i
	}
	bk = int64(*(*uint16)(unsafe.Add(a, uint32(d+q+h))))
	r = h | 2
	G = bk<<(uint(base.I64_extend_i32_u(h<<3))%64) | F
i:
	if uint32(p) <= uint32(r) {
		as = G
		goto j
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d+(r+q)))))
	as = bl<<(uint(base.I64_extend_i32_u(r<<3))%64) | G
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
k:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4]))) = I
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	bo = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 80
	au = bo | bn<<56
	av = bp ^ au
	t = 16
	aw = av + bq
	ax = base.I64_rotl(av, t) ^ aw
	u = 21
	ay = at + bm
	f = 32
	az = ax + base.I64_rotl(ay, f)
	aA = base.I64_rotl(ax, u) ^ az
	v = 13
	aB = base.I64_rotl(at, v) ^ ay
	aC = aw + aB
	aD = aA + (base.I64_rotl(aC, f) ^ 255)
	aE = base.I64_rotl(aA, t) ^ aD
	w = 17
	aF = aC ^ base.I64_rotl(aB, w)
	aG = az ^ au + aF
	aH = aE + base.I64_rotl(aG, f)
	aI = base.I64_rotl(aE, u) ^ aH
	aJ = aG ^ base.I64_rotl(aF, v)
	aK = aJ + aD
	aL = aI + base.I64_rotl(aK, f)
	aM = base.I64_rotl(aI, t) ^ aL
	aN = aK ^ base.I64_rotl(aJ, w)
	aO = aN + aH
	aP = aM + base.I64_rotl(aO, f)
	aQ = base.I64_rotl(aM, u) ^ aP
	aR = base.I64_rotl(aN, v) ^ aO
	aS = aR + aL
	aT = aQ + base.I64_rotl(aS, f)
	aU = base.I64_rotl(aR, w) ^ aS
	aV = base.I64_rotl(aU, v) ^ (aU + aP)
	aW = aV + aT
	N = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(aQ, t)^aT, u) ^ base.I64_rotl(aV, w) ^ int64(uint64(aW)>>(uint(f)%64)) ^ aW)
	O = -2
	if uint32(N) < uint32(O) {
		goto l
	}
	P = O
m:
	return P
a:
	a6 = m.G0
	z = a6 - 16
	m.G0 = z
	if k != -1 {
		goto n
	}
	a7 = m.G2
	Q = 8
	A = m.G1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(a7+Q)<<32 | base.I64_extend_i32_u(A+525876)
	Fn217(m, A+3861, z+Q, A+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 8 - l
	a4 = base.B2i32(uint32(e) < uint32(i))
	if uint32(e) < uint32(i) {
		goto o
	}
	n = i
p:
	if 4 <= uint32(n) {
		goto q
	}
	g = 0
	B = 0
r:
	if uint32(n) <= uint32(g|1) {
		o = g
		C = B
		goto s
	}
	a9 = int64(*(*uint16)(unsafe.Add(a, uint32(d+g))))
	o = g | 2
	C = a9<<(uint(base.I64_extend_i32_u(g<<3))%64) | B
s:
	if uint32(n) <= uint32(o) {
		S = C
		goto t
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	S = ba<<(uint(base.I64_extend_i32_u(o<<3))%64) | C
t:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	D = bb | S<<(uint(base.I64_extend_i32_u(l<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	if uint32(e) < uint32(i) {
		goto u
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = bd ^ D
	U = bc + T
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	W = V + be
	X = base.I64_rotl(V, int64(13)) ^ W
	Y = U + X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y ^ base.I64_rotl(X, int64(17))
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(Y, Z)
	aa = U ^ base.I64_rotl(T, int64(16))
	ab = aa + base.I64_rotl(W, Z)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aa, int64(21)) ^ ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ab ^ D
	j = i
	goto d
q:
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	g = 4
	B = a8
	goto r
o:
	n = e
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + e
	goto k
g:
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(d+q))))
	h = L
	F = bj
	goto h
l:
	P = N
	goto m
n:
	R = m.G1
	Fn217(m, R+205496, 125, R+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, f, d, aa, g, b, h, e, u, i, v, l, n, j, w, c int32
	var k int32
	var ab, o, ac, p, ad, x, ae, q, af, ag, y, z, A, ah, B, C int64
	var D, E, F, G, ai, aj, ak, al, r, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, am, s, an, t, ao, Y int64
	_ = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto a
	}
	e = 0
b:
	u = l2 - e
	i = u & 7
	v = u & -8
	if uint32(v) <= uint32(e) {
		j = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = e
	r = aj
	H = ai
	I = ak
	J = al
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	L = I ^ K
	N = H + L
	O = r + J
	P = base.I64_rotl(r, int64(13)) ^ O
	Q = N + P
	R = Q ^ base.I64_rotl(P, int64(17))
	S = N ^ base.I64_rotl(L, int64(16))
	T = 32
	U = S + base.I64_rotl(O, T)
	V = base.I64_rotl(S, int64(21)) ^ U
	W = base.I64_rotl(Q, T)
	X = U ^ K
	n = l + 8
	if uint32(n) < uint32(v) {
		l = n
		r = R
		H = W
		I = V
		J = X
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	j = n
c:
	w = 4
	if uint32(w) <= uint32(i) {
		goto e
	}
	c = 0
	s = 0
f:
	if uint32(i) <= uint32(c|1) {
		k = c
		t = s
		goto g
	}
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j+c))))
	k = c | 2
	t = an<<(uint(base.I64_extend_i32_u(c<<3))%64) | s
g:
	if uint32(i) <= uint32(k) {
		Y = t
		goto h
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(k+j)))))
	Y = ao<<(uint(base.I64_extend_i32_u(k<<3))%64) | t
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	return
a:
	d = 8 - f
	aa = base.B2i32(uint32(l2) < uint32(d))
	if uint32(l2) < uint32(d) {
		goto i
	}
	g = d
j:
	if 4 <= uint32(g) {
		goto k
	}
	b = 0
	o = 0
l:
	if uint32(g) <= uint32(b|1) {
		h = b
		p = o
		goto m
	}
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	h = b | 2
	p = ac<<(uint(base.I64_extend_i32_u(b<<3))%64) | o
m:
	if uint32(g) <= uint32(h) {
		x = p
		goto n
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	x = ad<<(uint(base.I64_extend_i32_u(h<<3))%64) | p
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = ae | x<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
	if uint32(l2) < uint32(d) {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	y = ag ^ q
	z = af + y
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = A + ah
	C = base.I64_rotl(A, int64(13)) ^ B
	D = z + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D ^ base.I64_rotl(C, int64(17))
	E = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(D, E)
	F = z ^ base.I64_rotl(y, int64(16))
	G = F + base.I64_rotl(B, E)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F, int64(21)) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G ^ q
	e = d
	goto b
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	o = ab
	goto l
i:
	g = l2
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + l2
	return
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1+j))))
	c = w
	s = am
	goto f
}
func Fn1354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, q, Q, r, e, R, S, s, T, f, U, d, V, t, u int32
	var i, v, W, g, w, X, x, y, z, j, k, A, l, B, n, C int32
	var D, o, E, F, G, Y, Z, H, I, J, aa, K, L, ab, c, ac int32
	var ad, p, ae, N, O, h int64
	P = m.G0
	b = P - 16
	m.G0 = b
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = r
e:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if S != R+166 {
		goto f
	}
	s = e
g:
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if f != 0 {
		goto h
	}
	t = 0
	u = T + 166
i:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if t != 0 {
		g = i
		goto b
	}
	if i == 0 {
		v = u
		goto c
	}
	g = i
b:
	if g != 0 {
		c = g
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	x = 8
	y = Fn1356(m, X+x, b+x)
	a = m.M
	if y != 0 {
		c = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	k = j
	A = z
	l = j + 8
	p = (ad ^ -1) & -9187201950435737472
k:
	if p != 0 {
		o = k
		E = l
		h = p
		goto l
	}
	B = k
	n = l
m:
	C = n + 8
	D = B + -96
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	N = -9187201950435737472
	O = ae & N
	if O == N {
		B = D
		n = C
		goto m
	}
	o = D
	E = C
	h = O ^ -9187201950435737472
l:
	F = 3
	G = *(*int32)(unsafe.Add(a, uint32(o+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(F)%32)))*12+-8)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if Y != F {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = 8
	I = Fn1356(m, Z+H, b+H)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
n:
	J = A + -1
	if J != 0 {
		k = o
		A = J
		l = E
		p = (h + -1) & h
		goto k
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if K != 0 {
		c = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L != 0 {
		goto o
	}
	c = 0
a:
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = Q
	m.G0 = b + 16
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if w != 0 {
		e = w
		goto e
	}
	goto d
c:
	W = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = W
	goto b
p:
	if d == 0 {
		goto d
	}
	v = d
	goto c
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if V&2 != 0 {
		goto p
	}
	t = base.B2i32(d == 0)
	u = d
	goto i
h:
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if d == U+166 {
		s = f
		goto g
	}
	goto q
o:
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	c = ab
	goto a
}
func Fn1422(m *base.Module, l0 int32) {
	a := m.M
	var d, l, e, n, f, g, o, h, p, q, i, r, z, s, j, b int32
	var A, t, u, v, w, B int32
	var C, k, D, x, y, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			C = *(*int64)(unsafe.Add(a, uint32(e)))
			n = l
			f = e
			g = e + 8
			k = (C ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					i = f
					r = g
					c = k
				} else {
					o = f
					h = g
					for {
						p = h + 8
						q = o + -1088
						D = *(*int64)(unsafe.Add(a, uint32(h)))
						x = -9187201950435737472
						y = D & x
						if y == x {
							o = q
							h = p
							continue
						}
						break
						break
					}
					i = q
					r = p
					c = y ^ -9187201950435737472
				}
				z = m.G1
				s = 0
				j = i + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*136
				b = *(*int32)(unsafe.Add(a, uint32(j+-136)))
				A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
				if s < A {
					t = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = u
						if u != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, b)
							a = m.M
						}
					}
				} else {
					Fn224(m, b)
					a = m.M
				}
				Fn1422(m, j+-120)
				a = m.M
				Fn1423(m, j+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					f = i
					g = r
					k = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		w = d * 136
		if w+d == -145 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, B-w+-136)
			a = m.M
		}
	}
	return
}
func Fn1423(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, s, v int32
	var w, i, x, t, u, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			w = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (w ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -1024
						x = *(*int64)(unsafe.Add(a, uint32(g)))
						t = -9187201950435737472
						u = x & t
						if u == t {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = u ^ -9187201950435737472
				}
				q = h - base.I32_wrap_i64(base.I64_ctz(b))<<4&1920
				Fn1422(m, q+-120)
				a = m.M
				Fn1423(m, q+-72)
				a = m.M
				r = k + -1
				if r != 0 {
					k = r
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		s = c << 7
		if s+c == -137 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, v-s+-128)
			a = m.M
		}
	}
	return
}
func Fn1509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, r, H, h, s, d, i, e, t, I, j, k, u, l, v int32
	var w, n, x, y, o, z, p, f, J, K, A, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, c, B, C, Y, Z, D int32
	var aa, q, ab, E, F, g int64
	G = m.G0
	b = G - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, H+76401, s)
	a = m.M
	if r == 0 {
		C = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	j = h
	k = 0
	u = r
	l = h + 8
	v = t
	q = (aa ^ -1) & -9187201950435737472
d:
	if q != 0 {
		o = j
		z = l
		g = q
		goto e
	}
	w = j
	n = l
f:
	x = n + 8
	y = w + -96
	ab = *(*int64)(unsafe.Add(a, uint32(n)))
	E = -9187201950435737472
	F = ab & E
	if F == E {
		w = y
		n = x
		goto f
	}
	o = y
	z = x
	g = F ^ -9187201950435737472
e:
	p = 1
	if v&p != 0 {
		c = p
		goto a
	}
	f = o + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*12
	if I&8388608 != 0 {
		goto g
	}
	if k&1 == 0 {
		goto b
	}
	J = m.G1
	K = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, J+208740, 2)
	a = m.M
	if K == 0 {
		goto b
	}
	c = 1
a:
	B = u + -1
	if B != 0 {
		j = o
		k = p
		u = B
		l = z
		v = c
		q = (g + -1) & g
		goto d
	}
	C = c
c:
	if C != 0 {
		D = s
		goto h
	}
	Y = m.G1
	Z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, Y+208778, 1)
	a = m.M
	D = Z
h:
	m.G0 = b + 16
	return D
b:
	V = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	W = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	X = Fn786(m, V, W, d, i)
	a = m.M
	c = X
	goto a
g:
	if k&1 != 0 {
		goto i
	}
	A = 1
	L = m.G1
	N = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, L+209068, A)
	a = m.M
	if N != 0 {
		c = A
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	Q = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	R = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	S = Fn786(m, Q, R, b, P+521948)
	a = m.M
	if S != 0 {
		c = 1
		goto a
	}
	T = m.G1
	U = Fn840(m, b, T+75299, 2)
	a = m.M
	c = U
	goto a
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, d, f, e, k, r, l, s, g, t, u, v, w, x int32
	var y, h, n, z, A, B, o, C, i, D, E, F, G, H, I, J int32
	var j, K, L, N, O, P, Q, R, S, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+64550, 8)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r == 3 {
		goto c
	}
	l = 1
	if k != 0 {
		c = l
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if s&128 != 0 {
		goto d
	}
	g = 1
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75301, g)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = m.G1
	w = Fn306(m, d, f, v+64558, 17)
	a = m.M
	if w == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	R = m.G1
	S = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, R+209296, 1)
	a = m.M
	c = S
	goto a
c:
	o = 1
	if k != 0 {
		c = o
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto e
	}
	i = 1
	D = m.G1
	E = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, D+75301, i)
	a = m.M
	if E != 0 {
		c = i
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn786(m, F, G, d, f)
	a = m.M
	if H == 0 {
		goto b
	}
	c = i
	goto a
d:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	z = Fn306(m, b, n+521948, n+64558, 17)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	A = m.G1
	B = Fn840(m, b, A+75299, 2)
	a = m.M
	if B == 0 {
		goto b
	}
	c = h
	goto a
e:
	I = m.G1
	J = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, I+75302, 2)
	a = m.M
	if J != 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = Fn786(m, L, N, b, K+521948)
	a = m.M
	if O != 0 {
		c = j
		goto a
	}
	P = m.G1
	Q = Fn840(m, b, P+75299, 2)
	a = m.M
	if Q != 0 {
		c = j
		goto a
	}
	goto b
	goto b
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, e, q, r, s, f, t, u, d, v, g, h, i, j, w int32
	var k, c, x, l, n int32
	var y, z, A, B, C, D, E, F, G, H, o, I int64
	p = m.G0
	b = p - 80
	m.G0 = b
	e = m.G1
	y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = y
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if q != 2 {
		goto c
	}
	f = e + 506508
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+16, t, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 1 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
c:
	r = m.G1
	s = Fn272(m, r+506504, b+64)
	a = m.M
	f = s
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn1428(m, b+16, b+12, l2, l3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 1 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
b:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 8
	Fn1429(m, b, i+j)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	w = m.G2
	o = base.I64_extend_i32_u(w+j) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+56)
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(k+515156)
	Fn214(m, b+64, k+30594, b+16)
	a = m.M
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = I
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, r, b, s, j, d, t, u, e, v, w, x, y, z, f, k int32
	var A, l, c, B, g, C, D, h, E, n, F, o, p, q int32
	var G, H, I, J, K, L, N, O, P int64
	i = 0
	r = m.G0
	b = r - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = m.Env.PyDict_GetItemRef(m, l1, s, b+16)
	a = m.M
	if j < i {
		goto b
	}
	if j == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn1809(m, b+16, b+12, 0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != -1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
e:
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
a:
	m.G0 = b + 128
	return
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(C+124)<<32 | base.I64_extend_i32_u(b+8)
	D = m.G1
	Fn214(m, b+68, D+29319, b+56)
	a = m.M
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	P = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + 493696
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	Fn1261(m, b+16)
	a = m.M
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto h
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto i
	}
	Fn187(m, b+127)
	a = m.M
i:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto g
	}
	f = b + 88
	k = 0
	A = m.G0
	l = 48
	c = A - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(k)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	Fn3039(m, c+36, c+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + l
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 88
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	goto a
h:
	Fn189(m, b+88)
	a = m.M
	goto j
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, r, b, s, j, d, t, u, e, v, w, x, y, z, f, k int32
	var A, l, c, B, g, C, D, h, E, n, F, o, p, q int32
	var G, H, I, J, K, L, N, O, P int64
	i = 0
	r = m.G0
	b = r - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = m.Env.PyDict_GetItemRef(m, l1, s, b+16)
	a = m.M
	if j < i {
		goto b
	}
	if j == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn1806(m, b+16, b+12, 0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != -1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
e:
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
a:
	m.G0 = b + 128
	return
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(C+124)<<32 | base.I64_extend_i32_u(b+8)
	D = m.G1
	Fn214(m, b+68, D+29272, b+56)
	a = m.M
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	P = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + 493696
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	Fn1261(m, b+16)
	a = m.M
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto h
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto i
	}
	Fn187(m, b+127)
	a = m.M
i:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto g
	}
	f = b + 88
	k = 0
	A = m.G0
	l = 48
	c = A - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(k)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	Fn3039(m, c+36, c+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + l
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 88
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	goto a
h:
	Fn189(m, b+88)
	a = m.M
	goto j
}
func Fn1794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var i, e, I, j, J, k, l, n, K, o, L, p, q, r, s, t int32
	var N, u, v, w, x, y, z, A, f, B, g, C, D, O, P, E int32
	var F, h, G, H, a, b, c int32
	if 10 <= uint32(l2) {
		goto c
	}
	i = 1
	a = i
	b = 0
	c = i
a:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(c)
	*(*uint8)(unsafe.Add(d, uint32(l0+a))) = uint8(b)
	return
c:
	e = 5
	I = int32(*(*uint8)(unsafe.Add(d, uint32(l1))))
	j = (I + -48) & 255
	if !(uint32(j) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	k = J + -48
	if !(uint32(k&255) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+2)))
	if !(uint32((l+-48)&255) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	n = 1
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+3)))
	o = K + -48
	if 9 < uint32(o&255) {
		a = n
		b = e
		c = n
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+4)))
	if L != 45 {
		a = 1
		b = 3
		c = 1
		goto a
	}
	p = 6
	q = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+5)))
	if !(uint32((q+-48)&255) <= 9) {
		a = 1
		b = p
		c = 1
		goto a
	}
	r = 1
	s = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+6)))
	if 9 < uint32((s+-48)&255) {
		a = r
		b = p
		c = r
		goto a
	}
	t = 1
	N = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+7)))
	if N != 45 {
		a = t
		b = 3
		c = t
		goto a
	}
	u = 7
	v = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if !(uint32((v+-48)&255) <= 9) {
		a = 1
		b = u
		c = 1
		goto a
	}
	w = 1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+9)))
	if 9 < uint32((x+-48)&255) {
		a = w
		b = u
		c = w
		goto a
	}
	y = 1
	z = 20
	A = q*10 + s + -16
	f = A & 255
	if !(uint32(f) <= 12) {
		a = y
		b = z
		c = 1
		goto a
	}
	B = 255
	g = k&B*100 + j*1000 + (l*10+32)&254 + o&B
	C = int32(1) << (uint(f) % 32)
	if C&5546 != 0 {
		h = 31
		goto b
	}
	if C&2640 != 0 {
		goto d
	}
	if f != 2 {
		a = y
		b = z
		c = 1
		goto a
	}
	D = g & 65535
	O = base.I32_rem_u_s(D, int32(100))
	if O == 0 {
		goto e
	}
	E = g & 3
f:
	if E != 0 {
		goto g
	}
	F = 29
h:
	h = F
b:
	G = x + v*10
	if uint32((G+-17)&255) < uint32(h) {
		goto i
	}
	H = 1
	a = H
	b = 21
	c = H
	goto a
e:
	P = base.I32_rem_u_s(D, int32(400))
	E = P
	goto f
d:
	h = 30
	goto b
g:
	F = 28
	goto h
i:
	*(*uint8)(unsafe.Add(d, uint32(l0)+4)) = uint8(A)
	*(*uint16)(unsafe.Add(d, uint32(l0)+2)) = uint16(g)
	a = 5
	b = G + -16
	c = 0
	goto a
}
func Fn1875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, i, o, d, p, q, r, s, t, j, u, e, v, w int32
	var x, c, f, g, h, k int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if i&268435456 != 0 {
		goto e
	}
	o = m.G6
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= d {
		j = i
		goto a
	}
	p = m.G6
	*(*int32)(unsafe.Add(a, uint32(p))) = d + 1
	if d == 1073741823 {
		j = i
		goto a
	}
	q = m.G6
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if d != 0 {
		j = i
		goto a
	}
	r = m.G6
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	j = t
a:
	if j&536870912 != 0 {
		goto f
	}
	u = m.G14
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= e {
		goto b
	}
	v = m.G14
	*(*int32)(unsafe.Add(a, uint32(v))) = e + 1
	if e == 1073741823 {
		goto b
	}
	w = m.G14
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	if e != 0 {
		goto b
	}
	x = m.G14
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < 1073741824 {
		goto h
	}
	g = m.G1
	y = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	k = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 48
	return
g:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	h = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	if f == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto c
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, b, aU, aw, ax, ah, ay, az, aA, at, aB, ai, aC, aD, aE, aV int32
	var aW, aX, aF, aG int32
	var aY, aH, aZ, a0, au, aI, aJ, a1, a2, a3, a4, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, a5, a6, a7, d, z, A, B int64
	var C, D, E, F, a8, a9, e, l, ba, aK, bb, f, G, H, I, J int64
	var K, L, N, aL, bc, g, n, aM, aN, bd, h, O, P, Q, R, S int64
	var T, U, be, i, o, aO, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aP, av, aQ, aR, as, aS int64
	aT = m.G0
	b = aT - 32
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aU == 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	au = (aH + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto f
	}
	if 1 < uint32(l2) {
		goto g
	}
	aI = 0
	if l2 != 1 {
		aj = aI
		ak = aI
		goto a
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aJ
	ak = aJ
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
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(a5+au)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
d:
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
	aP = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aP)
	aC = 0
h:
	av = *(*int64)(unsafe.Add(a, uint32(aB+ai)))
	aQ = av ^ int64(uint64(aP)>>25)&127*72340172838076673
	aR = (aQ ^ -1) & (aQ + -72340172838076673) & -9187201950435737472
	if aR == 0 {
		goto b
	}
	as = aR
i:
	aD = 3
	aE = aB - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>(uint(aD)%32))+ai)&at<<(uint(aD)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	if l2 != aV {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aE+-8)))
	aX = m.Env.Memcmp(m, l1, aW, l2)
	a = m.M
	if aX != 0 {
		goto e
	}
	aG = 1
j:
	m.G0 = b + 32
	return aG
c:
	aG = 0
	goto j
f:
	if 16 < uint32(l2) {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = a6 ^ a7
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = a8 ^ a9
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(ba+au)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto d
g:
	aw = l1 + l2
	if !(3 < uint32(l2)) {
		a1 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+-1))))
		a2 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a2
		ak = a1
		goto a
	}
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(aw+-4))))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = a4
	ak = a3
	goto a
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	ax = l1 + l2 + -16
	bb = *(*int64)(unsafe.Add(a, uint32(ax)))
	f = aK ^ bb
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	g = aL ^ bc
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	ay = l2
	aN = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aM+au)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
l:
	bd = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aK ^ bd
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	be = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aL ^ be
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aO = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aN+aM)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	az = 16
	aA = ay + -16
	if uint32(az) < uint32(aA) {
		ah = ah + az
		ay = aA
		aN = aO
		goto l
	}
	r = aO
	goto d
b:
	if av&(av<<1)&-9187201950435737472 != 0 {
		goto c
	}
	aF = aC + 8
	ai = (ai + aF) & at
	aC = aF
	goto h
e:
	aS = (as + -1) & as
	if aS != 0 {
		as = aS
		goto i
	}
	goto b
	goto b
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, x, n, y, b, f, c, o, g, h, p, z, i, d, q, j int32
	var k, r, A, l, B, C, D, E, F, e, s, G, H, t, u, I int32
	var J, K, L, v int32
	var N int64
	w = l5
	x = l6
	n = 0
	y = m.G0
	b = y - 128
	m.G0 = b
	f = m.Env.Malloc(m, l2)
	a = m.M
	if f == n {
		Fn194(m, 1, l2)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, f, l1, l2)
		}
		c = *(*int32)(unsafe.Add(a, uint32(l4)+28))
		if c == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741824 <= o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
			}
		}
		g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		if g != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			p = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741824 <= p {
				i = h
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
				z = *(*int32)(unsafe.Add(a, uint32(g)))
				i = z
			}
		} else {
			i = 0
		}
		d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
		if d == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741824 <= q {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
			}
		}
		j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
		if j != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			r = *(*int32)(unsafe.Add(a, uint32(k)))
			if 1073741824 <= r {
				l = k
			} else {
				*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
				A = *(*int32)(unsafe.Add(a, uint32(j)))
				l = A
			}
		} else {
			l = 0
		}
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+17)))
		e = *(*int32)(unsafe.Add(a, uint32(l4)+20))
		s = e + 8
		G = *(*int32)(unsafe.Add(a, uint32(e)))
		if G == 0 {
			base.MemoryCopy(m, b, s, int32(128))
			H = *(*int32)(unsafe.Add(a, uint32(e)+4))
			t = 0
			u = H
		} else {
			Fn527(m, b, s)
			a = m.M
			t = 1
			u = n
		}
		*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(C)
		*(*uint8)(unsafe.Add(a, uint32(l0)+186)) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l2
		*(*uint8)(unsafe.Add(a, uint32(l0)+187)) = uint8(B)
		*(*uint8)(unsafe.Add(a, uint32(l0)+189)) = uint8(E)
		*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(F)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = d
		I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
		N = *(*int64)(unsafe.Add(a, uint32(l4)))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
		K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		v = 128
		base.MemoryCopy(m, l0+8, b, v)
		*(*uint8)(unsafe.Add(a, uint32(l0)+193)) = uint8(L)
		*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(K)
		*(*uint8)(unsafe.Add(a, uint32(l0)+190)) = uint8(J)
		*(*int64)(unsafe.Add(a, uint32(l0)+144)) = N
		*(*uint8)(unsafe.Add(a, uint32(l0)+191)) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l0)+185)) = uint8(x)
		*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(w)
		m.G0 = b + v
		return
	}
}
func Fn2092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn2110(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = m.Env.Malloc(m, int32(288))
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn2110(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.Free(m, T)
	a = m.M
k:
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto m
	}
	l = j
n:
	if uint32(l) < uint32(k) {
		goto o
	}
	n = l
p:
	Fn259(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = u
	goto n
o:
	n = k
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto l
}
func Fn2110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, j, k, c, l, n, d, e, t, u, f, o, g, p, h int32
	var v, w, q, x, y, z, i, A, B, C, D, E int32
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
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = m.G2
	n = 8
	r = 32
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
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
	v = m.G1
	Fn214(m, b+84, v+424, b+96)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Fn2087(m, b+p, q, x, y, z)
	a = m.M
	if w == 0 {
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
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, h, i, j, u, v, k, w, l, c, e, f, n, o, d int32
	var p, q, r, x, g int32
	var y, z, A, B, C, D, E, F, G int64
	var H, s float64
	t = m.G0
	b = t - 96
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if h == 2 {
		goto e
	}
	i = h
f:
	Fn2207(m, b+8, l3, i&1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*float64)(unsafe.Add(a, uint32(b)+24))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	m.G0 = b + 96
	return
e:
	i = l1
	goto f
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch w {
	default:
	case 1:
		goto h
	case 2:
		l = k
		goto c
	}
d:
	s = *(*float64)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l2&1 == 0 {
		goto i
	}
	if e&1 != 0 {
		g = c
		goto b
	}
j:
	r = m.Env.PyFloat_FromDouble(m, s)
	a = m.M
	if r != 0 {
		g = r
		goto b
	}
	x = m.G1
	Fn167(m, x+525588)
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
	if e&1 != 0 {
		goto k
	}
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto j
	}
l:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto m
	}
	n = b + 80
	Fn2183(m, n, l3)
	a = m.M
	o = b + 8
	Fn2184(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	d = m.G1
	C = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	base.MemoryCopy(m, f, o, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if e == 0 {
		goto a
	}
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
k:
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(B<<1) <= 18437736874454810623 {
		g = c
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
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, e, h, i, c, f, j, k, d, g, l, n int32
	var p, q, r, s, t, u, v, w, x, y int64
	o = m.G0
	b = o - 96
	m.G0 = b
	if l1 == 2 {
		goto c
	}
	if l3&1 == 0 {
		goto d
	}
	if l1 != 1 {
		goto b
	}
	if l2 != l4 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 96
	return
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto f
	}
	l = b + 80
	Fn2183(m, l, l5)
	a = m.M
	n = b + 8
	Fn2184(m, n, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483728
	base.MemoryCopy(m, g, n, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
d:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto g
	}
	j = b + 80
	Fn2183(m, j, l5)
	a = m.M
	k = b + 8
	Fn2184(m, k, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	d = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	base.MemoryCopy(m, f, k, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	if l3 != 1 {
		goto b
	}
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto h
	}
	h = b + 80
	Fn2183(m, h, l5)
	a = m.M
	i = b + 8
	Fn2184(m, i, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	c = m.G1
	p = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	base.MemoryCopy(m, e, i, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, h, l, n, o, c, v, e, i, d, w, f, j, g int32
	var x, y, p, k, q, r, s, z, A int32
	var B, C, D, E, F int64
	t = m.G0
	b = t - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == -1 {
		goto d
	}
	Fn1290(m, b, l1)
	a = m.M
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto e
	}
	l = b + 112
	Fn2183(m, l, l2)
	a = m.M
	n = b + 40
	Fn2184(m, n, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	base.MemoryCopy(m, h, n, int32(72))
	s = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = b + 128
	return
g:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = m.G1
	A = m.G1
	Fn217(m, A+206209, 145, z+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, c)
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
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		i = o
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto j
	}
	if c == 0 {
		i = e
		goto a
	}
	base.MemoryCopy(m, e, v, c)
	i = e
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		j = o
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = m.Env.Malloc(m, d)
	a = m.M
	if f == 0 {
		goto i
	}
	if d == 0 {
		j = f
		goto b
	}
	base.MemoryCopy(m, f, w, d)
	j = f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g == 0 {
		goto c
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if y <= 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
c:
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto g
	}
	q = b + 112
	Fn2183(m, q, l2)
	a = m.M
	r = b + 40
	Fn2184(m, r, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483588
	base.MemoryCopy(m, k, r, int32(72))
	s = k
	goto f
}
func Fn2234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn2235(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = m.Env.Malloc(m, int32(288))
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn2235(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.Free(m, T)
	a = m.M
k:
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto m
	}
	l = j
n:
	if uint32(l) < uint32(k) {
		goto o
	}
	n = l
p:
	Fn259(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = u
	goto n
o:
	n = k
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto l
}
func Fn2235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, j, k, c, l, n, d, e, t, u, f, o, g, p, h int32
	var v, w, q, x, y, i, z, A, B, C, D int32
	var r, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, Y int64
	s = m.G0
	b = s - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = m.G2
	n = 8
	r = 32
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 56
	o = b + n | 4
	g = j
b:
	p = 8
	h = g + p
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(l+134)<<(uint(r)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+n)<<(uint(r)%64) | E
	v = m.G1
	Fn214(m, b+84, v+424, b+96)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Fn2233(m, b+p, q, x, u, y)
	a = m.M
	if w == 0 {
		goto c
	}
	m.Env.Free(m, q)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == -1 {
		goto e
	}
	Fn1261(m, c)
	a = m.M
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
f:
	m.G0 = b + 176
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto f
d:
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = A
	O = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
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
func Fn2242(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, g, k, B, C, d, e, l, D, n, E, o, F, p int32
	var G, H, q, I, J, f, K, L, r, s, N, O, h, P, t, i int32
	var u, Q, j, R, c, v, w, S int32
	var x, T, U, y int64
	z = m.G0
	b = z - 64
	m.G0 = b
	A = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))))
	if B == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = C
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = l
	if e != d {
		d = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	n = m.G2
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(n+305)<<(uint(x)%64) | base.I64_extend_i32_u(l0+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(n+32)<<(uint(x)%64) | base.I64_extend_i32_u(b+28)
	E = m.G1
	Fn214(m, b+4, E+32718, b+40)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyUnicode_FromStringAndSize(m, o, F)
	a = m.M
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G == 0 {
		goto h
	}
	m.Env.Free(m, o)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = H + -1
	r = p
i:
	s = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = N + -1
	m.G0 = b + 64
	return r
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	v = m.G2
	y = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(y)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(y)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G1
	Fn167(m, Q+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G0
	h = O - 16
	m.G0 = h
	if g != -1 {
		goto l
	}
	P = m.G2
	t = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(P+t)<<32 | base.I64_extend_i32_u(i+525876)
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
	I = Fn439(m, b+40, q+206518, 24)
	a = m.M
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	L = m.G2
	Fn190(m, f, 12, L+59)
	a = m.M
	r = 0
	goto i
e:
	l = d + 1
	goto f
l:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2244(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, g, k, B, C, d, e, l, D, n, E, o, F, p int32
	var G, H, q, I, J, f, K, L, r, s, N, O, h, P, t, i int32
	var u, Q, j, R, c, v, w, S int32
	var x, T, U, y int64
	z = m.G0
	b = z - 64
	m.G0 = b
	A = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))))
	if B == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = C
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = l
	if e != d {
		d = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	n = m.G2
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(n+305)<<(uint(x)%64) | base.I64_extend_i32_u(l0+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(n+32)<<(uint(x)%64) | base.I64_extend_i32_u(b+28)
	E = m.G1
	Fn214(m, b+4, E+32718, b+40)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyUnicode_FromStringAndSize(m, o, F)
	a = m.M
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G == 0 {
		goto h
	}
	m.Env.Free(m, o)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = H + -1
	r = p
i:
	s = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = N + -1
	m.G0 = b + 64
	return r
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	v = m.G2
	y = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(y)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(y)%64) | base.I64_extend_i32_u(c)
	S = m.G1
	Fn217(m, S+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G1
	Fn167(m, Q+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G0
	h = O - 16
	m.G0 = h
	if g != -1 {
		goto l
	}
	P = m.G2
	t = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(P+t)<<32 | base.I64_extend_i32_u(i+525876)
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
	I = Fn439(m, b+40, q+206518, 24)
	a = m.M
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	L = m.G2
	Fn190(m, f, 12, L+59)
	a = m.M
	r = 0
	goto i
e:
	l = d + 1
	goto f
l:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2279(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, g, k, z, A, d, e, l, B, C, n, D, o, E int32
	var F, p, G, H, f, I, J, q, r, K, L, h, N, s, i, t int32
	var O, j, P, c, u, v, Q int32
	var R, S, w int64
	x = m.G0
	b = x - 64
	m.G0 = b
	y = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = g + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))))
	if z == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	d = A
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l
	if e != d {
		d = e
		goto c
	}
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(B+313)<<32 | base.I64_extend_i32_u(l0+8)
	C = m.G1
	Fn214(m, b+4, C+32962, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = m.Env.PyUnicode_FromStringAndSize(m, n, D)
	a = m.M
	if o == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto h
	}
	m.Env.Free(m, n)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = F + -1
	q = o
i:
	r = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = K + -1
	m.G0 = b + 64
	return q
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = m.G1
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3518, c+16, j+594668)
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
	L = m.G0
	h = L - 16
	m.G0 = h
	if g != -1 {
		goto l
	}
	N = m.G2
	s = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(N+s)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+s, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	G = Fn439(m, b+40, p+206518, 24)
	a = m.M
	if G != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	J = m.G2
	Fn190(m, f, 12, J+59)
	a = m.M
	q = 0
	goto i
e:
	l = d + 1
	goto f
l:
	t = m.G1
	Fn217(m, t+205496, 125, t+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, j, s, t, k, u, l, d, g, c, f, h, e, n, o int32
	var p, v, i int32
	var w, x, y, z, A, B, C, D, E int64
	var F, q float64
	r = m.G0
	b = r - 48
	m.G0 = b
	Fn2350(m, b+8, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*float64)(unsafe.Add(a, uint32(b)+24))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	m.G0 = b + 48
	return
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch u {
	default:
	case 1:
		goto g
	case 2:
		l = k
		goto c
	}
d:
	q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l2&1 == 0 {
		goto h
	}
	if g&1 != 0 {
		i = d
		goto b
	}
i:
	p = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	if p != 0 {
		i = p
		goto b
	}
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(l)
	goto d
g:
	if k&255 != 0 {
		goto d
	}
	l = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
h:
	if g&1 != 0 {
		goto j
	}
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto i
	}
k:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	if l4 == 0 {
		h = 1
		goto e
	}
	f = m.Env.Malloc(m, l4)
	a = m.M
	if f == 0 {
		goto m
	}
	if l4 == 0 {
		h = f
		goto e
	}
	base.MemoryCopy(m, f, l3, l4)
	h = f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	e = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	if g == 0 {
		goto a
	}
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
j:
	z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(z<<1) <= 18437736874454810623 {
		i = d
		goto b
	}
	goto k
m:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, f, p, q, G, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	V = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	Fn2361(m, b+80, b+40)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 2 {
		goto d
	}
	f = m.Env.Malloc(m, int32(288))
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+80, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	d = q
	e = f
	i = p
f:
	Fn2361(m, b+184, b+152)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d != I {
		o = e
		goto b
	}
	g = b + 68
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.Free(m, T)
	a = m.M
k:
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	d = w
	e = o
	i = i + v
	goto f
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto m
	}
	l = j
n:
	if uint32(l) < uint32(k) {
		goto o
	}
	n = l
p:
	Fn259(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = u
	goto n
o:
	n = k
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto l
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, f, g, W, y, j, k, l, z, n, A, X, B, C, D int32
	var e, E, F, o, G, Y, H, Z, d, p, I, aa, J, q, ab, ac int32
	var ad, ae, K, af, L, h, i, N, r, O, P, s, t, u, v, Q int32
	var ag, c, ah int32
	var w, R, S, ai, aj, ak, x, T, al, am, U, an int64
	V = m.G0
	b = V - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if uint32(l2) < 65536 {
		goto d
	}
	if f == 0 {
		goto a
	}
	w = base.I64_extend_i32_u(l2)
	j = f << 2
	k = j + -4
	if k != 0 {
		goto e
	}
	F = g + j
	T = 0
f:
	al = int64(*(*uint32)(unsafe.Add(a, uint32(F+-4))))
	am = base.I64_rem_u_s(T<<32|al, w)
	U = am
g:
	o = base.I32_wrap_i64(U)
h:
	G = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	an = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	if o != 0 {
		goto i
	}
a:
	H = 0
	L = H
	h = H
	i = 4
	N = 1
j:
	if W == 0 {
		goto k
	}
	m.Env.Free(m, g)
	a = m.M
k:
	r = 1
	if y&255 == r {
		goto l
	}
	s = L
	t = h
	u = N
	v = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	m.G0 = b + 16
	return
c:
	Q = m.G1
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 203691
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q + 500776
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = m.G0
	d = Z - 16
	m.G0 = d
	p = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = I << 1
	if uint32(p) < uint32(J) {
		goto m
	}
	q = p
n:
	Fn2827(m, d+p, I, aa, q)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != 1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = (int32(uint32(k)>>2) + 1) & 2147483646
	e = g + j + -8
	R = 0
p:
	S = 32
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	aj = base.I64_rem_u_s(R<<(uint(S)%64)|ai, w)
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	x = base.I64_rem_u_s(aj<<(uint(S)%64)|ak, w)
	E = D + -2
	if E != 0 {
		D = E
		e = e + -8
		R = x
		goto p
	}
	if k&4 != 0 {
		U = x
		goto g
	}
	F = e
	T = x
	goto f
d:
	if f == 0 {
		goto a
	}
	l = f << 2
	z = 0
q:
	n = 16
	A = *(*int32)(unsafe.Add(a, uint32(g+-4+l)))
	X = base.I32_rem_u_s(z<<(uint(n)%32)|int32(uint32(A)>>(uint(n)%32)), l2)
	B = base.I32_rem_u_s(X<<(uint(n)%32)|A&65535, l2)
	C = l + -4
	if C != 0 {
		l = C
		z = B
		goto q
	}
	o = B
	goto h
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	L = 1
	h = af
	i = K
	N = y
	goto j
m:
	q = J
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	m.G0 = d + 16
	goto r
l:
	O = 4
	if !(uint32(O) <= uint32(h)) {
		s = 0
		t = h
		u = r
		v = i
		goto b
	}
	m.Env.Free(m, i)
	a = m.M
	P = 0
	s = P
	t = P
	u = r
	v = O
	goto b
}
func Fn2458(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, g, k, z, A, d, e, l, B, C, n, D, o, E int32
	var F, p, G, H, f, I, J, q, r, K, L, h, N, s, i, t int32
	var O, j, P, c, u, v, Q int32
	var R, S, w int64
	x = m.G0
	b = x - 64
	m.G0 = b
	y = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = g + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))))
	if z == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = A
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l
	if e != d {
		d = e
		goto c
	}
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(B+313)<<32 | base.I64_extend_i32_u(l0+8)
	C = m.G1
	Fn214(m, b+4, C+32929, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = m.Env.PyUnicode_FromStringAndSize(m, n, D)
	a = m.M
	if o == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto h
	}
	m.Env.Free(m, n)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = F + -1
	q = o
i:
	r = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = K + -1
	m.G0 = b + 64
	return q
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = m.G1
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3518, c+16, j+594668)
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
	L = m.G0
	h = L - 16
	m.G0 = h
	if g != -1 {
		goto l
	}
	N = m.G2
	s = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(N+s)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+s, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	G = Fn439(m, b+40, p+206518, 24)
	a = m.M
	if G != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	J = m.G2
	Fn190(m, f, 12, J+59)
	a = m.M
	q = 0
	goto i
e:
	l = d + 1
	goto f
l:
	t = m.G1
	Fn217(m, t+205496, 125, t+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, h, x, y, i, z, j, d, f, c, k, l, e, n, o int32
	var p, A, g int32
	var B, C, D, E, F, q, r, s, t, u int64
	var G, v float64
	w = m.G0
	b = w - 48
	m.G0 = b
	Fn2530(m, b, l3, l4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == -1 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*float64)(unsafe.Add(a, uint32(b)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
a:
	m.G0 = b + 48
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch z {
	default:
	case 1:
		goto f
	case 2:
		j = i
		goto c
	}
d:
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2&1 == 0 {
		goto g
	}
	if f&1 != 0 {
		g = d
		goto b
	}
h:
	p = m.Env.PyFloat_FromDouble(m, v)
	a = m.M
	if p != 0 {
		g = p
		goto b
	}
	A = m.G1
	Fn167(m, A+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(j)
	goto d
f:
	if i&255 != 0 {
		goto d
	}
	j = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
g:
	if f&1 != 0 {
		goto i
	}
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto h
	}
j:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < k {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	l = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	e = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f == 0 {
		goto a
	}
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
i:
	E = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(E<<1) <= 18437736874454810623 {
		g = d
		goto b
	}
	goto j
k:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, g, c, h, i, e, j, d, k, l, f int32
	var y, n, o, p, q, r, z, s, t, u, v, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	if l3 != 0 {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 48
	return
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1 != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto a
c:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	e = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	l = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	f = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, p, q, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn2541(m, b+88, b+48)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 2 {
		goto d
	}
	f = m.Env.Malloc(m, int32(288))
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+88, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	d = q
	e = f
	i = p
f:
	Fn2541(m, b+184, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != I {
		o = e
		goto b
	}
	g = b + 76
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.Free(m, T)
	a = m.M
k:
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	d = w
	e = o
	i = i + v
	goto f
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto m
	}
	l = j
n:
	if uint32(l) < uint32(k) {
		goto o
	}
	n = l
p:
	Fn259(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = u
	goto n
o:
	n = k
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto l
}
func Fn2541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, k, c, l, n, d, e, u, f, o, p, v, g, q int32
	var h, w, x, r, y, z, A, i, B, C, D, E, F int32
	var s, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa int64
	t = m.G0
	b = t - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = m.G2
	n = 8
	s = 32
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = b + 56
	o = 4
	p = b + n | o
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = j
b:
	q = 8
	h = g + q
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(l+134)<<(uint(s)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+n)<<(uint(s)%64) | G
	w = m.G1
	Fn214(m, b+84, w+424, b+96)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = *(*int32)(unsafe.Add(a, uint32(v+o)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Fn2539(m, b+q, r, y, z, A)
	a = m.M
	if x == 0 {
		goto c
	}
	m.Env.Free(m, r)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == -1 {
		goto e
	}
	Fn1261(m, c)
	a = m.M
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
f:
	m.G0 = b + 176
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto f
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	Q = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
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
func Fn2589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, p, d, q, f, r, g, s, h, t, i, u, j, v int32
	var w, x, k, y, z, A, B, l, C, c int32
	var D, E, n, F, G int64
	o = m.G0
	b = o - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == -1 {
		goto d
	}
	if e == -1 {
		goto e
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	D = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	q = m.G2
	n = base.I64_extend_i32_u(q+317) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n | base.I64_extend_i32_u(b+4)
	f = m.G1
	r = Fn306(m, l1, f+518148, f+30957, b+32)
	a = m.M
	if r == d {
		goto b
	}
	c = 1
a:
	m.G0 = b + 48
	return c
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 24
	x = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(x+46)<<32 | base.I64_extend_i32_u(b+16)
	k = m.G1
	y = Fn306(m, l1, k+518148, k+3861, b+32)
	a = m.M
	if y == 0 {
		goto c
	}
	c = 1
	goto a
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(i)
	G = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	u = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(u+317)<<32 | base.I64_extend_i32_u(b+32)
	j = m.G1
	v = Fn306(m, l1, j+518148, j+30960, b+16)
	a = m.M
	if v == i {
		goto b
	}
	c = 1
	goto a
d:
	if e == -1 {
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(g)
	F = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	s = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(s+317)<<32 | base.I64_extend_i32_u(b+32)
	h = m.G1
	t = Fn306(m, l1, h+518148, h+30958, b+16)
	a = m.M
	if t == g {
		goto b
	}
	c = 1
	goto a
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	if z != 1 {
		c = 0
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(A)
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(B+302)<<32 | base.I64_extend_i32_u(b+16)
	l = m.G1
	C = Fn306(m, l1, l+518148, l+420, b+32)
	a = m.M
	c = C
	goto a
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, e, c, i, z, l, f, A, n, o, h, p, B, C, q, r int32
	var s, d, D, E, t, F, G, u, H, I, v, J, K, w, b, g int32
	var j, k, x, L, N int32
	y = m.G0
	e = y - 16
	m.G0 = e
	if l2 != 0 {
		goto e
	}
	b = l1
	g = -1
b:
	Fn2825(m, e+4, b, b+l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j == -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn2751(m, l0, k, x)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == -1 {
		goto g
	}
	if j == 0 {
		goto c
	}
	m.Env.Free(m, k)
	a = m.M
c:
	if g == -1 {
		goto a
	}
	m.Env.Free(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
h:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	i = l2 + 3
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if z == 43 {
		goto j
	}
	l = c + 1
	if l2 != l {
		c = l
		i = i + 3
		goto i
	}
	b = l1
	g = -1
	goto b
j:
	f = m.Env.Malloc(m, l2)
	a = m.M
	if f == 0 {
		goto h
	}
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, f, l1, l2)
k:
	A = 32
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(A)
	n = c + 1
	if n == l2 {
		goto d
	}
	o = f + n
	if (l2+(c^-1))&3 == 0 {
		s = o
		goto l
	}
	h = o
	p = i & 3
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B != 43 {
		goto n
	}
	C = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
n:
	q = h + 1
	r = p + -1
	if r != 0 {
		h = q
		p = r
		goto m
	}
	s = q
l:
	if uint32(l2-c+-2) < 3 {
		goto d
	}
	d = s
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 43 {
		goto p
	}
	E = 32
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
p:
	t = d + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != 43 {
		goto q
	}
	G = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(G)
q:
	u = d + 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H != 43 {
		goto r
	}
	I = 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
r:
	v = d + 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J != 43 {
		goto s
	}
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(K)
s:
	w = d + 4
	if w != f+l2 {
		d = w
		goto o
	}
d:
	b = f
	g = l2
	goto b
f:
	Fn2751(m, l0, b, l2)
	a = m.M
	if g == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == -1 {
		goto t
	}
	m.Env.Free(m, b)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto a
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, q, D, h, f, E, F, d, G, H, l, ao, n, ap, aq, ar int32
	var as, at, au, av, w, I, J, K, L, x, N, O, P, aw, Q, R int32
	var y, ax, S, ay, c, r, T, U, az, s, V, aA, t, W, i, aB int32
	var X, o, j, k, z, Y, A, B, aC, aD, Z, aa, aE, aF, aG, aH int32
	var aI, ab, aJ, ac, aK, aL, aM, aN, g, aO, aP, aQ, ad, ae, aR, af int32
	var aS, ag, C, ah, aT, p, aU, ai, aV, u, aW, b, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, aj, e, a6, a7 int32
	var v, ak, al, am int64
	an = m.G0
	q = an - 16
	m.G0 = q
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	if D != 64 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = h + l4
	if uint32(l3) < uint32(f) {
		goto c
	}
	if uint32(f) < uint32(l4) {
		goto g
	}
	if h != 0 {
		goto h
	}
	y = 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l4
	r = y
i:
	T = ay + r&63*12
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s = az
	V = U << 3
k:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if aA != r {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	W = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if uint32(W) <= uint32(t) {
		goto m
	}
	if uint32(l3) < uint32(c) {
		goto n
	}
	i = 0
	aB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	X = aB + t*12
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(l3-c) < uint32(o) {
		g = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(X)+4))
	k = l2 + c
	if uint32(o) < 4 {
		goto o
	}
	z = o + -4
	Y = k + z
	if z == 0 {
		goto p
	}
	A = j
	B = k
q:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC != aD {
		g = i
		goto a
	}
	Z = 4
	aa = B + Z
	if uint32(aa) < uint32(Y) {
		A = A + Z
		B = aa
		goto q
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	aF = *(*int32)(unsafe.Add(a, uint32(j+z)))
	if aE == aF {
		goto b
	}
	g = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ != 0 {
		goto e
	}
l:
	ad = V + -8
	if ad != 0 {
		s = s + 8
		V = ad
		goto k
	}
j:
	ae = c + h
	if uint32(l3) <= uint32(ae) {
		goto c
	}
	if c != l3 {
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
		af = 1
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ae))))
		c = c + af
		r = (r-ax*aR)<<(uint(af)%32) + aS
		goto i
	}
	a4 = m.G1
	a5 = m.G0
	aj = 32
	e = a5 - aj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	a6 = m.G2
	am = base.I64_extend_i32_u(a6+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = am | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am | base.I64_extend_i32_u(e+12)
	a7 = m.G1
	Fn217(m, a7+1375, e+16, a4+519284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G1
	u = aV + 519300
	aW = m.G0
	b = aW - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto r
	}
	if uint32(l3) < uint32(f) {
		goto s
	}
	aX = m.G2
	v = base.I64_extend_i32_u(aX+32) << 32
	if uint32(l4) <= uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	aY = m.G1
	Fn217(m, aY+1206, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 0
	C = m.G1
	ah = 12
	aT = m.G0
	p = aT - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q + ah
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C + 68800
	aU = m.G1
	ai = aU + 521820
	Fn784(m, ag, p+8, ai, p+ah, ai, ag, C, C+519316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = q + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
h:
	E = l2 + l4
	F = h & 7
	if uint32(h) < 8 {
		K = E
		L = 0
		goto u
	}
	d = E
	G = 0
	H = h & -8
v:
	l = 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	w = (((G<<(uint(l)%32)+ao<<(uint(n)%32)+ap)<<(uint(l)%32)+aq<<(uint(n)%32)+ar)<<(uint(l)%32)+as<<(uint(n)%32)+at)<<(uint(l)%32) + au<<(uint(n)%32) + av
	I = d + 8
	J = H + -8
	if J != 0 {
		d = I
		G = w
		H = J
		goto v
	}
	if F == 0 {
		y = w
		goto d
	}
	K = I
	L = w
u:
	x = K
	N = L
	O = F
w:
	P = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Q = N<<(uint(P)%32) + aw
	R = O + -1
	if R != 0 {
		x = x + P
		N = Q
		O = R
		goto w
	}
	y = Q
	goto d
n:
	aP = m.G1
	Fn241(m, c, l3, l3, aP+519268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = m.G1
	Fn234(m, t, W, aO+519252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + c
	g = 1
	goto a
o:
	switch o {
	default:
		goto b
	case 1:
	case 2:
		goto x
	case 3:
		goto y
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aM != aN {
		g = i
		goto a
	}
	goto b
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ab = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+ab))))
	ac = 16
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j+ab))))
	if aI|aJ<<(uint(ac)%32) == aK|aL<<(uint(ac)%32) {
		goto b
	}
	g = i
	goto a
x:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aG == aH {
		goto b
	}
	g = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	a3 = m.G1
	Fn217(m, a3+1881, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	a1 = m.G2
	al = base.I64_extend_i32_u(a1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al | base.I64_extend_i32_u(b+8)
	a2 = m.G1
	Fn217(m, a2+1881, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aZ = m.G2
	ak = base.I64_extend_i32_u(aZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak | base.I64_extend_i32_u(b+8)
	a0 = m.G1
	Fn217(m, a0+1824, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, N, A, l, B, aa, O, ab, f, P, g, h, p, C, ac, D int32
	var ad, Q, R, q, E, ae, F, S, T, U, G, i, af, H, V, ag int32
	var r, W, I, s, J, ah, K, n, j, t, ai, X, u, v, w, k int32
	var L, aj, d, e, x, o, ak, y, al, b, am, an, ao, ap, aq, ar int32
	var as int32
	var z, Y, Z int64
	c = 0
	N = -8
	A = l2 + l3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = l * 16843009
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	f = c
	P = c
e:
	if uint32(f) < uint32(l3) {
		goto f
	}
	d = c
	e = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
g:
	ak = m.G1
	y = ak + 524572
	al = m.G0
	b = al - 32
	m.G0 = b
	if uint32(l3) < uint32(o) {
		goto h
	}
	if uint32(l3) < uint32(l3) {
		goto i
	}
	am = m.G2
	z = base.I64_extend_i32_u(am+32) << 32
	if uint32(o) <= uint32(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	an = m.G1
	Fn217(m, an+1206, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = w + 1
	if uint32(w) < uint32(l3) {
		f = o
		P = x
		goto e
	}
	goto g
f:
	g = l2 + f
	h = l3 - f
	if 3 < uint32(h) {
		goto k
	}
	p = g
	C = h
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l == ac {
		u = p
		v = C
		goto c
	}
	D = C + -1
	if D != 0 {
		p = p + 1
		C = D
		goto l
	}
	d = c
	e = D
	goto a
c:
	w = u - g + f
	if uint32(w) < uint32(O) {
		x = v
		goto b
	}
	k = w - O
	L = k + aa
	if uint32(L) < uint32(k) {
		x = k
		goto b
	}
	if uint32(l3) <= uint32(L) {
		x = k
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	if aj != ab&255 {
		x = k
		goto b
	}
	d = 1
	e = k
	goto a
k:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = ad ^ B
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		goto m
	}
	q = g
	E = h
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if l == ae {
		u = q
		v = E
		goto c
	}
	F = E + -1
	if F != 0 {
		q = q + 1
		E = F
		goto n
	}
	d = c
	e = F
	goto a
m:
	S = g & 3
	T = 4 - S
	U = T + f
	G = g + T
	if uint32(h) < 9 {
		goto o
	}
	if l3+N < U {
		n = G
		j = h
		goto d
	}
	i = G
p:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	H = af ^ B
	V = -2139062144
	if (16843008-H|H)&V != V {
		n = i
		j = H
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	r = ag ^ B
	W = -2139062144
	if (16843008-r|r)&W != W {
		n = i
		j = r
		goto d
	}
	I = i + 8
	if uint32(I) <= uint32(A+N) {
		i = I
		goto p
	}
	n = I
	j = r
d:
	if uint32(n) < uint32(A) {
		goto q
	}
	d = c
	e = j
	goto a
o:
	if !(uint32(U) < uint32(l3)) {
		d = c
		e = h
		goto a
	}
	s = G
	J = l3 + -4 + S - f
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l == ah {
		u = s
		v = J
		goto c
	}
	K = J + -1
	if K != 0 {
		s = s + 1
		J = K
		goto r
	}
	d = c
	e = K
	goto a
q:
	t = n
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l == ai {
		u = t
		v = j
		goto c
	}
	X = t + 1
	if X != A {
		t = X
		goto s
	}
	d = c
	e = j
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	as = m.G1
	Fn217(m, as+1881, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aq = m.G2
	Z = base.I64_extend_i32_u(aq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	ar = m.G1
	Fn217(m, ar+1881, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ao = m.G2
	Y = base.I64_extend_i32_u(ao+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	ap = m.G1
	Fn217(m, ap+1824, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2734(m *base.Module, l0 int32) {
	a := m.M
	var ax, e, c, w, o, f, b, x, y, z, A, B, C, D, E, F int32
	var G, H, p, I, J, ay, az, aA, aB, aC, aD, aE, K, L, q, h int32
	var r, s, aF, g, N, i, O, P, aG, aH, aI, j, t, d, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aJ, aK int32
	var aL, aM, aN, aO, aP, ag, ah, k, u, ai, aj, ak, al, am, an, ao int32
	var ap, aq, v, ar, as, at, aQ, aR, aS, aT, aU, aV, aW, au, av, l int32
	var n, aw int32
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto e
	}
	o = 0
	f = e
	b = c
	x = w
f:
	if o == 0 {
		goto g
	}
	h = o
	r = b
	s = f
h:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	if uint32(aF) <= uint32(r) {
		goto i
	}
	j = h
	t = r
	d = s
j:
	if d != 0 {
		goto k
	}
	k = j
	u = t + 1
c:
	ai = x + -1
	if ai != 0 {
		o = k
		f = 0
		b = u
		x = ai
		goto f
	}
	l = k
b:
	n = l
l:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if aw == 0 {
		goto m
	}
	m.Env.Free(m, n)
	a = m.M
	n = aw
	goto l
a:
	return
e:
	if c != 0 {
		goto n
	}
	l = e
	goto b
g:
	y = 0
	if b == y {
		q = f
		goto d
	}
	z = b & 7
	if z == 0 {
		H = b
		p = f
		goto o
	}
	A = b
	B = f
	C = z
p:
	D = -1
	E = A + D
	F = *(*int32)(unsafe.Add(a, uint32(B)+52))
	G = C + D
	if G != 0 {
		A = E
		B = F
		C = G
		goto p
	}
	H = E
	p = F
o:
	if uint32(b) < 8 {
		q = p
		goto d
	}
	I = H
	J = p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(J)+52))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	K = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	L = I + -8
	if L != 0 {
		I = L
		J = K
		goto q
	}
	q = K
d:
	h = q
	r = 0
	s = y
	goto h
i:
	g = h
	N = s
r:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto s
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+48)))
	m.Env.Free(m, g)
	a = m.M
	P = N + 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	if uint32(O) < uint32(aG) {
		j = i
		t = O
		d = P
		goto j
	}
	g = i
	N = P
	goto r
s:
	Fn2736(m, g)
	a = m.M
	aH = m.G1
	aI = m.G1
	Fn296(m, aI+76355, 43, aH+518868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = j + t<<2 + 56
	R = d & 7
	if R != 0 {
		goto t
	}
	aa = j
	ab = Q
	ac = d
u:
	ad = 0
	if uint32(d) < 8 {
		k = aa
		u = ad
		goto c
	}
	ae = ab
	af = ac
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	ah = af + -8
	if ah != 0 {
		ae = ag + 52
		af = ah
		goto v
	}
	k = ag
	u = ad
	goto c
t:
	S = Q
	T = R
	U = d
w:
	V = -1
	W = U + V
	X = *(*int32)(unsafe.Add(a, uint32(S)))
	Y = X + 52
	Z = T + V
	if Z != 0 {
		S = Y
		T = Z
		U = W
		goto w
	}
	aa = X
	ab = Y
	ac = W
	goto u
n:
	aj = c & 7
	if aj != 0 {
		goto x
	}
	v = e
	ar = c
y:
	if uint32(c) < 8 {
		l = v
		goto b
	}
	as = v
	at = ar
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	av = at + -8
	if av != 0 {
		as = au
		at = av
		goto z
	}
	l = au
	goto b
x:
	ak = e
	al = c
	am = aj
A:
	an = -1
	ao = al + an
	ap = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	aq = am + an
	if aq != 0 {
		ak = ap
		al = ao
		am = aq
		goto A
	}
	v = ap
	ar = ao
	goto y
m:
	m.Env.Free(m, n)
	a = m.M
	goto a
}
func Fn2735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, Q, d, R, j, f, v, w, S, x, n, e, y, z, A, B int32
	var g, i, C, T, D, U, E, V, F, G, o, H, p, q, I, J int32
	var K, r, W, s, X, b, Y, Z, aa, ab, ac, L, t, ad, u, ae int32
	var c, af, ag, ah, ai, aj, N int32
	var k, O, l, P int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	d = m.Env.Malloc(m, int32(100))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = R + (j ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(f)
	if 12 <= uint32(f) {
		goto b
	}
	v = 2
	w = h + j<<(uint(v)%32)
	S = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = f << (uint(v) % 32)
	if x == 0 {
		goto c
	}
	base.MemoryCopy(m, d+4, w+8, x)
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(j)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	e = n + 1
	if 12 <= uint32(n) {
		goto d
	}
	if Q-j != e {
		goto e
	}
	y = e << 2
	if y == 0 {
		goto f
	}
	base.MemoryCopy(m, d+52, h+j<<2+56, y)
f:
	z = 3
	A = e & z
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(z) {
		o = 0
		goto g
	}
	g = 3
	i = d + 64
h:
	C = *(*int32)(unsafe.Add(a, uint32(i+-12)))
	T = g + -3
	*(*uint16)(unsafe.Add(a, uint32(C)+48)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	D = *(*int32)(unsafe.Add(a, uint32(i+-8)))
	U = g + -2
	*(*uint16)(unsafe.Add(a, uint32(D)+48)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	E = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	V = g + -1
	*(*uint16)(unsafe.Add(a, uint32(E)+48)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint16)(unsafe.Add(a, uint32(F)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	G = g + 4
	if 0-e&28+G != 3 {
		g = G
		i = i + 16
		goto h
	}
	if A == 0 {
		goto i
	}
	o = g + 1
g:
	H = A
	p = o
	q = o<<2 + d + 52
j:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint16)(unsafe.Add(a, uint32(I)+48)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	J = H + -1
	if J != 0 {
		H = J
		p = p + 1
		q = q + 4
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
e:
	N = m.G1
	Fn217(m, N+68636, 81, N+518948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 0
	t = 12
	ad = m.G1
	u = ad + 518740
	ae = m.G0
	c = ae - 32
	m.G0 = c
	if uint32(t) < uint32(e) {
		goto k
	}
	af = m.G2
	l = base.I64_extend_i32_u(af+32) << 32
	if uint32(L) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	ag = m.G1
	Fn217(m, ag+1206, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 0
	r = 11
	W = m.G1
	s = W + 520584
	X = m.G0
	b = X - 32
	m.G0 = b
	if uint32(r) < uint32(f) {
		goto m
	}
	Y = m.G2
	k = base.I64_extend_i32_u(Y+32) << 32
	if uint32(K) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1206, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2748(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	aa = m.G2
	O = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	aj = m.G1
	Fn217(m, aj+1881, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	ah = m.G2
	P = base.I64_extend_i32_u(ah+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	ai = m.G1
	Fn217(m, ai+1881, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, k, f, z, h, A, l, i, n, b, c, o, B, p, C, q int32
	var D, r, E, s, F, t, G, u, H, d, v, j, w, I int32
	var e, g, x int64
	y = m.G0
	k = 256
	f = y - k
	m.G0 = f
	z = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+491456+h<<2)))
	l = m.Env.Calloc(m, k, int32(1))
	a = m.M
	if l == 0 {
		Fn194(m, 1, 256)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		n = 0
		base.MemoryFill(m, f, n, int32(256))
		b = n
		for {
			c = f + b
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
			o = 7
			B = b + o
			*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(B)
			p = 6
			C = b + p
			*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(C)
			q = 5
			D = b + q
			*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(D)
			r = 4
			E = b + r
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(E)
			s = 3
			F = b + s
			*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(F)
			t = 2
			G = b + t
			*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(G)
			u = 1
			H = b + u
			*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(H)
			if b != 248 {
				b = b + 8
				continue
			}
			break
			break
		}
		d = 0
		base.MemoryFill(m, l0, d, int32(326))
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+492)) = e
		g = 17179869184
		*(*int64)(unsafe.Add(a, uint32(l0)+484)) = g
		x = 4
		*(*int64)(unsafe.Add(a, uint32(l0)+476)) = x
		*(*int64)(unsafe.Add(a, uint32(l0)+468)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+460)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+452)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+444)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+436)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+432)) = l1
		v = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+421)) = uint8(v)
		*(*uint8)(unsafe.Add(a, uint32(l0)+420)) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(l0)+418)) = uint8(i)
		*(*uint16)(unsafe.Add(a, uint32(l0)+416)) = uint16(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+408)) = 256
		*(*int32)(unsafe.Add(a, uint32(l0)+404)) = l
		j = 256
		*(*int32)(unsafe.Add(a, uint32(l0)+400)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+397)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+393)) = 33686017
		*(*uint8)(unsafe.Add(a, uint32(l0)+388)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+384)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+376)) = -4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+368)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+360)) = x
		*(*int32)(unsafe.Add(a, uint32(l0)+356)) = A
		*(*int64)(unsafe.Add(a, uint32(l0)+348)) = e
		w = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = w
		*(*uint8)(unsafe.Add(a, uint32(l0)+327)) = uint8(v)
		*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(i)
		I = int32(base.Ui32(int32(65536)) >> (uint(h<<3) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l0)+392)) = uint8(I)
		base.MemoryCopy(m, l0+508, f, j)
		*(*int64)(unsafe.Add(a, uint32(l0)+768)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+764)) = w
		*(*int64)(unsafe.Add(a, uint32(l0)+776)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0)+788)) = uint8(h)
		m.G0 = f + j
		return
	}
}
func Fn2742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, F, n, b, i, ak, G, al, am, an, o, u, h, ao, ap, g int32
	var H, aq, I, J, v, K, w, L, ar, as, at, au, av, p, x, q int32
	var y, N, O, P, r, Q, s, R, S, T, j, z, aw, U, k, A int32
	var B, ax, ay, C, V, W, X, az, l, aA, aB, D, Y, aC, aD, Z int32
	var c, aE, aF, aG, aH, aa, d, aI, aJ, ab, aK, aL, ac, e, aM, aN int32
	var E, ad, aO, aP, ae, f, aQ, aR int32
	var af, ag, ah, ai, aj int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if t == 0 {
		goto b
	}
	F = l1 + 508
	n = l1 + 460
	b = 0
	i = t
f:
	if uint32(b) < 2 {
		E = i
		goto a
	}
	if uint32(i) <= uint32(b) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	G = b * 20
	al = *(*int32)(unsafe.Add(a, uint32(ak+G)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(an) <= uint32(al) {
		E = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+763)))
	u = o + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+460))
	if uint32(o) < uint32(ao-h) {
		p = h
		goto c
	}
	ap = m.G0
	g = ap - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = H << 1
	J = u + h
	if uint32(J) < uint32(I) {
		goto h
	}
	v = J
i:
	K = 4
	if uint32(K) < uint32(v) {
		goto j
	}
	w = K
k:
	L = 4
	Fn2655(m, g+4, H, aq, w, L, L)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ar != 1 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G1
	aP = m.G0
	ae = 32
	f = aP - ae
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	aQ = m.G2
	aj = base.I64_extend_i32_u(aQ+ae) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj | base.I64_extend_i32_u(f+12)
	aR = m.G1
	Fn217(m, aR+1375, f+16, aO+520408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
a:
	ad = b + 1
	if ad != t {
		b = ad
		i = E
		goto f
	}
	goto b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	q = u & 3
	if q != 0 {
		goto m
	}
	P = u
	r = p
n:
	if uint32(o) < 3 {
		j = r
		goto o
	}
	Q = P
	s = x + r<<2
	R = r
p:
	af = 4294967297
	*(*int64)(unsafe.Add(a, uint32(s))) = af
	*(*int64)(unsafe.Add(a, uint32(s+8))) = af
	S = R + 4
	T = Q + -4
	if T != 0 {
		Q = T
		s = s + 16
		R = S
		goto p
	}
	j = S
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+468)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(z) <= uint32(b) {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	U = aw + G
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if k == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(A) <= uint32(k) {
		ab = k
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B+k*9))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F+ax))))
	C = h + ay
	if uint32(j) <= uint32(C) {
		Y = C
		goto r
	}
	V = k
	W = C
s:
	X = B + V*9
	az = *(*int32)(unsafe.Add(a, uint32(X)+1))
	*(*int32)(unsafe.Add(a, uint32(x+W<<2))) = az
	l = *(*int32)(unsafe.Add(a, uint32(X)+5))
	if l == 0 {
		goto d
	}
	if uint32(A) <= uint32(l) {
		ab = l
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(B+l*9))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F+aA))))
	D = h + aB
	if uint32(D) < uint32(j) {
		V = l
		W = D
		goto s
	}
	Y = D
r:
	aC = m.G1
	aD = m.G0
	Z = 32
	c = aD - Z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aE = m.G2
	ag = base.I64_extend_i32_u(aE+Z) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+12)
	aF = m.G1
	Fn217(m, aF+1375, c+16, aC+520440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	p = av
	goto c
h:
	v = I
	goto i
j:
	w = v
	goto k
l:
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = au
	m.G0 = g + 16
	goto t
m:
	y = x + p<<2
	N = q
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	O = N + -1
	if O != 0 {
		y = y + 4
		N = O
		goto u
	}
	P = o - q + 1
	r = p + q
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = h
	E = z
	goto a
e:
	aK = m.G1
	aL = m.G0
	ac = 32
	e = aL - ac
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	aM = m.G2
	ai = base.I64_extend_i32_u(aM+ac) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+12)
	aN = m.G1
	Fn217(m, aN+1375, e+16, aK+520424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = m.G1
	aH = m.G0
	aa = 32
	d = aH - aa
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	aI = m.G2
	ah = base.I64_extend_i32_u(aI+aa) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+12)
	aJ = m.G1
	Fn217(m, aJ+1375, d+16, aG+520968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, t, ag, D, E, ah, u, F, ai, l, aj, b, G, q, H, I int32
	var o, n, J, K, ak, al, L, c, am, an, ao, ap, N, d, aq, ar int32
	var as, at, O, e, au, av, aw, ax, P, f, ay, az, Q, aA, r, aB int32
	var i, v, R, aC, S, w, T, aD, aE, aF, aG, aH, x, U, y, aI int32
	var aJ, V, g, aK, aL, p, aM, s, aN, j, z, W, aO, X, A, Y int32
	var aP, aQ, aR, aS, aT, B, aU, C, aV, aW, aX, Z, h, aY, aZ int32
	var aa, ab, ac, ad, ae, af int64
	k = l3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(t) <= uint32(l2) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ag + l2*20
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k&255)+72)))
	u = E + ah
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(F) <= uint32(u) {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(ai+u<<2))) = l4
f:
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if l != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = aj
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != aM {
		B = t
		goto b
	}
	s = l1 + 12
	aN = m.G0
	j = aN - 16
	m.G0 = j
	z = 4
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = W << 1
	if uint32(z) < uint32(X) {
		goto j
	}
	A = z
k:
	Y = 1
	Fn2655(m, j+z, W, aO, A, Y, 9)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP != Y {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = m.G1
	aX = m.G0
	Z = 32
	h = aX - Z
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	aY = m.G2
	af = base.I64_extend_i32_u(aY+Z) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = af | base.I64_extend_i32_u(h+12)
	aZ = m.G1
	Fn217(m, aZ+1375, h+16, aW+520824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != aA {
		x = q
		goto d
	}
	r = l1 + 12
	aB = m.G0
	i = aB - 16
	m.G0 = i
	v = 4
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	S = R << 1
	if uint32(v) < uint32(S) {
		goto n
	}
	w = v
o:
	T = 1
	Fn2655(m, i+v, R, aC, w, T, 9)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD != T {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aE, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = m.G1
	ax = m.G0
	P = 32
	f = ax - P
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	ay = m.G2
	ad = base.I64_extend_i32_u(ay+P) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad | base.I64_extend_i32_u(f+12)
	az = m.G1
	Fn217(m, az+1375, f+16, aw+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G1
	at = m.G0
	O = 32
	e = at - O
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	au = m.G2
	ac = base.I64_extend_i32_u(au+O) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac | base.I64_extend_i32_u(e+12)
	av = m.G1
	Fn217(m, av+1375, e+16, as+520760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G1
	ap = m.G0
	N = 32
	d = ap - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	aq = m.G2
	ab = base.I64_extend_i32_u(aq+N) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab | base.I64_extend_i32_u(d+12)
	ar = m.G1
	Fn217(m, ar+1375, d+16, ao+520744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(b) <= uint32(l) {
		goto q
	}
	G = k & 255
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = q + l*9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(G) < uint32(I) {
		p = b
		goto i
	}
	if G == I {
		goto r
	}
	o = l
s:
	n = *(*int32)(unsafe.Add(a, uint32(q+o*9)+5))
	if n != 0 {
		goto t
	}
	Q = 0
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(H)+1)) = l4
	goto a
u:
	ak = m.G1
	al = m.G0
	L = 32
	c = al - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	am = m.G2
	aa = base.I64_extend_i32_u(am+L) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+12)
	an = m.G1
	Fn217(m, an+1375, c+16, ak+520792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(k&255) < uint32(K) {
		Q = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J)+1)) = l4
	goto a
t:
	if uint32(b) <= uint32(n) {
		goto u
	}
	J = q + n*9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(K) < uint32(k&255) {
		o = n
		goto s
	}
	goto v
d:
	U = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = U
	y = x + b*9
	*(*int32)(unsafe.Add(a, uint32(y)+5)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+1)) = l4
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(k)
	if uint32(b) < uint32(o) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x+o*9)+5)) = b
	goto a
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = aH
	goto d
n:
	w = S
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aG
	m.G0 = i + 16
	goto x
w:
	aI = m.G1
	aJ = m.G0
	V = 32
	g = aJ - V
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	aK = m.G2
	ae = base.I64_extend_i32_u(aK+V) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae | base.I64_extend_i32_u(g+12)
	aL = m.G1
	Fn217(m, aL+1375, g+16, aI+520808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = aU + p*9
	*(*int32)(unsafe.Add(a, uint32(C)+5)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+1)) = l4
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(k)
	if uint32(B) <= uint32(l2) {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+l2*20))) = p
	goto a
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aT
	goto b
j:
	A = X
	goto k
l:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aS
	m.G0 = j + 16
	goto y
}
func Fn2752(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var g, f, a, b, i, j, w, x, y, q, z, A, r, k, B, s int32
	var l, n, C, t, D, o, E, u, F, p, G, v, H, h, c, d int32
	g = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	if g == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(e, uint32(l1)))
	a = 0
f:
	b = a + 1
	i = int32(*(*uint8)(unsafe.Add(e, uint32(f+a))))
	j = base.I32_extend8_s(i)
	if j <= -1 {
		goto g
	}
	h = b
c:
	if uint32(h) < uint32(g) {
		a = h
		goto f
	}
	c = h
	d = h
a:
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(e, uint32(l0))) = f
	*(*int32)(unsafe.Add(e, uint32(l1)+4)) = g - d
	*(*int32)(unsafe.Add(e, uint32(l1))) = f + d
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = d - c
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = f + c
	return
e:
	*(*int32)(unsafe.Add(e, uint32(l0))) = 0
	return
g:
	w = m.G1
	x = int32(*(*uint8)(unsafe.Add(e, uint32(w+76402+i))))
	switch x + -2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = a
		d = b
		goto a
	}
b:
	p = a + 2
	G = m.G1
	if uint32(p) < uint32(g) {
		goto k
	}
	v = G + 39091
l:
	H = int32(*(*int8)(unsafe.Add(e, uint32(v))))
	if -64 <= H {
		c = a
		d = p
		goto a
	}
	h = a + 3
	goto c
d:
	n = a + 2
	C = m.G1
	if uint32(n) < uint32(g) {
		goto m
	}
	t = C + 39091
n:
	D = int32(*(*int8)(unsafe.Add(e, uint32(t))))
	if -65 < D {
		c = a
		d = n
		goto a
	}
	o = a + 3
	E = m.G1
	if uint32(o) < uint32(g) {
		goto o
	}
	u = E + 39091
p:
	F = int32(*(*int8)(unsafe.Add(e, uint32(u))))
	if -65 < F {
		c = a
		d = o
		goto a
	}
	h = a + 4
	goto c
q:
	if -113 < l {
		c = a
		d = b
		goto a
	}
	goto d
r:
	if 48 <= uint32((l+112)&255) {
		c = a
		d = b
		goto a
	}
	goto d
s:
	if 2 < uint32((j+15)&255) {
		c = a
		d = b
		goto a
	}
	if -64 <= l {
		c = a
		d = b
		goto a
	}
	goto d
t:
	if uint32((j+31)&255) < 12 {
		goto u
	}
	if j&-2 != -18 {
		c = a
		d = b
		goto a
	}
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
v:
	if -97 < k {
		c = a
		d = b
		goto a
	}
	goto b
w:
	if k&-32 != -96 {
		c = a
		d = b
		goto a
	}
	goto b
j:
	B = m.G1
	if uint32(b) < uint32(g) {
		goto x
	}
	s = B + 39091
y:
	l = int32(*(*int8)(unsafe.Add(e, uint32(s))))
	switch i + -240 {
	case 0:
		goto r
	default:
		goto s
	case 4:
		goto q
	}
i:
	A = m.G1
	if uint32(b) < uint32(g) {
		goto z
	}
	r = A + 39091
A:
	k = int32(*(*int8)(unsafe.Add(e, uint32(r))))
	switch i + -224 {
	case 0:
		goto w
	default:
		goto t
	case 13:
		goto v
	}
h:
	y = m.G1
	if uint32(b) < uint32(g) {
		goto B
	}
	q = y + 39091
C:
	z = int32(*(*int8)(unsafe.Add(e, uint32(q))))
	if -64 <= z {
		c = a
		d = b
		goto a
	}
	h = a + 2
	goto c
B:
	q = f + b
	goto C
z:
	r = f + b
	goto A
x:
	s = f + b
	goto y
u:
	if -64 <= k {
		c = a
		d = b
		goto a
	}
	goto b
m:
	t = f + n
	goto n
o:
	u = f + o
	goto p
k:
	v = f + p
	goto l
}
func Fn2781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, s, t, k, n, o, u, V, v, w, x, h, y, p, b int32
	var q, W, l, z, X, Y, A, c, Z, aa, ab, ac, B, d, ad, ae int32
	var C, af, ag, D, e, ah, ai, aj, ak, E, f, al, am, F, G, H int32
	var I, J, an, ao, r, K, j, L, N, O, ap, aq, P, Q, ar int32
	var R, S, T, U int64
	if 1280 <= uint32(l1) {
		goto d
	}
	g = int32(uint32(l1) >> 5)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if i == 0 {
		goto e
	}
	s = 2
	t = -4
	k = i + -1
	n = i<<(uint(s)%32) + l0 + t
	o = (i+g)<<(uint(s)%32) + l0 + t
f:
	if 40 < uint32(i) {
		goto g
	}
	u = g + k
	if 40 <= uint32(u) {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	v = -4
	w = -1
	x = k + w
	if x != w {
		k = x
		n = n + v
		o = o + v
		goto f
	}
e:
	h = l1 & 31
	if g == 0 {
		goto a
	}
	y = g << 2
	if y == 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), y)
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b = p + g
	if h != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
	return l0
b:
	G = g + 1
	if uint32(b) <= uint32(G) {
		goto c
	}
	if p&1 == 0 {
		goto j
	}
	r = b
k:
	if p == 2 {
		goto c
	}
	K = r
	j = r<<2 + l0 + -12
l:
	L = j + 8
	N = j + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(int32(uint32(O)>>(uint(l)%32))) | int64(ap<<(uint(h)%32)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(int32(uint32(aq)>>(uint(l)%32))) | int64(O<<(uint(h)%32)))
	P = K + -2
	if uint32(G) < uint32(P) {
		K = P
		j = j + -8
		goto l
	}
c:
	Q = l0 + g<<2
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = F
	return l0
g:
	aj = m.G1
	ak = m.G0
	E = 32
	f = ak - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	al = m.G2
	U = base.I64_extend_i32_u(al+E) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = U | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U | base.I64_extend_i32_u(f+12)
	am = m.G1
	Fn217(m, am+1375, f+16, aj+521932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = m.G1
	ag = m.G0
	D = 32
	e = ag - D
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	ah = m.G2
	T = base.I64_extend_i32_u(ah+D) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = T | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = T | base.I64_extend_i32_u(e+12)
	ai = m.G1
	Fn217(m, ai+1375, e+16, af+521932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G1
	Fn217(m, C+75476, 59, C+521932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G1
	ac = m.G0
	B = 32
	d = ac - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	ad = m.G2
	S = base.I64_extend_i32_u(ad+B) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S | base.I64_extend_i32_u(d+12)
	ae = m.G1
	Fn217(m, ae+1375, d+16, ab+521932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = b + -1
	if 39 < uint32(q) {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+q<<2)))
	l = 32 - h
	z = int32(uint32(W) >> (uint(l) % 32))
	if z == 0 {
		F = b
		goto b
	}
	if !(39 < uint32(b)) {
		*(*int32)(unsafe.Add(a, uint32(l0+b<<2))) = z
		F = b + 1
		goto b
	}
	X = m.G1
	Y = m.G0
	A = 32
	c = Y - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	Z = m.G2
	R = base.I64_extend_i32_u(Z+A) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R | base.I64_extend_i32_u(c+12)
	aa = m.G1
	Fn217(m, aa+1375, c+16, X+521932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = b + -1
	I = 2
	J = l0 + H<<(uint(I)%32)
	an = *(*int32)(unsafe.Add(a, uint32(l0+b<<(uint(I)%32)+-8)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(int32(uint32(an)>>(uint(l)%32))) | int64(ao<<(uint(h)%32)))
	r = H
	goto k
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, l, y, z, A, n, o, e, B, i, p, q, C, D, j int32
	var E, r, s, F, G, H, I, J, K, b, t, L, k, h, u, v int32
	var N, c, O, P, Q, R, S, T, U, V, W, X, f, Y, Z, w int32
	var g int32
	x = m.G0
	d = x - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, l)
	a = m.M
	if A == 0 {
		goto d
	}
	g = 1
a:
	m.G0 = d + 16
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = o
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch B {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(i) < 65 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	q = i
k:
	C = m.G1
	D = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, C+75505, 64)
	a = m.M
	if D == 0 {
		goto l
	}
	g = 1
	goto a
e:
	g = 0
	goto a
c:
	w = e + 12
	if w != o+n*12 {
		e = w
		goto g
	}
	goto e
h:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	if b != 0 {
		goto m
	}
	L = b | 48
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(L)
	f = 1
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, f)
	a = m.M
	if Z == 0 {
		goto c
	}
	g = 1
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, I)
	a = m.M
	if K == 0 {
		goto c
	}
	g = 1
	goto a
f:
	F = m.G1
	G = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, F+75505, r)
	a = m.M
	if G == 0 {
		goto c
	}
	g = 1
	goto a
j:
	if i == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = i
	s = E
	goto f
l:
	j = q + -64
	if 64 < uint32(j) {
		q = j
		goto k
	}
	r = j
	s = p
	goto f
m:
	k = int32(uint32((b+393206)&(b+524188)^(b+916504)&(b+514288)) >> 17)
	h = d + 8 + k
	u = 10
	v = base.I32_div_u_s(b, u)
	N = b - v*u | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(N)
	c = k + 1
	if k == 0 {
		f = c
		goto b
	}
	O = base.I32_rem_u_s(v, int32(10))
	P = O | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-1))) = uint8(P)
	if c == 2 {
		f = c
		goto b
	}
	Q = base.I32_div_u_s(b, int32(100))
	R = base.I32_rem_u_s(Q, int32(10))
	S = R | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-2))) = uint8(S)
	if c == 3 {
		f = c
		goto b
	}
	T = base.I32_div_u_s(b, int32(1000))
	U = base.I32_rem_u_s(T, int32(10))
	V = U | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-3))) = uint8(V)
	if c == 4 {
		f = c
		goto b
	}
	W = base.I32_div_u_s(b, int32(10000))
	X = W | 48
	*(*uint8)(unsafe.Add(a, uint32(h+-4))) = uint8(X)
	f = c
	goto b
}
func Fn2850(m *base.Module, l0 int32) {
	a := m.M
	var E, f, b, q, h, r, l, F, G, d, H, s, g, i, j, t int32
	var k, u, v, I, e, J, w, K, x, y, z, A, n, o, L, c int32
	var B, N, C, p int32
	var D int64
	_ = G
	E = m.G0
	f = E - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	if uint32(b) < 254 {
		h = b
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < 0 {
		goto g
	}
	h = q
f:
	r = 32 - base.I32_clz(h)
	l = int32(1) << (uint(r) % 32)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = base.B2i32(253 < uint32(b))
	if 253 < uint32(b) {
		goto h
	}
	d = b
i:
	if uint32(l) < uint32(d) {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = l0 + 4
	if 253 < uint32(b) {
		goto k
	}
	g = s
l:
	if 253 < uint32(b) {
		goto m
	}
	i = 253
n:
	if uint32(h) < 128 {
		goto o
	}
	if l == i {
		goto b
	}
	if 536870911 < uint32(h) {
		goto a
	}
	j = int32(4) << (uint(r) % 32)
	if 2147483644 < uint32(j) {
		goto a
	}
	if uint32(b) < 254 {
		goto p
	}
	if 1073741823 < uint32(b) {
		goto a
	}
	if 2147483645 <= uint32(i<<2) {
		goto a
	}
	t = m.Env.Realloc(m, g, j)
	a = m.M
	if t == 0 {
		goto c
	}
	p = t
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = f + 16
	return
q:
	C = d << 2
	if C == 0 {
		p = k
		goto d
	}
	base.MemoryCopy(m, k, g, C)
	p = k
	goto d
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = d << 2
	if z == y {
		goto s
	}
	base.MemoryCopy(m, s, g, z)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = d
	A = i << 2
	if 1073741823 < uint32(b) {
		goto e
	}
	if 2147483645 <= uint32(A) {
		goto e
	}
	m.Env.Free(m, g)
	a = m.M
	goto b
j:
	x = m.G1
	Fn217(m, x+202760, 65, x+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = m.G1
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 202154
	J = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(J+w)<<32 | base.I64_extend_i32_u(e)
	K = m.G1
	Fn217(m, K+3861, e+w, v+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = F
	goto i
k:
	g = H
	goto l
m:
	i = b
	goto n
o:
	if 254 <= uint32(b) {
		goto r
	}
	goto b
a:
	u = m.G1
	Fn217(m, u+202154, 35, u+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, j, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k = m.Env.Malloc(m, j)
	a = m.M
	if k != 0 {
		goto q
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = m.G1
	o = 8
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 523144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + o
	B = m.G2
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+o)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(B+o)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	N = m.G1
	Fn217(m, N+3518, c+16, n+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, l, H, I, q, au, av, r, s, t, J, u, K, L, v, N int32
	var w, e, x, aw, ax, O, c, b, ay, P, Q, az, aA, aB, aC, aD int32
	var aE, aF, R, S, f, aG, g, aH, T, aI, y, U, V, W, X, aJ int32
	var aK, z, aL, Y, Z, aM, aa, A, aN, aO, ab, d, aP, h, aQ, aR int32
	var ac, i, aS, ad, ae, n, af, aT, j, ag, ah, ai, B, aj, ak, aU int32
	var aV, C, aW, aX, k, al, am, an, D, ao, ap, aY, aZ, a0, aq, E int32
	var ar, a1, as, F, at, o, p int32
	_ = aS
	G = 1
	l = int32(uint32(l2&57344) >> 13)
	H = l + l3 + G
	if uint32(H) < uint32(l3) {
		goto d
	}
	if uint32(l5) < uint32(H) {
		goto d
	}
	I = 3
	q = l4 + l3*I
	au = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	r = au | av<<16
	s = q + I
	if l2&4096 != 0 {
		u = s
		K = l
		L = r
		goto e
	}
	if l != 0 {
		goto j
	}
	o = 0
	p = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
j:
	v = l1 + 4
	N = l1 + 72
	w = 1
	e = s
	x = 0
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c = aw<<8 | ax<<16 | O
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ay != 0 {
		goto l
	}
	P = 65535
m:
	if uint32(P) < uint32(c) {
		goto n
	}
	Q = int32(uint32(c) >> 6)
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(Q) < uint32(az) {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = aA + -1
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(h) < uint32(aR) {
		goto p
	}
	ac = b
q:
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	aS = base.B2i32(i&-256 == 55296)
	if i&-256 == 55296 {
		goto r
	}
	ad = 0
s:
	ae = ad | c
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(n) < 18 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af != n {
		C = af
		goto f
	}
	aT = m.G0
	j = aT - 16
	m.G0 = j
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(ag) < 18 {
		ai = ag
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah < 0 {
		goto v
	}
	ai = ah
u:
	Fn2870(m, j+8, l1, int32(1)<<(uint(32-base.I32_clz(ai))%32))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if B == -1 {
		goto w
	}
	if B != 0 {
		goto x
	}
	aj = m.G1
	Fn296(m, aj+202154, 17, aj+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2871(m, l1, u, u+K*3)
	a = m.M
	o = 0
	p = L
	goto b
d:
	t = 0
	J = 65533
	if l2&4096 == t {
		o = t
		p = J
		goto b
	}
	u = G
	K = t
	L = J
	goto e
y:
	o = F
	p = r
	goto b
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aD) <= uint32(c) {
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if aE != 0 {
		goto A
	}
	R = 1020
B:
	S = int32(uint32(c)>>14) + R
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(S) < uint32(f) {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aG + -1
a:
	h = d
	goto c
l:
	P = 4095
	goto m
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB+Q<<1))))
	h = O&63 + aC
	goto c
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = aP + -2
	goto c
g:
	d = ab + c&15
	goto a
D:
	A = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(g+z<<(uint(A)%32)))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g+Z<<(uint(A)%32)))))
	ab = aN<<(uint(Y<<(uint(A)%32)+2)%32)&196608 | aO
	goto g
E:
	aa = m.G1
	Fn296(m, aa+201183, 93, aa+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aF) <= uint32(c) {
		goto E
	}
	R = 64
	goto B
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(g+S<<1))))
	T = int32(uint32(c)>>9)&31 + aH
	if !(uint32(T) < uint32(f)) {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
		d = aI + -1
		goto a
	}
	y = int32(uint32(c) >> 4)
	U = y & 31
	V = int32(*(*int16)(unsafe.Add(a, uint32(g+T<<1))))
	W = V & 65535
	if V < 0 {
		goto F
	}
	X = U + W
	if uint32(X) < uint32(f) {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aJ + -1
	goto a
F:
	z = int32(uint32(U)>>3) | y&24 + W&32767
	if uint32(z) < uint32(f) {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aL + -1
	goto a
G:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(g+X<<1))))
	ab = aK
	goto g
H:
	Y = y & 7
	Z = Y + z + 1
	if uint32(Z) < uint32(f) {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = aM + -1
	goto a
p:
	ac = aQ + h<<2
	goto q
r:
	ad = i << 24
	goto s
h:
	if i&-256 == 55296 {
		goto I
	}
	as = w
J:
	if i == 2 {
		goto K
	}
	F = as
L:
	at = e + 3
	if at != s+l*3 {
		w = w + 1
		e = at
		x = F
		goto k
	}
	goto y
t:
	if n != 17 {
		aq = n
		E = N
		ar = v
		goto i
	}
	aX = m.G0
	k = aX - 16
	m.G0 = k
	al = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(al) < 18 {
		an = al
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am < 0 {
		goto N
	}
	an = am
M:
	Fn2870(m, k+8, l1, int32(1)<<(uint(32-base.I32_clz(an))%32))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if D == -1 {
		goto O
	}
	if D != 0 {
		goto P
	}
	ao = m.G1
	Fn296(m, ao+202154, 17, ao+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aW+C<<2))) = ae
	goto h
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = aV
	goto f
x:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn194(m, B, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = m.G1
	Fn191(m, ak+202154, 17, ak+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = j + 16
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(ar+aq<<2))) = ae
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
	goto h
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = aZ
	E = v
	ar = a0
	goto i
P:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn194(m, D, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ap = m.G1
	Fn191(m, ap+202154, 17, ap+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = k + 16
	goto R
I:
	as = x
	goto J
K:
	F = x
	goto L
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, i, b, j, aa, A, ab, k, B, q, C, D, r, E, ac int32
	var l, d, ad, ae, n, F, e, s, f, t, u, af, ag, G, H, v int32
	var I, o, ah, ai, J, p, K, aj, g, L, N, O, w, P, Q, ak int32
	var al, x, am, an, h, R, S, T, y, U, V, ao, ap, aq, z, W int32
	var X, ar, Y, as int32
	_ = aa
	Z = m.G0
	c = Z - 16
	m.G0 = c
	i = l0 + 72
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = 17
	aa = base.B2i32(uint32(j) < uint32(b))
	if uint32(j) < uint32(b) {
		goto g
	}
	A = j
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(b) {
		goto i
	}
	k = b
j:
	B = base.I32_div_u_s(l2-l1, int32(3))
	if uint32(B) <= uint32(A-k) {
		l = b
		goto b
	}
	q = k + B
	if uint32(q) < uint32(k) {
		goto c
	}
	C = 0
	D = q - base.B2i32(q != C)
	if D < C {
		goto c
	}
	Fn2870(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(D))%32))
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == -1 {
		goto k
	}
	if r != 0 {
		goto l
	}
c:
	E = m.G1
	Fn217(m, E+202154, 35, E+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, as, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = l0 + 4
	if 18 <= uint32(l) {
		goto m
	}
	n = 17
	F = d
	e = l
	s = i
n:
	if uint32(n) <= uint32(e) {
		v = l1
		I = e
		goto o
	}
	f = l1
	t = F + e<<2
	u = e
p:
	if f == l2 {
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	*(*int32)(unsafe.Add(a, uint32(t))) = af | ag<<16 | -16777216
	G = f + 3
	H = u + 1
	if n != H {
		f = G
		t = t + 4
		u = H
		goto p
	}
	v = G
	I = n
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	if v == l2 {
		goto a
	}
	o = v
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	J = ah | ai<<16 | -16777216
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(p) < 18 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != p {
		x = K
		goto d
	}
	aj = m.G0
	g = aj - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(L) < 18 {
		O = L
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N < 0 {
		goto u
	}
	O = N
t:
	Fn2870(m, g+8, l0, int32(1)<<(uint(32-base.I32_clz(O))%32))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == -1 {
		goto v
	}
	if w != 0 {
		goto w
	}
	P = m.G1
	Fn296(m, P+202154, 17, P+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = b
	goto h
i:
	k = ab
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	l = ac
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l
	F = ae
	e = ad
	s = d
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto a
e:
	Y = o + 3
	if Y != l2 {
		o = Y
		goto r
	}
	goto a
s:
	if p != 17 {
		z = i
		W = p
		X = d
		goto f
	}
	an = m.G0
	h = an - 16
	m.G0 = h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(R) < 18 {
		T = R
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S < 0 {
		goto y
	}
	T = S
x:
	Fn2870(m, h+8, l0, int32(1)<<(uint(32-base.I32_clz(T))%32))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y == -1 {
		goto z
	}
	if y != 0 {
		goto A
	}
	U = m.G1
	Fn296(m, U+202154, 17, U+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(am+x<<2))) = J
	goto e
B:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = al
	goto d
w:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn194(m, w, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = m.G1
	Fn191(m, Q+202154, 17, Q+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = g + 16
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(X+W<<2))) = J
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	goto e
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = d
	W = ap
	X = aq
	goto f
A:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn194(m, y, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	V = m.G1
	Fn191(m, V+202154, 17, V+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = h + 16
	goto C
}
func Fn2977(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, h, i, j, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto b
	}
	c = 3
c:
	switch c {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
		goto a
	}
	Fn1270(m, l0+4)
	a = m.M
a:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	Fn1271(m, l0+4)
	a = m.M
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, j)
	a = m.M
	return
d:
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, h)
	a = m.M
	return
b:
	c = b ^ -2147483648
	goto c
}
func Fn3005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, l, z, A, n, B, g, Y, C, D, Z, f, aa, E, ab int32
	var ac, F, ad, ae, af, ag, ah, c, h, ai, G, i, H, aj, I, J int32
	var ak, K, j, al, d, o, L, am, N, p, an, ao, ap, aq, ar, O int32
	var as, P, k, at, e, q, Q, au, R, r, av, aw, ax, ay, az, S int32
	var T, aA, s, t, u, U, V, W, v, w, x, y int32
	var aB, aC, aD int64
	X = m.G0
	b = X - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l != 0 {
		F = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = A
	B = z << 2
	g = 0
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y != 0 {
		goto l
	}
	C = B + -4
	if C != 0 {
		n = n + 4
		B = C
		g = g + 1
		goto k
	}
j:
	D = m.G1
	Z = m.G0
	f = Z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 203574
	aa = m.G2
	E = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(aa+E)<<32 | base.I64_extend_i32_u(f)
	ab = m.G1
	Fn217(m, ab+3861, f+E, D+524828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == -1 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
d:
	if F == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	if c == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ai + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	if c == 1 {
		goto f
	}
	i = h + 4
	H = c<<2 + -4
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	I = aj + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto a
	}
	J = H + -4
	if J == 0 {
		goto f
	}
	i = i + 4
	H = J
	goto o
l:
	ac = *(*int32)(unsafe.Add(a, uint32(A+g<<2)))
	F = base.B2i32(base.I32_ctz(ac)|g == 0)
	goto b
c:
	Fn3015(m, b, l1, 0, 1)
	a = m.M
	goto d
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
e:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == s {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto q
	}
	V = 1
r:
	v = U
	w = u
	x = t
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.G0 = b + 32
	return
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto e
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != as {
		S = h
		goto h
	}
	P = 16
	k = b + P
	at = m.G0
	e = at - P
	m.G0 = e
	q = 4
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = Q << 1
	if uint32(q) < uint32(R) {
		goto s
	}
	r = q
t:
	Fn2992(m, e+q, Q, au, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ak != 0 {
		goto i
	}
	K = 16
	j = b + K
	al = m.G0
	d = al - K
	m.G0 = d
	o = 4
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = L << 1
	if uint32(o) < uint32(N) {
		goto v
	}
	p = o
w:
	Fn2992(m, d+o, L, am, p)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 1 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	goto a
v:
	p = N
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	m.G0 = d + 16
	goto i
h:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(S+c<<2))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + T
	goto a
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = az
	goto h
s:
	r = R
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	m.G0 = e + 16
	goto y
p:
	if uint32(u) < 4 {
		v = 0
		w = u
		x = t
		y = s
		goto g
	}
	m.Env.Free(m, t)
	a = m.M
	W = 0
	v = W
	w = W
	x = 4
	y = s
	goto g
q:
	V = l
	goto r
}
func Fn3043(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, ap, c, v, aq, ar, C, as, k, at, e, w, D, E, l, au int32
	var F, G, n, H, I, J, K, L, x, h, o, av, N, O, P, f int32
	var y, Q, R, p, aw, S, T, q, U, V, W, X, Y, z, i, r int32
	var ax, Z, aa, ab, g, ac, ad, s, ay, az, aA, aB, aC, t, ae, aD int32
	var af, b, aE, ag, u, A, aF, d, ah, ai, aG, aj, ak, al, aH, j int32
	var aI, aJ, am, an, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, ao int64
	B = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	aq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.Env.PyEval_RestoreThread(m, ar)
	a = m.M
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))))
	if as == B {
		goto g
	}
	Fn186(m)
	a = m.M
g:
	k = m.G1
	at = m.G29
	e = k + 28668
	w = 28
	D = (k + 28671) & -4
	if D == e {
		G = 0
		goto h
	}
	E = D - e
	l = 0
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+l))))
	if au == 0 {
		O = l
		goto b
	}
	F = l + 1
	if E != F {
		l = F
		goto i
	}
	G = E
h:
	n = G
j:
	H = 16843008
	I = e + n
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(I+4)))
	L = -2139062144
	if (H-J|J)&(H-K|K)&L != L {
		h = n
		goto k
	}
	x = n + 8
	if uint32(x) <= 20 {
		n = x
		goto j
	}
	h = x
k:
	if w == h {
		goto c
	}
	o = 0
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+h+o))))
	if av == 0 {
		goto m
	}
	N = o + 1
	if w-h != N {
		o = N
		goto l
	}
c:
	P = m.G1
	Fn217(m, P+206558, 51, P+526692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = k + 34507
	y = 236
	Q = (k + 34510) & -4
	if Q == f {
		T = 0
		goto o
	}
	R = Q - f
	p = 0
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	if aw == 0 {
		aa = p
		goto d
	}
	S = p + 1
	if R != S {
		p = S
		goto p
	}
	T = R
o:
	q = T
q:
	U = 16843008
	V = f + q
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(V+4)))
	Y = -2139062144
	if (U-W|W)&(U-X|X)&Y != Y {
		i = q
		goto r
	}
	z = q + 8
	if uint32(z) <= 228 {
		q = z
		goto q
	}
	i = z
r:
	if y == i {
		goto e
	}
	r = 0
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+i+r))))
	if ax == 0 {
		goto t
	}
	Z = r + 1
	if y-i != Z {
		r = Z
		goto s
	}
e:
	ab = m.G1
	Fn217(m, ab+206558, 51, ab+526692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if O+1 != w {
		goto c
	}
	goto n
m:
	O = o + h
	goto b
u:
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
v:
	ad = m.Env.PyErr_NewExceptionWithDoc(m, e, f, g, int32(0))
	a = m.M
	if ad != 0 {
		goto w
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto x
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if aA == 2 {
		goto y
	}
	Fn187(m, c+79)
	a = m.M
y:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	if az == aC {
		goto z
	}
	t = c + 40
	ae = 0
	aD = m.G0
	af = 48
	b = aD - af
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ae)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aE)
	Fn3039(m, b+36, b+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aO
	m.G0 = b + af
A:
	ag = 40
	u = c + ag
	aP = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	A = m.G1
	aF = m.G0
	d = aF - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 204933
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A + 525636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ah = m.G2
	ao = 32
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ah+28)<<(uint(ao)%64) | base.I64_extend_i32_u(d+ai)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ah+ai)<<(uint(ao)%64) | base.I64_extend_i32_u(d)
	aG = m.G1
	Fn217(m, aG+3518, d+16, A+525780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if aa+1 != y {
		goto e
	}
	goto u
t:
	aa = r + i
	goto d
z:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	if j == 0 {
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if 0 < aJ {
		goto B
	}
	Fn224(m, j)
	a = m.M
a:
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad
	m.G0 = c + 80
	return 1
x:
	Fn189(m, c+40)
	a = m.M
	goto A
B:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, f, d, aa, g, b, h, e, u, i, v, l, n, j, w, c int32
	var k int32
	var ab, o, ac, p, ad, x, ae, q, af, ag, y, z, A, ah, B, C int64
	var D, E, F, G, ai, aj, ak, al, r, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, am, s, an, t, ao, Y int64
	_ = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto a
	}
	e = 0
b:
	u = l2 - e
	i = u & 7
	v = u & -8
	if uint32(v) <= uint32(e) {
		j = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = e
	r = aj
	H = ai
	I = ak
	J = al
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	L = K ^ I
	N = L + H
	O = J + r
	P = O ^ base.I64_rotl(r, int64(13))
	Q = N + P
	R = Q ^ base.I64_rotl(P, int64(17))
	S = N ^ base.I64_rotl(L, int64(16))
	T = 32
	U = S + base.I64_rotl(O, T)
	V = base.I64_rotl(S, int64(21)) ^ U
	W = base.I64_rotl(Q, T)
	X = U ^ K
	n = l + 8
	if uint32(n) < uint32(v) {
		l = n
		r = R
		H = W
		I = V
		J = X
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	j = n
c:
	w = 4
	if uint32(w) <= uint32(i) {
		goto e
	}
	c = 0
	s = 0
f:
	if uint32(i) <= uint32(c|1) {
		k = c
		t = s
		goto g
	}
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j+c))))
	k = c | 2
	t = an<<(uint(base.I64_extend_i32_u(c<<3))%64) | s
g:
	if uint32(i) <= uint32(k) {
		Y = t
		goto h
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(k+j)))))
	Y = ao<<(uint(base.I64_extend_i32_u(k<<3))%64) | t
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	return
a:
	d = 8 - f
	aa = base.B2i32(uint32(l2) < uint32(d))
	if uint32(l2) < uint32(d) {
		goto i
	}
	g = d
j:
	if 4 <= uint32(g) {
		goto k
	}
	b = 0
	o = 0
l:
	if uint32(g) <= uint32(b|1) {
		h = b
		p = o
		goto m
	}
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	h = b | 2
	p = ac<<(uint(base.I64_extend_i32_u(b<<3))%64) | o
m:
	if uint32(g) <= uint32(h) {
		x = p
		goto n
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	x = ad<<(uint(base.I64_extend_i32_u(h<<3))%64) | p
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = ae | x<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
	if uint32(l2) < uint32(d) {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	y = ag ^ q
	z = af + y
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = A + ah
	C = base.I64_rotl(A, int64(13)) ^ B
	D = z + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D ^ base.I64_rotl(C, int64(17))
	E = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(D, E)
	F = z ^ base.I64_rotl(y, int64(16))
	G = F + base.I64_rotl(B, E)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F, int64(21)) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G ^ q
	e = d
	goto b
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	o = ab
	goto l
i:
	g = l2
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + l2
	return
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1+j))))
	c = w
	s = am
	goto f
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, p, c, d, t, g, j, e, u, h, q, v, i, k, f int32
	var w, l, n, o, r, x int32
	var y, z, A, B int64
	s = m.G0
	b = s - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.T0[p].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if y^2375203474875045480|(z^3458144129655688005) == 0 {
		goto d
	}
	m.T0[p].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(A^-5046843186896832932|(B^2648505749699871217) == 0) == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto f
	}
	k = 1
a:
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	w = m.G1
	l = f
	n = w + 525860
b:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == o {
		goto h
	}
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x == 0 {
		goto i
	}
	m.Env.Free(m, l1)
	a = m.M
i:
	m.G0 = b + 16
	return
g:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2748(m, 8, 4)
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
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = m.Env.Malloc(m, c)
	a = m.M
	if i == 0 {
		goto j
	}
	if c == 0 {
		k = i
		goto a
	}
	base.MemoryCopy(m, i, v, c)
	k = i
	goto a
e:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 205066
	l = h
	n = q + 525844
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto n
	}
	j = 1
c:
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	u = m.G1
	l = e
	n = u + 525860
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = m.Env.Malloc(m, d)
	a = m.M
	if g == 0 {
		goto m
	}
	if d == 0 {
		j = g
		goto c
	}
	base.MemoryCopy(m, g, t, d)
	j = g
	goto c
}
func Fn3098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, J, K, L, w, l, n, x, y, o, e, g, h, N, b, i int32
	var O, P, f, z, Q, c, R, A, B, j, p, q, r, S, s, T int32
	var U, d, t, C, V, D, u, W, X, Y, Z, aa, E, F int32
	var G, ab, H, I, k int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = G
	y = J
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = v + -1
	*(*int64)(unsafe.Add(a, uint32(l1))) = (k + -1) & k
	o = 0
	e = y + (o-int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3))*28
	g = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	h = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if i == o {
		goto f
	}
	O = m.G2
	if h|g != 0 {
		goto a
	}
	j = i
	p = o
	q = O + 353
	r = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(e+-20)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != T {
		goto c
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	t = 4
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = C << 1
	if uint32(t) < uint32(D) {
		goto g
	}
	u = t
h:
	Fn3040(m, d+t, C, V, u, 4, 8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W != 1 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, X, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = K
	l = L
j:
	n = w + -224
	ab = *(*int64)(unsafe.Add(a, uint32(l)))
	x = l + 8
	H = -9187201950435737472
	I = ab & H
	if I == H {
		w = n
		l = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	k = I ^ -9187201950435737472
	y = n
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	A = m.G2
	if i != 0 {
		goto l
	}
	B = 0
m:
	j = f
	p = 2
	q = B
	r = A + 356
	goto b
n:
	z = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 213
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 205861
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 526204
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f != 0 {
		goto k
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if h == 0 {
		goto o
	}
	P = m.G2
	if g != 0 {
		goto a
	}
	j = h
	p = 1
	q = 0
	r = P + 354
	goto b
o:
	if g == 0 {
		goto n
	}
	goto a
l:
	B = A + 355
	goto m
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = aa + s<<3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + F
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	return
g:
	u = D
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	m.G0 = d + 16
	goto c
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, B, f, j, C, k, d, l, n, D, o, e, p, q, E int32
	var r, F, G, g, s, H, I, t, J, c, K, u, L, v, N, w int32
	var x, O, P, h, Q, y, i, z int32
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if f <= -1 {
		goto c
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))))
	if C == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	if l1 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		goto f
	}
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, b+8, l0, l1)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch F {
	case 0:
		w = r
		goto g
	default:
	case 2:
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto j
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
b:
	w = -1
g:
	x = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = O + -1
	m.G0 = b + 48
	return w
k:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	h = P - 16
	m.G0 = h
	if f != -1 {
		goto m
	}
	Q = m.G2
	y = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(Q+y)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+y, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto n
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	goto a
f:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 204839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l + 525764
	goto a
n:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 204861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p + 525764
	goto a
h:
	v = b + 8
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3058(m, v, r, N)
	a = m.M
	Fn3036(m, v)
	a = m.M
	goto b
i:
	t = m.G1
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 205295
	K = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(K+u)<<32 | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3861, c+u, t+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, s, H, I)
	a = m.M
	goto b
m:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, o, p, ay, x, az, aA, aB, aC, y, z, g, A, B, h, C int64
	var d, D, E, i, F, G, H, I, j, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, q, ae, af int64
	var k, ag, r, aD int64
	var aE, ah, b, ai, aj, aF, aG, e, c, ak, f, al, am, s, t, an int32
	var u, aH, l, ao, ap, aI, aq, n, ar, as, aJ, at, aK, v, au, av int32
	var aw, ax int32
	_ = aG
	w = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aE = m.G0
	ah = 80
	b = aE - ah
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	ai = 8
	aj = b + ai
	Fn1342(m, aj, b+76, 4)
	a = m.M
	Fn1342(m, aj, l1+ai, l2)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + ah
	y = aA | az<<56
	z = aB ^ y
	g = 16
	A = z + aC
	B = base.I64_rotl(z, g) ^ A
	h = 21
	C = x + ay
	d = 32
	D = B + base.I64_rotl(C, d)
	E = base.I64_rotl(B, h) ^ D
	i = 13
	F = base.I64_rotl(x, i) ^ C
	G = A + F
	H = E + (base.I64_rotl(G, d) ^ 255)
	I = base.I64_rotl(E, g) ^ H
	j = 17
	J = G ^ base.I64_rotl(F, j)
	K = D ^ y + J
	L = I + base.I64_rotl(K, d)
	N = base.I64_rotl(I, h) ^ L
	O = K ^ base.I64_rotl(J, i)
	P = O + H
	Q = N + base.I64_rotl(P, d)
	R = base.I64_rotl(N, g) ^ Q
	S = P ^ base.I64_rotl(O, j)
	T = S + L
	U = R + base.I64_rotl(T, d)
	V = base.I64_rotl(R, h) ^ U
	W = base.I64_rotl(S, i) ^ T
	X = W + Q
	Y = V + base.I64_rotl(X, d)
	Z = base.I64_rotl(W, j) ^ X
	aa = base.I64_rotl(Z, i) ^ (Z + U)
	ab = aa + Y
	ac = base.I64_rotl(base.I64_rotl(V, g)^Y, h) ^ base.I64_rotl(aa, j) ^ base.I64_rotl(ab, d) ^ ab
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF != 0 {
		goto d
	}
	aG = Fn3137(m, l0, l0+16)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = int64(uint64(ac) >> 25)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 0
	f = e & base.I32_wrap_i64(ac)
	al = ak
	am = ak
	s = 0
e:
	q = *(*int64)(unsafe.Add(a, uint32(c+f)))
	ae = q ^ ad&127*72340172838076673
	af = (ae ^ -1) & (ae + -72340172838076673) & -9187201950435737472
	if af == 0 {
		goto b
	}
	k = af
f:
	t = c + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3)+f)&e)*12
	an = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	u = *(*int32)(unsafe.Add(a, uint32(t+-12)))
	if l1 == u {
		goto c
	}
	if l2 != an {
		goto c
	}
	aH = m.Env.Memcmp(m, l1+8, u+8, l2)
	a = m.M
	if aH != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(t+-4))) = l3
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + -1
	if ax == 1 {
		Fn1416(m, l1, l2)
		a = m.M
		return
	}
h:
	return
b:
	r = q & -9187201950435737472
	if al == 1 {
		l = s
		goto i
	}
	if r == 0 {
		goto j
	}
	l = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(r)))>>3) + f) & e
i:
	if r&(q<<1) != 0 {
		goto k
	}
	au = 1
	av = l
l:
	aw = am + 8
	f = (aw + f) & e
	al = au
	am = aw
	s = av
	goto e
a:
	ag = (k + -1) & k
	if ag != 0 {
		k = ag
		goto f
	}
	goto b
c:
	if l1 != u {
		goto a
	}
	if l2 == an {
		goto g
	}
	goto a
j:
	au = 0
	av = s
	goto l
k:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c+l))))
	if ao < 0 {
		aq = ao
		n = l
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	ap = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aD&-9187201950435737472))) >> 3)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+ap))))
	aq = aI
	n = ap
m:
	ar = base.I32_wrap_i64(ad) & 127
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(ar)
	as = -8
	*(*uint8)(unsafe.Add(a, uint32(c+(n+as)&e+8))) = uint8(ar)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ - aq&at
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK + at
	v = c + (0-n)*12
	*(*int32)(unsafe.Add(a, uint32(v+-12))) = l1
	*(*int32)(unsafe.Add(a, uint32(v+as))) = l2
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = l3
	goto h
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, r, D, E, d, k, F, G, e, l, s, f, n, o int32
	var g, H, p, q, t, u, v, I, w, h, i, j, x, y, z, J int32
	var c, K int32
	var A int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(r) <= uint32(l4) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(D+l4))))
	if E <= -65 {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 64
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = m.G2
	y = 32
	A = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(x+y)<<(uint(A)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(x+358)<<(uint(A)%64) | base.I64_extend_i32_u(b+36)
	z = m.G1
	J = m.G0
	c = J - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 1606
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 526796
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
j:
	if uint32(l4) < uint32(d) {
		goto k
	}
	if l4 != d {
		goto d
	}
	h = l2
	i = l3
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	if l4 == r {
		goto i
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = l + -1
	if uint32(d) < uint32(s) {
		goto j
	}
	f = l
	n = l2
	o = l3
	g = l4
l:
	if uint32(d) <= uint32(g) {
		goto m
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(k+g))))
	if -65 < H {
		h = n
		i = o
		goto b
	}
n:
	p = 0
	if f == p {
		j = p
		goto a
	}
	q = f + -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if uint32(f) < uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn3186(m, b+48, l5, l6, b+8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto o
	}
	if u != 1 {
		j = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = q
	n = t
	o = v
	g = v
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	j = 2
	goto a
m:
	if g == d {
		h = n
		i = o
		goto b
	}
	goto n
d:
	w = 0
	if l == w {
		j = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	goto f
k:
	I = int32(*(*int8)(unsafe.Add(a, uint32(k+l4))))
	if -65 < I {
		h = l2
		i = l3
		goto b
	}
	goto d
	goto d
}
func Fn3229(m *base.Module, l0 int32) {
	a := m.M
	var b, B, e, l, n, g, o, p, C, D, h, E, F, G, H, I int32
	var c, i, q, J, K, L, N, r, s, d, j, t, O, u, P, v int32
	var f, w, x, k, y, z, Q, A, R int32
	Fn3281(m, l0)
	a = m.M
	b = l0 + 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch B {
	case 0:
		goto d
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
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		goto o
	}
	g = l
	o = n
p:
	Fn3229(m, g)
	a = m.M
	p = o + -1
	if p != 0 {
		g = g + 8
		o = p
		goto p
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 0 {
		goto q
	}
	m.Env.Free(m, l)
	a = m.M
q:
	m.Env.Free(m, e)
	a = m.M
	return
a:
	m.Env.Free(m, c)
	a = m.M
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(c+A)))
	m.Env.Free(m, R)
	a = m.M
	goto a
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x == 0 {
		goto r
	}
	k = w
	y = x
s:
	Fn3229(m, k)
	a = m.M
	z = y + -1
	if z != 0 {
		k = k + 8
		y = z
		goto s
	}
r:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		goto t
	}
	m.Env.Free(m, w)
	a = m.M
t:
	m.Env.Free(m, f)
	a = m.M
	return
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 0 {
		goto u
	}
	t = 1
v:
	switch t {
	case 0:
		goto b
	case 1:
		goto w
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 0 {
		goto b
	}
	u = 8
x:
	P = *(*int32)(unsafe.Add(a, uint32(d+u)))
	m.Env.Free(m, P)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn3229(m, v)
	a = m.M
	m.Env.Free(m, v)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+36))
	Fn3229(m, s)
	a = m.M
	m.Env.Free(m, s)
	a = m.M
	m.Env.Free(m, r)
	a = m.M
	return
k:
	Fn3282(m, b)
	a = m.M
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, N)
	a = m.M
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i < 0 {
		goto y
	}
	q = 2
z:
	switch q {
	case 0:
		goto a
	case 1:
		goto A
	default:
	}
	if i == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.Env.Free(m, J)
	a = m.M
B:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto a
	}
	A = 16
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, I)
	a = m.M
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, H)
	a = m.M
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, G)
	a = m.M
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.Env.Free(m, F)
	a = m.M
C:
	m.Env.Free(m, h)
	a = m.M
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, D)
	a = m.M
	return
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 0 {
		goto a
	}
	A = 8
	goto c
y:
	q = i ^ -2147483648
	goto z
w:
	if j == 0 {
		goto b
	}
	u = 4
	goto x
u:
	t = j ^ -2147483648
	goto v
}
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var P, r, b, g, Q, c, s, R, t, i, u, v, S, j, T, U int32
	var V, W, w, x, y, X, z, A, Y, B, Z, e, k, l, C, h int32
	var D, E, aa, F, n, o, ab, p, G, ac, ad, ae, H, f, af, ag int32
	var ah, q, ai, d, I, J, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, K int64
	var L, N, O int64
	P = m.G0
	r = 64
	b = P - r
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = m.G0
	c = Q - r
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(s) <= uint32(g) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	t = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	if t != 0 {
		goto f
	}
	Fn3257(m, c, l1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == -2 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = u
a:
	m.G0 = c + 64
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == -2 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
b:
	m.G0 = b + 64
	return
i:
	W = m.G1
	Fn234(m, g, v, W+528712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	goto a
e:
	V = m.G1
	Fn234(m, g, s, V+528696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(v) <= uint32(g) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(S+g<<2))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if j != T {
		goto j
	}
	Fn3179(m, l1+328)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = j + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	*(*int32)(unsafe.Add(a, uint32(U+j<<2))) = g
	goto a
h:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	K = base.I64_extend_i32_u(w)<<43 | l4 | ay<<42
	y = l1 + 396
	X = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	A = z + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	e = Z
	k = 0
	l = l3
c:
	if k&1 == 0 {
		goto k
	}
	if uint32(e) < uint32(A) {
		goto l
	}
	C = e
m:
	h = e
n:
	if C == h {
		goto d
	}
	if h == 256 {
		goto o
	}
	D = h + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	if l&255 == E {
		h = D
		goto n
	}
	F = h + 0
	n = E
	o = D
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+F))))
	p = int32(int64(l2<<(uint(X)%32)) + int64(ab))
	if uint32(B) <= uint32(p) {
		goto q
	}
	G = Y + p<<3
	L = *(*int64)(unsafe.Add(a, uint32(G)))
	if 8796093022208 <= uint64(L) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = K
	e = o
	k = 1
	l = n
	goto c
o:
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	q = m.G1
	ai = m.G0
	d = ai - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 475994
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 527484
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	I = m.G2
	O = 32
	J = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(I+28)<<(uint(O)%64) | base.I64_extend_i32_u(d+J)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(I+J)<<(uint(O)%64) | base.I64_extend_i32_u(d)
	aj = m.G1
	Fn217(m, aj+3518, d+16, q+533596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ad = m.G1
	ae = m.G0
	H = 32
	f = ae - H
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	af = m.G2
	N = base.I64_extend_i32_u(af+H) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N | base.I64_extend_i32_u(f+12)
	ag = m.G1
	Fn217(m, ag+1375, f+16, ad+530568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 22
	*(*int32)(unsafe.Add(a, uint32(l0))) = 46
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac + 206973
	goto b
r:
	if L == K {
		e = o
		k = 1
		l = n
		goto c
	}
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto b
k:
	if uint32(z) < uint32(e) {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
	F = e
	n = aa
	o = e + 1
	goto p
l:
	C = A
	goto m
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, d, v, w, r, h, Y, Z, aa, x, y, z, e, ab int32
	var i, ac, ad, A, B, ae, af, C, j, ag, D, ah, ai, k, s, aj int32
	var E, F, G, ak, H, l, al, am, I, J, K, f, an, n, ao, ap int32
	var L, N, aq, ar, O, o, as, P, at, au, p, t, av, Q, R, S int32
	var aw, T, U, q, ax, ay, g, az, u, aA, V, aB, c, aC int32
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if X == 2 {
		goto k
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if Y&1 == d {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+354)))
	if Z != 1 {
		x = d
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+355)))
	x = aa
m:
	y = Fn3188(m, l0, l1, l2, b+8)
	a = m.M
	if y != 0 {
		g = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z&x&1 == 0 {
		E = z
		goto n
	}
	e = b + 8
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = i
p:
	if uint32(A) <= uint32(j) {
		goto q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if ag <= -65 {
		goto h
	}
c:
	k = 0
d:
	s = k
r:
	if s != 0 {
		g = s
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = aj
n:
	if E != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) <= uint32(F) {
		goto a
	}
	G = w + F
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ak != 0 {
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + H
	u = 0
i:
	m.G0 = b + 48
	return u
s:
	aA = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(aA+369)<<32 | base.I64_extend_i32_u(b+44)
	V = m.G1
	aB = m.G0
	c = aB - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 3000
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V + 534108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(az) {
		goto s
	}
	m.Env.Free(m, g)
	a = m.M
	u = 1
	goto i
k:
	ax = m.G1
	ay = m.G1
	Fn296(m, ay+76355, 43, ax+531320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	goto i
l:
	l = v
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+354)))
	if al != 1 {
		I = 0
		goto u
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+355)))
	I = am
u:
	J = Fn3188(m, l0, l1, l2, b+8)
	a = m.M
	if J != 0 {
		g = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K&I&1 == 0 {
		Q = K
		goto v
	}
	f = b + 8
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao != 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = n
x:
	if uint32(L) <= uint32(o) {
		goto y
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(ap+o))))
	if as <= -65 {
		goto f
	}
e:
	p = 0
g:
	t = p
z:
	if t != 0 {
		g = t
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = av
v:
	if Q != 1 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) <= uint32(R) {
		q = l
		goto j
	}
	S = w + R
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aw != 0 {
		q = l
		goto j
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	U = l + T
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U
	q = U
j:
	if q != r {
		l = q
		goto t
	}
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(B) <= uint32(i) {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = int32(*(*int8)(unsafe.Add(a, uint32(ae+i))))
	if !(af <= -65) {
		k = 0
		goto d
	}
B:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	s = C
	goto r
A:
	if i == B {
		k = 0
		goto d
	}
	goto B
h:
	D = Fn3188(m, l0, l1, l2, e)
	a = m.M
	if D != 0 {
		k = D
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah != 1 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = ai
	goto p
q:
	if j == A {
		goto c
	}
	goto h
w:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(N) <= uint32(n) {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(aq+n))))
	if !(ar <= -65) {
		p = 0
		goto g
	}
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	t = O
	goto z
C:
	if n == N {
		p = 0
		goto g
	}
	goto D
f:
	P = Fn3188(m, l0, l1, l2, f)
	a = m.M
	if P != 0 {
		p = P
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at != 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = au
	goto x
y:
	if o == L {
		goto e
	}
	goto f
	goto f
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, c, n, ag, ah, h, ai, d, C, aj, ak, D, p, E, q, F int32
	var G, al, H, r, i, am, e, I, an, ao, J, s, K, t, L, N int32
	var ap, u, j, v, O, k, aq, f, P, ar, as, Q, w, R, x, S int32
	var T, l, U, V, at, g, W, au, av, X, y, Y, z, Z, aa, ab int32
	var ac, ad, A, aw, B, ax, b, ay, az, aA, aB, aC int32
	var o, ae int64
	af = m.G0
	c = af - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if ag != 1 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	if ah != 0 {
		goto g
	}
f:
	h = c + 20
	ai = m.G0
	d = ai - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+354)))
	if aj != 1 {
		D = 0
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+355)))
	D = ak
h:
	Fn3159(m, d, l1, l2, l3, l4, l5)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
b:
	m.G0 = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G != 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
a:
	m.G0 = c + 32
	return
g:
	al = *(*int32)(unsafe.Add(a, uint32(n)+324))
	H = *(*int32)(unsafe.Add(a, uint32(al)+16))
	r = H << 1
	if uint32(l5) < uint32(r) {
		goto k
	}
	i = c + 20
	am = m.G0
	e = am - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+354)))
	if an != 1 {
		J = 0
		goto l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+355)))
	J = ao
l:
	Fn3159(m, e, l1, l2, l3, l4, l5)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
c:
	m.G0 = e + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N != 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto a
i:
	if E != 1 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn3158(m, h, l3, p, q, q, d)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto a
r:
	ad = 0
	A = 2
	aw = m.G1
	B = aw + 530024
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if uint32(A) < uint32(l5) {
		goto s
	}
	ay = m.G2
	o = base.I64_extend_i32_u(ay+32) << 32
	if uint32(ad) <= uint32(l5) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	az = m.G1
	Fn217(m, az+1206, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto a
k:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if ap == 1 {
		goto v
	}
	u = H << 3
	j = m.Env.Malloc(m, u)
	a = m.M
	if j == 0 {
		goto u
	}
	v = u + -4
	if v == 0 {
		goto w
	}
	base.MemoryFill(m, j, int32(0), v)
w:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(v+j))) = O
	k = c + 20
	aq = m.G0
	f = aq - 16
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+354)))
	if ar != 1 {
		Q = O
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+355)))
	Q = as
x:
	Fn3159(m, f, l1, l2, l3, j, r)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 2 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
d:
	m.G0 = f + 16
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
A:
	m.Env.Free(m, j)
	a = m.M
	goto a
m:
	if K != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn3158(m, i, l3, s, t, t, e)
	a = m.M
	goto c
z:
	ac = l5 << 2
	if ac == 0 {
		goto D
	}
	base.MemoryCopy(m, l4, j, ac)
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	l = c + 20
	U = c + 12
	V = 2
	at = m.G0
	g = at - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W)+354)))
	if au != 1 {
		X = 0
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(W)+355)))
	X = av
E:
	Fn3159(m, g, l1, l2, l3, U, V)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
e:
	m.G0 = g + 16
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa == 2 {
		goto q
	}
	if 3 <= uint32(l5) {
		goto r
	}
	ab = l5 << 2
	if ab == 0 {
		goto G
	}
	base.MemoryCopy(m, l4, c+12, ab)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	goto a
y:
	if R != 1 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q&1 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	Fn3158(m, k, l3, w, x, x, f)
	a = m.M
	goto d
F:
	if Y != 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X&1 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn3158(m, l, l3, y, z, z, g)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	aC = m.G1
	Fn217(m, aC+1881, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	aA = m.G2
	ae = base.I64_extend_i32_u(aA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	aB = m.G1
	Fn217(m, aB+1881, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, au, b, av, aw, ax, ay, az, aA, g, l, j, O, P, Q, R int32
	var aB, aC, S, aD, aE, aF, aG, T, U, n, aH, aI, aJ, aK, aL, o int32
	var k, aM, c, V, h, W, aN, X, Y, aO, p, q, Z, aP, aQ, r int32
	var aa, aR, aS, s, t, aT, ab, aU, u, ac, aV, aW, aX, v, w, aY int32
	var ad, aZ, x, ae, a0, a1, y, af, a2, a3, a4, a5, a6, z, a7, d int32
	var ag, i, ah, a8, ai, aj, a9, A, B, ak, ba, bb, C, al, bc, bd int32
	var D, E, be, am, bf, F, an, bg, bh, bi, G, H, bj, ao, bk, I int32
	var ap, bl, bm, J, e, f, aq, K, ar, bn, bo, bp, bq, br, as int32
	var L, bs, bt, bu, bv, at, bw int64
	N = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, av+76401, 1)
	a = m.M
	g = N
	l = aA
	j = N
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	L = 0
	m.Env.X__ashlti3(m, b, int64(1), L, g&127)
	a = m.M
	O = aw + int32(uint32(g&128)>>3)
	bs = *(*int64)(unsafe.Add(a, uint32(O)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	bu = *(*int64)(unsafe.Add(a, uint32(O+8)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	at = bs&bt | bu&bv
	P = base.B2i32(at != L)
	Q = P | j
	R = P | l
	if base.B2i32(at == L) == 0 {
		goto e
	}
	e = R
	f = Q
a:
	aq = 255
	K = g&aq + 1
	if K&aq == K {
		g = K
		l = e
		j = f
		goto d
	}
	ar = 1
	if e&ar != 0 {
		as = ar
		goto f
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+208778, 1)
	a = m.M
	as = br
f:
	m.G0 = b + 64
	return as
e:
	if l&1 != 0 {
		e = R
		f = Q
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aB&128 != 0 {
		goto g
	}
	if j&1 == 0 {
		goto h
	}
	aC = m.G1
	S = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, aD, aC+208740, 2)
	a = m.M
	if aG != 0 {
		e = S
		f = S
		goto a
	}
h:
	z = b + 31
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag&33554432 != 0 {
		goto i
	}
	if ag&67108864 != 0 {
		goto j
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(i) < 10 {
		A = 3
		B = i
		goto k
	}
	ah = 1
	a8 = m.G1
	ai = 100
	aj = base.I32_div_u_s(i, ai)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+489912+(i-aj*ai)&255<<(uint(ah)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(a9)
	A = ah
	B = aj
k:
	if i == 0 {
		goto l
	}
	if B == 0 {
		C = A
		goto m
	}
l:
	ak = A + -1
	ba = m.G1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+489912+B<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ak))) = uint8(bb)
	C = ak
m:
	al = 1
	bc = Fn789(m, l1, al, al, 0, d+11+C, C^3)
	a = m.M
	J = bc
b:
	m.G0 = d + 16
	e = J
	f = 1
	goto a
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j&1 != 0 {
		goto n
	}
	n = 1
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, U, aH+209068, n)
	a = m.M
	if aJ != 0 {
		e = n
		f = n
		goto a
	}
n:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 521948
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	o = b + 31
	k = b + 48
	aM = m.G0
	c = aM - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if V&33554432 != 0 {
		goto o
	}
	if V&67108864 != 0 {
		goto p
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(h) < 10 {
		p = 3
		q = h
		goto q
	}
	W = 1
	aN = m.G1
	X = 100
	Y = base.I32_div_u_s(h, X)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+489912+(h-Y*X)&255<<(uint(W)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aO)
	p = W
	q = Y
q:
	if h == 0 {
		goto r
	}
	if q == 0 {
		r = p
		goto s
	}
r:
	Z = p + -1
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+489912+q<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Z))) = uint8(aQ)
	r = Z
s:
	aa = 1
	aR = Fn789(m, k, aa, aa, 0, c+11+r, r^3)
	a = m.M
	y = aR
c:
	m.G0 = c + 16
	if y != 0 {
		af = 1
		e = af
		f = af
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+75299, 2)
	a = m.M
	e = a6
	f = 1
	goto a
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	v = 3
	w = aX
t:
	aY = m.G1
	ad = 15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+86023+w&ad))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+v+-2))) = uint8(aZ)
	x = v + -1
	ae = int32(uint32(w)>>4) & ad
	if ae != 0 {
		v = x
		w = ae
		goto t
	}
	a0 = m.G1
	a1 = Fn789(m, k, 1, a0+476457, 2, c+14+x+-1, 3-x)
	a = m.M
	y = a1
	goto c
o:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = 3
	t = aS
u:
	aT = m.G1
	ab = 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+477204+t&ab))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+s+-2))) = uint8(aU)
	u = s + -1
	ac = int32(uint32(t)>>4) & ab
	if ac != 0 {
		s = u
		t = ac
		goto u
	}
	aV = m.G1
	aW = Fn789(m, k, 1, aV+476457, 2, c+9+u+-1, 3-u)
	a = m.M
	y = aW
	goto c
j:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	G = 3
	H = bi
v:
	bj = m.G1
	ao = 15
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+86023+H&ao))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+G+-2))) = uint8(bk)
	I = G + -1
	ap = int32(uint32(H)>>4) & ao
	if ap != 0 {
		G = I
		H = ap
		goto v
	}
	bl = m.G1
	bm = Fn789(m, l1, 1, bl+476457, 2, d+14+I+-1, 3-I)
	a = m.M
	J = bm
	goto b
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	D = 3
	E = bd
w:
	be = m.G1
	am = 15
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+477204+E&am))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+D+-2))) = uint8(bf)
	F = D + -1
	an = int32(uint32(E)>>4) & am
	if an != 0 {
		D = F
		E = an
		goto w
	}
	bg = m.G1
	bh = Fn789(m, l1, 1, bg+476457, 2, d+9+F+-1, 3-F)
	a = m.M
	J = bh
	goto b
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, d, z, A, B, aa, C, ab, p, b, q, D, E, F, ac int32
	var h, ad, G, ae, H, j, r, k, I, af, g, s, J, K, ag, L int32
	var N, t, u, ah, ai, aj, ak, al, am, l, n, v, w, O, P, x int32
	var Q, o, y, an, i, ao, R, S, T, U, V, W, X, ap, e, aq int32
	var Y, ar, f, as int32
	var at int64
	Z = m.G0
	c = Z - 16
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = 12
	A = l2 * z
	B = A + -12
	aa = base.I32_div_u_s(B, z)
	C = d + aa<<1
	if uint32(C) < uint32(d) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = B
	b = C
	q = l1 + 12
f:
	if p == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+8)))
	E = D + b
	if uint32(D) <= uint32(E) {
		p = p + -12
		b = E
		q = q + 12
		goto f
	}
e:
	F = m.G1
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 211029
	ad = m.G2
	G = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ad+G)<<32 | base.I64_extend_i32_u(h)
	ae = m.G1
	Fn217(m, ae+3861, h+G, F+534492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return
h:
	Y = m.G1
	ar = m.G0
	f = ar - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y + 211082
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y + 534476
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = m.G1
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X + 211082
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X + 534476
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	W = m.G1
	Fn217(m, W+202154, 35, W+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
g:
	if b <= -1 {
		goto k
	}
	if b != 0 {
		goto l
	}
	j = 1
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto n
	}
	k = c + 4
	I = 1
	af = m.G0
	g = af - 16
	m.G0 = g
	s = d + 0
	if uint32(d) <= uint32(s) {
		goto o
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = m.Env.Malloc(m, b)
	a = m.M
	if H == 0 {
		goto j
	}
	j = H
	goto m
a:
	O = w + d
	P = b - O
	if l2 == 1 {
		V = P
		goto p
	}
	x = v + O
	Q = A + -12
	o = l1 + 20
	y = P
q:
	if uint32(y) <= 1 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = 8236
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ao)
	R = y + -2
	if uint32(R) < uint32(i) {
		goto h
	}
	S = x + 2
	if i == 0 {
		goto r
	}
	base.MemoryCopy(m, S, an, i)
r:
	T = R - i
	U = Q + -12
	if U != 0 {
		x = S + i
		Q = U
		o = o + 12
		y = T
		goto q
	}
	V = T
p:
	at = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - V
	goto b
c:
	if d == 0 {
		v = l
		w = n
		goto a
	}
	base.MemoryCopy(m, l+n, ab, d)
	v = l
	w = n
	goto a
n:
	if d == 0 {
		v = j
		w = r
		goto a
	}
	l = j
	n = r
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = al
	n = am
	goto c
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = 8
	N = K << 1
	if uint32(s) < uint32(N) {
		goto t
	}
	t = s
u:
	if uint32(t) < uint32(L) {
		goto v
	}
	u = t
w:
	Fn3157(m, g+4, K, ag, u, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah != 1 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = N
	goto u
v:
	u = L
	goto w
x:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	m.G0 = g + 16
	goto s
}
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, d, r, e, z, s, A, t, B, C, D, E, F int32
	var G, H, I, J, u, K, L, f, v, N, O, P, Q, R, S, w int32
	var aa, p, ab, b, ac, ad, ae, af, ag, ah, ai, g, h, x, T, i int32
	var U, y, V, c, W, X, j int32
	var q, Y, Z int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	k = 0
	if uint32(l5) <= uint32(l4) {
		j = k
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = l2 + l4
	r = l5 - l4
	if 3 < uint32(r) {
		goto g
	}
	e = d
	z = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == s {
		c = e
		goto a
	}
	if o == s {
		c = e
		goto a
	}
	if n == s {
		c = e
		goto a
	}
	A = z + -1
	if A != 0 {
		e = e + 1
		z = A
		goto h
	}
	j = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return
a:
	W = c - d + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + X
	j = X
	goto b
e:
	i = d
	U = r
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l == y {
		c = i
		goto a
	}
	if o == y {
		c = i
		goto a
	}
	if n == y {
		c = i
		goto a
	}
	V = U + -1
	if V != 0 {
		i = i + 1
		U = V
		goto i
	}
	j = k
	goto b
f:
	goto e
c:
	if uint32(u) <= uint32(g) {
		j = k
		goto b
	}
	h = g
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == x {
		c = h
		goto a
	}
	if o == x {
		c = h
		goto a
	}
	if n == x {
		c = h
		goto a
	}
	T = h + 1
	if T != u {
		h = T
		goto j
	}
	j = k
	goto b
d:
	aa = m.G1
	p = aa + 533564
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	ac = m.G2
	q = base.I64_extend_i32_u(ac+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1206, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	B = o * 16843009
	C = t ^ B
	D = -2139062144
	if (16843008-C|C)&D != D {
		goto f
	}
	E = n * 16843009
	F = t ^ E
	G = -2139062144
	if (16843008-F|F)&G != G {
		goto f
	}
	H = l * 16843009
	I = t ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto e
	}
	u = l2 + l5
	K = 4 - d&3
	L = d + K
	if l5+-4 < K+l4 {
		g = L
		goto c
	}
	f = L
n:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	N = v ^ B
	O = -2139062144
	if (16843008-N|N)&O != O {
		g = f
		goto c
	}
	P = v ^ E
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = f
		goto c
	}
	R = v ^ H
	S = -2139062144
	if (16843008-R|R)&S != S {
		g = f
		goto c
	}
	w = f + 4
	if uint32(w) <= uint32(u+-4) {
		f = w
		goto n
	}
	g = w
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	ai = m.G1
	Fn217(m, ai+1881, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ag = m.G2
	Z = base.I64_extend_i32_u(ag+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	ah = m.G1
	Fn217(m, ah+1881, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ae = m.G2
	Y = base.I64_extend_i32_u(ae+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	af = m.G1
	Fn217(m, af+1824, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, e, K, q, f, L, c, k, r, N, s, l, O, P, Q int32
	var R, t, u, S, T, U, v, w, V, n, W, X, x, g, y, Y int32
	var Z, z, aa, ab, A, ac, ad, ae, af, B, C, D, h, E, ag, ah int32
	var F, ai, i, aj, d, o, G, ak, H, p, al, am, an, ao, ap, j int32
	var I int32
	var aq, ar int64
	J = m.G0
	b = J - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != K {
		goto a
	}
	q = 16
	f = l1 + q
	L = m.G0
	c = L - q
	m.G0 = c
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = r << 1
	if uint32(k) < uint32(s) {
		goto e
	}
	l = k
f:
	Fn3157(m, c+k, r, N, l, 4, 16)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, P, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = 1
	u = e + t
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(S+e<<4))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != t {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(U+u<<4) <= uint32(v) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
h:
	m.G0 = b + 32
	return
e:
	l = s
	goto f
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	m.G0 = c + 16
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	n = V + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(n)
	if n&65535 == n {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3545(m, b, b+12, X)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = x
	y = w
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.Env.Free(m, Z)
	a = m.M
k:
	z = y + -1
	if z != 0 {
		g = g + 20
		y = z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa == 0 {
		goto l
	}
	m.Env.Free(m, x)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if B == C {
		goto m
	}
	h = D
	E = B
n:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.Env.Free(m, ah)
	a = m.M
o:
	F = E + -1
	if F != 0 {
		h = h + 16
		E = F
		goto n
	}
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ai != 0 {
		j = D
		goto d
	}
	i = l2 + 20
	aj = m.G0
	d = aj - 16
	m.G0 = d
	o = 4
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = G << 1
	if uint32(o) < uint32(H) {
		goto p
	}
	p = o
q:
	Fn3157(m, d+o, G, ak, p, 4, 16)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(A)
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3545(m, b, b+12, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad == A {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, ae)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = af
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	goto c
d:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(j))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 1
	goto h
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = ap
	goto d
p:
	p = H
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	m.G0 = d + 16
	goto t
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, w, x, e, j, R, y, z, A, S, B, T, C, U, V int32
	var k, W, D, i, X, c, l, E, Y, F, n, Z, aa, ab, ac, ad int32
	var o, ae, p, G, q, H, r, af, f, I, ag, J, ah, ai, K, s int32
	var h, aj, ak, d, t, L, al, N, u, am, an, ao, ap, aq, v, O int32
	var ar, g, as, P, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	Q = m.G0
	b = Q - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l2 + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(x) {
		H = w
		r = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = w
	z = j
g:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	B = S + A<<4
	au = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(C)
	if T&1 == C {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != W {
		goto c
	}
	D = 16
	i = b + D
	X = m.G0
	c = X - D
	m.G0 = c
	l = 4
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = E << 1
	if uint32(l) < uint32(F) {
		goto h
	}
	n = l
i:
	Fn3157(m, c+l, E, Y, n, 4, 8)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aa, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = m.G1
	ar = m.G0
	g = ar - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 207885
	as = m.G2
	P = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(as+P)<<32 | base.I64_extend_i32_u(g)
	at = m.G1
	Fn217(m, at+3861, g+P, O+530712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 80
	return
a:
	if r == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = af + r<<4
	I = f + -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	if ag&1 == J {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+-2))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+-3))))
	K = f + -8
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	h = f + -16
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != aj {
		goto f
	}
	ak = m.G0
	d = ak - 16
	m.G0 = d
	t = 4
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = L << 1
	if uint32(t) < uint32(N) {
		goto l
	}
	u = t
m:
	Fn3157(m, d+t, L, al, u, 4, 8)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am != 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = p
	r = q
	goto a
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn3547(m, b+16, R, e, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == -2 {
		goto p
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = ad + k<<3
	*(*uint8)(unsafe.Add(a, uint32(o)+5)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + 1
	goto b
h:
	n = F
	goto i
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	m.G0 = c + 16
	goto c
p:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(x) < uint32(q) {
		y = p
		z = q
		goto g
	}
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(K))) = s + 1
	aq = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	v = aq + s<<3
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	goto e
l:
	u = N
	goto m
n:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	m.G0 = d + 16
	goto f
}
func Fn3607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, h, y, i, l, c, j, f, n, z, o, p, A, B, q int32
	var C, D, E, F, G, d, r, g, s, t, H, I, J, K, L, N int32
	var O, P, e, u, k, Q, R, v int32
	var w int64
	x = m.G0
	b = x - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, y+476492, l)
	a = m.M
	if h != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = z & 8388608
		w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				G = Fn3608(m, i, l1)
				a = m.M
				d = G
			} else {
				p = 1
				A = m.G1
				B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, A+209068, p)
				a = m.M
				if B != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
					C = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 521948
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					D = Fn3608(m, i, b+16)
					a = m.M
					if D != 0 {
						d = q
					} else {
						E = m.G1
						F = Fn840(m, b, E+75299, 2)
						a = m.M
						d = F
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			r = 12
			g = i + r
			s = h*r + -12
			t = d
			for {
				if t&1 == 0 {
					if o == 0 {
						N = m.G1
						O = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, N+208740, 2)
						a = m.M
						if O != 0 {
							e = 1
						} else {
							P = Fn3608(m, g, l1)
							a = m.M
							e = P
						}
					} else {
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
						I = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 521948
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn3608(m, g, b+16)
						a = m.M
						if J == 0 {
							K = m.G1
							L = Fn840(m, b, K+75299, 2)
							a = m.M
							e = L
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				u = s + -12
				if u != 0 {
					g = g + 12
					s = u
					t = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		v = 1
	} else {
		Q = m.G1
		R = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, Q+476493, 1)
		a = m.M
		v = R
	}
	m.G0 = b + 32
	return v
}
func Fn3608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, i, x, l, c, j, f, n, y, o, p, z, A, q int32
	var B, C, D, E, F, d, g, r, s, G, H, I, J, K, L, N int32
	var O, e, t, k, P, Q, u int32
	var v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = m.G1
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, x+476492, l)
	a = m.M
	if h != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = y & 8388608
		v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				F = Fn3609(m, i, l1)
				a = m.M
				d = F
			} else {
				p = 1
				z = m.G1
				A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, z+209068, p)
				a = m.M
				if A != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
					B = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 521948
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					C = Fn3609(m, i, b+16)
					a = m.M
					if C != 0 {
						d = q
					} else {
						D = m.G1
						E = Fn840(m, b, D+75299, 2)
						a = m.M
						d = E
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			g = i + 8
			r = h<<3 + -8
			s = d
			for {
				if s&1 == 0 {
					if o == 0 {
						L = m.G1
						N = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, L+208740, 2)
						a = m.M
						if N != 0 {
							e = 1
						} else {
							O = Fn3609(m, g, l1)
							a = m.M
							e = O
						}
					} else {
						G = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(G)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
						H = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn3609(m, g, b+16)
						a = m.M
						if I == 0 {
							J = m.G1
							K = Fn840(m, b, J+75299, 2)
							a = m.M
							e = K
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				t = r + -8
				if t != 0 {
					g = g + 8
					r = t
					s = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		u = 1
	} else {
		P = m.G1
		Q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, P+476493, 1)
		a = m.M
		u = Q
	}
	m.G0 = b + 32
	return u
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, x, i, l, c, j, f, n, y, o, p, z, A, q int32
	var B, C, D, E, F, d, g, r, s, G, H, I, J, K, L, N int32
	var O, e, t, k, P, Q, u int32
	var v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, x+476492, l)
	a = m.M
	if h != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		o = y & 8388608
		v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		if n != 0 {
			d = l
		} else {
			if o == 0 {
				F = Fn3730(m, i, l1)
				a = m.M
				d = F
			} else {
				p = 1
				z = m.G1
				A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, z+209068, p)
				a = m.M
				if A != 0 {
					d = p
				} else {
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
					B = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 521948
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					C = Fn3730(m, i, b+16)
					a = m.M
					if C != 0 {
						d = q
					} else {
						D = m.G1
						E = Fn840(m, b, D+75299, 2)
						a = m.M
						d = E
					}
				}
			}
		}
		if h == 1 {
			k = d
		} else {
			g = i + 8
			r = h<<3 + -8
			s = d
			for {
				if s&1 == 0 {
					if o == 0 {
						L = m.G1
						N = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, L+208740, 2)
						a = m.M
						if N != 0 {
							e = 1
						} else {
							O = Fn3730(m, g, l1)
							a = m.M
							e = O
						}
					} else {
						G = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(G)
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
						H = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 521948
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn3730(m, g, b+16)
						a = m.M
						if I == 0 {
							J = m.G1
							K = Fn840(m, b, J+75299, 2)
							a = m.M
							e = K
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				t = r + -8
				if t != 0 {
					g = g + 8
					r = t
					s = e
					continue
				}
				break
				break
			}
			k = e
		}
	} else {
		k = n
	}
	if k != 0 {
		u = 1
	} else {
		P = m.G1
		Q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, P+476493, 1)
		a = m.M
		u = Q
	}
	m.G0 = b + 32
	return u
}
func Fn3816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, W, j, d, D, E, F, k, l, G, f, H, e, h, n, X int32
	var x, I, o, p, Y, y, J, K, L, q, N, O, Z, P, aa, r int32
	var Q, z, A, g, s, ab, B, t, i, b, ac, R, u, S, ad, ae int32
	var af, T, U, V, C, v, w int32
	c = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if W == c {
		goto g
	}
	v = c
	w = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(D) < uint32(d) {
		u = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(E) {
		u = c
		goto b
	}
	F = l1 + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(F+k+-1))))
	G = l * 16843009
	f = E
	H = c
h:
	e = j + f
	h = d - f
	if 7 < uint32(h) {
		goto i
	}
	if d == f {
		t = H
		goto c
	}
	n = 0
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	if X == l {
		i = n
		goto d
	}
	x = n + 1
	if h != x {
		n = x
		goto j
	}
	t = x
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	u = t
b:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(S)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if ad != S {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = ae
	C = af
l:
	v = j + C
	w = V - C
	goto a
m:
	u = i
	goto b
d:
	b = f + i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	if uint32(b) < uint32(k) {
		goto e
	}
	if uint32(D) < uint32(b) {
		goto e
	}
	ac = m.Env.Memcmp(m, j+(b-k), F, k)
	a = m.M
	if ac != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	v = j + R
	w = b - R
	goto a
n:
	i = s + g
	goto d
i:
	I = (e + 3) & -4
	if I == e {
		goto o
	}
	o = I - e
	p = 0
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if Y == l {
		i = p
		goto d
	}
	y = p + 1
	if o != y {
		p = y
		goto p
	}
	J = h + -8
	if uint32(J) < uint32(o) {
		A = y
		g = o
		goto f
	}
	K = o
	L = J
q:
	q = K
r:
	N = 16843008
	O = e + q
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Z ^ G
	aa = *(*int32)(unsafe.Add(a, uint32(O+4)))
	r = aa ^ G
	Q = -2139062144
	if (N-P|P)&(N-r|r)&Q != Q {
		A = r
		g = q
		goto f
	}
	z = q + 8
	if uint32(z) <= uint32(L) {
		q = z
		goto r
	}
	A = r
	g = z
f:
	if h == g {
		t = A
		goto c
	}
	s = 0
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+g+s))))
	if ab == l {
		goto n
	}
	B = s + 1
	if d-g-f != B {
		s = B
		goto s
	}
	t = B
	goto c
o:
	K = 0
	L = h + -8
	goto q
e:
	if uint32(b) <= uint32(d) {
		f = b
		H = i
		goto h
	}
	goto m
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if T == U {
		v = c
		w = u
		goto a
	}
	V = T
	C = U
	goto l
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, i, s, t, af, D, E, u, v, ag, F, h, w, G, H, I int32
	var J, x, y, ah, j, ai, k, aj, b, ak, al, am, an, ao, ap, aq int32
	var K, z, A, ar, l, L, f, d, N, O, g, P, Q, as, n, at int32
	var au, av, B, R, S, T, U, C, V, W, aw, X, Y, Z, aa, o int32
	var ax, p, ay, c, az, aA, aB, aC, aD, aE, aF int32
	var q, ab, ac, r, ad, ae int64
	if uint32(l2) < uint32(l3) {
		goto e
	}
	e = 0
	if l3 == e {
		d = e
		goto a
	}
	i = l1 + l3
	if 3 < uint32(l3) {
		goto f
	}
	s = i
g:
	if uint32(s) <= uint32(l1) {
		d = e
		goto a
	}
	t = s + -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af != 10 {
		s = t
		goto g
	}
	l = t
b:
	L = l - l1
	f = L + 1
	if uint32(l2) <= uint32(L) {
		goto h
	}
	d = f
a:
	if uint32(l1+d) <= uint32(l1) {
		aa = 1
		goto i
	}
	N = 3
	O = d & N
	if uint32(d+-1) < uint32(N) {
		T = l1
		U = 0
		goto j
	}
	g = l1
	P = d & -4
	Q = 0
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = 10
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	B = Q + base.B2i32(as == n) + base.B2i32(at == n) + base.B2i32(au == n) + base.B2i32(av == n)
	R = g + 4
	S = P + -4
	if S != 0 {
		g = R
		P = S
		Q = B
		goto k
	}
	if O == 0 {
		Z = B
		goto l
	}
	T = R
	U = B
j:
	C = T
	V = U
	W = O
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	X = V + base.B2i32(aw == 10)
	Y = W + -1
	if Y != 0 {
		C = C + 1
		V = X
		W = Y
		goto m
	}
	Z = X
l:
	aa = Z + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3 - d
	return
h:
	o = 0
	ax = m.G1
	p = ax + 594828
	ay = m.G0
	c = ay - 32
	m.G0 = c
	if uint32(l2) < uint32(o) {
		goto n
	}
	if uint32(l2) < uint32(f) {
		goto o
	}
	az = m.G2
	r = base.I64_extend_i32_u(az+32) << 32
	if uint32(o) <= uint32(f) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+8)
	aA = m.G1
	Fn217(m, aA+1206, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = K
q:
	if uint32(z) <= uint32(l1) {
		d = e
		goto a
	}
	A = z + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ar != 10 {
		z = A
		goto q
	}
	l = A
	goto b
e:
	j = 0
	ai = m.G1
	k = ai + 594844
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if uint32(l2) < uint32(j) {
		goto r
	}
	if uint32(l2) < uint32(l3) {
		goto s
	}
	ak = m.G2
	q = base.I64_extend_i32_u(ak+32) << 32
	if uint32(j) <= uint32(l3) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	al = m.G1
	Fn217(m, al+1206, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	E = -2139062144
	if (16843008-(D^168430090)|D)&E == E {
		goto u
	}
	u = i
v:
	if uint32(u) <= uint32(l1) {
		d = e
		goto a
	}
	v = u + -1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag != 10 {
		u = v
		goto v
	}
	l = v
	goto b
u:
	F = l3 - i&3
	if uint32(l3) < 9 {
		goto w
	}
	h = F
x:
	if h < 8 {
		goto d
	}
	w = l1 + h
	G = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	H = -2139062144
	if (16843008-(G^168430090)|G)&H != H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	J = -2139062144
	if (16843008-(I^168430090)|I)&J == J {
		h = h + -8
		goto x
	}
	K = w
	goto c
d:
	K = l1 + h
	goto c
w:
	x = l1 + F
y:
	if uint32(x) <= uint32(l1) {
		d = e
		goto a
	}
	y = x + -1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 10 {
		x = y
		goto y
	}
	l = y
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	aq = m.G1
	Fn217(m, aq+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ao = m.G2
	ac = base.I64_extend_i32_u(ao+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	ap = m.G1
	Fn217(m, ap+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	am = m.G2
	ab = base.I64_extend_i32_u(am+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	an = m.G1
	Fn217(m, an+1824, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+8)
	aF = m.G1
	Fn217(m, aF+1881, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	aD = m.G2
	ae = base.I64_extend_i32_u(aD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	aE = m.G1
	Fn217(m, aE+1881, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	aB = m.G2
	ad = base.I64_extend_i32_u(aB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	aC = m.G1
	Fn217(m, aC+1824, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, h, u, j, au, b, N, av, c, O, aw, P, Q, v, R, w int32
	var ax, ay, az, aA, k, r, aB, S, aC, aD, T, aE, x, U, aF, y int32
	var V, aG, z, A, aH, d, W, aI, X, Y, B, Z, C, aJ, aK, aL int32
	var aM, aN, i, l, s, t, aa, aO, e, aP, D, aQ, aR, f, ab, aS int32
	var ac, ad, E, ae, F, aT, aU, aV, aW, aX, af, G, aY, ag, aZ, a0 int32
	var ah, n, a1, a2, a3, a4, a5, a6, ai, H, aj, ak, a7, I, o, al int32
	var J, a8, am, a9, g, an, ba, ao, ap, K, aq, L, bb, bc, bd, be int32
	var ar, bf, bg, as, p, bh, bi, bj, bk, bl, bm, q int32
	_ = aP
	at = m.G0
	h = at - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != b {
		goto d
	}
	N = 1
	av = m.G0
	c = av - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = O << (uint(N) % 32)
	Q = N + b
	if uint32(Q) < uint32(P) {
		goto h
	}
	v = Q
i:
	R = 8
	if uint32(R) < uint32(v) {
		goto j
	}
	w = R
k:
	Fn3821(m, c+4, O, aw, w)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ax != 1 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ay, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 101
	*(*uint8)(unsafe.Add(a, uint32(r+b))) = uint8(aB)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(S) <= uint32(j) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+j))))
	switch aD + -43 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
m:
	T = 43
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == k {
		z = j
		A = T
		goto b
	}
	i = j
	l = r
	s = T
c:
	t = b + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*uint8)(unsafe.Add(a, uint32(l+k))) = uint8(s)
	if uint32(S) <= uint32(i) {
		goto p
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + aa
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*int8)(unsafe.Add(a, uint32(aO+i))))
	aP = base.B2i32(-1 < e)
	if -1 < e {
		goto q
	}
	D = 2
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(D) <= uint32(aQ-t) {
		af = l
		goto e
	}
	aR = m.G0
	f = aR - 16
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = ab << 1
	ad = D + t
	if uint32(ad) < uint32(ac) {
		goto s
	}
	E = ad
t:
	ae = 8
	if uint32(ae) < uint32(E) {
		goto u
	}
	F = ae
v:
	Fn3821(m, f+4, ab, aS, F)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 1 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
h:
	v = P
	goto i
j:
	w = v
	goto k
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA
	m.G0 = c + 16
	goto x
b:
	aH = m.G0
	d = aH - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = W << 1
	Y = b + 2
	if uint32(Y) < uint32(X) {
		goto y
	}
	B = Y
z:
	Z = 8
	if uint32(Z) < uint32(B) {
		goto A
	}
	C = Z
B:
	Fn3821(m, d+4, W, aI, C)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ != 1 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	V = 45
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != k {
		i = y
		l = r
		s = V
		goto c
	}
	z = y
	A = V
	goto b
n:
	x = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	U = 43
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == k {
		z = x
		A = U
		goto b
	}
	i = x
	l = r
	s = U
	goto c
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	l = aN
	s = A
	goto c
y:
	B = X
	goto z
A:
	C = B
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM
	m.G0 = d + 16
	goto D
a:
	m.G0 = h + 16
	return q
f:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 13
	bg = m.G0
	as = 16
	p = bg - as
	m.G0 = p
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn3824(m, p+8, bh, bi, bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = Fn3822(m, h+4, bk, bl)
	a = m.M
	m.G0 = p + as
	q = bm
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(e)
	ai = b + 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	if 9 < uint32((e+-48)&255) {
		goto f
	}
	H = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ak) <= uint32(aj) {
		q = H
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = aj
	o = ai
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a7+I))))
	if 9 < uint32((al+-48)&255) {
		q = H
		goto a
	}
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != a8 {
		goto g
	}
	am = 1
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an << (uint(am) % 32)
	ap = am + o
	if uint32(ap) < uint32(ao) {
		goto G
	}
	K = ap
H:
	aq = 8
	if uint32(aq) < uint32(K) {
		goto I
	}
	L = aq
J:
	Fn3821(m, g+4, an, ba, L)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb != 1 {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	a0 = m.G0
	ah = 16
	n = a0 - ah
	m.G0 = n
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn3824(m, n+8, a1, a2, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = Fn3822(m, h+4, a4, a5)
	a = m.M
	m.G0 = n + ah
	q = a6
	goto a
e:
	G = af + t
	if -1 < e {
		goto E
	}
	aY = e & 191
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 4
	ag = 192
	aZ = int32(uint32(e&ag)>>6) | ag
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aZ)
	goto f
q:
	D = aa
	goto r
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = aX
	goto e
s:
	E = ac
	goto t
u:
	F = E
	goto v
w:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	m.G0 = f + 16
	goto L
g:
	ar = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bf+o))) = uint8(al)
	if ak != J {
		I = J
		o = ar
		goto F
	}
	q = H
	goto a
G:
	K = ao
	goto H
I:
	L = K
	goto J
K:
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	m.G0 = g + 16
	goto g
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, c, k, p, D, q, r, E, F, G, g, d, h, e, s int32
	var H, I, t, u, l, J, K, L, N, O, P, n, v, Q, i, R int32
	var b, S, T, U, V, W, X, Y, w, Z, x, aa, o int32
	var j, y, z, A, B int64
	f = l1
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto d
	}
	k = f&63 | -128
	p = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(k)
	D = p | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(D)
	g = 2
a:
	d = g
	h = c + 4
f:
	e = m.Env.Write(m, int32(2), h, d)
	a = m.M
	if e != -1 {
		goto g
	}
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	I = m.G45
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	if H == s+595508 {
		goto h
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))) = u + 595508
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if N != 0 {
		n = d
		v = h
		goto b
	}
	w = c + 8
i:
	A = *(*int64)(unsafe.Add(a, uint32(w)))
	B = 255
	if A&B != B {
		goto j
	}
	o = 0
c:
	m.G0 = c + 16
	return o
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	g = 1
	goto a
e:
	q = int32(uint32(f) >> 12)
	r = p&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(k)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(r)
		E = q | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(E)
		g = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(r)
	F = q&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(F)
	G = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	g = 4
	goto a
k:
	Q = m.G1
	i = Q + 596008
	R = m.G0
	b = R - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto l
	}
	if uint32(d) < uint32(d) {
		goto m
	}
	S = m.G2
	j = base.I64_extend_i32_u(S+32) << 32
	if uint32(e) <= uint32(d) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	T = m.G1
	Fn217(m, T+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = 0
	goto c
b:
	if n != 0 {
		d = n
		h = v
		goto f
	}
	goto o
g:
	O = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	P = m.G1
	if e == 0 {
		w = P + 595808
		goto i
	}
	if uint32(d) < uint32(e) {
		goto k
	}
	n = d - e
	v = h + e
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Y = m.G1
	Fn217(m, Y+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	W = m.G2
	z = base.I64_extend_i32_u(W+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	U = m.G2
	y = base.I64_extend_i32_u(U+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	V = m.G1
	Fn217(m, V+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 3 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[aa].(func(*base.Module, int32))(m, x)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	o = 1
	goto c
}
func Fn3906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, H, f, I, o, g, c, d, v, J, K, w, x, p, L int32
	var N, O, P, Q, R, y, h, S, T, i, U, V, W, X, Y, j int32
	var Z, b, aa, ab, ac, ad, ae, af, ag, z, q, r, ah, A, k, s int32
	var ai, B, aj, C, ak, l int32
	var n, D, E, t, F, u int64
	G = m.G0
	e = G - 16
	m.G0 = e
	if l2&1 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if I != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	o = int32(uint32(l2) >> 1)
	if o == 0 {
		A = o
		goto c
	}
	g = l1
	c = o
g:
	d = m.Env.Write(m, int32(2), g, c)
	a = m.M
	if d != -1 {
		goto h
	}
	v = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	K = m.G45
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == v+595508 {
		goto i
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40]))) = x + 595508
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if P != 0 {
		y = g
		h = c
		goto d
	}
	z = e + 8
j:
	t = *(*int64)(unsafe.Add(a, uint32(z)))
	F = t & 4294967040
	q = base.I32_wrap_i64(int64(uint64(t) >> 32))
	r = base.I32_wrap_i64(t)
	if r&255 != 0 {
		k = r
		u = F
		s = q
		goto a
	}
	if q != 8 {
		k = r
		u = F
		s = q
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah + 1
	l = 0
b:
	m.G0 = e + 16
	return l
a:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai + 1
	B = 255
	if k&B != B {
		goto k
	}
	l = 0
	goto b
c:
	k = 255
	u = 0
	s = A
	goto a
l:
	Y = m.G1
	j = Y + 596008
	Z = m.G0
	b = Z - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto m
	}
	if uint32(c) < uint32(c) {
		goto n
	}
	aa = m.G2
	n = base.I64_extend_i32_u(aa+32) << 32
	if uint32(d) <= uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G1
	X = Fn306(m, l0, W+595328, l1, l2)
	a = m.M
	l = X
	goto b
f:
	S = m.G1
	T = m.G0
	i = T - 16
	m.G0 = i
	U = m.G2
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(U+69)<<32 | base.I64_extend_i32_u(i+15)
	V = m.G1
	Fn217(m, V+3861, i, S+595992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h == 0 {
		A = h
		goto c
	}
	g = y
	c = h
	goto g
h:
	Q = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	R = m.G1
	if d == 0 {
		z = R + 595808
		goto j
	}
	if uint32(c) < uint32(d) {
		goto l
	}
	y = g + d
	h = c - d
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	ag = m.G1
	Fn217(m, ag+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ae = m.G2
	E = base.I64_extend_i32_u(ae+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	af = m.G1
	Fn217(m, af+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ac = m.G2
	D = base.I64_extend_i32_u(ac+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1824, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 3 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[ak].(func(*base.Module, int32))(m, C)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(s)<<32 | u | base.I64_extend_i32_u(k)&255
	l = 1
	goto b
}
func Fn3934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, A, b, t, j, c, u, k, v, B, w, o, x, C, y int32
	var z, D, e, l, E, F, p, h, G, q, i, H, I, J, K, r int32
	var s, L, N, f, g int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == d {
		A = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
		return
	}
	b = n - d
	t = l1 + 8
	j = n
	c = d
e:
	u = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if -1 < base.I32_extend8_s(k) {
		e = u
		l = k
		goto b
	}
	v = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = B & 63
	o = k & 31
	if 223 < uint32(k) {
		goto f
	}
	e = v
	l = o<<6 | w
b:
	switch l + -9 {
	case 0, 1, 4:
		goto g
	default:
	case 26:
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 0 {
		goto j
	}
	r = j
	s = e
k:
	if s != r {
		j = r
		c = s
		goto e
	}
	f = b
	g = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	return
c:
	N = m.G1
	Fn2785(m, d, b, 0, h, N+597016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G1
	Fn2785(m, d, b, 0, i, L+597032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = c + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	y = w<<6 | C&63
	if !(240 <= uint32(k)) {
		e = x
		l = y | o<<12
		goto b
	}
	z = c + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	e = z
	l = y<<6 | D&63 | o<<18&1835008
	goto b
j:
	I = m.G2
	Fn3920(m, t, I+435, l, e, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = J
	s = K
	goto k
l:
	q = 1
	i = b + (j ^ -1) + e
	if i != 0 {
		goto m
	}
	f = 0
	g = q
	goto a
g:
	p = 0
	h = b + (j ^ -1) + e
	if h != 0 {
		goto n
	}
	f = 0
	g = p
	goto a
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 0 {
		goto l
	}
	goto i
n:
	if uint32(h) < uint32(b) {
		goto o
	}
	if h == b {
		f = b
		g = p
		goto a
	}
	goto c
o:
	G = int32(*(*int8)(unsafe.Add(a, uint32(d+h))))
	if G <= -65 {
		goto c
	}
	f = h
	g = p
	goto a
m:
	if uint32(i) < uint32(b) {
		goto p
	}
	if i == b {
		f = b
		g = q
		goto a
	}
	goto d
p:
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+i))))
	if H <= -65 {
		goto d
	}
	f = i
	g = q
	goto a
}
