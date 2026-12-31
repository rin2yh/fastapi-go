//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p47"
	"math"
	"unsafe"
)

func Fn338(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, e, n, o, f, c, d, p, g, q, r, h, i, j, s int32
	var k, t int32
	l = m.G0
	b = l - 48
	m.G0 = b
	e = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))))
	if n != 3 {
		goto a
	}
	h = e + 511584
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != j {
		goto c
	}
	k = 1
d:
	m.G0 = b + 48
	return k
e:
	t = m.G1
	Fn225(m, b+16, t+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	f = 16
	c = o - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 512436
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 67804
	p = m.G2
	g = 4
	Fn196(m, b+8, d+511544, p+g, d+40646, 3, c+g)
	a = m.M
	m.G0 = c + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	goto b
c:
	s = m.Env.PyType_IsSubtype(m, i, j)
	a = m.M
	k = base.B2i32(s != 0)
	goto d
}
func Fn435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, u, k, l, T, U, V, W, n, X, d, v, w, i, Y int32
	var Z, aa, ab, ac, j, x, ad, y, c, ae, af, f, o, z, ag, ah int32
	var ai, A, B, C, D, E, aj, ak, al, p, F, G, H, am, h, I int32
	var an, ao, q, ap, aq, J, K, ar, as, at, L, N, O, g, r, P int32
	var Q, s, t, e, R, au int32
	var av, aw, ax, ay, az, aA, aB, aC int64
	S = m.G0
	b = S - 112
	m.G0 = b
	u = Fn439(m)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if T == 3 {
		goto g
	}
	U = Fn612(m, l0)
	a = m.M
	n = U
h:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
i:
	w = m.Env.PyType_GetQualName(m, d)
	a = m.M
	if w != 0 {
		goto j
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto k
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	if aa == 2 {
		goto l
	}
	Fn187(m, b+111)
	a = m.M
l:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	if Z == ac {
		goto m
	}
	j = b + 72
	x = 0
	ad = m.G0
	y = 48
	c = ad - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ae)
	Fn3039(m, c+36, c+47)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ay
	m.G0 = c + y
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if o == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == 0 {
		goto p
	}
	m.T0[z].(func(*base.Module, int32))(m, o)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C <= 1073741823 {
		goto q
	}
	e = 1
b:
	if u == 2 {
		goto r
	}
	m.Env.PyGILState_Release(m, u)
	a = m.M
r:
	R = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = au + -1
	m.G0 = b + 112
	return e
d:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = t
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		e = g
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		e = g
		goto b
	}
	s = r
	t = g
	goto d
m:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G1
	Fn217(m, O+211140, 81, O+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W != 0 {
		goto e
	}
	n = l0 + 24
	goto h
q:
	L = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	N = 1
	if L != 0 {
		e = N
		goto b
	}
	s = d
	t = N
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	aj = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(aj+41)<<32 | base.I64_extend_i32_u(b+12)
	ak = m.G1
	al = Fn421(m, l, k, ak+3861, b+64)
	a = m.M
	if al == 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F <= 1073741823 {
		goto t
	}
	e = 1
	goto b
k:
	Fn189(m, b+72)
	a = m.M
	goto n
o:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if !(0 < ai) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
s:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	h = m.Env.PyObject_Str(m, am)
	a = m.M
	if h == 0 {
		goto u
	}
	I = b + 64
	Fn423(m, I, h)
	a = m.M
	an = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(an+46)<<32 | base.I64_extend_i32_u(I)
	ao = m.G1
	q = Fn421(m, l, k, ao+3519, b+56)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap < 1 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m.Env.Free(m, aq)
	a = m.M
v:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		g = q
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		g = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = q
	goto c
t:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = 1
	if G == 0 {
		s = p
		t = H
		goto d
	}
	e = H
	goto b
u:
	Fn239(m, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	az = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	ar = m.G1
	Fn437(m, b+16)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, ar+204707, 26)
	a = m.M
	g = at
	goto c
}
func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, O, b, c, P, Q, R, S, T, U, j, h, V, W, X, Y int32
	var Z, r, aa, f, ab, s, t, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, u, v, l, w, x, y, z, A, B, C, D, E, am, an, ao int32
	var i, n, ap, d, F, G, aq, o, ar, e, H, I, as, at, p, q int32
	var J, K, au, av, aw, ax, ay, k int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, L, aL, aM, aN int64
	var aO, N, aP, aQ int64
	g = 0
	O = m.G0
	b = O - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn447(m, b+88)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if P == S {
		goto g
	}
	Fn447(m, b+88)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 1 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h + 1
	if h == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	Fn473(m, b, l1)
	a = m.M
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if V == 0 {
		goto i
	}
	i = b
j:
	aD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	k = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 160
	return
c:
	J = 8
	K = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X<<(uint(J)%32) | Y | W<<(uint(K)%32) | Z<<24
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw<<(uint(J)%32) | ax<<(uint(K)%32) | ay
	k = r
	goto b
d:
	p = l1
	q = 0
	goto c
k:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	k = 0
	goto b
l:
	at = m.G1
	Fn167(m, at+525948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	o = m.G1
	ar = m.G0
	e = ar - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 205864
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 525444
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 128
	H = m.G2
	N = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(H+28)<<(uint(N)%64) | base.I64_extend_i32_u(e+I)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(H+I)<<(uint(N)%64) | base.I64_extend_i32_u(e)
	as = m.G1
	Fn217(m, as+3518, e+16, o+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	n = m.G1
	ap = m.G0
	d = ap - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 205864
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 128
	F = m.G2
	L = 32
	G = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(F+28)<<(uint(L)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(F+G)<<(uint(L)%64) | base.I64_extend_i32_u(d)
	aq = m.G1
	Fn217(m, aq+3518, d+16, n+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+2))
	Fn810(m, b+40, l1, l1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == 0 {
		goto k
	}
	i = b + 40
	goto j
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	r = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aa == r {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = m.G15
	if f == ab {
		goto d
	}
	if f == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	Fn811(m, b+88, b+84, l1)
	a = m.M
	t = 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac != t {
		goto n
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = l1
	w = t
	x = ae
	y = af
	z = ag
	A = ah
	B = ai
	C = aj
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	switch w {
	case 0:
		goto p
	default:
	case 2:
		p = l
		q = 0
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	k = 1
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 1 {
		goto q
	}
	u = l1
	v = 2
r:
	l = u
	w = v
	x = g
	y = g
	z = g
	A = g
	B = g
	C = g
	goto o
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = al
	v = 0
	goto r
p:
	p = l
	q = 1
	goto c
}
func Fn471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var br, b, x, aB, y, aC, z, bs, aD, aE, bt, aF, aG, bu, bv, bw int32
	var bx, k, A, l, aH, f, L, N, O, aI, by, bz, ad, bA, bB, ae int32
	var aJ, aK, bC, P, af, aL, bD, ag, bE, ah, bF, ai, B, Q, bG, aM int32
	var C, bH, aN, bI, bJ, bK, aO, bL, aP, bM, aQ, i, aR, j, bN, aS int32
	var aT, bO, aU, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, aV, aW, b3, b4, b5, b6, b7, D, n, s, aX, g, R, S, T int32
	var aY, b8, b9, aj, ca, cb, ak, aZ, a0, cc, U, al, a1, cd, am, ce int32
	var an, cf, ao, E, V, cg, a2, F, ch, a3, ci, cj, ck, a4, cl, ap int32
	var cm, t, a5, a6, cn, aq, co, u, a7, a8, cp, ar, as, cq, G, cr int32
	var cs, a9, ba, ct, bb, cu, at, W, bc, X, cv, bd, be, bf, cw, cx int32
	var cy, H, o, v, bg, h, Y, Z, aa, bh, cz, cA, au, cB, cC, av int32
	var bi, bj, cD, ab, aw, bk, cE, ax, cF, ay, cG, az, I, ac, cH, bl int32
	var J, cI, cJ, cK, cL, K, aA, cM, w, bm, bn, cN int32
	var p, c, cO, q, d, cP, bo, cQ, bp, r, e, cR, bq int64
	br = m.G0
	b = br - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 3472339291344613424
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = 10
	aC = base.I32_div_u_s(aB, y)
	z = 48
	bs = aC + z
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aE = base.I32_div_u_s(aD, y)
	bt = aE + z
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(bt)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aG = base.I32_div_u_s(aF, y)
	bu = aG + z
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bu)
	bv = aB - aC*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bv)
	bw = aD - aE*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bw)
	bx = aF - aG*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bx)
	k = 8
	A = b + k
	l = b + 40
	aH = 1
	f = 0
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto w
	}
	if ((b+43)&-4-l-f)&3 != 0 {
		goto x
	}
	if uint32(aH) <= uint32(f) {
		B = f
		goto q
	}
	O = f
y:
	aI = l + O
	by = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if (by|bz)&-2139062144 != 0 {
		B = O
		goto q
	}
	ad = O + 8
	if uint32(ad) < uint32(aH) {
		O = ad
		goto y
	}
	B = ad
q:
	if uint32(k) <= uint32(B) {
		C = B
		goto d
	}
	Q = B
z:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(l+Q))))
	if bG < 0 {
		C = Q
		goto d
	}
	aM = Q + 1
	if k != aM {
		Q = aM
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
B:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH != 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, bI, bJ)
	a = m.M
	if bL == 0 {
		ar = aO
		as = aN
		goto r
	}
	K = 1
e:
	m.G0 = b + 48
	return K
D:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	aA = m.G1
	cM = m.G0
	w = cM - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 475794
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aA + 594924
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 24
	bm = m.G2
	bq = 32
	bn = 8
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(bm+28)<<(uint(bq)%64) | base.I64_extend_i32_u(w+bn)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(bm+bn)<<(uint(bq)%64) | base.I64_extend_i32_u(w)
	cN = m.G1
	Fn217(m, cN+3518, w+16, aA+594972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cq != 0 {
		goto E
	}
	K = 0
	goto e
F:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	aq = m.G1
	co = m.G0
	u = co - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 475794
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aq + 594924
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 40
	a7 = m.G2
	bp = 32
	a8 = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(a7+28)<<(uint(bp)%64) | base.I64_extend_i32_u(u+a8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(a7+a8)<<(uint(bp)%64) | base.I64_extend_i32_u(u)
	cp = m.G1
	Fn217(m, cp+3518, u+16, aq+594988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	ap = m.G1
	cm = m.G0
	t = cm - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 475794
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap + 594924
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 24
	a5 = m.G2
	bo = 32
	a6 = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(a5+28)<<(uint(bo)%64) | base.I64_extend_i32_u(t+a6)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(a5+a6)<<(uint(bo)%64) | base.I64_extend_i32_u(t)
	cn = m.G1
	Fn217(m, cn+3518, t+16, ap+594956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aP = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bM)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	i = 10
	aR = base.I32_div_u_s(aQ, i)
	j = 48
	bN = aR + j
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bN)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aT = base.I32_div_u_s(aS, i)
	bO = aT + j
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bO)
	aU = base.I32_div_u_s(x, i)
	bP = base.I32_rem_u_s(aU, i)
	bQ = bP | j
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bQ)
	bR = base.I32_div_u_s(x, int32(100))
	bS = base.I32_rem_u_s(bR, i)
	bT = bS | j
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bT)
	bU = base.I32_div_u_s(x, int32(1000))
	bV = base.I32_rem_u_s(bU, i)
	bW = bV | j
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bW)
	bX = base.I32_div_u_s(x, int32(10000))
	bY = base.I32_rem_u_s(bX, i)
	bZ = bY | j
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bZ)
	b0 = base.I32_div_u_s(x, int32(100000))
	b1 = base.I32_rem_u_s(b0, i)
	b2 = b1 | j
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(b2)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aW = base.I32_div_u_s(aV, i)
	b3 = aW + j
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(b3)
	b4 = x - aU*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(b4)
	b5 = aQ - aR*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(b5)
	b6 = aS - aT*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(b6)
	b7 = aV - aW*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(b7)
	D = b + 24
	n = b + 8
	s = 15
	aX = 8
	g = 0
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	S = base.I32_extend8_s(R)
	if S < 0 {
		goto H
	}
	if ((b+11)&-4-n-g)&3 != 0 {
		goto I
	}
	if uint32(aX) <= uint32(g) {
		E = g
		goto s
	}
	T = g
J:
	aY = n + T
	b8 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if (b8|b9)&-2139062144 != 0 {
		E = T
		goto s
	}
	aj = T + 8
	if uint32(aj) < uint32(aX) {
		T = aj
		goto J
	}
	E = aj
s:
	if uint32(s) <= uint32(E) {
		F = E
		goto f
	}
	V = E
K:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(n+V))))
	if cg < 0 {
		F = V
		goto f
	}
	a2 = V + 1
	if s != a2 {
		V = a2
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
M:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ch != 0 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a3, ci, cj)
	a = m.M
	if cl == 0 {
		ar = a4
		as = a3
		goto r
	}
	K = 1
	goto e
d:
	if uint32(C) < uint32(k) {
		f = C
		goto v
	}
	goto A
x:
	C = f + 1
	goto d
w:
	p = 1103806595072
	bA = m.G1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+76202+L))))
	switch bB + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		c = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto B
k:
	C = ai + 1
	goto d
g:
	ah = f + 2
	if uint32(k) <= uint32(ah) {
		c = 0
		goto a
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(l+ah))))
	if bF <= -65 {
		ai = ah
		goto k
	}
	c = 2203318222848
	goto a
Q:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l+aK))))
	switch L + -240 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	}
	if 2 < uint32((N+15)&255) {
		c = p
		goto a
	}
	if af < -64 {
		goto l
	}
	c = p
	goto a
T:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l+aJ))))
	switch L + -224 {
	case 0:
		goto U
	default:
	case 13:
		goto V
	}
	if uint32((N+31)&255) < 12 {
		goto W
	}
	if N&-2 != -18 {
		c = p
		goto a
	}
	if P < -64 {
		goto g
	}
	c = p
	goto a
X:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(l+ae))))
	if -65 < bC {
		c = p
		goto a
	}
	ai = ae
	goto k
P:
	aK = f + 1
	if uint32(aK) < uint32(k) {
		goto Q
	}
	c = 0
	goto a
O:
	aJ = f + 1
	if uint32(aJ) < uint32(k) {
		goto T
	}
	c = 0
	goto a
N:
	ae = f + 1
	if uint32(ae) < uint32(k) {
		goto X
	}
	c = 0
	goto a
V:
	if -97 < P {
		c = p
		goto a
	}
	goto g
U:
	if P&-32 == -96 {
		goto g
	}
	c = p
	goto a
W:
	if P < -64 {
		goto g
	}
	c = p
	goto a
l:
	aL = f + 2
	if uint32(aL) < uint32(k) {
		goto Y
	}
	c = 0
	goto a
S:
	if -113 < af {
		c = p
		goto a
	}
	goto l
R:
	if uint32((af+112)&255) < 48 {
		goto l
	}
	c = p
	goto a
Y:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(l+aL))))
	if !(bD <= -65) {
		c = 2203318222848
		goto a
	}
	ag = f + 3
	if uint32(k) <= uint32(ag) {
		c = 0
		goto a
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(l+ag))))
	if bE < -64 {
		ai = ag
		goto k
	}
	c = 3302829850624
	goto a
f:
	if uint32(F) < uint32(s) {
		g = F
		goto G
	}
	goto L
I:
	F = g + 1
	goto f
H:
	q = 1103806595072
	ca = m.G1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+76202+R))))
	switch cb + -2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		d = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = d | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto M
m:
	F = ao + 1
	goto f
h:
	an = g + 2
	if uint32(s) <= uint32(an) {
		d = 0
		goto b
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if cf <= -65 {
		ao = an
		goto m
	}
	d = 2203318222848
	goto b
ac:
	al = int32(*(*int8)(unsafe.Add(a, uint32(n+a0))))
	switch R + -240 {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	}
	if 2 < uint32((S+15)&255) {
		d = q
		goto b
	}
	if al < -64 {
		goto n
	}
	d = q
	goto b
af:
	U = int32(*(*int8)(unsafe.Add(a, uint32(n+aZ))))
	switch R + -224 {
	case 0:
		goto ag
	default:
	case 13:
		goto ah
	}
	if uint32((S+31)&255) < 12 {
		goto ai
	}
	if S&-2 != -18 {
		d = q
		goto b
	}
	if U < -64 {
		goto h
	}
	d = q
	goto b
aj:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(n+ak))))
	if -65 < cc {
		d = q
		goto b
	}
	ao = ak
	goto m
ab:
	a0 = g + 1
	if uint32(a0) < uint32(s) {
		goto ac
	}
	d = 0
	goto b
aa:
	aZ = g + 1
	if uint32(aZ) < uint32(s) {
		goto af
	}
	d = 0
	goto b
Z:
	ak = g + 1
	if uint32(ak) < uint32(s) {
		goto aj
	}
	d = 0
	goto b
ah:
	if -97 < U {
		d = q
		goto b
	}
	goto h
ag:
	if U&-32 == -96 {
		goto h
	}
	d = q
	goto b
ai:
	if U < -64 {
		goto h
	}
	d = q
	goto b
n:
	a1 = g + 2
	if uint32(a1) < uint32(s) {
		goto ak
	}
	d = 0
	goto b
ae:
	if -113 < al {
		d = q
		goto b
	}
	goto n
ad:
	if uint32((al+112)&255) < 48 {
		goto n
	}
	d = q
	goto b
ak:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(n+a1))))
	if !(cd <= -65) {
		d = 2203318222848
		goto b
	}
	am = g + 3
	if uint32(s) <= uint32(am) {
		d = 0
		goto b
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(n+am))))
	if ce < -64 {
		ao = am
		goto m
	}
	d = 3302829850624
	goto b
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		cr = m.G1
		cs = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, as, cr+473872, 1)
		a = m.M
		K = cs
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 976236587
	a9 = base.I32_div_s(G, int32(3600))
	ba = 60
	ct = base.I32_div_s(G, ba)
	bb = base.I32_rem_s(ct, ba)
	if 0 <= G {
		goto al
	}
	cu = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(cu)
al:
	if G < -3599 {
		goto am
	}
	at = a9
an:
	W = 10
	bc = base.I32_div_u_s(at, W)
	X = 48
	cv = bc + X
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(cv)
	bd = bb >> 31
	be = bb ^ bd - bd
	bf = base.I32_div_u_s(be&255, W)
	cw = bf + X
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cw)
	cx = at - bc*W | X
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(cx)
	cy = be - bf*W | X
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(cy)
	H = b + 8
	o = b + 40
	v = 6
	bg = 0
	h = 0
ao:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	Z = base.I32_extend8_s(Y)
	if Z < 0 {
		goto ap
	}
	if ((b+43)&-4-o-h)&3 != 0 {
		goto aq
	}
	if uint32(bg) <= uint32(h) {
		I = h
		goto t
	}
	aa = h
ar:
	bh = o + aa
	cz = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if (cz|cA)&-2139062144 != 0 {
		I = aa
		goto t
	}
	au = aa + 8
	if uint32(au) < uint32(bg) {
		aa = au
		goto ar
	}
	I = au
t:
	if uint32(v) <= uint32(I) {
		J = I
		goto i
	}
	ac = I
as:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(o+ac))))
	if cH < 0 {
		J = ac
		goto i
	}
	bl = ac + 1
	if v != bl {
		ac = bl
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
au:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cI != 0 {
		goto D
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cL = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, as, cJ, cK)
	a = m.M
	K = cL
	goto e
am:
	at = 0 - a9
	goto an
i:
	if uint32(J) < uint32(v) {
		h = J
		goto ao
	}
	goto at
aq:
	J = h + 1
	goto i
ap:
	r = 1103806595072
	cB = m.G1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+76202+Y))))
	switch cC + -2 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
		e = r
	}
c:
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = e | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto au
o:
	J = az + 1
	goto i
j:
	ay = h + 2
	if uint32(v) <= uint32(ay) {
		e = 0
		goto c
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(o+ay))))
	if cG <= -65 {
		az = ay
		goto o
	}
	e = 2203318222848
	goto c
ay:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(o+bj))))
	switch Y + -240 {
	case 0:
		goto az
	default:
	case 4:
		goto aA
	}
	if 2 < uint32((Z+15)&255) {
		e = r
		goto c
	}
	if aw < -64 {
		goto p
	}
	e = r
	goto c
aB:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o+bi))))
	switch Y + -224 {
	case 0:
		goto aC
	default:
	case 13:
		goto aD
	}
	if uint32((Z+31)&255) < 12 {
		goto aE
	}
	if Z&-2 != -18 {
		e = r
		goto c
	}
	if ab < -64 {
		goto j
	}
	e = r
	goto c
aF:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(o+av))))
	if -65 < cD {
		e = r
		goto c
	}
	az = av
	goto o
ax:
	bj = h + 1
	if uint32(bj) < uint32(v) {
		goto ay
	}
	e = 0
	goto c
aw:
	bi = h + 1
	if uint32(bi) < uint32(v) {
		goto aB
	}
	e = 0
	goto c
av:
	av = h + 1
	if uint32(av) < uint32(v) {
		goto aF
	}
	e = 0
	goto c
aD:
	if -97 < ab {
		e = r
		goto c
	}
	goto j
aC:
	if ab&-32 == -96 {
		goto j
	}
	e = r
	goto c
aE:
	if ab < -64 {
		goto j
	}
	e = r
	goto c
p:
	bk = h + 2
	if uint32(bk) < uint32(v) {
		goto aG
	}
	e = 0
	goto c
aA:
	if -113 < aw {
		e = r
		goto c
	}
	goto p
az:
	if uint32((aw+112)&255) < 48 {
		goto p
	}
	e = r
	goto c
aG:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(o+bk))))
	if !(cE <= -65) {
		e = 2203318222848
		goto c
	}
	ax = h + 3
	if uint32(v) <= uint32(ax) {
		e = 0
		goto c
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(o+ax))))
	if cF < -64 {
		az = ax
		goto o
	}
	e = 3302829850624
	goto c
}
func Fn476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, b, bl, bm, bn, z, k, bo, c, A, ae, af, bp, ag, ah, B int32
	var C, bq, br, bs, bt, bu, D, ai, bv, bw, l, bx, n, by, d, E int32
	var aj, ak, bz, al, am, F, G, bA, bB, bC, bD, bE, H, bF, bG, j int32
	var an, bH, ao, ap, bI, aq, bJ, ar, as, bK, g, o, at, au, av, aw int32
	var bL, ax, bM, I, p, bN, e, J, ay, az, bO, aA, aB, K, L, bP int32
	var bQ, bR, bS, bT, N, bU, bV, bW, aC, aD, bX, bY, aE, aF, bZ, b0 int32
	var aG, b1, aH, O, h, b2, q, aI, b3, r, b4, P, b5, b6, aJ, aK int32
	var s, Q, aL, t, R, b7, aM, aN, b8, aO, aP, S, b9, u, v, aQ int32
	var aR, T, aS, aT, aU, aV, aW, aX, aY, ca, aZ, a0, a1, a2, a3, a4 int32
	var a5, cb, cc, a6, U, i, cd, w, a7, ce, x, cf, V, cg, ch, a8 int32
	var ci, y, cj, W, a9, ck, X, cl, ba, cm, Y, bb, bc, cn, f, Z int32
	var bd, be, co, bf, bg, aa, ab, cp, cq, cr, cs, ct, ac, cu, bh, bi int32
	var cv, cw, ad int32
	var bj, cx int64
	bk = m.G0
	b = bk - 64
	m.G0 = b
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bl != 1 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = bm
l:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx != l {
		H = l
		goto d
	}
	n = 1
	by = m.G0
	d = by - 16
	m.G0 = d
	E = n + l
	if uint32(n) <= uint32(E) {
		goto m
	}
	aj = 0
	Fn257(m, aj, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bn != z {
		D = z
		goto e
	}
	k = 1
	bo = m.G0
	c = bo - 16
	m.G0 = c
	A = k + z
	if uint32(k) <= uint32(A) {
		goto n
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = 45
	*(*uint8)(unsafe.Add(a, uint32(bv+D))) = uint8(bw)
	l = ai
	goto l
o:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = bu
	goto e
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(A) < uint32(ah) {
		goto p
	}
	B = A
q:
	if uint32(B) < uint32(ag) {
		goto r
	}
	C = B
s:
	Fn259(m, c+4, af, bp, C, k, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq != 1 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	B = ah
	goto q
r:
	C = ag
	goto s
t:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bt
	m.G0 = c + 16
	goto o
d:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = 80
	*(*uint8)(unsafe.Add(a, uint32(bF+H))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	an = base.I32_div_u_s(j, int32(365))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if uint32(j) <= 364 {
		goto u
	}
	bH = m.G2
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(bH+ao)<<32 | base.I64_extend_i32_u(b+48)
	ap = m.G1
	bI = Fn421(m, l1, ap+517956, ap+30730, b+ao)
	a = m.M
	if bI != 0 {
		goto a
	}
u:
	aq = j - an*365
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto f
	}
	bJ = m.G2
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(bJ+ar)<<32 | base.I64_extend_i32_u(b+56)
	as = m.G1
	bK = Fn421(m, l1, as+517956, as+30765, b+ar)
	a = m.M
	if bK != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g|o == 0 {
		goto b
	}
	at = 3600
	au = base.I32_div_u_s(g, at)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = g - au*at
	aw = 60
	bL = base.I32_div_u_s(av&65535, aw)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	ax = base.I32_rem_u_s(g, aw)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM != I {
		N = I
		goto g
	}
	p = 1
	bN = m.G0
	e = bN - 16
	m.G0 = e
	J = p + I
	if uint32(p) <= uint32(J) {
		goto v
	}
	ay = 0
	Fn257(m, ay, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = bE
	goto d
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 8
	am = ak << 1
	if uint32(E) < uint32(am) {
		goto x
	}
	F = E
y:
	if uint32(F) < uint32(al) {
		goto z
	}
	G = F
A:
	Fn259(m, d+4, ak, bz, G, n, n)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA != 1 {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bB, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = am
	goto y
z:
	G = al
	goto A
B:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bD
	m.G0 = d + 16
	goto w
c:
	m.G0 = b + 64
	return ad
a:
	ad = 1
	goto c
b:
	ba = 0
	if g|j|o != 0 {
		ad = ba
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(cm-Y) {
		ac = Y
		goto h
	}
	bb = 3
	bc = 1
	cn = m.G0
	f = cn - 16
	m.G0 = f
	Z = bb + Y
	if uint32(bb) <= uint32(Z) {
		goto C
	}
	bd = 0
	Fn257(m, bd, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N + 1
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = 84
	*(*uint8)(unsafe.Add(a, uint32(bU+N))) = uint8(bV)
	if uint32(g) <= 3599 {
		goto D
	}
	bW = m.G2
	aC = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(bW+aC)<<32 | base.I64_extend_i32_u(b+20)
	aD = m.G1
	bX = Fn421(m, l1, aD+517956, aD+30761, b+aC)
	a = m.M
	if bX != 0 {
		goto a
	}
D:
	if uint32(av) < 60 {
		goto E
	}
	bY = m.G2
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(bY+aE)<<32 | base.I64_extend_i32_u(b+24)
	aF = m.G1
	bZ = Fn421(m, l1, aF+517956, aF+30734, b+aE)
	a = m.M
	if bZ != 0 {
		goto a
	}
E:
	if ax|o == 0 {
		goto b
	}
	b0 = m.G2
	aG = 32
	bj = base.I64_extend_i32_u(b0+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj | base.I64_extend_i32_u(b+28)
	b1 = m.G1
	aH = b1 + 3861
	O = b + aG
	if O&1 == 0 {
		goto F
	}
	h = int32(uint32(O) >> 1)
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) <= uint32(b2-q) {
		goto G
	}
	aI = 1
	Fn255(m, l1, q, h, aI, aI)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = b3
H:
	if h == 0 {
		P = r
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b4+r, aH, h)
	P = r
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P + h
	aJ = 0
I:
	if aJ != 0 {
		goto a
	}
	if o == 0 {
		goto J
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj | base.I64_extend_i32_u(l0+8)
	s = b + 32
	Q = b + 56
	aL = 1
	if Q&aL == aK {
		goto K
	}
	t = int32(uint32(Q) >> 1)
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(6-R) < uint32(t) {
		aM = aL
		goto L
	}
	b7 = m.G1
	if t == 0 {
		goto M
	}
	base.MemoryCopy(m, s+R+4, b7+473875, t)
M:
	*(*int32)(unsafe.Add(a, uint32(s))) = R + t
	aM = 0
L:
	aO = aM
N:
	if aO != 0 {
		goto a
	}
	aP = b + 8
	S = b + 36
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = b9
O:
	if u != 0 {
		goto P
	}
	a5 = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	cb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(cb+8)<<32 | base.I64_extend_i32_u(b+48)
	cc = m.G1
	a6 = cc + 481
	U = b + 56
	if U&1 == 0 {
		goto R
	}
	i = int32(uint32(U) >> 1)
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) <= uint32(cd-w) {
		goto S
	}
	a7 = 1
	Fn255(m, l1, w, i, a7, a7)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = ce
T:
	if i == 0 {
		V = x
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, cf+x, a6, i)
	V = x
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V + i
	a8 = 0
U:
	if a8 != 0 {
		goto a
	}
J:
	ci = m.G1
	y = 1
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(y) <= uint32(cj-W) {
		goto V
	}
	a9 = 1
	Fn255(m, l1, W, y, a9, a9)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = ck
W:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, cl+X, ci+473883, y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X + y
	goto b
X:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = bT
	goto g
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = 8
	aB = az << 1
	if uint32(J) < uint32(aB) {
		goto Y
	}
	K = J
Z:
	if uint32(K) < uint32(aA) {
		goto aa
	}
	L = K
ab:
	Fn259(m, e+4, az, bO, L, p, p)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bP != 1 {
		goto ac
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bQ, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	K = aB
	goto Z
aa:
	L = aA
	goto ab
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bS
	m.G0 = e + 16
	goto X
F:
	b5 = m.G1
	b6 = Fn421(m, l1, b5+517956, aH, O)
	a = m.M
	aJ = b6
	goto I
G:
	if h == 0 {
		P = q
		goto i
	}
	r = q
	goto H
K:
	aN = m.G1
	b8 = Fn421(m, s, aN+595004, aN+473875, Q)
	a = m.M
	aO = b8
	goto N
ad:
	a5 = u
	goto Q
P:
	v = S + u
	aQ = -1
	aR = v + aQ
	T = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if aQ < T {
		a3 = aR
		a4 = T
		goto ae
	}
	aS = v + -2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aU = base.I32_extend8_s(aT)
	if aU < -64 {
		goto af
	}
	a1 = aS
	a2 = aT & 31
ag:
	a3 = a1
	a4 = a2<<6 | T&63
ae:
	if a4 == 48 {
		u = a3 - S
		goto O
	}
	goto ad
af:
	aV = v + -3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	aX = base.I32_extend8_s(aW)
	if aX < -64 {
		goto ah
	}
	aZ = aV
	a0 = aW & 15
ai:
	a1 = aZ
	a2 = a0<<6 | aU&63
	goto ag
ah:
	aY = v + -4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = aY
	a0 = ca&7<<6 | aX&63
	goto ai
R:
	cg = m.G1
	ch = Fn421(m, l1, cg+517956, a6, U)
	a = m.M
	a8 = ch
	goto U
S:
	if i == 0 {
		V = w
		goto j
	}
	x = w
	goto T
V:
	X = W
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac + 3
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = cu + ac
	bi = m.G1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2)) = uint8(cw)
	ad = ba
	goto c
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = ct
	goto h
C:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = 8
	bg = be << 1
	if uint32(Z) < uint32(bg) {
		goto ak
	}
	aa = Z
al:
	if uint32(aa) < uint32(bf) {
		goto am
	}
	ab = aa
an:
	Fn259(m, f+4, be, co, ab, bc, bc)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cp != 1 {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, cq, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aa = bg
	goto al
am:
	ab = bf
	goto an
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cs
	m.G0 = f + 16
	goto aj
}
func Fn482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, N, b, t, u, v, c, O, o, p, P, d, Q, w, g, e int32
	var x, f, R, y, q, z, A, S, T, U, V, W, X, Y, Z, aa int32
	var B, C, h, D, i, E, j, F, k, G, l, H, ab, ac, ad, ae int32
	var af, n, I, J int32
	var K, L, r, ag, ah, ai, aj int64
	s = 0
	K = 0
	N = m.G0
	b = N - 176
	m.G0 = b
	t = -2147483648
	u = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if u < s {
		goto i
	}
	v = 2
j:
	switch v {
	default:
		p = t
		r = K
	case 1:
		goto k
	case 2:
		goto l
	}
a:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if d != 0 {
		goto m
	}
	q = 4
b:
	z = l1 + 8
	A = 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+195)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+194)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z != A {
		goto n
	}
	Fn524(m, b+8, z)
	a = m.M
	B = A
	C = s
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D < 1073741824 {
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if i == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= E {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if j == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= F {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if k == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= I {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+207)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	J = 8
	base.MemoryCopy(m, l0+J, b+J, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l0)+208)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+205)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+209)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+206)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = k
	m.G0 = b + 176
	return
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto c
q:
	Fn194(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if c != 0 {
		goto s
	}
	L = 1
t:
	p = c
	r = base.I64_extend_i32_u(c)<<32 | L
	goto a
k:
	p = -2147483647
	r = K
	goto a
i:
	v = u ^ t
	goto j
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	o = m.Env.Malloc(m, c)
	a = m.M
	if o == 0 {
		goto r
	}
	if c == 0 {
		goto u
	}
	base.MemoryCopy(m, o, O, c)
u:
	L = base.I64_extend_i32_u(o)
	goto t
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	w = d * 36
	g = m.Env.Malloc(m, w)
	a = m.M
	if g == 0 {
		goto q
	}
	e = 0
	x = d
v:
	if d*36 == e {
		q = g
		goto b
	}
	Fn523(m, b+140, Q+e)
	a = m.M
	f = g + e
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	ag = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	y = x + -1
	if y != 0 {
		e = e + 36
		x = y
		goto v
	}
	q = g
	goto b
n:
	base.MemoryCopy(m, b+8, z, int32(128))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	C = aa
	goto o
}
func Fn516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, P, b, v, w, x, c, Q, o, p, R, S, g, y, h, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, d, q, A, i, e, B int32
	var f, ad, C, r, s, D, E, ae, af, F, G, j, H, k, I, l int32
	var J, ag, ah, ai, n, K, L, aj int32
	var N, O, t, ak, al, am, an int64
	u = 0
	N = 0
	P = m.G0
	b = P - 176
	m.G0 = b
	v = -2147483648
	w = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if w < u {
		goto i
	}
	x = 2
j:
	switch x {
	default:
		p = v
		t = N
	case 1:
		goto k
	case 2:
		goto l
	}
a:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if S == 2 {
		goto m
	}
	Fn313(m, b+175)
	a = m.M
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < 1073741824 {
		goto n
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if h == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+205)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+203)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+202)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+201)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+207)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+206)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+209)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if d != 0 {
		goto o
	}
	r = 4
	s = u
d:
	D = l1 + 8
	E = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != E {
		goto p
	}
	Fn524(m, b+8, D)
	a = m.M
	F = s
	G = E
q:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if j == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H < 1073741824 {
		goto r
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if k == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= J {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+208)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if n == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= K {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	L = 8
	base.MemoryCopy(m, l0+L, b+L, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+195)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+194)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+193)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = g
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aj + 604248
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l
	m.G0 = b + 176
	return
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto b
s:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if c != 0 {
		goto t
	}
	O = 1
u:
	p = c
	t = base.I64_extend_i32_u(c)<<32 | O
	goto a
k:
	p = -2147483647
	t = N
	goto a
i:
	x = w ^ v
	goto j
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	o = m.Env.Malloc(m, c)
	a = m.M
	if o == 0 {
		goto s
	}
	if c == 0 {
		goto v
	}
	base.MemoryCopy(m, o, Q, c)
v:
	O = base.I64_extend_i32_u(o)
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	goto e
w:
	Fn194(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	A = d * 36
	i = m.Env.Malloc(m, A)
	a = m.M
	if i == 0 {
		goto w
	}
	e = 0
	B = d
x:
	if d*36 == e {
		r = i
		s = q
		goto d
	}
	Fn523(m, b+136, q+e)
	a = m.M
	f = i + e
	ad = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ad
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	C = B + -1
	if C != 0 {
		e = e + 36
		B = C
		goto x
	}
	r = i
	s = q
	goto d
p:
	base.MemoryCopy(m, b+8, D, int32(128))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = af
	G = 0
	goto q
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, z, d, e, A, X, Y, Z, aa, r, B, ab, ac, ad, C int32
	var h, o, ae, af, ag, D, E, F, ah, G, ai, aj, H, i, p, ak int32
	var al, am, I, q, k, an, ao, ap, aq, s, ar, as, f, t, J, at int32
	var K, u, au, av, aw, ax, ay, l, az, j, L, aA, v, aB, aC, g int32
	var w, N, aD, O, x, aE, aF, aG, aH, aI, n, aJ, P, Q, R, S int32
	var aK, aL, y, aM, c, T, U, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, V int64
	W = m.G0
	b = W - 80
	m.G0 = b
	if l2 == 0 {
		goto g
	}
	z = b + 12
	d = l0 + 144
	e = l1
	A = l2 << 5
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+28))))
	if X == 3 {
		goto i
	}
	Y = Fn612(m, e)
	a = m.M
	r = Y
j:
	B = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))))
	if ac != 3 {
		goto k
	}
	D = B + 514092
l:
	E = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == F {
		goto c
	}
	ah = m.Env.PyType_IsSubtype(m, E, F)
	a = m.M
	if ah != 0 {
		goto c
	}
	G = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))))
	if ai != 3 {
		goto m
	}
	I = G + 514092
n:
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = k + 1
	if k == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 48
	ao = Fn435(m, e, b+60)
	a = m.M
	if ao != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	aO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(z))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if aq != 0 {
		goto p
	}
	Fn418(m, b+8)
	a = m.M
a:
	R = A + -32
	if R != 0 {
		e = e + 32
		A = R
		goto h
	}
g:
	m.G0 = b + 80
	return
o:
	y = m.G1
	aM = m.G0
	c = aM - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	T = m.G2
	V = 32
	U = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(T+28)<<(uint(V)%64) | base.I64_extend_i32_u(c+U)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(T+U)<<(uint(V)%64) | base.I64_extend_i32_u(c)
	aN = m.G1
	Fn217(m, aN+3518, c+16, y+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aL = m.G1
	Fn225(m, b+16, aL+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aK = m.G1
	Fn225(m, b+16, aK+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G1
	Fn217(m, S+211140, 81, S+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if Z != 1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aa != 0 {
		goto d
	}
	r = e + 24
	goto j
k:
	ad = m.G0
	C = 16
	h = ad - C
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o + 514796
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o + 67804
	ae = m.G2
	Fn196(m, b+8, o+514052, ae+20, o+40750, 36, h+4)
	a = m.M
	m.G0 = h + C
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = ag
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
s:
	Fn523(m, b+8, j+36)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if aA != 0 {
		goto t
	}
	Fn418(m, b+8)
	a = m.M
u:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	aj = m.G0
	H = 16
	i = aj - H
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p + 514796
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p + 67804
	ak = m.G2
	Fn196(m, b+8, p+514052, ak+20, p+40750, 36, i+4)
	a = m.M
	m.G0 = i + H
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = am
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s != ar {
		goto e
	}
	as = m.G0
	f = as - 16
	m.G0 = f
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = J << 1
	if uint32(t) < uint32(K) {
		goto v
	}
	u = t
w:
	Fn259(m, f+t, J, at, u, 4, 36)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au != 1 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = s + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	l = ay + s*36
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aS
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = az
	goto a
v:
	u = K
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	m.G0 = f + 16
	goto e
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if v != aB {
		goto f
	}
	aC = m.G0
	g = aC - 16
	m.G0 = g
	w = 4
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = N << 1
	if uint32(w) < uint32(O) {
		goto y
	}
	x = w
z:
	Fn259(m, g+w, N, aD, x, 4, 36)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE != 1 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = v + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	n = aI + v*36
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aW
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aJ
	goto u
y:
	x = O
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	m.G0 = g + 16
	goto f
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var n, b, o, p, q, r, s, c, i, d, t, u, v, w, x, y int32
	var z, A, B, C, j, e, g, D, E, F, G, k, f, h, H, I int32
	var J, K, L, N, l, O int32
	var P, Q, R, S, T, U, V, W, X int64
	n = m.G0
	b = n - 80
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if o != 1 {
		c = l2
		goto d
	}
	p = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))))
	if q == 3 {
		goto e
	}
	Fn402(m)
	a = m.M
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	c = s + 8
d:
	if l7 <= -1 {
		goto c
	}
	if l7 == 0 {
		d = 1
		goto f
	}
	i = m.Env.Malloc(m, l7)
	a = m.M
	if i == 0 {
		goto g
	}
	d = i
f:
	if l4 != 1 {
		goto h
	}
	if l6 != 0 {
		goto i
	}
	if l5 <= -1 {
		goto c
	}
	if l5 != 0 {
		goto j
	}
	e = 1
k:
	if l5 == 0 {
		goto l
	}
	base.MemoryFill(m, e, int32(32), l5)
l:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	Fn618(m, b+52, c, l1, b+24, l3)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == -1 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	T = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn616(m, l0+8, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, G)
	a = m.M
n:
	if l5 == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
a:
	m.G0 = b + 80
	return
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
o:
	Fn194(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, l7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = m.G1
	Fn217(m, l+201954, 35, l+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	if l5 == 0 {
		goto b
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l5 == 0 {
		goto b
	}
	m.Env.Free(m, e)
	a = m.M
	goto b
i:
	if l5 <= -1 {
		goto c
	}
	if l5 != 0 {
		goto r
	}
	f = 1
s:
	if l5 == 0 {
		goto t
	}
	base.MemoryFill(m, f, int32(32), l5)
t:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	Fn619(m, b+52, c, l1, b+24, l3)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == -1 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	U = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn616(m, l0+8, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, K)
	a = m.M
u:
	if l5 == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
	goto a
j:
	j = m.Env.Malloc(m, l5)
	a = m.M
	if j == 0 {
		goto p
	}
	e = j
	goto k
h:
	if l6 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l7
	Fn615(m, b+64, c, l1, b+52, l3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == -1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn616(m, l0+8, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, w)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l7
	Fn617(m, b+64, c, l1, b+52, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == -1 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn616(m, l0+8, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, B)
	a = m.M
	goto a
w:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	goto b
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto b
r:
	k = m.Env.Malloc(m, l5)
	a = m.M
	if k == 0 {
		goto o
	}
	f = k
	goto s
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, L, b, u, i, N, O, P, Q, R, j, v, S, w, c, T int32
	var x, k, U, V, W, X, Y, l, y, Z, z, d, aa, n, g, o int32
	var ab, ac, ad, ae, p, q, A, af, e, B, ag, ah, ai, C, D, f int32
	var E, aj, r, F, G, ak, h, s, H, al, am, an, I, J, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, K, aG int64
	t = 0
	L = m.G0
	b = L - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.Env.PyObject_Vectorcall(m, l1, b+8, int32(-2147483646), t)
	a = m.M
	if u != 0 {
		goto d
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto e
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	if P == 2 {
		goto f
	}
	Fn187(m, b+143)
	a = m.M
f:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if O == R {
		goto g
	}
	j = b + 56
	v = 0
	S = m.G0
	w = 48
	c = S - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	Fn3039(m, c+36, c+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = as
	m.G0 = c + w
	at = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	x = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if x != 0 {
		f = x
		goto a
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto i
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	if W == 2 {
		goto j
	}
	Fn187(m, b+143)
	a = m.M
j:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if V == Y {
		goto k
	}
	l = b + 104
	y = 0
	Z = m.G0
	z = 48
	d = Z - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aa)
	Fn3039(m, d+36, d+47)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aE
	m.G0 = d + z
l:
	n = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aF
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 143
	if ac != 2 {
		goto m
	}
	p = n + 499032
n:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	e = af
o:
	if ab == 0 {
		f = e
		goto a
	}
	if o == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		goto q
	}
	m.T0[B].(func(*base.Module, int32))(m, o)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag == 0 {
		f = e
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	f = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	E = m.G2
	K = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(E+59)<<(uint(K)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(E+44)<<(uint(K)%64) | base.I64_extend_i32_u(b+92)
	aj = m.G1
	Fn214(m, b+4, aj+3329, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == 0 {
		goto s
	}
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if al == 0 {
		goto b
	}
	m.Env.Free(m, s)
	a = m.M
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
t:
	m.G0 = b + 144
	return
k:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto t
e:
	Fn189(m, b+16)
	a = m.M
	goto h
i:
	Fn189(m, b+104)
	a = m.M
	goto l
m:
	ad = m.G1
	ae = Fn272(m, ad+499028, b+16)
	a = m.M
	p = ae
	goto n
p:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if !(0 < ai) {
		Fn224(m, g)
		a = m.M
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		f = e
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = e
	goto a
r:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	if !(0 < an) {
		Fn224(m, h)
		a = m.M
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var y, b, c, z, A, e, f, B, C, i, D, E, F, G, H, I int32
	var J, g, d, K, j, k, l, n, L, N, o, O, P, Q, p, R int32
	var S, h, q, r, s, t int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, u, v, w, x int64
	y = m.G0
	b = y - 240
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if c == 0 {
		goto l
	}
	Fn542(m, b+200, l1, l2, l3, l6)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z == 0 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
a:
	m.G0 = b + 240
	return
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if A != 1 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+212))
	f = *(*int32)(unsafe.Add(a, uint32(b)+208))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+194)))
	C = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if C != 0 {
		goto o
	}
	i = 0
p:
	Fn773(m, b+88, l4, B, l7, i)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if D == 0 {
		goto q
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
b:
	o = l5 + 12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+198)))
	if O == 0 {
		h = o
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 1 < uint32(P) {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if Q != 0 {
		h = o
		goto d
	}
r:
	p = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))))
	if R == 3 {
		h = p + 604512
		goto d
	}
	S = m.G1
	Fn402(m)
	a = m.M
	h = S + 604512
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if N != 0 {
		goto g
	}
	goto b
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto i
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if d != 0 {
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
j:
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	goto h
u:
	Fn189(m, b+168)
	a = m.M
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
o:
	i = l5 + 16
	goto p
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if E != 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+193)))
	if F != 1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 35 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if H != 2 {
		goto v
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if I&1 != 0 {
		goto b
	}
v:
	Fn774(m, b+200, c+12, 0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if J == 1 {
		ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if g == 0 {
		goto b
	}
	d = m.Env.PyObject_RichCompare(m, l4, g, int32(2))
	a = m.M
	if d != 0 {
		goto e
	}
	Fn286(m, b+200)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if K == 0 {
		goto u
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	goto e
t:
	Fn602(m, b+128, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto k
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if L != 1 {
		goto s
	}
	goto j
	goto j
}
func Fn585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, p, k, F, G, H, I, J, q, e, K, r, f, L, N int32
	var O, P, Q, g, s, R, t, c, S, h, u, T, l, U, V, W int32
	var X, Y, v, n, w, x, i, y, z, Z, A, o, aa, d, B, C int32
	var ab, j int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var D int64
	E = m.G0
	b = E - 144
	m.G0 = b
	p = 11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k + 42012
	F = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 143
	if F != 2 {
		goto b
	}
	G = m.G1
	q = G + 604400
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = m.Env.PyObject_IsInstance(m, e, K)
	a = m.M
	if -1 < r {
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	if O == 2 {
		goto f
	}
	Fn187(m, b+143)
	a = m.M
f:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if N == Q {
		goto g
	}
	g = b + 16
	s = 0
	R = m.G0
	t = 48
	c = R - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	Fn3039(m, c+36, c+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = af
	m.G0 = c + t
h:
	h = b + 16
	ag = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
i:
	j = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 144
	return
j:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	o = m.G1
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 492608
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	B = m.G2
	D = 32
	C = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(B+28)<<(uint(D)%64) | base.I64_extend_i32_u(d+C)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(B+C)<<(uint(D)%64) | base.I64_extend_i32_u(d)
	ab = m.G1
	Fn217(m, ab+3518, d+16, o+514844)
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
l:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	j = 0
	goto a
n:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	goto i
b:
	H = m.G1
	Fn446(m, b+96, H+604396, b+48)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = J
	goto c
d:
	if r == 1 {
		goto o
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	j = u
	goto a
e:
	Fn189(m, b+16)
	a = m.M
	goto h
o:
	T = Fn445(m, e)
	a = m.M
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 15
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l + 59405
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 143
	if U != 2 {
		goto p
	}
	V = m.G1
	v = V + 604712
q:
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
r:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
s:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z + 526372
	j = z
	goto a
p:
	W = m.G1
	Fn446(m, b+96, W+604708, b+48)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	v = Y
	goto q
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, J, b, K, L, N, v, O, w, o, P, Q, x, c, R, S int32
	var T, y, U, z, p, V, W, A, f, X, Y, Z, aa, ab, B, ac int32
	var C, q, ad, ae, D, E, F, af, ag, r, ah, l, ai, aj, ak, G int32
	var H, g, h, I, t, al, n, am, an, u, s, d, e, i, j int32
	k = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	if l1&255 != 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if L&4 != 0 {
		goto e
	}
	N = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < v {
		goto f
	}
	O = m.G16
	*(*int32)(unsafe.Add(a, uint32(O))) = v + 1
f:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
g:
	o = m.Env.Malloc(m, int32(8))
	a = m.M
	if o == 0 {
		goto h
	}
	P = m.G16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q + 526372
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == 0 {
		goto j
	}
	m.T0[I].(func(*base.Module, int32))(m, h)
	a = m.M
j:
	t = 0
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al == t {
		d = t
		e = h
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
	d = t
	e = h
a:
	i = d
	j = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 48
	return
k:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&32 != 0 {
		goto m
	}
	r = 0
	ah = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= l {
		d = r
		e = k
		goto a
	}
	ai = m.G14
	*(*int32)(unsafe.Add(a, uint32(ai))) = l + 1
	if l == 1073741823 {
		d = r
		e = k
		goto a
	}
	aj = m.G14
	*(*int32)(unsafe.Add(a, uint32(aj))) = l
	if l != 0 {
		d = r
		e = k
		goto a
	}
	ak = m.G14
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = r
	e = k
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if x != 2 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto o
	}
	T = m.G14
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < y {
		goto p
	}
	U = m.G14
	*(*int32)(unsafe.Add(a, uint32(U))) = y + 1
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
q:
	p = m.Env.Malloc(m, int32(8))
	a = m.M
	if p == 0 {
		goto l
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W + 526372
	goto b
r:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	ab = m.G14
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < B {
		goto t
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
u:
	q = m.Env.Malloc(m, int32(8))
	a = m.M
	if q == 0 {
		goto k
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae + 526372
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
n:
	Fn586(m, b+16, x, 2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y != 0 {
		goto b
	}
	d = 0
	e = k
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
v:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	X = m.G15
	if f != X {
		goto r
	}
	i = c
	j = 0
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		i = c
		j = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	i = c
	j = f
	goto c
m:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(H <= 1073741823) {
		i = l2
		j = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
	i = l2
	j = G
	goto c
i:
	n = 0
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	if !(n < an) {
		Fn224(m, g)
		a = m.M
		d = n
		e = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = n
		e = u
		goto a
	}
	s = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		d = n
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = n
	e = s
	goto a
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, o, j, az, e, p, R, S, aA, T, U, q, r, aB int32
	var aC, aD, aE, aF, s, V, aG, aH, aI, W, c, t, u, X, v, aJ int32
	var Y, w, k, Z, i, aK, aL, aM, l, aN, n, aO, f, x, aa, ab int32
	var aP, ac, ad, y, z, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, aZ int32
	var a0, B, a1, ae, a2, a3, a4, C, af, ag, a5, g, D, ah, ai, a6 int32
	var aj, ak, E, F, a7, a8, a9, ba, bb, G, bc, H, bd, be, bf, al int32
	var bg, bh, bi, I, bj, d, am, an, bk, ao, bl, J, ap, aq, bm, h int32
	var K, ar, as, bn, at, au, L, N, bo, bp, bq, br, bs, O, bt, av int32
	var bu, P, bv int32
	var Q, bw, bx, aw int64
	ax = m.G0
	b = ax - 64
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != o {
		s = o
		goto b
	}
	j = 1
	az = m.G0
	e = az - 16
	m.G0 = e
	p = j + o
	if uint32(j) <= uint32(p) {
		goto l
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 34
	*(*uint8)(unsafe.Add(a, uint32(aG+s))) = uint8(aH)
	aI = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	W = V
	c = 0
	t = l2
m:
	u = 0
n:
	X = t + u
	if X == l2+l3 {
		goto o
	}
	v = u + 1
	aJ = m.G1
	Y = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+Y+w))))
	if k == Y {
		u = v
		goto n
	}
	Z = c + v
	i = Z + -1
	if uint32(i) <= uint32(c) {
		goto p
	}
	if uint32(l3) < uint32(i) {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if i == l3 {
		goto s
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l2+i))))
	if aZ <= -65 {
		goto a
	}
s:
	Fn775(m, b, l1, l2+c, i-c)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 255 {
		goto c
	}
p:
	B = k + -92
	if 25 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&21234753 != 0 {
		goto e
	}
	if B != 25 {
		goto d
	}
	a1 = m.G1
	ae = a1 + 477012
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+w&15))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(w)>>4)))))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 < uint32(a4-C) {
		G = C
		goto f
	}
	af = 6
	ag = 1
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	D = af + C
	if uint32(af) <= uint32(D) {
		goto t
	}
	ah = 0
	Fn257(m, ah, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = aF
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = 8
	U = S << 1
	if uint32(p) < uint32(U) {
		goto v
	}
	q = p
w:
	if uint32(q) < uint32(T) {
		goto x
	}
	r = q
y:
	Fn259(m, e+4, S, aA, r, j, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB != 1 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aC, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = U
	goto w
x:
	r = T
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	m.G0 = e + 16
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	bv = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bv)
	W = P
	c = Z
	t = t + v
	goto m
e:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(bl-J) {
		O = J
		goto h
	}
	ap = 2
	aq = 1
	bm = m.G0
	h = bm - 16
	m.G0 = h
	K = ap + J
	if uint32(ap) <= uint32(K) {
		goto A
	}
	ar = 0
	Fn257(m, ar, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 34 {
		goto e
	}
	ao = m.G1
	Fn217(m, ao+211140, 81, ao+493816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	I = m.G1
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	am = m.G2
	aw = 32
	an = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(am+28)<<(uint(aw)%64) | base.I64_extend_i32_u(d+an)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(am+an)<<(uint(aw)%64) | base.I64_extend_i32_u(d)
	bk = m.G1
	Fn217(m, bk+3518, d+16, I+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = m.G1
	Fn2784(m, l2, l3, c, i, bi+493800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 64
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	be = Fn753(m, b+24, b+44)
	a = m.M
	if be != 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	if Q&255 != 3 {
		goto C
	}
	al = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	bg = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.T0[bg].(func(*base.Module, int32))(m, al)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	bx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto i
j:
	aY = m.G1
	Fn2784(m, l2, l3, c, l3, aY+493832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < aX {
		goto r
	}
	goto a
o:
	if l3 == c {
		l = W
		goto D
	}
	if c == 0 {
		goto E
	}
	if uint32(l3) <= uint32(c) {
		goto j
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if aK <= -65 {
		goto j
	}
E:
	Fn775(m, b, l1, l2+c, l3-c)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aL != 255 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = aM
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN != l {
		A = l
		goto k
	}
	n = 1
	aO = m.G0
	f = aO - 16
	m.G0 = f
	x = n + l
	if uint32(n) <= uint32(x) {
		goto F
	}
	aa = 0
	Fn257(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = 34
	*(*uint8)(unsafe.Add(a, uint32(aV+A))) = uint8(aW)
	goto i
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aU
	goto k
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = 8
	ad = ab << 1
	if uint32(x) < uint32(ad) {
		goto H
	}
	y = x
I:
	if uint32(y) < uint32(ac) {
		goto J
	}
	z = y
K:
	Fn259(m, f+4, ab, aP, z, n, n)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ != 1 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	y = ad
	goto I
J:
	z = ac
	goto K
L:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aT
	m.G0 = f + 16
	goto G
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = bc + G
	*(*uint8)(unsafe.Add(a, uint32(H)+5)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(H))) = 808482140
	P = G + 6
	goto g
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bb
	goto f
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = 8
	ak = ai << 1
	if uint32(D) < uint32(ak) {
		goto N
	}
	E = D
O:
	if uint32(E) < uint32(aj) {
		goto P
	}
	F = E
Q:
	Fn259(m, g+4, ai, a6, F, ag, ag)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a7 != 1 {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	E = ak
	goto O
P:
	F = aj
	goto Q
R:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ba
	m.G0 = g + 16
	goto M
h:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = bt + O
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(k)
	bu = 92
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bu)
	P = O + 2
	goto g
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bs
	goto h
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = 8
	au = as << 1
	if uint32(K) < uint32(au) {
		goto T
	}
	L = K
U:
	if uint32(L) < uint32(at) {
		goto V
	}
	N = L
W:
	Fn259(m, h+4, as, bn, N, aq, aq)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bo != 1 {
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	L = au
	goto U
V:
	N = at
	goto W
X:
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = br
	m.G0 = h + 16
	goto S
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, o, j, az, e, p, R, S, aA, T, U, q, r, aB int32
	var aC, aD, aE, aF, s, V, aG, aH, aI, W, c, t, u, X, v, aJ int32
	var Y, w, k, Z, i, aK, aL, aM, l, aN, n, aO, f, x, aa, ab int32
	var aP, ac, ad, y, z, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, aZ int32
	var a0, B, a1, ae, a2, a3, a4, C, af, ag, a5, g, D, ah, ai, a6 int32
	var aj, ak, E, F, a7, a8, a9, ba, bb, G, bc, H, bd, be, bf, al int32
	var bg, bh, bi, I, bj, d, am, an, bk, ao, bl, J, ap, aq, bm, h int32
	var K, ar, as, bn, at, au, L, N, bo, bp, bq, br, bs, O, bt, av int32
	var bu, P, bv int32
	var Q, bw, bx, aw int64
	ax = m.G0
	b = ax - 64
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != o {
		s = o
		goto b
	}
	j = 1
	az = m.G0
	e = az - 16
	m.G0 = e
	p = j + o
	if uint32(j) <= uint32(p) {
		goto l
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 34
	*(*uint8)(unsafe.Add(a, uint32(aG+s))) = uint8(aH)
	aI = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	W = V
	c = 0
	t = l2
m:
	u = 0
n:
	X = t + u
	if X == l2+l3 {
		goto o
	}
	v = u + 1
	aJ = m.G1
	Y = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+Y+w))))
	if k == Y {
		u = v
		goto n
	}
	Z = c + v
	i = Z + -1
	if uint32(i) <= uint32(c) {
		goto p
	}
	if uint32(l3) < uint32(i) {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if i == l3 {
		goto s
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l2+i))))
	if aZ <= -65 {
		goto a
	}
s:
	Fn775(m, b, l1, l2+c, i-c)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 255 {
		goto c
	}
p:
	B = k + -92
	if 25 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&21234753 != 0 {
		goto e
	}
	if B != 25 {
		goto d
	}
	a1 = m.G1
	ae = a1 + 477012
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+w&15))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(w)>>4)))))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 < uint32(a4-C) {
		G = C
		goto f
	}
	af = 6
	ag = 1
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	D = af + C
	if uint32(af) <= uint32(D) {
		goto t
	}
	ah = 0
	Fn257(m, ah, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = aF
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = 8
	U = S << 1
	if uint32(p) < uint32(U) {
		goto v
	}
	q = p
w:
	if uint32(q) < uint32(T) {
		goto x
	}
	r = q
y:
	Fn259(m, e+4, S, aA, r, j, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB != 1 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aC, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = U
	goto w
x:
	r = T
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	m.G0 = e + 16
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	bv = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bv)
	W = P
	c = Z
	t = t + v
	goto m
e:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(bl-J) {
		O = J
		goto h
	}
	ap = 2
	aq = 1
	bm = m.G0
	h = bm - 16
	m.G0 = h
	K = ap + J
	if uint32(ap) <= uint32(K) {
		goto A
	}
	ar = 0
	Fn257(m, ar, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 34 {
		goto e
	}
	ao = m.G1
	Fn217(m, ao+211140, 81, ao+493816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	I = m.G1
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	am = m.G2
	aw = 32
	an = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(am+28)<<(uint(aw)%64) | base.I64_extend_i32_u(d+an)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(am+an)<<(uint(aw)%64) | base.I64_extend_i32_u(d)
	bk = m.G1
	Fn217(m, bk+3518, d+16, I+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = m.G1
	Fn2784(m, l2, l3, c, i, bi+493800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 64
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	be = Fn753(m, b+24, b+44)
	a = m.M
	if be != 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	if Q&255 != 3 {
		goto C
	}
	al = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	bg = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.T0[bg].(func(*base.Module, int32))(m, al)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	bx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto i
j:
	aY = m.G1
	Fn2784(m, l2, l3, c, l3, aY+493832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < aX {
		goto r
	}
	goto a
o:
	if l3 == c {
		l = W
		goto D
	}
	if c == 0 {
		goto E
	}
	if uint32(l3) <= uint32(c) {
		goto j
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if aK <= -65 {
		goto j
	}
E:
	Fn775(m, b, l1, l2+c, l3-c)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aL != 255 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = aM
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN != l {
		A = l
		goto k
	}
	n = 1
	aO = m.G0
	f = aO - 16
	m.G0 = f
	x = n + l
	if uint32(n) <= uint32(x) {
		goto F
	}
	aa = 0
	Fn257(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = 34
	*(*uint8)(unsafe.Add(a, uint32(aV+A))) = uint8(aW)
	goto i
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aU
	goto k
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = 8
	ad = ab << 1
	if uint32(x) < uint32(ad) {
		goto H
	}
	y = x
I:
	if uint32(y) < uint32(ac) {
		goto J
	}
	z = y
K:
	Fn259(m, f+4, ab, aP, z, n, n)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ != 1 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	y = ad
	goto I
J:
	z = ac
	goto K
L:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aT
	m.G0 = f + 16
	goto G
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = bc + G
	*(*uint8)(unsafe.Add(a, uint32(H)+5)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(H))) = 808482140
	P = G + 6
	goto g
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bb
	goto f
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = 8
	ak = ai << 1
	if uint32(D) < uint32(ak) {
		goto N
	}
	E = D
O:
	if uint32(E) < uint32(aj) {
		goto P
	}
	F = E
Q:
	Fn259(m, g+4, ai, a6, F, ag, ag)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a7 != 1 {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	E = ak
	goto O
P:
	F = aj
	goto Q
R:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ba
	m.G0 = g + 16
	goto M
h:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = bt + O
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(k)
	bu = 92
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bu)
	P = O + 2
	goto g
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bs
	goto h
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = 8
	au = as << 1
	if uint32(K) < uint32(au) {
		goto T
	}
	L = K
U:
	if uint32(L) < uint32(at) {
		goto V
	}
	N = L
W:
	Fn259(m, h+4, as, bn, N, aq, aq)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bo != 1 {
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	L = au
	goto U
V:
	N = at
	goto W
X:
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = br
	m.G0 = h + 16
	goto S
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aF, b, P, aG, Q, aH, R, aI, aJ, C, x, y, aK, s, D, S int32
	var T, aL, U, V, E, F, aM, aN, aO, aP, aQ, G, aR, aS, aT, W int32
	var aU, aV, aW, H, t, aX, aY, X, c, k, aZ, d, Y, a0, a1, I int32
	var u, a2, a3, Z, e, l, a4, f, aa, a5, a6, a7, z, a8, a9, ba int32
	var bb, J, v, bc, bd, ab, g, n, be, h, ac, bf, bg, K, w, bh int32
	var bi, ad, i, o, bj, j, ae, bk, bl, bm, A, bn, bo, bp, B, L int32
	var bq, p, af, ag, br, N, bs, q, ah, ai, bt, O, bu, r, aj, ak int32
	var bv int32
	var bw, bx, by, bz, al, am, bA, an, ao, ap, bB, bC, bD, bE, bF, aq int64
	var ar, as, bG, bH, at, bI, au, av, aw, bJ, bK, bL, bM, bN, ax, ay int64
	var az, bO, bP, aA, bQ, aB, aC, aD int64
	var aE float64
	aF = m.G0
	b = aF - 128
	m.G0 = b
	Fn469(m, b+56, l2)
	a = m.M
	P = 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG != P {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	B = P
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 128
	return
i:
	O = m.G1
	bu = m.G0
	r = bu - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	aj = m.G2
	aD = 32
	ak = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(aj+28)<<(uint(aD)%64) | base.I64_extend_i32_u(r+ak)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(aj+ak)<<(uint(aD)%64) | base.I64_extend_i32_u(r)
	bv = m.G1
	Fn217(m, bv+3518, r+16, O+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = m.G1
	bs = m.G0
	q = bs - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	ah = m.G2
	aC = 32
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(ah+28)<<(uint(aC)%64) | base.I64_extend_i32_u(q+ai)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(ah+ai)<<(uint(aC)%64) | base.I64_extend_i32_u(q)
	bt = m.G1
	Fn217(m, bt+3518, q+16, N+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = m.G1
	bq = m.G0
	p = bq - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 461777
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L + 495332
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	af = m.G2
	aB = 32
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(af+28)<<(uint(aB)%64) | base.I64_extend_i32_u(p+ag)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(af+ag)<<(uint(aB)%64) | base.I64_extend_i32_u(p)
	br = m.G1
	Fn217(m, br+3518, p+16, L+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	al = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 4294967296
	aH = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(aH+48)<<32 | base.I64_extend_i32_u(b+24)
	R = m.G1
	aI = Fn421(m, b+108, R+517956, R+3861, b+96)
	a = m.M
	if aI != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != C {
		G = C
		goto g
	}
	x = b + 108
	y = 1
	aK = m.G0
	s = aK - 16
	m.G0 = s
	D = y + C
	if uint32(y) <= uint32(D) {
		goto m
	}
	S = 0
	Fn257(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb != 1 {
		goto n
	}
	J = b + 48
	v = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bc = base.I32_rem_u_s(v, int32(100))
	if bc == 0 {
		goto o
	}
	ab = v & 3
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	n = base.B2i32(ab == 0)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	switch be + -1 {
	case 0:
		h = g
		goto a
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	default:
	}
	h = n + g + 334
a:
	au = base.I64_extend_i32_u(v)
	if v != 0 {
		goto A
	}
	aw = 0
B:
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	aA = (au*365+base.I64_extend_i32_u(h+-1)&65535+aw)*86400 + -62167219200 - bJ + bK*3600 + bL*60 + bM
C:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 96
	aE = float64(1000)
	bo = Fn806(m, b+108, base.F64_add(base.F64_mul(base.F64_convert_i64_s(aA), aE), base.F64_div(base.F64_convert_i32_u(bm), aE)), A, A)
	a = m.M
	if bo != 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bQ
	B = A
	goto e
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aW != 1 {
		goto D
	}
	H = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aX = base.I32_rem_u_s(t, int32(100))
	if aX == 0 {
		goto E
	}
	X = t & 3
F:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	k = base.B2i32(X == 0)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	switch aZ + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	default:
	}
	d = k + c + 334
b:
	an = base.I64_extend_i32_u(t)
	if t != 0 {
		goto Q
	}
	ap = 0
R:
	bB = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	at = (an*365+base.I64_extend_i32_u(d+-1)&65535+ap)*86400 + -62167219200 - bB + bC*3600 + bD*60 + bE
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 96
	a9 = Fn806(m, b+108, base.F64_add(base.F64_div(base.F64_convert_i32_u(a7), float64(1e+06)), base.F64_convert_i64_s(at)), z, z)
	a = m.M
	if a9 != 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	bI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bI
	B = z
	goto e
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = 84
	*(*uint8)(unsafe.Add(a, uint32(aR+G))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G + 1
	aT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(aT+49)<<32 | base.I64_extend_i32_u(b+8)
	W = m.G1
	aU = Fn421(m, b+108, W+517956, W+3861, b+96)
	a = m.M
	if aU != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bA
	B = 0
	goto e
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = aQ
	goto g
m:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = 8
	V = T << 1
	if uint32(D) < uint32(V) {
		goto U
	}
	E = D
V:
	if uint32(E) < uint32(U) {
		goto W
	}
	F = E
X:
	Fn259(m, s+4, T, aL, F, y, y)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aM != 1 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	E = V
	goto V
W:
	F = U
	goto X
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aP
	m.G0 = s + 16
	goto T
D:
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	I = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	a2 = base.I32_rem_u_s(u, int32(100))
	if a2 == 0 {
		goto Z
	}
	Z = u & 3
aa:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	l = base.B2i32(Z == 0)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	switch a4 + -1 {
	case 0:
		f = e
		goto c
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	default:
	}
	f = l + e + 334
c:
	aq = base.I64_extend_i32_u(u)
	if u != 0 {
		goto al
	}
	as = 0
am:
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	at = bF*3600 + ((aq*365+base.I64_extend_i32_u(f+-1)&65535+as)*86400 + -62167219200) + bG*60 + bH
	goto S
E:
	aY = base.I32_rem_u_s(t, int32(400))
	X = aY
	goto F
P:
	d = k + c + 304
	goto b
O:
	d = k + c + 273
	goto b
N:
	d = k + c + 243
	goto b
M:
	d = k + c + 212
	goto b
L:
	d = k + c + 181
	goto b
K:
	d = k + c + 151
	goto b
J:
	d = k + c + 120
	goto b
I:
	d = k + c + 90
	goto b
H:
	d = k + c + 59
	goto b
G:
	d = c + 31
	goto b
Q:
	ao = an + -1
	Y = base.I32_wrap_i64(ao) & 65535
	a0 = base.I32_div_u_s(Y, int32(100))
	a1 = base.I32_div_u_s(Y, int32(400))
	ap = int64(uint64(ao)>>2) - base.I64_extend_i32_u(a0) + base.I64_extend_i32_u(a1) + 1
	goto R
Z:
	a3 = base.I32_rem_u_s(u, int32(400))
	Z = a3
	goto aa
ak:
	f = l + e + 304
	goto c
aj:
	f = l + e + 273
	goto c
ai:
	f = l + e + 243
	goto c
ah:
	f = l + e + 212
	goto c
ag:
	f = l + e + 181
	goto c
af:
	f = l + e + 151
	goto c
ae:
	f = l + e + 120
	goto c
ad:
	f = l + e + 90
	goto c
ac:
	f = l + e + 59
	goto c
ab:
	f = e + 31
	goto c
al:
	ar = aq + -1
	aa = base.I32_wrap_i64(ar) & 65535
	a5 = base.I32_div_u_s(aa, int32(100))
	a6 = base.I32_div_u_s(aa, int32(400))
	as = int64(uint64(ar)>>2) - base.I64_extend_i32_u(a5) + base.I64_extend_i32_u(a6) + 1
	goto am
n:
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	K = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bh = base.I32_rem_u_s(w, int32(100))
	if bh == 0 {
		goto an
	}
	ad = w & 3
ao:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	o = base.B2i32(ad == 0)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch bj + -1 {
	case 0:
		j = i
		goto d
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8:
		goto aw
	case 9:
		goto ax
	case 10:
		goto ay
	default:
	}
	j = o + i + 334
d:
	ax = base.I64_extend_i32_u(w)
	if w != 0 {
		goto az
	}
	az = 0
aA:
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	aA = bN*3600 + ((ax*365+base.I64_extend_i32_u(j+-1)&65535+az)*86400 + -62167219200) + bO*60 + bP
	goto C
o:
	bd = base.I32_rem_u_s(v, int32(400))
	ab = bd
	goto p
z:
	h = n + g + 304
	goto a
y:
	h = n + g + 273
	goto a
x:
	h = n + g + 243
	goto a
w:
	h = n + g + 212
	goto a
v:
	h = n + g + 181
	goto a
u:
	h = n + g + 151
	goto a
t:
	h = n + g + 120
	goto a
s:
	h = n + g + 90
	goto a
r:
	h = n + g + 59
	goto a
q:
	h = g + 31
	goto a
A:
	av = au + -1
	ac = base.I32_wrap_i64(av) & 65535
	bf = base.I32_div_u_s(ac, int32(100))
	bg = base.I32_div_u_s(ac, int32(400))
	aw = int64(uint64(av)>>2) - base.I64_extend_i32_u(bf) + base.I64_extend_i32_u(bg) + 1
	goto B
an:
	bi = base.I32_rem_u_s(w, int32(400))
	ad = bi
	goto ao
ay:
	j = o + i + 304
	goto d
ax:
	j = o + i + 273
	goto d
aw:
	j = o + i + 243
	goto d
av:
	j = o + i + 212
	goto d
au:
	j = o + i + 181
	goto d
at:
	j = o + i + 151
	goto d
as:
	j = o + i + 120
	goto d
ar:
	j = o + i + 90
	goto d
aq:
	j = o + i + 59
	goto d
ap:
	j = i + 31
	goto d
az:
	ay = ax + -1
	ae = base.I32_wrap_i64(ay) & 65535
	bk = base.I32_div_u_s(ae, int32(100))
	bl = base.I32_div_u_s(ae, int32(400))
	az = int64(uint64(ay)>>2) - base.I64_extend_i32_u(bk) + base.I64_extend_i32_u(bl) + 1
	goto aA
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, v, aj, ak, al, am, an, ao, r, o, E, ap, aq, F, G int32
	var ar, w, H, as, at, au, x, p, av, aw, I, c, g, ax, d, J int32
	var ay, az, s, aA, aB, aC, y, q, aD, aE, K, e, h, aF, f, L int32
	var aG, aH, t, aI, aJ, aK, u, z, aL, i, N, O, aM, A, aN, j int32
	var P, Q, aO, B, aP, k, R, S, aQ, C, aR, l, T, U, aS, D int32
	var aT, n, V, W, aU int32
	var aV, aW, aX, aY, aZ, X, Y, Z, a0, aa, ab, ac, a1, a2, a3, a4 int64
	var a5, ad, a6, a7, a8, a9, ae, af, ag, ah int64
	ai = m.G0
	b = ai - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn447(m, b+48)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ak == 1 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if aj == am {
		goto g
	}
	Fn447(m, b+48)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == 1 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	o = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = o + 1
	if o == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	Fn473(m, b+8, l2)
	a = m.M
	E = 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if ap != E {
		goto e
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	u = E
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 128
	return
i:
	D = m.G1
	aT = m.G0
	n = aT - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	V = m.G2
	ah = 32
	W = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(V+28)<<(uint(ah)%64) | base.I64_extend_i32_u(n+W)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(V+W)<<(uint(ah)%64) | base.I64_extend_i32_u(n)
	aU = m.G1
	Fn217(m, aU+3518, n+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = m.G1
	aR = m.G0
	l = aR - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 461777
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C + 495332
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 127
	T = m.G2
	ag = 32
	U = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(T+28)<<(uint(ag)%64) | base.I64_extend_i32_u(l+U)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(T+U)<<(uint(ag)%64) | base.I64_extend_i32_u(l)
	aS = m.G1
	Fn217(m, aS+3518, l+16, C+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = m.G1
	aP = m.G0
	k = aP - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	R = m.G2
	af = 32
	S = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(R+28)<<(uint(af)%64) | base.I64_extend_i32_u(k+S)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(R+S)<<(uint(af)%64) | base.I64_extend_i32_u(k)
	aQ = m.G1
	Fn217(m, aQ+3518, k+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	A = m.G1
	aN = m.G0
	j = aN - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	P = m.G2
	ae = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(P+28)<<(uint(ae)%64) | base.I64_extend_i32_u(j+Q)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(ae)%64) | base.I64_extend_i32_u(j)
	aO = m.G1
	Fn217(m, aO+3518, j+16, A+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	z = m.G1
	aL = m.G0
	i = aL - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	N = m.G2
	ad = 32
	O = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(N+28)<<(uint(ad)%64) | base.I64_extend_i32_u(i+O)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(N+O)<<(uint(ad)%64) | base.I64_extend_i32_u(i)
	aM = m.G1
	Fn217(m, aM+3518, i+16, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	switch l1 & 255 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	at = Fn470(m, b+4, b+48)
	a = m.M
	if at != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aZ
	u = H
	goto d
g:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(v)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aq)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v)+13)))
	G = 8
	ar = F<<(uint(G)%32) | int32(uint32(F)>>(uint(G)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(ar)
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	y = b + 48
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aD = base.I32_rem_u_s(q, int32(100))
	if aD == 0 {
		goto n
	}
	K = q & 3
o:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	h = base.B2i32(K == 0)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	switch aF + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
	}
	f = h + e + 334
a:
	aa = base.I64_extend_i32_u(q)
	if q != 0 {
		goto z
	}
	ac = 0
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	aJ = Fn806(m, b+48, base.F64_convert_i64_s(((aa*365+base.I64_extend_i32_u(f+-1)&65535+ac)*86400+-62167219200)*1000), t, t)
	a = m.M
	if aJ != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	u = t
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	x = b + 48
	p = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	av = base.I32_rem_u_s(p, int32(100))
	if av == 0 {
		goto B
	}
	I = p & 3
C:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	g = base.B2i32(I == 0)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	switch ax + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	default:
	}
	d = g + c + 334
b:
	X = base.I64_extend_i32_u(p)
	if p != 0 {
		goto N
	}
	Z = 0
O:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	aB = Fn806(m, b+48, base.F64_convert_i64_s((X*365+base.I64_extend_i32_u(d+-1)&65535+Z)*86400+-62167219200), s, s)
	a = m.M
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a0
	u = s
	goto d
B:
	aw = base.I32_rem_u_s(p, int32(400))
	I = aw
	goto C
M:
	d = g + c + 304
	goto b
L:
	d = g + c + 273
	goto b
K:
	d = g + c + 243
	goto b
J:
	d = g + c + 212
	goto b
I:
	d = g + c + 181
	goto b
H:
	d = g + c + 151
	goto b
G:
	d = g + c + 120
	goto b
F:
	d = g + c + 90
	goto b
E:
	d = g + c + 59
	goto b
D:
	d = c + 31
	goto b
N:
	Y = X + -1
	J = base.I32_wrap_i64(Y) & 65535
	ay = base.I32_div_u_s(J, int32(100))
	az = base.I32_div_u_s(J, int32(400))
	Z = int64(uint64(Y)>>2) - base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(az) + 1
	goto O
n:
	aE = base.I32_rem_u_s(q, int32(400))
	K = aE
	goto o
y:
	f = h + e + 304
	goto a
x:
	f = h + e + 273
	goto a
w:
	f = h + e + 243
	goto a
v:
	f = h + e + 212
	goto a
u:
	f = h + e + 181
	goto a
t:
	f = h + e + 151
	goto a
s:
	f = h + e + 120
	goto a
r:
	f = h + e + 90
	goto a
q:
	f = h + e + 59
	goto a
p:
	f = e + 31
	goto a
z:
	ab = aa + -1
	L = base.I32_wrap_i64(ab) & 65535
	aG = base.I32_div_u_s(L, int32(100))
	aH = base.I32_div_u_s(L, int32(400))
	ac = int64(uint64(ab)>>2) - base.I64_extend_i32_u(aG) + base.I64_extend_i32_u(aH) + 1
	goto A
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, b, q, aD, aE, r, h, af, k, aF, aG, s, aH, aI, aJ, aK int32
	var aL, t, aM, aN, aO, aP, aQ, aR, aS, ag, i, ah, l, aT, aU, u int32
	var aV, aW, aX, d, v, ai, aY, aZ, w, x, a0, a1, y, aj, a2, a3 int32
	var a4, z, A, a5, a6, B, ak, a7, a8, C, a9, ba, bb, bc, bd, D int32
	var be, al, n, bf, e, E, am, bg, bh, F, G, bi, bj, H, an, bk int32
	var bl, bm, I, J, bn, bo, K, ao, bp, bq, L, br, bs, bt, bu, bv int32
	var ap, aq, bw, bx, by, ar, j, as, o, bz, bA, N, bB, bC, bD, f int32
	var O, at, bE, bF, P, Q, bG, bH, R, au, bI, bJ, bK, S, T, bL int32
	var bM, U, av, bN, bO, V, bP, bQ, bR, bS, bT, W, bU, aw, p, bV int32
	var g, X, ax, bW, bX, Y, Z, bY, bZ, aa, ay, b0, b1, b2, ab, ac int32
	var b3, b4, ad, az, b5, b6, ae, b7, b8, b9, ca, cb, aA, aB, cc, cd int32
	var c int32
	var ce, cf, cg int64
	aC = m.G0
	b = aC - 48
	m.G0 = b
	q = l0 + 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aD {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	aE = m.G1
	r = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aF = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, aE+473883, r)
	a = m.M
	if aF != 0 {
		c = r
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aG&128 != 0 {
		goto i
	}
	s = 1
	aH = m.G1
	aI = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, aH+75101, s)
	a = m.M
	if aI != 0 {
		c = s
		goto a
	}
	aJ = Fn928(m, b+12, l1)
	a = m.M
	if aJ == 0 {
		goto b
	}
	c = s
a:
	m.G0 = b + 48
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	by = m.G1
	ar = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bz = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, by+67492, 3)
	a = m.M
	if bz != 0 {
		c = ar
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bA&128 != 0 {
		goto j
	}
	N = 1
	bB = m.G1
	bC = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, bB+75101, N)
	a = m.M
	if bC != 0 {
		c = N
		goto a
	}
	bD = m.G0
	f = bD - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at&33554432 != 0 {
		goto k
	}
	if at&67108864 != 0 {
		goto l
	}
	bE = Fn521(m, O, l1)
	a = m.M
	V = bE
c:
	m.G0 = f + 16
	if V != 0 {
		c = N
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aA = bR
	aB = bP
m:
	cc = m.G1
	cd = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, aB, cc+209096, 1)
	a = m.M
	c = cd
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	aS = m.G1
	ag = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aT = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, aS+67489, 3)
	a = m.M
	if aT != 0 {
		c = ag
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aU&128 != 0 {
		goto n
	}
	u = 1
	aV = m.G1
	aW = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, aV+75101, u)
	a = m.M
	if aW != 0 {
		c = u
		goto a
	}
	aX = m.G0
	d = aX - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai&33554432 != 0 {
		goto o
	}
	if ai&67108864 != 0 {
		goto p
	}
	aY = Fn521(m, v, l1)
	a = m.M
	C = aY
d:
	m.G0 = d + 16
	if C != 0 {
		c = u
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ap = bb
	aq = a9
q:
	bw = m.G1
	bx = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, aq, bw+209096, 1)
	a = m.M
	c = bx
	goto a
b:
	aQ = m.G1
	aR = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, aQ+209096, 1)
	a = m.M
	c = aR
	goto a
i:
	aK = m.G1
	aL = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, aK+75102, 2)
	a = m.M
	if aL != 0 {
		c = r
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 521756
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aN = Fn928(m, b+12, b+32)
	a = m.M
	if aN != 0 {
		c = t
		goto a
	}
	aO = m.G1
	aP = Fn838(m, b+16, aO+75099, 2)
	a = m.M
	if aP != 0 {
		c = t
		goto a
	}
	goto b
n:
	bc = m.G1
	bd = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, bc+75102, 2)
	a = m.M
	if bd != 0 {
		c = ag
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 521756
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + al
	n = b + 32
	bf = m.G0
	e = bf - al
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am&33554432 != 0 {
		goto r
	}
	if am&67108864 != 0 {
		goto s
	}
	bg = Fn521(m, E, n)
	a = m.M
	L = bg
e:
	m.G0 = e + 16
	if L != 0 {
		c = D
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, bs, br+75099, 2)
	a = m.M
	if bv != 0 {
		c = D
		goto a
	}
	ap = l
	aq = i
	goto q
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	z = 9
	A = a4
t:
	a5 = m.G1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+z+-2))) = uint8(a6)
	B = z + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		z = B
		A = ak
		goto t
	}
	a7 = m.G1
	a8 = Fn786(m, l1, 1, a7+476257, 2, d+8+B+-1, 9-B)
	a = m.M
	C = a8
	goto d
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 9
	x = aZ
u:
	a0 = m.G1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+w+-2))) = uint8(a1)
	y = w + -1
	aj = int32(uint32(x) >> 4)
	if aj != 0 {
		w = y
		x = aj
		goto u
	}
	a2 = m.G1
	a3 = Fn786(m, l1, 1, a2+476257, 2, d+8+y+-1, 9-y)
	a = m.M
	C = a3
	goto d
s:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	I = 9
	J = bm
v:
	bn = m.G1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+85823+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+I+-2))) = uint8(bo)
	K = I + -1
	ao = int32(uint32(J) >> 4)
	if ao != 0 {
		I = K
		J = ao
		goto v
	}
	bp = m.G1
	bq = Fn786(m, n, 1, bp+476257, 2, e+8+K+-1, 9-K)
	a = m.M
	L = bq
	goto e
r:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 9
	G = bh
w:
	bi = m.G1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+477012+G&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+F+-2))) = uint8(bj)
	H = F + -1
	an = int32(uint32(G) >> 4)
	if an != 0 {
		F = H
		G = an
		goto w
	}
	bk = m.G1
	bl = Fn786(m, n, 1, bk+476257, 2, e+8+H+-1, 9-H)
	a = m.M
	L = bl
	goto e
j:
	bS = m.G1
	bT = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, bS+75102, 2)
	a = m.M
	if bT != 0 {
		c = ar
		goto a
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU + 521756
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aw
	p = b + 32
	bV = m.G0
	g = bV - aw
	m.G0 = g
	X = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ax&33554432 != 0 {
		goto x
	}
	if ax&67108864 != 0 {
		goto y
	}
	bW = Fn521(m, X, p)
	a = m.M
	ae = bW
f:
	m.G0 = g + 16
	if ae != 0 {
		c = W
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b8, b7+75099, 2)
	a = m.M
	if cb != 0 {
		c = W
		goto a
	}
	aA = o
	aB = j
	goto m
l:
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	S = 9
	T = bK
z:
	bL = m.G1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+85823+T&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+S+-2))) = uint8(bM)
	U = S + -1
	av = int32(uint32(T) >> 4)
	if av != 0 {
		S = U
		T = av
		goto z
	}
	bN = m.G1
	bO = Fn786(m, l1, 1, bN+476257, 2, f+8+U+-1, 9-U)
	a = m.M
	V = bO
	goto c
k:
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 9
	Q = bF
A:
	bG = m.G1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+477012+Q&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+P+-2))) = uint8(bH)
	R = P + -1
	au = int32(uint32(Q) >> 4)
	if au != 0 {
		P = R
		Q = au
		goto A
	}
	bI = m.G1
	bJ = Fn786(m, l1, 1, bI+476257, 2, f+8+R+-1, 9-R)
	a = m.M
	V = bJ
	goto c
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	ab = 9
	ac = b2
B:
	b3 = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+85823+ac&15))))
	*(*uint8)(unsafe.Add(a, uint32(g+8+ab+-2))) = uint8(b4)
	ad = ab + -1
	az = int32(uint32(ac) >> 4)
	if az != 0 {
		ab = ad
		ac = az
		goto B
	}
	b5 = m.G1
	b6 = Fn786(m, p, 1, b5+476257, 2, g+8+ad+-1, 9-ad)
	a = m.M
	ae = b6
	goto f
x:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 9
	Z = bX
C:
	bY = m.G1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+477012+Z&15))))
	*(*uint8)(unsafe.Add(a, uint32(g+8+Y+-2))) = uint8(bZ)
	aa = Y + -1
	ay = int32(uint32(Z) >> 4)
	if ay != 0 {
		Y = aa
		Z = ay
		goto C
	}
	b0 = m.G1
	b1 = Fn786(m, p, 1, b0+476257, 2, g+8+aa+-1, 9-aa)
	a = m.M
	ae = b1
	goto f
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, h, C, D, E, k, l, F, e, i, G, H, I, n, J int32
	var d, K, f, L, o, p, q, r, s, t, u, g, N, v, w, O int32
	var c, P, x, y, z, A int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, j, ak, al, am int64
	B = m.G0
	b = B - 128
	m.G0 = b
	h = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = Q
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if C != 2 {
		goto f
	}
	k = h + 507308
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1047(m, b+40, l, k)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != 1 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
f:
	D = m.G1
	E = Fn272(m, D+507304, b+112)
	a = m.M
	k = E
	goto g
i:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = V
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if G != 2 {
		goto j
	}
	n = i + 507324
k:
	Fn1047(m, b+40, l, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J != 1 {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto c
	}
	goto a
j:
	H = m.G1
	I = Fn272(m, H+507320, b+112)
	a = m.M
	n = I
	goto k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = 8
	Fn1053(m, b+16, f+g)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn1053(m, b+g, u+g)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	N = m.G2
	j = base.I64_extend_i32_u(N+g) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j | base.I64_extend_i32_u(b+80)
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j | base.I64_extend_i32_u(v+514900)
	w = 112
	Fn214(m, b+w, v+30481, b+40)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ak
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	c = m.Env.Malloc(m, w)
	a = m.M
	if c == 0 {
		goto i
	}
	P = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	al = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	goto c
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn848(m, b+40, b+28, l2, l3)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 1 {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn848(m, b+40, b+32, l2, l3)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L != 1 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + -1
	if p != o {
		goto e
	}
	Fn486(m, b+36)
	a = m.M
	goto e
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, t, Y, Z, aa, z, ab, A, ac, j, e, ad, k, u, f int32
	var g, ae, B, l, C, i, D, d, n, v, E, w, x, F, G, H int32
	var I, af, o, J, K, L, ag, N, ah, p, ai, y, q, aj, h, r int32
	var ak, O, P, Q, R, al, c, s, am, an, ao, S, T, ap, aq int32
	var ar, as, at, au, av, aw, U, ax, V, W, ay int64
	X = m.G0
	b = X - 64
	m.G0 = b
	t = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ar
	Y = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if Y != 2 {
		goto c
	}
	z = t + 508516
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1120(m, b+8, ab, z)
	a = m.M
	A = 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != A {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
a:
	m.G0 = b + 64
	return
c:
	Z = m.G1
	aa = Fn272(m, Z+508512, b+48)
	a = m.M
	z = aa
	goto d
f:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G1
	aq = m.G1
	Fn217(m, aq+69174, 41, ap+497352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2746(m, 20, 4)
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
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		u = A
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = m.Env.Malloc(m, e)
	a = m.M
	if k == 0 {
		goto l
	}
	if e == 0 {
		u = k
		goto b
	}
	base.MemoryCopy(m, k, ad, e)
	u = k
b:
	f = m.Env.Malloc(m, int32(20))
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967298
	Fn1121(m, b+8, l2, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = m.Env.Malloc(m, int32(16))
	a = m.M
	if l == 0 {
		goto j
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	i = m.Env.Malloc(m, int32(28))
	a = m.M
	if i == C {
		goto i
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = n & B
	aw = *(*int64)(unsafe.Add(a, uint32(d+v)))
	U = aw & -9187201950435737472
	if U != 0 {
		W = U
		F = v
		goto n
	}
	E = v
	w = 8
o:
	x = (E + w) & n
	ax = *(*int64)(unsafe.Add(a, uint32(d+x)))
	V = ax & -9187201950435737472
	if V == 0 {
		E = x
		w = w + 8
		goto o
	}
	W = V
	F = x
n:
	G = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(W)))>>3) + F) & n
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+G))))
	if H < 0 {
		o = G
		J = H
		goto p
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)))
	I = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay&-9187201950435737472))) >> 3)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	o = I
	J = af
p:
	K = int32(uint32(B) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(K)
	L = -8
	*(*uint8)(unsafe.Add(a, uint32(d+(o+L)&n+8))) = uint8(K)
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag - J&N
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah + N
	p = d + (0-o)*12
	*(*int32)(unsafe.Add(a, uint32(p+-4))) = i
	*(*int32)(unsafe.Add(a, uint32(p+L))) = l
	*(*int32)(unsafe.Add(a, uint32(p+-12))) = ae
	y = p
q:
	q = *(*int32)(unsafe.Add(a, uint32(y+-8)))
r:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = aj
s:
	if h == -1 {
		goto r
	}
	if h < 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = base.B2i32(r == h)
	if r == h {
		goto t
	}
	O = r
u:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	if ak == 0 {
		h = r
		goto s
	}
	P = y + -4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R <= -1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto f
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	am = 44
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if s < ao {
		goto v
	}
	Fn224(m, j)
	a = m.M
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = ai
	goto q
t:
	O = h + 1
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
}
func Fn1182(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, b, T, o, v, U, V, W, p, w, f, X, Y, x, y, z int32
	var g, Z, aa, A, B, C, h, ab, ac, D, E, i, ad, ae, af, ag int32
	var ah, F, ai, aj, j, ak, al, k, G, am, H, c, an, l, ao, ap int32
	var aq, q, n, I, ar, e, as, J, at, au, av, aw, r, ax, K, s int32
	var L, t, ay, d, N, O, az, u, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, R int64
	S = m.G0
	b = S - 112
	m.G0 = b
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	if o <= -1 {
		goto g
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = o + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	if U == 0 {
		goto h
	}
	Fn186(m)
	a = m.M
h:
	V = m.G2
	W = Fn512(m, l0, V+137)
	a = m.M
	if W != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto j
	}
	w = -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	if p != 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if 0 < Y {
		goto m
	}
	Fn224(m, f)
	a = m.M
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == z {
		goto b
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	if 0 < aa {
		goto n
	}
	Fn224(m, g)
	a = m.M
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == C {
		goto c
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if 0 < ac {
		goto o
	}
	Fn224(m, h)
	a = m.M
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u
	P = u
p:
	Q = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = aA + -1
	m.G0 = b + 112
	return P
q:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = m.G1
	ay = m.G0
	d = ay - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	N = m.G2
	R = 32
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(N+28)<<(uint(R)%64) | base.I64_extend_i32_u(d+O)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(N+O)<<(uint(R)%64) | base.I64_extend_i32_u(d)
	az = m.G1
	Fn217(m, az+3518, d+16, t+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G0
	r = aw - 16
	m.G0 = r
	if o != -1 {
		goto s
	}
	ax = m.G2
	K = 8
	s = m.G1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(ax+K)<<32 | base.I64_extend_i32_u(s+525684)
	Fn217(m, s+3861, r+K, s+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = -1
	goto p
t:
	au = *(*int32)(unsafe.Add(a, uint32(n+4)))
	av = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, q, au, av)
	a = m.M
	goto d
u:
	I = m.G1
	ar = m.G0
	e = ar - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 205095
	as = m.G2
	J = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(as+J)<<32 | base.I64_extend_i32_u(e)
	at = m.G1
	Fn217(m, at+3861, e+J, I+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if q != 0 {
		goto t
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao != 1 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = aq
	n = ap
	goto e
v:
	k = b + 8
	G = 0
	am = m.G0
	H = 48
	c = am - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(an)
	Fn3039(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aG
	m.G0 = c + H
	l = b + 48
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aK
	goto f
w:
	Fn189(m, b+48)
	a = m.M
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	ai = Fn436(m, b, F+206342, 16)
	a = m.M
	if ai != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	aB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(j))) = aC
	al = m.G1
	q = j
	n = al + 526028
	goto e
i:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto w
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	if af == 2 {
		goto x
	}
	Fn187(m, b+111)
	a = m.M
x:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	if ae != ah {
		goto v
	}
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = p
	goto k
m:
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
s:
	L = m.G1
	Fn217(m, L+205296, 125, L+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1207(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, b, T, o, v, U, V, W, p, w, f, X, Y, x, y, z int32
	var g, Z, aa, A, B, C, h, ab, ac, D, E, i, ad, ae, af, ag int32
	var ah, F, ai, aj, j, ak, al, k, G, am, H, c, an, l, ao, ap int32
	var aq, q, n, I, ar, e, as, J, at, au, av, aw, r, ax, K, s int32
	var L, t, ay, d, N, O, az, u, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, R int64
	S = m.G0
	b = S - 112
	m.G0 = b
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	if o <= -1 {
		goto g
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = o + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	if U == 0 {
		goto h
	}
	Fn186(m)
	a = m.M
h:
	V = m.G2
	W = Fn512(m, l0, V+141)
	a = m.M
	if W != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if p != 0 {
		goto j
	}
	w = -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = w
	if p != 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if f == 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if 0 < Y {
		goto m
	}
	Fn224(m, f)
	a = m.M
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = z
	g = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if g == z {
		goto b
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	if 0 < aa {
		goto n
	}
	Fn224(m, g)
	a = m.M
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if h == C {
		goto c
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if 0 < ac {
		goto o
	}
	Fn224(m, h)
	a = m.M
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = u
	P = u
p:
	Q = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = aA + -1
	m.G0 = b + 112
	return P
q:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = m.G1
	ay = m.G0
	d = ay - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	N = m.G2
	R = 32
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(N+28)<<(uint(R)%64) | base.I64_extend_i32_u(d+O)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(N+O)<<(uint(R)%64) | base.I64_extend_i32_u(d)
	az = m.G1
	Fn217(m, az+3518, d+16, t+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G0
	r = aw - 16
	m.G0 = r
	if o != -1 {
		goto s
	}
	ax = m.G2
	K = 8
	s = m.G1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(ax+K)<<32 | base.I64_extend_i32_u(s+525684)
	Fn217(m, s+3861, r+K, s+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = -1
	goto p
t:
	au = *(*int32)(unsafe.Add(a, uint32(n+4)))
	av = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, q, au, av)
	a = m.M
	goto d
u:
	I = m.G1
	ar = m.G0
	e = ar - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 205095
	as = m.G2
	J = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(as+J)<<32 | base.I64_extend_i32_u(e)
	at = m.G1
	Fn217(m, at+3861, e+J, I+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if q != 0 {
		goto t
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao != 1 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = aq
	n = ap
	goto e
v:
	k = b + 8
	G = 0
	am = m.G0
	H = 48
	c = am - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(an)
	Fn3039(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aG
	m.G0 = c + H
	l = b + 48
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aK
	goto f
w:
	Fn189(m, b+48)
	a = m.M
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	ai = Fn436(m, b, F+206342, 16)
	a = m.M
	if ai != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	aB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(j))) = aC
	al = m.G1
	q = j
	n = al + 526028
	goto e
i:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto w
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	if af == 2 {
		goto x
	}
	Fn187(m, b+111)
	a = m.M
x:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	if ae != ah {
		goto v
	}
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = p
	goto k
m:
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
s:
	L = m.G1
	Fn217(m, L+205296, 125, L+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, g, K, L, N, h, O, P, Q, R, S, p int32
	var T, e, i, l, j, q, U, r, c, V, W, f, n, s, X, Y int32
	var Z, t, u, aa, ab, v, ac, w, x, ad, y, ae, af, ag, ah, ai int32
	var z, aj, k, A, B, o, ak, d, C, D, al int32
	var E, am, an, ao, ap, aq, ar, F int64
	G = m.G0
	b = G - 80
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if I&16 != 0 {
		goto h
	}
	J = m.G6
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g {
		goto c
	}
	K = m.G6
	*(*int32)(unsafe.Add(a, uint32(K))) = g + 1
	if g == 1073741823 {
		goto c
	}
	L = m.G6
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	if g != 0 {
		goto c
	}
	N = m.G6
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c:
	E = m.Env.PyLong_AsLongLong(m, l1)
	a = m.M
	if E != -1 {
		goto d
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto d
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if Q == 2 {
		goto i
	}
	Fn187(m, b+79)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if P != S {
		goto j
	}
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	o = m.G1
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	C = m.G2
	F = 32
	D = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(C+28)<<(uint(F)%64) | base.I64_extend_i32_u(d+D)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(C+D)<<(uint(F)%64) | base.I64_extend_i32_u(d)
	al = m.G1
	Fn217(m, al+3518, d+16, o+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch aj + 1 {
	case 0:
		k = z
		goto f
	case 1:
		goto a
	default:
	}
	m.Env.Free(m, z)
	a = m.M
	goto a
l:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	goto a
j:
	j = b + 32
	q = 0
	U = m.G0
	r = 48
	c = U - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(V)
	Fn3039(m, c+36, c+47)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	m.G0 = c + r
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if W == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto n
	}
	m.T0[s].(func(*base.Module, int32))(m, n)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X == 0 {
		goto b
	}
	m.Env.Free(m, n)
	a = m.M
b:
	Fn345(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == -1 {
		goto o
	}
	ab = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(ab+45)<<32 | base.I64_extend_i32_u(b+64)
	v = m.G1
	ac = Fn421(m, b+12, v+517956, v+3861, b+24)
	a = m.M
	if ac == 0 {
		goto k
	}
	goto e
h:
	Fn423(m, b+24, l1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		l = 1
		goto g
	}
	i = m.Env.Malloc(m, e)
	a = m.M
	if i == 0 {
		goto l
	}
	if e == 0 {
		l = i
		goto g
	}
	base.MemoryCopy(m, i, p, e)
	l = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if T < 1 {
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	goto a
m:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	if !(0 < Z) {
		Fn224(m, f)
		a = m.M
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
o:
	w = b + 24
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn423(m, w, x)
	a = m.M
	ad = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(ad+46)<<32 | base.I64_extend_i32_u(w)
	y = m.G1
	ae = Fn421(m, b+12, y+517956, y+3861, b+64)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af < 1 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, ag)
	a = m.M
p:
	if ae != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	aq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = x
	goto f
}
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, g, o, k, J, p, e, K, L, N, O, P, h, q int32
	var Q, r, c, R, S, s, T, U, d, t, u, i, V, f, l, W int32
	var v, X, Y, j, Z, w, aa, ab, ac, x, y, z, A, ad, ae, B int32
	var C, D, af, E, ag int32
	var ah, ai, aj, ak, F, al, am, an, ao, ap, n, aq, ar, G int64
	H = m.G0
	b = H - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if g == 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	k = m.Env.PyDict_GetItemRef(m, I, g, b+32)
	a = m.M
	if k < o {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto h
	}
	p = 0
i:
	d = p
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if 0 <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 80
	al = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
b:
	m.G0 = b + 160
	return
k:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G1
	Fn167(m, U+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	s = 8
	F = base.I64_extend_i32_u(S+s) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F | base.I64_extend_i32_u(b+24)
	T = m.G1
	Fn347(m, l0+s, T+3932, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
g:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	if N == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if L == P {
		goto k
	}
	h = b + 80
	q = 0
	Q = m.G0
	r = 48
	c = Q - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	Fn3039(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
	m.G0 = c + r
	d = e
	goto c
h:
	p = J
	goto i
l:
	Fn189(m, b+80)
	a = m.M
	d = e
	goto c
j:
	if d == 0 {
		goto n
	}
	Fn431(m, b+32, d)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = 8
	m.T0[l6].(func(*base.Module, int32))(m, b+v)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	X = m.G2
	n = base.I64_extend_i32_u(X+v) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n | base.I64_extend_i32_u(b+24)
	Y = m.G1
	Fn214(m, b+144, Y+2208, b+120)
	a = m.M
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(j))) = aq
	if W == 0 {
		goto a
	}
	if l == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto r
	}
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa == 0 {
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad + 492944
	B = A
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
p:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	af = m.G2
	E = 8
	G = base.I64_extend_i32_u(af+E) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G | base.I64_extend_i32_u(b+24)
	ag = m.G1
	Fn347(m, l0+E, ag+3932, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	ar = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	B = 0
	goto s
q:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if !(0 < ac) {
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
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, g, o, k, J, p, e, K, L, N, O, P, h, q int32
	var Q, r, c, R, S, s, T, U, d, t, u, i, V, f, l, W int32
	var v, X, Y, j, Z, w, aa, ab, ac, x, y, z, A, ad, ae, B int32
	var C, D, af, E, ag int32
	var ah, ai, aj, ak, F, al, am, an, ao, ap, n, aq, G int64
	H = m.G0
	b = H - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if g == 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	k = m.Env.PyDict_GetItemRef(m, I, g, b+32)
	a = m.M
	if k < o {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto h
	}
	p = 0
i:
	d = p
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if 0 <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 80
	al = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
b:
	m.G0 = b + 160
	return
k:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G1
	Fn167(m, U+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	s = 8
	F = base.I64_extend_i32_u(S+s) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F | base.I64_extend_i32_u(b+24)
	T = m.G1
	Fn347(m, l0+s, T+3932, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
g:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	if N == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if L == P {
		goto k
	}
	h = b + 80
	q = 0
	Q = m.G0
	r = 48
	c = Q - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	Fn3039(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
	m.G0 = c + r
	d = e
	goto c
h:
	p = J
	goto i
l:
	Fn189(m, b+80)
	a = m.M
	d = e
	goto c
j:
	if d == 0 {
		goto n
	}
	Fn481(m, b+32, d)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = 8
	m.T0[l6].(func(*base.Module, int32))(m, b+v)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	X = m.G2
	n = base.I64_extend_i32_u(X+v) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n | base.I64_extend_i32_u(b+24)
	Y = m.G1
	Fn214(m, b+144, Y+2208, b+120)
	a = m.M
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(j))) = aq
	if W == 0 {
		goto a
	}
	if l == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto r
	}
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa == 0 {
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad + 492944
	B = A
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
p:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	af = m.G2
	E = 8
	G = base.I64_extend_i32_u(af+E) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G | base.I64_extend_i32_u(b+24)
	ag = m.G1
	Fn347(m, l0+E, ag+3932, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	B = 0
	goto s
q:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if !(0 < ac) {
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
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, g, o, k, I, p, e, J, K, L, N, O, h, q int32
	var P, r, c, Q, R, s, S, T, d, t, u, i, U, f, l, V int32
	var v, W, X, j, Y, w, Z, aa, ab, x, y, z, ac, A, B, ad int32
	var C, ae int32
	var af, ag, ah, ai, D, aj, ak, al, am, an, n, ao, ap, E, F int64
	G = m.G0
	b = G - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if g == 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	k = m.Env.PyDict_GetItemRef(m, H, g, b+32)
	a = m.M
	if k < o {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto h
	}
	p = 0
i:
	d = p
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if 0 <= k {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 80
	aj = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
b:
	m.G0 = b + 160
	return
k:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G1
	Fn167(m, T+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	s = 8
	D = base.I64_extend_i32_u(R+s) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D | base.I64_extend_i32_u(b+24)
	S = m.G1
	Fn347(m, l0+s, S+3932, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
g:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	if L == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if K == O {
		goto k
	}
	h = b + 80
	q = 0
	P = m.G0
	r = 48
	c = P - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Q)
	Fn3039(m, c+36, c+47)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	m.G0 = c + r
	d = e
	goto c
h:
	p = I
	goto i
l:
	Fn189(m, b+80)
	a = m.M
	d = e
	goto c
j:
	if d == 0 {
		goto n
	}
	Fn1328(m, b+32, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = 8
	m.T0[l6].(func(*base.Module, int32))(m, b+v)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	W = m.G2
	n = base.I64_extend_i32_u(W+v) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n | base.I64_extend_i32_u(b+24)
	X = m.G1
	Fn214(m, b+144, X+2208, b+120)
	a = m.M
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(j))) = ao
	if V == 0 {
		goto a
	}
	if l == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto r
	}
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z == 0 {
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac + 492944
	E = 1
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
p:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ad = m.G2
	C = 8
	F = base.I64_extend_i32_u(ad+C) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F | base.I64_extend_i32_u(b+24)
	ae = m.G1
	Fn347(m, l0+C, ae+3932, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	E = 0
	goto s
q:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if !(0 < ab) {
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
func Fn1512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, h, s, i, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, e, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, j, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, f, au, k, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, c, aE, aF, l, aG, n, o, p int32
	var d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, g int32
	var aS, aT int64
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, r+40840, 19)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if t != 0 {
		c = 1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto d
	}
	v = m.G1
	w = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, v+75093, 3)
	a = m.M
	if w != 0 {
		c = 1
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+49693, 10)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+209296, 2)
	a = m.M
	if G != 0 {
		c = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn783(m, H, I, J, K)
	a = m.M
	if L == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	aE = m.G2
	aF = m.G1
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	aG = Fn302(m, b+8, aF+52415, 7, b+4, aE+254)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	p = n | o
	if n != l {
		g = p
		goto b
	}
	if o&1 != 0 {
		g = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aH&128 != 0 {
		goto e
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aI+75274, 2)
	a = m.M
	g = aM
b:
	m.G0 = b + 32
	return g & 1
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Z&128 != 0 {
		goto f
	}
	aa = m.G1
	j = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+208540, 2)
	a = m.M
	if ae != 0 {
		c = j
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+49703, 16)
	a = m.M
	if aj != 0 {
		c = j
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+209296, 2)
	a = m.M
	if ao != 0 {
		c = j
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn783(m, ap, aq, ar, as)
	a = m.M
	c = at
	goto a
d:
	N = m.G1
	O = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, N+75096, 3)
	a = m.M
	if O != 0 {
		c = 1
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	Q = Fn838(m, b+16, P+49693, 10)
	a = m.M
	if Q != 0 {
		c = e
		goto a
	}
	R = m.G1
	S = Fn838(m, b+16, R+209296, 2)
	a = m.M
	if S != 0 {
		c = e
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = Fn783(m, U, V, b+16, T+521756)
	a = m.M
	if W != 0 {
		c = e
		goto a
	}
	X = m.G1
	Y = Fn838(m, b+16, X+75099, 2)
	a = m.M
	if Y != 0 {
		c = 1
		goto a
	}
	goto c
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	k = 16
	av = Fn838(m, b+k, au+49703, k)
	a = m.M
	if av != 0 {
		c = f
		goto a
	}
	aw = m.G1
	ax = Fn838(m, b+16, aw+209296, 2)
	a = m.M
	if ax != 0 {
		c = f
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = Fn783(m, az, aA, b+16, ay+521756)
	a = m.M
	if aB != 0 {
		c = f
		goto a
	}
	aC = m.G1
	aD = Fn838(m, b+16, aC+75099, 2)
	a = m.M
	c = aD
	goto a
e:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+208578, 1)
	a = m.M
	g = aR
	goto b
}
func Fn1521(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.M
	var p, ah, a, q, w, ai, x, y, z, aj, A, e, g, B, ak, al int32
	var C, D, E, F, am, G, H, r, s, I, an, J, t, ao, K, ap int32
	var L, N, k, aq, O, P, ar, Q, as, at, R, au, S, T, f, U int32
	var V, W, h, X, av, Y, Z, aa, ab, ac, aw, l, n, o, ax int32
	var u, c, v, d, ad, ae, af, ag, i, j, ay int64
	_, _, _, _ = aj, am, ap, av
	p = 0
	u = 0
	ah = m.G0
	a = ah - 160
	m.G0 = a
	c = base.I64_reinterpret_f64(l1)
	v = c & 4503599627370495
	q = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if q != 0 {
		goto c
	}
	d = c << 1 & 9007199254740990
d:
	ad = d & 1
	w = 2
	ai = base.B2i32(v == 0)
	if v == 0 {
		goto e
	}
	x = 3
f:
	ae = c & 9218868437227405312
	if ae == 0 {
		goto g
	}
	y = 4
h:
	if ae == 9218868437227405312 {
		goto i
	}
	z = y
j:
	switch z {
	default:
		i = d
		e = w
		g = p
		j = u
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
a:
	*(*uint16)(unsafe.Add(b, uint32(a)+136)) = uint16(g)
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*uint8)(unsafe.Add(b, uint32(a)+138)) = uint8(e)
	if 1 < uint32(e&255) {
		goto o
	}
	B = m.G1
	Fn2803(m, a+96, a+112, a+7)
	b = m.M
	ak = *(*int32)(unsafe.Add(b, uint32(a)+96))
	if ak == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(b, uint32(a)+104))
	*(*int32)(unsafe.Add(b, uint32(a)+152)) = al
	ay = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ay
q:
	J = *(*int32)(unsafe.Add(b, uint32(a)+148))
	if J == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+144))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if uint32(ao) <= 48 {
		goto s
	}
	K = B + 473874
	ap = base.B2i32(c < 0)
	if c < 0 {
		goto t
	}
	L = B + 75024
u:
	if c < 0 {
		goto v
	}
	N = 1
w:
	k = int32(*(*int16)(unsafe.Add(b, uint32(a)+152)))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = t
	aq = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(aq)
	O = J + -1
	if O != 0 {
		goto x
	}
	f = a + 36
	U = 3
y:
	if l2 != 0 {
		goto z
	}
	V = N
A:
	if l2 != 0 {
		goto B
	}
	W = base.I32_wrap_i64(int64(uint64(c) >> 63))
C:
	h = 1
	*(*uint16)(unsafe.Add(b, uint32(f)+12)) = uint16(h)
	X = 2
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(X)
	av = base.B2i32(k < h)
	if k < h {
		goto D
	}
	Y = h
E:
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = Y
	Z = m.G1
	if k < h {
		goto F
	}
	aa = Z + 76627
G:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = aa
	ab = k + -1
	ac = ab >> 31
	aw = ab ^ ac - ac
	*(*uint16)(unsafe.Add(b, uint32(f)+14)) = uint16(aw)
	l = W
	n = V
	o = U
b:
	*(*int32)(unsafe.Add(b, uint32(a)+108)) = o
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = l
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = a + 24
	ax = Fn2811(m, l0, a+96)
	b = m.M
	m.G0 = a + 160
	return ax
c:
	d = v | 4503599627370496
	goto d
n:
	aj = base.B2i32(d == 4503599627370496)
	if d == 4503599627370496 {
		goto H
	}
	af = d << 1
I:
	if d == 4503599627370496 {
		goto J
	}
	ag = 1
K:
	if d == 4503599627370496 {
		goto L
	}
	A = -1076
M:
	i = af
	e = base.I32_wrap_i64(ad) ^ 1
	g = A + q
	j = ag
	goto a
m:
	i = d
	e = base.I32_wrap_i64(ad) ^ 1
	g = q + -1075
	j = 1
	goto a
l:
	i = d
	e = 4
	g = p
	j = u
	goto a
k:
	i = d
	e = 3
	g = p
	j = u
	goto a
e:
	x = w
	goto f
g:
	y = x
	goto h
i:
	z = ai
	goto j
H:
	af = 18014398509481984
	goto I
J:
	ag = 2
	goto K
L:
	A = -1077
	goto M
s:
	T = m.G1
	Fn217(m, T+76596, 63, T+522048)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = m.G1
	Fn217(m, S+76563, 67, S+522032)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	au = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = au + 75034
	l = s
	n = r
	o = D
	goto b
O:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	as = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(as)
	at = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = at + 75025
	R = 1
	l = 0
	n = R
	o = R
	goto b
p:
	Fn2804(m, a+144, a+112, a+7)
	b = m.M
	goto q
o:
	C = e + -2
	if C&255 == 0 {
		goto O
	}
	D = 1
	E = m.G1
	F = E + 473874
	am = base.B2i32(c < 0)
	if c < 0 {
		goto P
	}
	G = E + 75024
Q:
	if c < 0 {
		goto R
	}
	H = 1
S:
	if l2 != 0 {
		goto T
	}
	r = H
U:
	if l2 != 0 {
		goto V
	}
	s = base.I32_wrap_i64(int64(uint64(c) >> 63))
W:
	I = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(I)
	if C&255 == I {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = an + 75028
	l = s
	n = r
	o = D
	goto b
P:
	G = F
	goto Q
R:
	H = F
	goto S
T:
	r = G
	goto U
V:
	s = 1
	goto W
t:
	L = K
	goto u
v:
	N = K
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = O
	P = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+48)) = uint16(P)
	*(*uint16)(unsafe.Add(b, uint32(a)+36)) = uint16(P)
	ar = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = ar + 76200
	Q = 1
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = Q
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = t + Q
	f = a + 60
	U = 5
	goto y
z:
	V = L
	goto A
B:
	W = 1
	goto C
D:
	Y = X
	goto E
F:
	aa = Z + 76628
	goto G
}
func Fn1660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, j, E, F, G, k, H, I, e, J, K, g, L, N, O int32
	var P, Q, h, n, R, o, c, S, T, f, l, p, U, V, W, q int32
	var r, i, s, t, u, X, v, w, x, y, d, z, A int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, B, C, ah, ai, aj, ak, al int64
	var am, an int64
	D = m.G0
	b = D - 176
	m.G0 = b
	j = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 175
	if E != 2 {
		goto c
	}
	k = j + 504636
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1112(m, b+8, H, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 176
	return
c:
	F = m.G1
	G = Fn272(m, F+504632, b+8)
	a = m.M
	k = G
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = m.Env.PyObject_IsInstance(m, J, e)
	a = m.M
	if -1 < K {
		goto f
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto g
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	if O == 2 {
		goto h
	}
	Fn187(m, b+175)
	a = m.M
h:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if N == Q {
		goto i
	}
	h = b + 136
	n = 0
	R = m.G0
	o = 48
	c = R - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	Fn3039(m, c+36, c+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
	m.G0 = c + o
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if T == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+160))
	l = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if l == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto l
	}
	m.T0[p].(func(*base.Module, int32))(m, l)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U == 0 {
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
a:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 57
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 59466
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u + 493408
n:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1735(m, b+88, l1, b+4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	B = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(w+33)<<(uint(C)%64) | base.I64_extend_i32_u(b+48)
	x = 8
	y = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(w+x)<<(uint(C)%64) | base.I64_extend_i32_u(y+514868)
	Fn214(m, b+76, y+30406, b+x)
	a = m.M
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 50
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	Fn189(m, b+136)
	a = m.M
	goto j
k:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if !(0 < W) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto n
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, h, B, C, D, k, l, E, e, i, F, G, H, n, I int32
	var d, J, f, K, o, p, q, r, s, t, u, g, L, v, c, N int32
	var w, x, y, z int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, j, ai int64
	A = m.G0
	b = A - 112
	m.G0 = b
	h = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = O
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if B != 2 {
		goto f
	}
	k = h + 505132
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1112(m, b+40, l, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E != 1 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
f:
	C = m.G1
	D = Fn272(m, C+505128, b+96)
	a = m.M
	k = D
	goto g
i:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = T
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if F != 2 {
		goto j
	}
	n = i + 505148
k:
	Fn1112(m, b+40, l, n)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if I != 1 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto c
	}
	goto a
j:
	G = m.G1
	H = Fn272(m, G+505144, b+96)
	a = m.M
	n = H
	goto k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = 8
	Fn1427(m, b+16, f+g)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn1427(m, b+g, u+g)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	L = m.G2
	j = base.I64_extend_i32_u(L+g) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j | base.I64_extend_i32_u(b+80)
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j | base.I64_extend_i32_u(v+514900)
	Fn214(m, b+96, v+30459, b+40)
	a = m.M
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 65
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	goto c
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1426(m, b+40, b+28, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J != 1 {
		goto n
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn1426(m, b+40, b+32, l2, l3)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 1 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + -1
	if p != o {
		goto e
	}
	Fn1372(m, b+36)
	a = m.M
	goto e
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, a6, b, ao, ap, aq, G, a7, a8, a9, ba, bb, ar, as, at, c int32
	var au, H, av, q, aw, bc, d, I, ax, ay, bd, az, aA, J, K, be int32
	var bf, bg, bh, bi, bj, bk, L, N, O, r, s, t, bl, e, P, aB int32
	var aC, bm, aD, aE, Q, R, bn, bo, bp, bq, br, aF, bs, l, n, bt int32
	var aG, f, u, aH, bu, g, S, aI, aJ, bv, aK, aL, T, U, bw, bx int32
	var by, bz, bA, bB, v, V, bC, W, w, X, aM, Y, x, Z, y, z int32
	var bD, h, aa, aN, aO, bE, aP, aQ, ab, ac, bF, bG, bH, bI, aR, bJ int32
	var o, bK, aS, bL, i, ad, A, aT, bM, j, ae, aU, aV, bN, aW, aX int32
	var af, ag, bO, bP, bQ, bR, bS, bT, bU, aY, B, ah, ai, C, aj, aZ int32
	var a0, p, D, E, F, bV, k, ak, a1, a2, bW, a3, a4, al, am, bX int32
	var bY, bZ, b0, b1, b2, a5, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc int64
	an = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	ao = l2 << 2
	if l2 == an {
		at = an
		goto d
	}
	ap = 0
	aq = ao
	G = l1
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	a8 = m.Env.PyUnicode_AsUTF8AndSize(m, a7, b+4)
	a = m.M
	if a8 != 0 {
		goto n
	}
	Fn239(m, b+24)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
a:
	m.G0 = b + 64
	return
d:
	c = l2 - base.B2i32(l2 != 0) + l4 + at + 2
	if c <= -1 {
		goto o
	}
	if c != 0 {
		goto p
	}
	H = 1
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if uint32(l4) <= uint32(c) {
		L = av
		N = H
		O = c
		goto e
	}
	q = b + 4
	aw = 1
	bc = m.G0
	d = bc - 16
	m.G0 = d
	I = l4 + 0
	if uint32(l4) <= uint32(I) {
		goto r
	}
	ax = 0
	Fn257(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = ar
	goto d
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = bb + ap
	as = aq + -4
	if as != 0 {
		ap = ar
		aq = as
		G = G + 4
		goto m
	}
	goto s
f:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cc
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b4
	if a5 == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, b5)
	a = m.M
	goto a
b:
	if D != p {
		goto g
	}
	E = b + 4
	F = 1
	bV = m.G0
	k = bV - 16
	m.G0 = k
	ak = F + D
	if uint32(F) <= uint32(ak) {
		goto t
	}
	a1 = 0
	Fn257(m, a1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a0 = m.G1
	Fn217(m, a0+201954, 35, a0+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	au = m.Env.Malloc(m, c)
	a = m.M
	if au == 0 {
		goto u
	}
	H = au
	goto q
e:
	if l4 == 0 {
		goto v
	}
	base.MemoryCopy(m, N+L, l3, l4)
v:
	r = L + l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if O != r {
		aF = N
		goto h
	}
	s = b + 4
	t = 1
	bl = m.G0
	e = bl - 16
	m.G0 = e
	P = t + O
	if uint32(t) <= uint32(P) {
		goto w
	}
	aB = 0
	Fn257(m, aB, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = bk
	N = bj
	O = bi
	goto e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = 8
	aA = ay << 1
	if uint32(I) < uint32(aA) {
		goto y
	}
	J = I
z:
	if uint32(J) < uint32(az) {
		goto A
	}
	K = J
B:
	Fn259(m, d+4, ay, bd, K, aw, aw)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if be != 1 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bf, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	J = aA
	goto z
A:
	K = az
	goto B
C:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bh
	m.G0 = d + 16
	goto x
h:
	bs = 91
	*(*uint8)(unsafe.Add(a, uint32(aF+r))) = uint8(bs)
	l = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 == 0 {
		p = l
		D = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aG = m.Env.PyUnicode_AsUTF8AndSize(m, bt, b+60)
	a = m.M
	if aG != 0 {
		goto D
	}
	Fn239(m, b+24)
	a = m.M
	a5 = n
	goto f
E:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = br
	goto h
w:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = 8
	aE = aC << 1
	if uint32(P) < uint32(aE) {
		goto F
	}
	Q = P
G:
	if uint32(Q) < uint32(aD) {
		goto H
	}
	R = Q
I:
	Fn259(m, e+4, aC, bm, R, t, t)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bn != 1 {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bo, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Q = aE
	goto G
H:
	R = aD
	goto I
J:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bq
	m.G0 = e + 16
	goto E
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(n-l) < uint32(f) {
		goto K
	}
	if f != 0 {
		v = l
		V = n
		goto i
	}
	W = l
	w = n
j:
	X = W + f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	if l2 == 1 {
		p = X
		D = w
		goto b
	}
	aM = ao + -4
	Y = l1 + 4
	x = X
	Z = w
L:
	if Z != x {
		goto k
	}
	y = b + 4
	z = 1
	bD = m.G0
	h = bD - 16
	m.G0 = h
	aa = z + Z
	if uint32(z) <= uint32(aa) {
		goto M
	}
	aN = 0
	Fn257(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == 0 {
		W = v
		w = V
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, bC+v, aG, f)
	W = v
	w = V
	goto j
K:
	u = b + 4
	aH = 1
	bu = m.G0
	g = bu - 16
	m.G0 = g
	S = f + l
	if uint32(f) <= uint32(S) {
		goto N
	}
	aI = 0
	Fn257(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = bB
	V = bA
	goto i
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aK = 8
	aL = aJ << 1
	if uint32(S) < uint32(aL) {
		goto P
	}
	T = S
Q:
	if uint32(T) < uint32(aK) {
		goto R
	}
	U = T
S:
	Fn259(m, g+4, aJ, bv, U, aH, aH)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != 1 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	T = aL
	goto Q
R:
	U = aK
	goto S
T:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bz
	m.G0 = g + 16
	goto O
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = 44
	*(*uint8)(unsafe.Add(a, uint32(aR+x))) = uint8(bJ)
	o = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aS = m.Env.PyUnicode_AsUTF8AndSize(m, bK, b+60)
	a = m.M
	if aS != 0 {
		goto U
	}
	Fn239(m, b+24)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = bL
	goto f
M:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aP = 8
	aQ = aO << 1
	if uint32(aa) < uint32(aQ) {
		goto V
	}
	ab = aa
W:
	if uint32(ab) < uint32(aP) {
		goto X
	}
	ac = ab
Y:
	Fn259(m, h+4, aO, bE, ac, z, z)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bF != 1 {
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bG, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ab = aQ
	goto W
X:
	ac = aP
	goto Y
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bI
	m.G0 = h + 16
	goto k
U:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(ad-o) {
		goto aa
	}
	A = b + 4
	aT = 1
	bM = m.G0
	j = bM - 16
	m.G0 = j
	ae = i + o
	if uint32(i) <= uint32(ae) {
		goto ab
	}
	aU = 0
	Fn257(m, aU, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = ai + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aZ = aM + -4
	if aZ != 0 {
		aM = aZ
		Y = Y + 4
		x = aj
		Z = C
		goto L
	}
	p = aj
	D = C
	goto b
l:
	if i == 0 {
		ai = B
		C = ah
		goto c
	}
	base.MemoryCopy(m, aY+B, aS, i)
	ai = B
	C = ah
	goto c
aa:
	if i == 0 {
		ai = o
		C = ad
		goto c
	}
	aY = aR
	B = o
	ah = ad
	goto l
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = bS
	B = bU
	ah = bT
	goto l
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = 8
	aX = aV << 1
	if uint32(ae) < uint32(aX) {
		goto ad
	}
	af = ae
ae:
	if uint32(af) < uint32(aW) {
		goto af
	}
	ag = af
ag:
	Fn259(m, j+4, aV, bN, ag, aT, aT)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bO != 1 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	af = aX
	goto ae
af:
	ag = aW
	goto ag
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bR
	m.G0 = j + 16
	goto ac
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b2 = 93
	*(*uint8)(unsafe.Add(a, uint32(b1+p))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	goto a
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a3 = 8
	a4 = a2 << 1
	if uint32(ak) < uint32(a4) {
		goto ai
	}
	al = ak
aj:
	if uint32(al) < uint32(a3) {
		goto ak
	}
	am = al
al:
	Fn259(m, k+4, a2, bW, am, F, F)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bX != 1 {
		goto am
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bY, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	al = a4
	goto aj
ak:
	am = a3
	goto al
am:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b0
	m.G0 = k + 16
	goto g
}
func Fn1783(m *base.Module, l0 int32, l1 int64) {
	d := m.M
	var k, l, N, n, g, O, P, o, p, h, q int64
	var Q, r, e, s, R, S, t, u, v, w, f, x, T, U, i, y int32
	var j, V, W, X, Y, z, A, a, B, C, D, E, F, G, H, I int32
	var J, K, L, b, c, Z int32
	if l1 < -62167219200 {
		goto c
	}
	if 253402300799 < l1 {
		goto d
	}
	k = l1 + 62167219200
	l = base.I64_div_u_s(k, int64(31536000))
	N = base.I64_div_u_s(k, int64(86400))
	if l1 < -62135683200 {
		o = 0
		goto e
	}
	n = -1
	g = l + n
	O = base.I64_div_u_s(g, int64(100))
	P = base.I64_div_u_s(g, int64(400))
	o = int64(uint64(g)>>2) - O + P ^ n
e:
	Q = base.I32_rem_u_s(base.I32_wrap_i64(N), int32(365))
	r = base.I32_wrap_i64(o + base.I64_extend_i32_u(Q))
	e = base.I32_wrap_i64(l)
	s = e & 65535
	R = base.I32_rem_u_s(s, int32(100))
	if R == 0 {
		goto f
	}
	t = e & 3
g:
	u = r + 1
	if 32767 <= uint32(r&65535) {
		goto h
	}
	z = base.B2i32(t == 0)
	A = e
	a = u
i:
	if z != 0 {
		goto j
	}
	B = a & 65535
	if uint32(B) < 32 {
		goto k
	}
	if uint32(B) < 60 {
		goto l
	}
	C = a & 65535
	if uint32(C) < 91 {
		goto m
	}
	if uint32(C) < 121 {
		goto n
	}
	D = a & 65535
	if uint32(D) < 152 {
		goto o
	}
	if uint32(D) < 182 {
		goto p
	}
	E = a & 65535
	if uint32(E) < 213 {
		goto q
	}
	if uint32(E) < 244 {
		goto r
	}
	F = a & 65535
	if uint32(F) < 274 {
		goto s
	}
	if uint32(F) < 305 {
		goto t
	}
	if uint32(a&65535) < 335 {
		goto u
	}
	b = 786432
	c = a + -78
a:
	p = 86400
	h = base.I64_rem_s(l1, p)
	if h < 0 {
		goto v
	}
	q = h
w:
	*(*uint32)(unsafe.Add(d, uint32(l0)+8)) = uint32(q)
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = c<<24 | b | A&65535
	Z = 0
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(Z)
	return
d:
	X = 38
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(X)
	Y = 1
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(Y)
	return
c:
	V = 37
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(V)
	W = 1
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(W)
	return
f:
	S = base.I32_rem_u_s(s, int32(400))
	t = S
	goto g
h:
	v = e
	w = u
x:
	f = v + -1
	x = f & 65535
	T = base.I32_rem_u_s(x, int32(100))
	if T == 0 {
		goto y
	}
	i = f & 3
z:
	if i != 0 {
		goto A
	}
	y = 366
B:
	j = base.I32_extend16_s(y + w)
	if j < 1 {
		v = f
		w = j
		goto x
	}
	z = base.B2i32(i == 0)
	A = f
	a = j
	goto i
y:
	U = base.I32_rem_u_s(x, int32(400))
	i = U
	goto z
A:
	y = 365
	goto B
C:
	b = 655360
	c = a + -18
	goto a
D:
	b = 589824
	c = a + 12
	goto a
E:
	b = 524288
	c = a + 43
	goto a
F:
	b = 458752
	c = a + 74
	goto a
G:
	b = 393216
	c = a + 104
	goto a
H:
	b = 327680
	c = a + -121
	goto a
I:
	b = 262144
	c = a + -91
	goto a
J:
	b = 196608
	c = a + -60
	goto a
K:
	b = 131072
	c = a + -31
	goto a
L:
	b = 65536
	c = a
	goto a
t:
	b = 655360
	c = a + -17
	goto a
s:
	b = 589824
	c = a + 13
	goto a
r:
	b = 524288
	c = a + 44
	goto a
q:
	b = 458752
	c = a + 75
	goto a
p:
	b = 393216
	c = a + 105
	goto a
o:
	b = 327680
	c = a + -120
	goto a
n:
	b = 262144
	c = a + -90
	goto a
m:
	b = 196608
	c = a + -59
	goto a
l:
	b = 131072
	c = a + -31
	goto a
k:
	b = 65536
	c = a
	goto a
b:
	b = 720896
	c = L
	goto a
j:
	G = a & 65535
	if uint32(G) < 32 {
		goto L
	}
	if uint32(G) < 61 {
		goto K
	}
	H = a & 65535
	if uint32(H) < 92 {
		goto J
	}
	if uint32(H) < 122 {
		goto I
	}
	I = a & 65535
	if uint32(I) < 153 {
		goto H
	}
	if uint32(I) < 183 {
		goto G
	}
	J = a & 65535
	if uint32(J) < 214 {
		goto F
	}
	if uint32(J) < 245 {
		goto E
	}
	K = a & 65535
	if uint32(K) < 275 {
		goto D
	}
	if uint32(K) < 306 {
		goto C
	}
	if uint32(a&65535) < 336 {
		goto M
	}
	b = 786432
	c = a + -79
	goto a
u:
	L = a + -48
	goto b
M:
	L = a + -49
	goto b
v:
	q = h + p
	goto w
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bg, b, aG, d, f, c, aH, aI, an, aJ, aK, aL, bh, bi, ag, o int32
	var aM, ah, aN, aO, aB, aC, bj, bk, bl, ao, aP, aQ, bm, aR, ap, bn int32
	var aS, aT, bo, aU, bp, aV, aW, aX, aY, bq, aq, br, aZ, a0, a1, a2 int32
	var a3 int32
	var bs, bt, bu, bv, bw, aD, a4, a5, bx, by, bz, bA, ar, as, ai, aj int64
	var w, x, y, z, A, B, C, ak, al, p, bB, bC, bD, g, D, E int64
	var F, G, H, I, J, bE, bF, h, q, bG, a6, bH, i, K, L, N int64
	var O, P, Q, R, a7, bI, j, r, a8, a9, bJ, k, S, T, U, V int64
	var W, X, Y, bK, l, s, ba, v, am, at, au, av, aw, ax, ay, az int64
	var t, n, Z, aa, ab, ac, ad, ae, af, e, u, bb, bc, aE, bd, be int64
	var aA, bf, aF, bL, bM int64
	_ = bi
	bg = m.G0
	b = bg - 144
	m.G0 = b
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	aG = 8
	d = b + aG
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aD = (bw + base.I64_extend_i32_u(c)) * 6364136223846793005
	if uint32(aG) < uint32(c) {
		goto d
	}
	if 1 < uint32(c) {
		goto e
	}
	a4 = 0
	if c != 1 {
		ar = a4
		as = a4
		goto b
	}
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = a5
	as = a5
b:
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	aj = ai ^ ar
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	B = 4278190080
	C = 8
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = ak ^ as
	p = (aj<<(uint(w)%64) | aj&x<<(uint(y)%64) | (aj&z<<(uint(A)%64) | aj&B<<(uint(C)%64)) | (int64(uint64(ai)>>(uint(C)%64))&B | int64(uint64(ai)>>(uint(A)%64))&z | (int64(uint64(ai)>>(uint(y)%64))&x | int64(uint64(ai)>>(uint(w)%64))))) * (al ^ -1)
	bB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	v = base.I64_rotl(p<<(uint(w)%64)|p&x<<(uint(y)%64)|(p&z<<(uint(A)%64)|p&B<<(uint(C)%64))|(int64(uint64(p)>>(uint(C)%64))&B|int64(uint64(p)>>(uint(A)%64))&z|(int64(uint64(p)>>(uint(y)%64))&x|int64(uint64(p)>>(uint(w)%64))))^(bB+aD)^(al<<(uint(w)%64)|al&x<<(uint(y)%64)|(al&z<<(uint(A)%64)|al&B<<(uint(C)%64))|(int64(uint64(ak)>>(uint(C)%64))&B|int64(uint64(ak)>>(uint(A)%64))&z|(int64(uint64(ak)>>(uint(y)%64))&x|int64(uint64(ak)>>(uint(w)%64)))))*aj, int64(23))
c:
	am = v ^ 255
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	t = (am<<(uint(at)%64) | am&au<<(uint(av)%64) | (am&aw<<(uint(ax)%64) | am&ay<<(uint(az)%64)) | (int64(uint64(v)>>(uint(az)%64))&ay | int64(uint64(v)>>(uint(ax)%64))&aw | (int64(uint64(v)>>(uint(av)%64))&au | int64(uint64(v)>>(uint(at)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t<<(uint(at)%64) | t&au<<(uint(av)%64) | (t&aw<<(uint(ax)%64) | t&ay<<(uint(az)%64)) | (int64(uint64(t)>>(uint(az)%64))&ay | int64(uint64(t)>>(uint(ax)%64))&aw | (int64(uint64(t)>>(uint(av)%64))&au | int64(uint64(t)>>(uint(at)%64)))) ^ am*3278503208170049880
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = (e<<(uint(Z)%64) | e&aa<<(uint(ab)%64) | (e&ac<<(uint(ad)%64) | e&ae<<(uint(af)%64)) | (int64(uint64(e)>>(uint(af)%64))&ae | int64(uint64(e)>>(uint(ad)%64))&ac | (int64(uint64(e)>>(uint(ab)%64))&aa | int64(uint64(e)>>(uint(Z)%64))))) * (n ^ -1)
	bb = base.I64_rotl((n<<(uint(Z)%64)|n&aa<<(uint(ab)%64)|(n&ac<<(uint(ad)%64)|n&ae<<(uint(af)%64))|(int64(uint64(n)>>(uint(af)%64))&ae|int64(uint64(n)>>(uint(ad)%64))&ac|(int64(uint64(n)>>(uint(ab)%64))&aa|int64(uint64(n)>>(uint(Z)%64)))))*e^(u<<(uint(Z)%64)|u&aa<<(uint(ab)%64)|(u&ac<<(uint(ad)%64)|u&ae<<(uint(af)%64))|(int64(uint64(u)>>(uint(af)%64))&ae|int64(uint64(u)>>(uint(ad)%64))&ac|(int64(uint64(u)>>(uint(ab)%64))&aa|int64(uint64(u)>>(uint(Z)%64))))), e)
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh != 0 {
		goto f
	}
	bi = Fn1833(m, l1, 1, l1+16)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = int64(uint64(bb) >> 25)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = 0
	ah = ag & base.I32_wrap_i64(bb)
	aN = aM
	aO = aM
	aB = 0
g:
	aE = *(*int64)(unsafe.Add(a, uint32(o+ah)))
	bd = aE ^ bc&127*72340172838076673
	be = (bd ^ -1) & (bd + -72340172838076673) & -9187201950435737472
	if be == 0 {
		goto h
	}
	aA = be
i:
	aC = o + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aA)))>>3)+ah)&ag)*136
	bj = *(*int32)(unsafe.Add(a, uint32(aC+-128)))
	if c != bj {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aC+-132)))
	bl = m.Env.Memcmp(m, f, bk, c)
	a = m.M
	if bl == 0 {
		goto k
	}
j:
	bf = (aA + -1) & aA
	if bf != 0 {
		aA = bf
		goto i
	}
h:
	aF = aE & -9187201950435737472
	if aN == 1 {
		ao = aB
		goto l
	}
	if aF == 0 {
		goto m
	}
	ao = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aF)))>>3) + ah) & ag
l:
	if aF&(aE<<1) != 0 {
		goto n
	}
	a1 = 1
	a2 = ao
o:
	a3 = aO + 8
	ah = (a3 + ah) & ag
	aN = a1
	aO = a3
	aB = a2
	goto g
d:
	if 16 < uint32(c) {
		goto p
	}
	bC = *(*int64)(unsafe.Add(a, uint32(d)))
	bD = *(*int64)(unsafe.Add(a, uint32(f)))
	g = bC ^ bD
	D = 56
	E = 65280
	F = 40
	G = 16711680
	H = 24
	I = 4278190080
	J = 8
	bE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(f+c+-8)))
	h = bE ^ bF
	q = (g<<(uint(D)%64) | g&E<<(uint(F)%64) | (g&G<<(uint(H)%64) | g&I<<(uint(J)%64)) | (int64(uint64(g)>>(uint(J)%64))&I | int64(uint64(g)>>(uint(H)%64))&G | (int64(uint64(g)>>(uint(F)%64))&E | int64(uint64(g)>>(uint(D)%64))))) * (h ^ -1)
	bG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	v = base.I64_rotl(q<<(uint(D)%64)|q&E<<(uint(F)%64)|(q&G<<(uint(H)%64)|q&I<<(uint(J)%64))|(int64(uint64(q)>>(uint(J)%64))&I|int64(uint64(q)>>(uint(H)%64))&G|(int64(uint64(q)>>(uint(F)%64))&E|int64(uint64(q)>>(uint(D)%64))))^(bG+aD)^(h<<(uint(D)%64)|h&E<<(uint(F)%64)|(h&G<<(uint(H)%64)|h&I<<(uint(J)%64))|(int64(uint64(h)>>(uint(J)%64))&I|int64(uint64(h)>>(uint(H)%64))&G|(int64(uint64(h)>>(uint(F)%64))&E|int64(uint64(h)>>(uint(D)%64)))))*g, int64(23))
	goto c
e:
	aH = f + c
	if !(3 < uint32(c)) {
		bx = int64(*(*uint8)(unsafe.Add(a, uint32(aH+-1))))
		by = int64(*(*uint16)(unsafe.Add(a, uint32(f))))
		ar = by
		as = bx
		goto b
	}
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(aH+-4))))
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	ar = bA
	as = bz
	goto b
p:
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	aI = f + c + -16
	bH = *(*int64)(unsafe.Add(a, uint32(aI)))
	i = a6 ^ bH
	K = 56
	L = 65280
	N = 40
	O = 16711680
	P = 24
	Q = 4278190080
	R = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	j = a7 ^ bI
	r = (i<<(uint(K)%64) | i&L<<(uint(N)%64) | (i&O<<(uint(P)%64) | i&Q<<(uint(R)%64)) | (int64(uint64(i)>>(uint(R)%64))&Q | int64(uint64(i)>>(uint(P)%64))&O | (int64(uint64(i)>>(uint(N)%64))&L | int64(uint64(i)>>(uint(K)%64))))) * (j ^ -1)
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	an = f
	aJ = c
	a9 = base.I64_rotl(r<<(uint(K)%64)|r&L<<(uint(N)%64)|(r&O<<(uint(P)%64)|r&Q<<(uint(R)%64))|(int64(uint64(r)>>(uint(R)%64))&Q|int64(uint64(r)>>(uint(P)%64))&O|(int64(uint64(r)>>(uint(N)%64))&L|int64(uint64(r)>>(uint(K)%64))))^(a8+aD)^(j<<(uint(K)%64)|j&L<<(uint(N)%64)|(j&O<<(uint(P)%64)|j&Q<<(uint(R)%64))|(int64(uint64(j)>>(uint(R)%64))&Q|int64(uint64(j)>>(uint(P)%64))&O|(int64(uint64(j)>>(uint(N)%64))&L|int64(uint64(j)>>(uint(K)%64)))))*i, int64(23))
q:
	bJ = *(*int64)(unsafe.Add(a, uint32(an)))
	k = a6 ^ bJ
	S = 56
	T = 65280
	U = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	bK = *(*int64)(unsafe.Add(a, uint32(an)+8))
	l = a7 ^ bK
	s = (k<<(uint(S)%64) | k&T<<(uint(U)%64) | (k&V<<(uint(W)%64) | k&X<<(uint(Y)%64)) | (int64(uint64(k)>>(uint(Y)%64))&X | int64(uint64(k)>>(uint(W)%64))&V | (int64(uint64(k)>>(uint(U)%64))&T | int64(uint64(k)>>(uint(S)%64))))) * (l ^ -1)
	ba = base.I64_rotl(s<<(uint(S)%64)|s&T<<(uint(U)%64)|(s&V<<(uint(W)%64)|s&X<<(uint(Y)%64))|(int64(uint64(s)>>(uint(Y)%64))&X|int64(uint64(s)>>(uint(W)%64))&V|(int64(uint64(s)>>(uint(U)%64))&T|int64(uint64(s)>>(uint(S)%64))))^(a9+a8)^(l<<(uint(S)%64)|l&T<<(uint(U)%64)|(l&V<<(uint(W)%64)|l&X<<(uint(Y)%64))|(int64(uint64(l)>>(uint(Y)%64))&X|int64(uint64(l)>>(uint(W)%64))&V|(int64(uint64(l)>>(uint(U)%64))&T|int64(uint64(l)>>(uint(S)%64)))))*k, int64(23))
	aK = 16
	aL = aJ + -16
	if uint32(aK) < uint32(aL) {
		an = an + aK
		aJ = aL
		a9 = ba
		goto q
	}
	v = ba
	goto c
m:
	a1 = 0
	a2 = aB
	goto o
a:
	m.G0 = b + 144
	return
k:
	aX = aC + -120
	aY = 120
	base.MemoryCopy(m, l0, aX, aY)
	base.MemoryCopy(m, aX, l3, aY)
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	if 0 < br {
		goto r
	}
	Fn224(m, aq)
	a = m.M
	goto a
n:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(o+ao))))
	if aP < 0 {
		aR = aP
		ap = ao
		goto s
	}
	bL = *(*int64)(unsafe.Add(a, uint32(o)))
	aQ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bL&-9187201950435737472))) >> 3)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o+aQ))))
	aR = bm
	ap = aQ
s:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	base.MemoryCopy(m, b+24, l3, int32(120))
	aS = base.I32_wrap_i64(bc) & 127
	*(*uint8)(unsafe.Add(a, uint32(o+ap))) = uint8(aS)
	aT = 8
	*(*uint8)(unsafe.Add(a, uint32(o+(ap+-8)&ag+aT))) = uint8(aS)
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bo - aR&aU
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bp + aU
	aV = 0
	aW = 136
	base.MemoryCopy(m, o+(aV-ap)*aW+-136, b+aT, aW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	goto a
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
}
func Fn1883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, h, k, l, E, F, n, G, o, H, p, e, i, q, r int32
	var I, s, J, K, L, N, O, f, t, P, d, Q, u, R, S, T int32
	var v, g, U, w, j, V, c, x, y, W, X, Y, Z, aa, z, A int32
	var B int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, C, ak, al, am, an int64
	var ao float64
	D = m.G0
	b = D - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < 0 {
		goto c
	}
	k = 3
d:
	switch k {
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
	case 6:
		goto j
	case 7:
		goto k
	}
	I = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= s {
		goto l
	}
	J = m.G15
	*(*int32)(unsafe.Add(a, uint32(J))) = s + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	K = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
a:
	m.G0 = b + 80
	return
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + -1
	if B != A {
		goto a
	}
	Fn1269(m, b+48)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + -1
	if z != 1 {
		goto a
	}
	Fn1268(m, b)
	a = m.M
	goto a
n:
	aa = m.G1
	Fn167(m, aa+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Z = m.G1
	Fn167(m, Z+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = m.G1
	Fn167(m, Y+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = m.G1
	Fn167(m, X+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = r
s:
	Fn2987(m, b+8, b+4, g, g+16)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto t
	}
	w = g + 32
	if w == r+q<<5 {
		goto b
	}
	g = w
	goto s
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Q = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn2986(m, b+8, u, u+R<<4, Q+524220)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + -1
	if v != 1 {
		goto a
	}
	Fn1269(m, b+48)
	a = m.M
	goto a
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	N = m.G31
	O = m.G19
	if L != 0 {
		goto v
	}
	f = N
w:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= t {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	goto r
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = m.Env.PyUnicode_FromStringAndSize(m, o, H)
	a = m.M
	if p == 0 {
		goto o
	}
	if 4294967293 < uint32(G+-1) {
		goto y
	}
	m.Env.Free(m, o)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
h:
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	n = m.Env.PyFloat_FromDouble(m, ao)
	a = m.M
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
g:
	Fn456(m, b+8, l1)
	a = m.M
	if h == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, E)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto u
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = m.Env.PyLong_FromLongLong(m, ab)
	a = m.M
	if l == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
c:
	k = h ^ -2147483648
	goto d
v:
	f = O
	goto w
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	j = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 523652
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	x = m.G2
	C = 32
	y = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(x+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+y)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(x+y)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	W = m.G1
	Fn217(m, W+3518, c+16, j+524236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, b, j, k, K, x, l, ah, c, y, L, ai, N, z, aj, ak int32
	var al, am, an, n, f, O, ao, ap, o, A, B, p, C, aq, ar, as int32
	var D, P, at, au, av, q, i, r, s, Q, E, aw, d, F, R, ax int32
	var S, G, ay, az, aA, aB, aC, t, g, T, aD, U, V, aE, u, W int32
	var X, Y, Z, H, v, aF, e, I, aa, aG, ab, J, aH, aI, aJ, aK int32
	var aL, w, ac, h, ad, ae, aM, aN, aO, aP int32
	var aQ, af int64
	ag = m.G0
	b = ag - 80
	m.G0 = b
	if l3 != 0 {
		goto j
	}
	base.MemoryCopy(m, b+8, l2, int32(72))
	if l5 != 0 {
		goto k
	}
	k = 1
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == -1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != K {
		goto b
	}
	l = b + 64
	ah = m.G0
	c = ah - 16
	m.G0 = c
	y = 4
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = L << 1
	if uint32(y) < uint32(N) {
		goto m
	}
	z = y
n:
	Fn259(m, c+y, L, ai, z, 8, 16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 1 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 80
	return
p:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aO = m.G1
	aP = m.G1
	Fn217(m, aP+206009, 145, aO+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aM = m.G1
	aN = m.G1
	Fn217(m, aN+206009, 145, aM+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O != 0 {
		goto v
	}
	ao = m.G1
	V = ao + 604684
w:
	base.MemoryCopy(m, b+8, l2, int32(72))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if aE <= 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == -1 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != Z {
		goto d
	}
	v = b + 64
	aF = m.G0
	e = aF - 16
	m.G0 = e
	I = 4
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ab = aa << 1
	if uint32(I) < uint32(ab) {
		goto z
	}
	J = I
A:
	Fn259(m, e+I, aa, aG, J, 8, 16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 1 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j = m.Env.Malloc(m, l5)
	a = m.M
	if j == 0 {
		goto u
	}
	if l5 == 0 {
		k = j
		goto a
	}
	base.MemoryCopy(m, j, l4, l5)
	k = j
	goto a
e:
	base.MemoryCopy(m, l0, b+8, int32(72))
	goto c
l:
	f = m.Env.Malloc(m, int32(48))
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto e
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = an + x<<4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x + 1
	goto e
m:
	z = N
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = am
	m.G0 = c + 16
	goto b
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = b + 64
	A = O << 4
	B = 0
C:
	base.MemoryCopy(m, b+8, l2, int32(72))
	p = ap + A
	C = p + -12
	aq = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	switch aq {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	if as <= 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
F:
	at = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	au = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	q = at
	i = D
	r = au
	s = 1
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == -1 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E != Q {
		goto g
	}
	aw = m.G0
	d = aw - 16
	m.G0 = d
	F = 4
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = R << 1
	if uint32(F) < uint32(S) {
		goto H
	}
	G = F
I:
	Fn259(m, d+F, R, ax, G, 8, 16)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay != 1 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	V = aD + 604684
	goto w
E:
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	af = 0 - aQ
	q = base.I32_wrap_i64(af)
	i = B
	r = base.I32_wrap_i64(int64(uint64(af) >> 32))
	s = 2
	goto f
D:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	q = av
	i = B
	r = 0
	s = 2
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	base.MemoryCopy(m, l2, b+8, int32(72))
	aD = m.G1
	U = A + -16
	if U != 0 {
		A = U
		B = i
		goto C
	}
	goto K
G:
	g = m.Env.Malloc(m, int32(48))
	a = m.M
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	T = 1
	goto h
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = aC + E<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	T = E + 1
	goto h
H:
	G = S
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aB
	m.G0 = d + 16
	goto g
i:
	ae = 72
	base.MemoryCopy(m, l2, b+8, ae)
	base.MemoryCopy(m, l0, l2, ae)
	goto c
y:
	h = m.Env.Malloc(m, int32(48))
	a = m.M
	if h == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto i
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = aL + H<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H + ac
	goto i
z:
	J = ab
	goto A
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aK
	m.G0 = e + 16
	goto d
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, N, av, O, aw, P, g, n, Q, o, ax, c, p, R, ay int32
	var S, q, az, aA, aB, aC, aD, aE, r, T, aF, aG, U, V, aH, W int32
	var h, s, X, t, aI, d, u, Y, aJ, Z, v, aK, aL, aM, aN, aO int32
	var aP, w, aa, aQ, aR, aS, aT, ab, aU, ac, i, x, ad, y, aV, e int32
	var z, ae, aW, af, A, aX, aY, aZ, a0, a1, a2, B, ag, a3, a4, ah int32
	var ai, a5, aj, j, C, ak, D, a6, f, E, al, a7, am, F, a8, a9 int32
	var ba, bb, bc, bd, G, an, be, bf, bg, bh, bi, bj, ao int32
	var k, bk, H, ap, bl, bm, bn, bo, I, aq, bp, bq, br, J, ar, bs int64
	var l, bt, K, as, bu, bv, bw, bx, L, at, by, bz, bA int64
	au = m.G0
	b = au - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av == -1 {
		goto h
	}
	if N == -1 {
		goto i
	}
	Fn2360(m, l0, l1, l2)
	a = m.M
a:
	m.G0 = b + 32
	return
j:
	ao = m.G1
	Fn217(m, ao+76515, 97, ao+518404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G1
	bj = m.G1
	Fn217(m, bj+76458, 115, bi+518404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if -1 < l {
		goto l
	}
	ab = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bt = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	ac = 0
	i = 1
	K = 0 - l
	x = ac
	ad = 4
	y = ac
m:
	if i+-1 != y {
		B = ad
		ag = y
		goto d
	}
	aV = m.G0
	e = aV - 16
	m.G0 = e
	z = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = ae << 1
	if uint32(z) < uint32(af) {
		goto n
	}
	A = z
o:
	Fn2826(m, e+z, ae, aW, A)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX != 1 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if N == -1 {
		goto q
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < k {
		goto r
	}
	O = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	P = 0
	g = 1
	H = 0 - k
	n = P
	Q = 4
	o = P
s:
	if g+-1 != o {
		r = Q
		T = o
		goto e
	}
	ax = m.G0
	c = ax - 16
	m.G0 = c
	p = 4
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = R << 1
	if uint32(p) < uint32(S) {
		goto t
	}
	q = p
u:
	Fn2826(m, c+p, R, ay, q)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az != 1 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar != int64(-9223372036854775807-1) {
		goto w
	}
	if J == -1 {
		goto j
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bs = base.I64_rem_s(ar, J)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	goto a
b:
	Fn2360(m, b, b+16, l2)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aT)
	a = m.M
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto a
r:
	if k != 0 {
		goto y
	}
	U = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	goto b
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aG)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r+n))) = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ap = int64(uint64(H) >> 32)
	if base.B2i32(ap == 0) == 0 {
		g = g + 1
		H = ap
		n = n + 4
		Q = r
		o = T
		goto s
	}
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	r = aD
	T = aE
	goto e
t:
	q = S
	goto u
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	m.G0 = c + 16
	goto A
y:
	V = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bo = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	W = 0
	h = 1
	I = k
	s = W
	X = 4
	t = W
B:
	if h+-1 != t {
		w = X
		aa = t
		goto f
	}
	aI = m.G0
	d = aI - 16
	m.G0 = d
	u = 4
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = Y << 1
	if uint32(u) < uint32(Z) {
		goto C
	}
	v = u
D:
	Fn2826(m, d+u, Y, aJ, v)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK != 1 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aL, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aR)
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w+s))) = base.I32_wrap_i64(I)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	aq = int64(uint64(I) >> 32)
	if base.B2i32(aq == 0) == 0 {
		h = h + 1
		I = aq
		s = s + 4
		X = w
		t = aa
		goto B
	}
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aO
	aa = aP
	goto f
C:
	v = Z
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	m.G0 = d + 16
	goto G
c:
	Fn2360(m, b, l1, b+16)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, bh)
	a = m.M
H:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto a
l:
	if l != 0 {
		goto I
	}
	ah = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	goto c
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(a4)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(B+x))) = base.I32_wrap_i64(K)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	as = int64(uint64(K) >> 32)
	if base.B2i32(as == 0) == 0 {
		i = i + 1
		K = as
		x = x + 4
		ad = B
		y = ag
		goto m
	}
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	B = a1
	ag = a2
	goto d
n:
	A = af
	goto o
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	m.G0 = e + 16
	goto K
I:
	ai = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	bx = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	aj = 0
	j = 1
	L = l
	C = aj
	ak = 4
	D = aj
L:
	if j+-1 != D {
		G = ak
		an = D
		goto g
	}
	a6 = m.G0
	f = a6 - 16
	m.G0 = f
	E = 4
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = al << 1
	if uint32(E) < uint32(am) {
		goto M
	}
	F = E
N:
	Fn2826(m, f+E, al, a7, F)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a8 != 1 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	by = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bf = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bf)
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(G+C))) = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	at = int64(uint64(L) >> 32)
	if base.B2i32(at == 0) == 0 {
		j = j + 1
		L = at
		C = C + 4
		ak = G
		D = an
		goto L
	}
	goto P
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	G = bc
	an = bd
	goto g
M:
	F = am
	goto N
O:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	m.G0 = f + 16
	goto Q
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, au, q, R, av, aw, r, I, e, ax, ay, S, v, w, h, f int32
	var az, aA, T, U, aB, aC, aD, aE, b, i, J, aF, aG, aH, aI, aJ int32
	var aK, V, aL, aM, aN, aO, W, j, k, g, s, x, aP, X, Y, y int32
	var z, aQ, Z, aa, ab, ac, A, ad, ae, af, ag, ah, ai, K, l, B int32
	var aR, aj, L, N, C, aS, O, ak, al, D, d, t, aT, am, P, aU int32
	var an, aV, E, F, ao, c, u, aW, ap, Q, aX, aq, aY, G, H, n int32
	var ar, as, aZ, o, a0, at, a1, a2 int32
	p = 0
	au = m.G0
	q = au - 16
	m.G0 = q
	if l3 == p {
		n = p
		goto a
	}
	R = q + 8
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 1 {
		goto n
	}
	S = l0 + 4
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(h) < uint32(f) {
		goto d
	}
	if uint32(v) < uint32(h) {
		goto d
	}
	if f == v {
		goto j
	}
	if f == 0 {
		goto p
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(w+f))))
	if az <= -65 {
		goto d
	}
p:
	if h == v {
		goto j
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(w+h))))
	if aA <= -65 {
		goto d
	}
j:
	T = h - f
	U = w + f
q:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(R))) = U
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aC != 1 {
		n = p
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE != 47 {
		n = p
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(i) < uint32(J) {
		goto r
	}
	if i == J {
		goto e
	}
s:
	a2 = m.G1
	Fn2784(m, b, J, 0, i, a2+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = m.G1
	as = 16
	aZ = m.G0
	o = aZ - as
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 54422
	a0 = m.G2
	at = 8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(a0+at)<<32 | base.I64_extend_i32_u(o)
	a1 = m.G1
	Fn217(m, a1+3861, o+at, ar+499912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	return n
d:
	aB = m.G1
	Fn258(m, w, v, f, h, aB+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		S = l0 + 12
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(r) {
		goto t
	}
	if r == e {
		goto f
	}
u:
	ay = m.G1
	Fn258(m, I, r, e, r, ay+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = r - e
	U = I + e
	goto q
t:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if ax < -64 {
		goto u
	}
	goto f
e:
	switch i + -2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		W = 0
	}
z:
	j = W
c:
	if j == 0 {
		n = p
		goto a
	}
	k = 0
A:
	g = l1 + k
	s = l2 - k
	if 7 < uint32(s) {
		goto B
	}
	if l2 == k {
		goto b
	}
	x = 0
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	if aP == 58 {
		L = x
		goto g
	}
	X = x + 1
	if s != X {
		x = X
		goto C
	}
	goto b
r:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(b+i))))
	if aF < -64 {
		goto s
	}
	goto e
D:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(aO == 1701603686)
	goto z
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	V = b + 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if (aK^29559|(aL^115))&65535 != 0 {
		goto E
	}
	j = 1
	goto c
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	j = base.B2i32(aJ == 29559)
	goto c
y:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	j = base.B2i32(aH^1886680168|(aI^115) == 0)
	goto c
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 1886680168 {
		goto D
	}
	j = 1
	goto c
E:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	j = base.B2i32((aM^29798|(aN^112))&65535 == 0)
	goto c
g:
	N = L + k
	C = N + 1
	if uint32(l2) <= uint32(N) {
		goto k
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if aS != 58 {
		goto k
	}
	O = l2 - C
	ak = l1 + l2
	al = l1 + C
	D = 0
F:
	if D != O {
		goto G
	}
	ao = O
H:
	c = al + ao
I:
	if c == ak {
		goto l
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if u <= -1 {
		goto J
	}
	G = u & 255
	H = c + 1
h:
	switch G + -35 {
	case 0, 28:
		goto l
	default:
		c = H
		goto I
	case 12:
		n = 0
		goto a
	}
B:
	Y = (g + 3) & -4
	if Y == g {
		goto K
	}
	y = Y - g
	z = 0
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	if aQ == 58 {
		L = z
		goto g
	}
	Z = z + 1
	if y != Z {
		z = Z
		goto L
	}
	aa = s + -8
	if uint32(aa) < uint32(y) {
		l = y
		goto m
	}
	ab = y
	ac = aa
M:
	A = ab
N:
	ad = 16843008
	ae = g + A
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = 976894522
	ah = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ai = -2139062144
	if (ad-(af^ag)|af)&(ad-(ah^ag)|ah)&ai != ai {
		l = A
		goto m
	}
	K = A + 8
	if uint32(K) <= uint32(ac) {
		A = K
		goto N
	}
	l = K
m:
	if s == l {
		goto b
	}
	B = 0
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+l+B))))
	if aR == 58 {
		goto P
	}
	aj = B + 1
	if l2-l-k != aj {
		B = aj
		goto O
	}
	goto b
K:
	ab = 0
	ac = s + -8
	goto M
P:
	L = B + l
	goto g
k:
	if uint32(C) <= uint32(l2) {
		k = C
		goto A
	}
	goto b
Q:
	ao = D
	goto H
G:
	d = al + D
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if t <= -1 {
		goto R
	}
	E = t & 255
	F = d + 1
i:
	if E == 47 {
		D = O - ak + F
		goto F
	}
	goto Q
R:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = aT & 63
	P = t & 31
	if !(4294967263 < uint32(t)) {
		E = P<<6 | am
		F = d + 2
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	an = am<<6 | aU&63
	if !(4294967280 <= uint32(t)) {
		E = an | P<<12
		F = d + 3
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	E = an<<6 | aV&63 | P<<18&1835008
	F = d + 4
	goto i
l:
	n = 1
	goto a
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ap = aW & 63
	Q = u & 31
	if !(4294967263 < uint32(u)) {
		G = Q<<6 | ap
		H = c + 2
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aq = ap<<6 | aX&63
	if !(4294967280 <= uint32(u)) {
		G = aq | Q<<12
		H = c + 3
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	G = aq<<6 | aY&63 | Q<<18&1835008
	H = c + 4
	goto h
}
func Fn2097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, am, an, ao, A, B, ap, aq, ar, C, as, at, au, D, av int32
	var aw, i, E, F, ax, e, j, G, H, ay, I, J, k, l, az, aA int32
	var aB, aC, aD, n, aE, K, L, aF, aG, N, aH, aI, o, O, P, aJ int32
	var f, p, Q, R, aK, S, T, q, r, aL, aM, aN, aO, aP, s, aQ int32
	var t, u, aR, v, U, V, aS, g, w, W, X, aT, Y, Z, x, y int32
	var aU, aV, aW, aX, aY, z, aZ, aa, ab, a0, ac, a1, h, a2, a3, a4 int32
	var ad, d, a5, a6, ae, a7, af, ag, a8, c int32
	var ah, a9, ba, bb, bc, bd, be, bf, ai, aj, ak int64
	al = m.G0
	b = al - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch am {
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
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	A = m.G2
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(A+32)<<(uint(ah)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(A+149)<<(uint(ah)%64) | base.I64_extend_i32_u(b+12)
	B = m.G1
	ap = Fn421(m, l1, B+517956, B+1285, b+16)
	a = m.M
	c = ap
a:
	m.G0 = b + 48
	return c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869188
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869192
	if uint32(h) < 5 {
		goto m
	}
	a3 = m.G1
	a4 = m.G0
	ad = 32
	d = a4 - ad
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	a5 = m.G2
	ai = base.I64_extend_i32_u(a5+ad) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai | base.I64_extend_i32_u(d+12)
	a6 = m.G1
	Fn217(m, a6+1375, d+16, a3+596976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 4
	a0 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(a0+300)<<32 | base.I64_extend_i32_u(b+44)
	ac = m.G1
	a1 = Fn421(m, l1, ac+517956, ac+3152, b+16)
	a = m.M
	c = a1
	goto a
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 14 < uint32(aR-v) {
		z = v
		goto b
	}
	U = 15
	V = 1
	aS = m.G0
	g = aS - 16
	m.G0 = g
	w = U + v
	if uint32(U) <= uint32(w) {
		goto n
	}
	W = 0
	Fn257(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 21 < uint32(aI-o) {
		s = o
		goto c
	}
	O = 22
	P = 1
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	p = O + o
	if uint32(O) <= uint32(p) {
		goto o
	}
	Q = 0
	Fn257(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	aG = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(aG+32)<<32 | base.I64_extend_i32_u(b+44)
	N = m.G1
	aH = Fn421(m, l1, N+517956, N+2004, b+16)
	a = m.M
	c = aH
	goto a
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 13 < uint32(aw-i) {
		n = i
		goto d
	}
	E = 14
	F = 1
	ax = m.G0
	e = ax - 16
	m.G0 = e
	j = E + i
	if uint32(E) <= uint32(j) {
		goto p
	}
	G = 0
	Fn257(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(au+32)<<32 | base.I64_extend_i32_u(b+44)
	D = m.G1
	av = Fn421(m, l1, D+517956, D+2073, b+16)
	a = m.M
	c = av
	goto a
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(ar+32)<<32 | base.I64_extend_i32_u(b+44)
	C = m.G1
	as = Fn421(m, l1, C+517956, C+2029, b+16)
	a = m.M
	c = as
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n + 14
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = aE + n
	L = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(K))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(K)+6)) = ba
	c = 0
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aD
	goto d
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 8
	J = H << 1
	if uint32(j) < uint32(J) {
		goto r
	}
	k = j
s:
	if uint32(k) < uint32(I) {
		goto t
	}
	l = k
u:
	Fn259(m, e+4, H, ay, l, F, F)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if az != 1 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = J
	goto s
t:
	l = I
	goto u
v:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	m.G0 = e + 16
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + 22
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = aQ + s
	u = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(t))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(t)+14)) = bd
	c = 0
	goto a
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = aP
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 8
	T = R << 1
	if uint32(p) < uint32(T) {
		goto x
	}
	q = p
y:
	if uint32(q) < uint32(S) {
		goto z
	}
	r = q
A:
	Fn259(m, f+4, R, aK, r, P, P)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != 1 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aM, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	q = T
	goto y
z:
	r = S
	goto A
B:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aO
	m.G0 = f + 16
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 15
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = aZ + z
	ab = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(aa))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(aa)+7)) = bf
	c = 0
	goto a
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = aY
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = 8
	Z = X << 1
	if uint32(w) < uint32(Z) {
		goto D
	}
	x = w
E:
	if uint32(x) < uint32(Y) {
		goto F
	}
	y = x
G:
	Fn259(m, g+4, X, aT, y, V, V)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aU != 1 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = Z
	goto E
F:
	y = Y
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	m.G0 = g + 16
	goto C
m:
	ae = b + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	af = m.G2
	aj = 32
	ak = base.I64_extend_i32_u(af+32) << (uint(aj) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(af+65)<<(uint(aj)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak | base.I64_extend_i32_u(b+8)
	ag = m.G1
	a8 = Fn421(m, l1, ag+517956, ag+2115, ae)
	a = m.M
	c = a8
	goto a
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, e, c, d, f, Y, z, Z, aa, ab, ac, ad, ae, A, af int32
	var B, ag, ah, ai, aj, u, k, ak, al, i, g, l, p, am, C, D int32
	var q, r, an, E, F, G, H, s, I, J, K, L, N, O, v, j int32
	var t, ao, P, w, n, ap, Q, x, aq, ar, as, at, au, av, R, aw int32
	var S, ax, ay, az, aA, y, o, T, U, aB, V, W, aC, h, aD, aE int32
	var aF, aG, aH, aI int64
	X = m.G0
	b = X - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = d + 1
	if f == 0 {
		goto g
	}
	if uint32(f) < uint32(e) {
		goto r
	}
	if f == e {
		goto g
	}
s:
	aE = m.G1
	Fn2784(m, c, e, f, e, aE+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = 8
	if e == f {
		h = z
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if Z != 47 {
		h = z
		goto a
	}
	if d == 0 {
		goto h
	}
	if uint32(d) < uint32(e) {
		goto t
	}
	if d == e {
		goto h
	}
u:
	aD = m.G1
	Fn2784(m, c, e, 0, d, aD+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if Y < -64 {
		goto s
	}
	goto g
a:
	m.G0 = b + 80
	return h
h:
	switch d + -2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
	}
c:
	k = 2
d:
	if l2 != 0 {
		goto l
	}
	if k&253 == 0 {
		goto l
	}
	h = 0
	goto a
t:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if aa <= -65 {
		goto u
	}
	goto h
i:
	k = u
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 1701603686 {
		goto c
	}
	u = 0
	goto i
w:
	A = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	B = c + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if (af^29559|(ag^115))&65535 == 0 {
		u = A
		goto i
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if (ah^29798|(ai^112))&65535 == 0 {
		u = A
		goto i
	}
	goto c
v:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29559 {
		goto c
	}
	k = 1
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ac^1886680168|(ad^115) != 0 {
		goto c
	}
	k = 1
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1886680168 {
		goto z
	}
	k = 1
	goto d
l:
	if l2 == 0 {
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ak != 91 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))))
	if al == 93 {
		goto b
	}
m:
	i = 0
A:
	g = l1 + i
	l = l2 - i
	if 7 < uint32(l) {
		goto B
	}
	if l2 == i {
		goto b
	}
	p = 0
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	if am == 58 {
		w = p
		goto j
	}
	C = p + 1
	if l != C {
		p = C
		goto C
	}
b:
	x = l2
D:
	if d == 0 {
		goto n
	}
	if uint32(d) < uint32(e) {
		goto E
	}
	if d != e {
		goto o
	}
n:
	switch d + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
e:
	o = 2
f:
	if o&255 != 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn3922(m, b+28, b+48)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if U == 255 {
		h = T
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(aB)
	aF = *(*int64)(unsafe.Add(a, uint32(b)+38))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+30))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(U)
	Fn3941(m, l0, b+60)
	a = m.M
K:
	h = 255
	goto a
j:
	n = w + i
	if uint32(l2) <= uint32(n) {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if ap != 58 {
		goto p
	}
	if n != 0 {
		x = n
		goto D
	}
	h = 5
	goto a
B:
	D = (g + 3) & -4
	if D == g {
		goto L
	}
	q = D - g
	r = 0
M:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	if an == 58 {
		w = r
		goto j
	}
	E = r + 1
	if q != E {
		r = E
		goto M
	}
	F = l + -8
	if uint32(F) < uint32(q) {
		j = q
		goto q
	}
	G = q
	H = F
N:
	s = G
O:
	I = 16843008
	J = g + s
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = 976894522
	N = *(*int32)(unsafe.Add(a, uint32(J+4)))
	O = -2139062144
	if (I-(K^L)|K)&(I-(N^L)|N)&O != O {
		j = s
		goto q
	}
	v = s + 8
	if uint32(v) <= uint32(H) {
		s = v
		goto O
	}
	j = v
q:
	if l == j {
		goto b
	}
	t = 0
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g+j+t))))
	if ao == 58 {
		goto Q
	}
	P = t + 1
	if l2-j-i != P {
		t = P
		goto P
	}
	goto b
L:
	G = 0
	H = l + -8
	goto N
Q:
	w = t + j
	goto j
p:
	Q = n + 1
	if uint32(Q) <= uint32(l2) {
		i = Q
		goto A
	}
	goto b
o:
	ar = m.G1
	Fn2784(m, c, e, 0, d, ar+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if -65 < aq {
		goto n
	}
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn3923(m, b+28, b+48)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if W == 255 {
		h = V
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(aC)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+38))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+30))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = aI
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	Fn3941(m, l0, b+8)
	a = m.M
	goto K
k:
	o = y
	goto f
R:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 1701603686 {
		goto e
	}
	y = 0
	goto k
G:
	R = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	S = c + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if (aw^29559|(ax^115))&65535 == 0 {
		y = R
		goto k
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if (ay^29798|(az^112))&65535 == 0 {
		y = R
		goto k
	}
	goto e
F:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if av != 29559 {
		goto e
	}
	o = 1
	goto f
I:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if at^1886680168|(au^115) != 0 {
		goto e
	}
	o = 1
	goto f
H:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 1886680168 {
		goto R
	}
	o = 1
	goto f
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, h, C, k, l, D, E, f, F, n, G, o, p, H, I int32
	var d, q, c, J, g, i, j, r, s, K, L, N, O, P, Q, R int32
	var t, u, S, T, e, U, v, w int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x, y, z int64
	var A, ai, aj, ak, al, am, an, ao, ap, aq int64
	B = m.G0
	b = B - 112
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1871(m, b+40, C+8, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == -1 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = h
a:
	m.G0 = b + 112
	return
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if o == 2 {
		goto f
	}
	p = o
g:
	if p&1 == 0 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if H&255 == 0 {
		goto i
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1871(m, b+40, I+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == -1 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn2198(m, b+40, D, E, f, k, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != -1 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
l:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if K != 2 {
		goto n
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(L)
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn1992(m, b+40, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 1 {
		goto o
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if 0 < R {
		goto p
	}
	Fn224(m, d)
	a = m.M
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto q
	}
	i = 1
c:
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto l
	}
	r = b + 8
	Fn2181(m, r, l2)
	a = m.M
	s = b + 40
	Fn2182(m, s, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483633
	base.MemoryCopy(m, j, s, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	p = G
	goto g
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = m.Env.Malloc(m, c)
	a = m.M
	if g == 0 {
		goto m
	}
	if c == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g, J, c)
	i = g
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2198(m, b+40, S, T, e, d, l2)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == -1 {
		goto r
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, S, T, aI, U, t, V, W, aJ, z, X, Y, o, A, Z int32
	var B, e, i, p, aK, aa, C, aL, ab, aM, c, d, k, ac, aN, aO int32
	var aP, aQ, ad, f, g, h, l, ae, af, D, ag, ah, ai, aj, ak, al int32
	var am, aR, an, ao, ap, aq, E, j, ar, aS, aT, aU, aV, u, q, aW int32
	var aX, aY, F, G, aZ, a0, a1, H, as, at, r, au, a2, a3, av, a4 int32
	var a5, I, aw, ax, s int32
	var a6, ay, J, az, K, L, v, N, aA, w, n, a7, O, a8, x, a9 int64
	var ba, bb, bc, bd, aB, aC, y, P, aD, be, bf, bg, bh, bi int64
	var aE, bj, Q, aF, bk, bl, R, aG float64
	aH = m.G0
	b = aH - 112
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < 0 {
		goto m
	}
	T = 3
n:
	switch T + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
j:
	I = m.Env.Malloc(m, int32(72))
	a = m.M
	if I == 0 {
		goto t
	}
	aw = b + 96
	Fn2181(m, aw, l1)
	a = m.M
	ax = b + 24
	Fn2182(m, ax, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	s = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	base.MemoryCopy(m, I, ax, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 112
	return
t:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aD = base.I64_clz(y) + P + -64
	bl = m.Env.X__powidf2(m, float64(2), base.I32_wrap_i64(aD))
	a = m.M
	if 1024 < uint64(aD) {
		goto u
	}
	R = base.F64_mul(bl, base.F64_convert_i64_u(y))
v:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if a5 != 0 {
		goto w
	}
	aG = base.F64_neg(R)
x:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aG
	goto c
k:
	y = aB
	P = base.I64_extend_i32_u(t)<<5 - aC
	goto f
y:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	aB = base.I64_extend_i32_u(av)
	aC = base.I64_extend_i32_u(base.I32_clz(av))
	goto k
r:
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bk = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bk
	goto c
z:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a2 != 0 {
		goto A
	}
	aF = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aF
	goto c
s:
	if l2 != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = 0
	B = o + A
	if A != 0 {
		goto C
	}
	f = o
	g = Z
	h = 0
a:
	if f == B {
		u = g
		q = h
		goto g
	}
	l = B
D:
	ae = -1
	af = l + ae
	D = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if ae < D {
		E = af
		j = D
		goto E
	}
	ag = l + -2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = base.I32_extend8_s(ah)
	if ai < -64 {
		goto F
	}
	ap = ag
	aq = ah & 31
G:
	E = ap
	j = aq<<6 | D&63
E:
	if uint32(j+-9) < 5 {
		goto d
	}
	if j == 32 {
		goto d
	}
	if uint32(j) < 133 {
		goto b
	}
	ar = int32(uint32(j) >> 8)
	switch ar + -22 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto I
	case 26:
		goto J
	default:
	}
	if ar != 0 {
		goto b
	}
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+462138+j&255))))
	if aV&1 == 0 {
		goto b
	}
d:
	if f != E {
		l = E
		goto D
	}
	u = g
	q = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - q
	*(*int32)(unsafe.Add(a, uint32(b))) = o + q
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2255(m, b+8, aW, aX)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY != 1 {
		goto K
	}
	Fn1823(m, b+96, o, A)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == -1 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2255(m, b+24, G, aZ)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a0 == 0 {
		goto L
	}
	if F == 0 {
		goto l
	}
	m.Env.Free(m, G)
	a = m.M
l:
	H = m.Env.Malloc(m, int32(72))
	a = m.M
	if H != 0 {
		goto M
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch t {
	case 0:
		y = ay
		P = ay
		goto f
	case 1:
		goto y
	default:
	}
	J = 0
	V = U + -4
	W = t << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(V+W)))
	az = base.I64_extend_i32_u(base.I32_clz(aJ))
	z = W
	K = J
	L = J - az
	v = J
N:
	N = 64 - v
	aA = (L + -1) & 31
	w = aA + 1
	if uint64(N) < uint64(w) {
		goto O
	}
	n = w
P:
	X = V + z
	if v == 64 {
		O = K
		goto Q
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	O = int64(uint64(a7)>>(uint(w-n)%64)) | K<<(uint(n)%64)
Q:
	if uint64(aA) < uint64(N) {
		x = O
		goto R
	}
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	x = O | base.I64_extend_i32_u(base.B2i32(a8<<(uint(n-w)%64) != 0))
R:
	Y = z + -4
	if Y != 0 {
		z = Y
		K = x
		L = L - n
		v = n + v
		goto N
	}
	if t != 0 {
		aB = x
		aC = az
		goto k
	}
	y = x
	P = 0
	goto f
p:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_convert_i64_s(a6)
	goto c
o:
	if l2 == 0 {
		goto z
	}
	goto j
m:
	T = S ^ -2147483648
	goto n
O:
	n = N
	goto P
C:
	e = o
	i = Z
S:
	p = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if p <= -1 {
		goto T
	}
	c = e + 1
	d = p & 255
h:
	k = c - e + i
	if uint32(d+-9) < 5 {
		goto e
	}
	if d == 32 {
		goto e
	}
	if uint32(d) < 133 {
		f = c
		g = k
		h = i
		goto a
	}
	ac = int32(uint32(d) >> 8)
	switch ac + -22 {
	case 0:
		goto U
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		f = c
		g = k
		h = i
		goto a
	case 10:
		goto V
	case 26:
		goto W
	default:
	}
	if ac != 0 {
		f = c
		g = k
		h = i
		goto a
	}
	aN = m.G1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+462138+d&255))))
	if aO&1 == 0 {
		f = c
		g = k
		h = i
		goto a
	}
e:
	if c != B {
		e = c
		i = k
		goto S
	}
	ad = 0
	u = ad
	q = ad
	goto g
T:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aa = aK & 63
	C = p & 31
	if !(4294967263 < uint32(p)) {
		c = e + 2
		d = C<<6 | aa
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ab = aa<<6 | aL&63
	if !(4294967280 <= uint32(p)) {
		c = e + 3
		d = ab | C<<12
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	c = e + 4
	d = ab<<6 | aM&63 | C<<18&1835008
	goto h
V:
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+462138+d&255))))
	if aQ&2 == 0 {
		f = c
		g = k
		h = i
		goto a
	}
	goto e
W:
	if d != 12288 {
		f = c
		g = k
		h = i
		goto a
	}
	goto e
U:
	if d != 5760 {
		f = c
		g = k
		h = i
		goto a
	}
	goto e
X:
	u = g - f + l
	q = h
	goto g
F:
	aj = l + -3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = base.I32_extend8_s(ak)
	if al < -64 {
		goto Y
	}
	an = aj
	ao = ak & 15
Z:
	ap = an
	aq = ao<<6 | ai&63
	goto G
Y:
	am = l + -4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = am
	ao = aR&7<<6 | al&63
	goto Z
b:
	goto X
I:
	aS = m.G1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+462138+j&255))))
	if aT&2 != 0 {
		goto d
	}
	goto b
J:
	if j == 12288 {
		goto d
	}
	goto b
H:
	if j == 5760 {
		goto d
	}
	goto b
i:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
K:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Q = bj
	goto i
L:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		Q = aE
		goto i
	}
	m.Env.Free(m, G)
	a = m.M
	Q = aE
	goto i
M:
	as = b + 96
	Fn2181(m, as, l1)
	a = m.M
	at = b + 24
	Fn2182(m, at, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	r = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	base.MemoryCopy(m, H, at, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
A:
	aF = float64(1)
	goto B
u:
	R = math.Float64frombits(uint64(0x7ff0000000000000))
	goto v
w:
	aG = R
	goto x
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, r, s, H, I, J, K, t, u, v, o, w, x, y int32
	var f, L, h, p, d, i, q, g, N, j, k, O, P, Q, R, S int32
	var l, z, T, A, c, U, n, V, B, C, D, e, W, X, E, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax int64
	F = m.G0
	b = F - 160
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if r == 2 {
		goto g
	}
	s = r
h:
	if s&1 == 0 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if H&255 == 0 {
		goto j
	}
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((I+-1)&255) {
		goto k
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(J)
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2350(m, b+72, K, l2, l3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u != -1 {
		goto l
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= w {
		y = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x == 0 {
		goto b
	}
	y = x
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
a:
	m.G0 = b + 160
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if j != 0 {
		goto n
	}
	e = b + 8
	W = Fn2049(m, e)
	a = m.M
	if W != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = at
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = X
	goto a
p:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = m.G1
	Fn167(m, V+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	goto a
r:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if g == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	j = m.Env.PyObject_CallOneArg(m, N, g)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	B = 0
	goto c
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto v
	}
	p = 1
e:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto s
	}
	if l3 == 0 {
		q = 1
		goto f
	}
	i = m.Env.Malloc(m, l3)
	a = m.M
	if i == 0 {
		goto r
	}
	if l3 == 0 {
		q = i
		goto f
	}
	base.MemoryCopy(m, i, l2, l3)
	q = i
f:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	s = G
	goto h
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = m.Env.Malloc(m, f)
	a = m.M
	if h == 0 {
		goto t
	}
	if f == 0 {
		p = h
		goto e
	}
	base.MemoryCopy(m, h, L, f)
	p = h
	goto e
u:
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto w
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if Q == 2 {
		goto x
	}
	Fn187(m, b+159)
	a = m.M
x:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if P == S {
		goto p
	}
	l = b + 120
	z = 0
	T = m.G0
	A = 48
	c = T - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ad
	m.G0 = c + A
y:
	n = b + 120
	ae = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	B = 1
	goto c
w:
	Fn189(m, b+120)
	a = m.M
	goto y
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto a
o:
	au = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	E = b + 72
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1289(m, E|4, Y, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn2345(m, l0, E, l2, l3)
	a = m.M
	Fn656(m, b+40)
	a = m.M
	goto a
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, i, f, B int64
	var ah, b, ai, C, aj, ak, v, D, al, E, F, am, an, c, w, s int32
	var x, G, j, H, ao, d, I, t, y, k, e, J, u, z, l, A int32
	var K, ap, aq, ar, as, n, o, p, q, g, h, L, N, at int32
	r = 0
	ah = m.G0
	b = ah - 48
	m.G0 = b
	Fn1817(m, b+24, l1, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai != 1 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch ak + -1 {
	case 0, 1:
		goto j
	default:
	case 13:
		goto k
	}
d:
	Fn1818(m, b+12, l1, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == -2 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1817(m, b+24, F, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto m
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto n
	}
	w = 1
	if l2 == 0 {
		x = w
		goto e
	}
	s = m.Env.Malloc(m, l2)
	a = m.M
	if s == 0 {
		goto o
	}
	if l2 == 0 {
		x = s
		goto e
	}
	base.MemoryCopy(m, s, l1, l2)
	x = s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	G = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	j = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = U
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch ao + G {
	case 0:
		goto p
	case 1:
		goto q
	default:
		n = H
		o = w
		p = c
		i = r
	}
b:
	if E < 1 {
		q = n
		g = o
		h = p
		f = i
		goto a
	}
	m.Env.Free(m, F)
	a = m.M
	q = n
	g = o
	h = p
	f = i
a:
	if q == -1 {
		goto r
	}
	L = g
	N = h
	B = f
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
t:
	m.G0 = b + 48
	return
r:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
c:
	n = H
	o = w
	p = c
	i = r
	goto b
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, as)
	a = m.M
	goto c
o:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar != 0 {
		goto f
	}
	goto c
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto c
	}
	goto f
m:
	A = -1
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == A {
		goto y
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = A
	o = ap
	p = K
	i = af
	goto b
l:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	J = 1
	if l2 == 0 {
		z = J
		goto g
	}
	u = m.Env.Malloc(m, l2)
	a = m.M
	if u == 0 {
		goto u
	}
	if l2 == 0 {
		z = u
		goto g
	}
	base.MemoryCopy(m, u, l1, l2)
	z = u
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	l = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ae
	L = J
	N = e
	B = r
	goto s
k:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto x
	}
	I = 1
	if l2 == 0 {
		y = I
		goto h
	}
	t = m.Env.Malloc(m, l2)
	a = m.M
	if t == 0 {
		goto w
	}
	if l2 == 0 {
		y = t
		goto h
	}
	base.MemoryCopy(m, t, l1, l2)
	y = t
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	k = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Z
	q = 0
	g = I
	h = d
	f = r
	goto a
j:
	if aj == 0 {
		goto d
	}
	m.Env.Free(m, C)
	a = m.M
	goto d
i:
	v = -1
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D != v {
		O = *(*int64)(unsafe.Add(a, uint32(b)+40))
		al = *(*int32)(unsafe.Add(a, uint32(b)+36))
		q = v
		g = al
		h = D
		f = O
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	q = v
	g = 0
	h = -2147483648
	f = P
	goto a
y:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	n = A
	o = C
	p = -2147483648
	i = ag
	goto b
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, c, Y, b, f, g, d int32
	var Z, aa, ab, ac, ad int64
	switch l2 + -1 {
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
	default:
	}
a:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto i
	}
	if l2 == 0 {
		g = 1
		goto c
	}
	f = m.Env.Malloc(m, l2)
	a = m.M
	if f == 0 {
		goto j
	}
	if l2 == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, f, l1, l2)
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	d = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	return
b:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((W+-65)&255) < 26 {
		goto l
	}
	X = 0
m:
	if (X|W)&255 != 111 {
		goto a
	}
	c = k
	goto b
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((O+-65)&255) < 26 {
		goto n
	}
	P = 0
o:
	if (P|O)&255 != 116 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((Q+-65)&255) < 26 {
		goto p
	}
	R = 0
q:
	if (R|Q)&255 != 114 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((S+-65)&255) < 26 {
		goto r
	}
	T = 0
s:
	if (T|S)&255 != 117 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((U+-65)&255) < 26 {
		goto t
	}
	V = 0
u:
	if (V|U)&255 != 101 {
		goto a
	}
	c = 1
	goto b
v:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((J+-65)&255) < 26 {
		goto w
	}
	K = 0
x:
	if (K|J)&255 != 101 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((L+-65)&255) < 26 {
		goto y
	}
	N = 0
z:
	if (N|L)&255 != 115 {
		goto a
	}
	c = 1
	goto b
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((H+-65)&255) < 26 {
		goto B
	}
	I = 0
C:
	if (I|H)&255 != 110 {
		goto a
	}
	c = 1
	goto b
D:
	G = 1
	if e == 49 {
		c = G
		goto b
	}
	switch j + -116 {
	case 0, 5:
		c = G
		goto b
	default:
		goto a
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((v+-65)&255) < 26 {
		goto E
	}
	w = 0
F:
	if (w|v)&255 != 102 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((x+-65)&255) < 26 {
		goto G
	}
	y = 0
H:
	if (y|x)&255 != 97 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((z+-65)&255) < 26 {
		goto I
	}
	A = 0
J:
	if (A|z)&255 != 108 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((B+-65)&255) < 26 {
		goto K
	}
	C = 0
L:
	if (C|B)&255 != 115 {
		goto a
	}
	D = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((E+-65)&255) < 26 {
		goto M
	}
	F = D
N:
	if (F|E)&255 != 101 {
		goto a
	}
	c = D
	goto b
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((o+-65)&255) < 26 {
		goto O
	}
	p = 0
P:
	switch (p|o)&255 + -111 {
	case 0:
		goto Q
	default:
		goto a
	case 10:
		goto v
	}
e:
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((l+-65)&255) < 26 {
		goto R
	}
	n = k
S:
	switch (n|l)&255 + -110 {
	case 0:
		goto k
	case 1:
		goto A
	default:
		goto a
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e == 48 {
		c = 0
		goto b
	}
	h = 0
	if uint32((e+-65)&255) < 26 {
		goto T
	}
	i = h
U:
	j = i | e
	switch j + -102 {
	case 0, 8:
		c = h
		goto b
	default:
		goto D
	}
T:
	i = 32
	goto U
R:
	n = 32
	goto S
Q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((q+-65)&255) < 26 {
		goto V
	}
	r = 0
W:
	if (r|q)&255 != 102 {
		goto a
	}
	s = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((t+-65)&255) < 26 {
		goto X
	}
	u = s
Y:
	if (u|t)&255 == 102 {
		c = s
		goto b
	}
	goto a
O:
	p = 32
	goto P
V:
	r = 32
	goto W
X:
	u = 32
	goto Y
E:
	w = 32
	goto F
G:
	y = 32
	goto H
I:
	A = 32
	goto J
K:
	C = 32
	goto L
M:
	F = 32
	goto N
B:
	I = 32
	goto C
w:
	K = 32
	goto x
y:
	N = 32
	goto z
n:
	P = 32
	goto o
p:
	R = 32
	goto q
r:
	T = 32
	goto s
t:
	V = 32
	goto u
l:
	X = 32
	goto m
j:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bk, h, r, T, s, bl, U, bm, V, W, X, bn, Y, bo, Z, aa int32
	var ab, ac, ad, bp, ae, af, ag, ah, ai, aj, ak, z, al, A, am, an int32
	var bq, br, ao, ap, B, aq, ar, e, f, g, bs, bt, C, t, bu, as int32
	var at, l, D, E, n, u, bv, au, bw, F, G, av, bx, aw, ax, ay int32
	var az, aA, H, I, by, aB, aC, aD, aE, aF, aG, v, p, bz, aH, w int32
	var aI, bA, bB, aJ, aK, aL, aM, x, aN, bC, bD, J, aO, K, bE, bF int32
	var bG, bH, aP, aQ, b, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var c, d, bI, bJ, bK, bL, bM, i, a2, a3, bN, bO, j, y, L, N int32
	var bP, a4 int32
	var a5, a6, a7, a8, q, O, bQ, a9, ba, k, P, bR, bb, bc, bd, Q int64
	var o, be, bf, bS, bg, R, bT, bU, bh, bi, S, bj int64
	_ = bw
	bk = m.G0
	h = bk - 32
	m.G0 = h
	r = h + 20
	if 10 <= uint32(l2) {
		goto n
	}
	T = 1
	e = T
	f = 0
	g = T
b:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(r+e))) = uint8(f)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if bs != 0 {
		goto o
	}
	if 10 < uint32(l2) {
		t = 1
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+22))
	N = bt
p:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(N) >> (uint(a4) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N << (uint(a4) % 32)
q:
	m.G0 = h + 32
	return
n:
	s = 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	U = (bl + -48) & 255
	if !(uint32(U) <= 9) {
		e = 1
		f = s
		g = 1
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	V = bm + -48
	if !(uint32(V&255) <= 9) {
		e = 1
		f = s
		g = 1
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if !(uint32((W+-48)&255) <= 9) {
		e = 1
		f = s
		g = 1
		goto b
	}
	X = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	Y = bn + -48
	if 9 < uint32(Y&255) {
		e = X
		f = s
		g = X
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bo != 45 {
		e = 1
		f = 3
		g = 1
		goto b
	}
	Z = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if !(uint32((aa+-48)&255) <= 9) {
		e = 1
		f = Z
		g = 1
		goto b
	}
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if 9 < uint32((ac+-48)&255) {
		e = ab
		f = Z
		g = ab
		goto b
	}
	ad = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bp != 45 {
		e = ad
		f = 3
		g = ad
		goto b
	}
	ae = 7
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if !(uint32((af+-48)&255) <= 9) {
		e = 1
		f = ae
		g = 1
		goto b
	}
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if 9 < uint32((ah+-48)&255) {
		e = ag
		f = ae
		g = ag
		goto b
	}
	ai = 1
	aj = 20
	ak = aa*10 + ac + -16
	z = ak & 255
	if !(uint32(z) <= 12) {
		e = ai
		f = aj
		g = 1
		goto b
	}
	al = 255
	A = V&al*100 + U*1000 + (W*10+32)&254 + Y&al
	am = int32(1) << (uint(z) % 32)
	if am&5546 != 0 {
		B = 31
		goto g
	}
	if am&2640 != 0 {
		goto r
	}
	if z != 2 {
		e = ai
		f = aj
		g = 1
		goto b
	}
	an = A & 65535
	bq = base.I32_rem_u_s(an, int32(100))
	if bq == 0 {
		goto s
	}
	ao = A & 3
t:
	if ao != 0 {
		goto u
	}
	ap = 29
v:
	B = ap
g:
	aq = ah + af*10
	if uint32((aq+-17)&255) < uint32(B) {
		goto w
	}
	ar = 1
	e = ar
	f = 21
	g = ar
	goto b
s:
	br = base.I32_rem_u_s(an, int32(400))
	ao = br
	goto t
r:
	B = 30
	goto g
u:
	ap = 28
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(A)
	e = 5
	f = aq + -16
	g = 0
	goto b
c:
	a2 = m.G1
	a3 = i & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(a2+490804+a3))))
	bO = *(*int32)(unsafe.Add(a, uint32(a2+600240+a3<<2)))
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto x
	}
	if l2 == 0 {
		L = 1
		goto h
	}
	y = m.Env.Malloc(m, l2)
	a = m.M
	if y == 0 {
		goto y
	}
	if l2 == 0 {
		L = y
		goto h
	}
	base.MemoryCopy(m, y, l1, l2)
	L = y
h:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto q
d:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	au = bv + -48
	if 9 < uint32(au&255) {
		i = l
		goto c
	}
	a5 = base.I64_extend_i32_u(au) & 255
	bw = base.B2i32(17 < uint32(n))
	if 17 < uint32(n) {
		goto z
	}
	F = n
A:
	if F == 0 {
		a8 = a5
		goto B
	}
	G = u
	a6 = a5
	av = F
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aw = bx + -48
	if 9 < uint32(aw&255) {
		i = l
		goto c
	}
	a7 = a6*10 + base.I64_extend_i32_u(aw)&255
	ax = av + -1
	if ax != 0 {
		G = G + 1
		a6 = a7
		av = ax
		goto C
	}
	a8 = a7
B:
	if 17 < uint32(n) {
		goto D
	}
	ay = 1
E:
	az = n + -18
	if uint32(n) < uint32(az) {
		goto F
	}
	aA = az
G:
	H = aA
	q = a8
	I = ay
H:
	if H == 0 {
		goto I
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aB = by + -48
	if 9 < uint32(aB&255) {
		i = l
		goto c
	}
	O = 0
	m.Env.X__multi3(m, h, q, O, int64(10), O)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if bQ != O {
		i = l
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	ba = a9 + base.I64_extend_i32_u(aB)&255
	if uint64(a9) <= uint64(ba) {
		H = H + -1
		q = ba
		I = I + 1
		goto H
	}
	i = l
	goto c
i:
	l = at
	D = l1
	E = 0
	n = l2 + -1
	u = l1 + 1
	goto d
f:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bu + -43 {
	case 0:
		goto J
	default:
		at = t
		goto i
	case 2:
		goto K
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if 1 < uint32(l2) {
		t = C
		goto f
	}
	if l2 == 0 {
		i = C
		goto c
	}
	at = C
	goto i
J:
	l = t
	D = l1 + 1
	E = 0
	n = l2 + -2
	u = l1 + 2
	goto d
K:
	as = 1
	l = t
	D = l1 + as
	E = as
	n = l2 + -2
	u = l1 + 2
	goto d
z:
	F = 18
	goto A
D:
	ay = u + 18
	goto E
F:
	aA = 0
	goto G
I:
	if E != 0 {
		goto L
	}
	if 0 <= q {
		k = q
		goto j
	}
	i = l
	goto c
j:
	aC = l3 & 255
	switch aC {
	default:
		v = aC
		o = k
	case 1:
		goto M
	case 2:
		goto N
	}
e:
	p = h + 20
	if o < -62167219200 {
		goto O
	}
	if 253402300799 < o {
		goto P
	}
	be = o + 62167219200
	bf = base.I64_div_u_s(be, int64(31536000))
	bS = base.I64_div_u_s(be, int64(86400))
	if o < -62135683200 {
		bh = 0
		goto Q
	}
	bg = -1
	R = bf + bg
	bT = base.I64_div_u_s(R, int64(100))
	bU = base.I64_div_u_s(R, int64(400))
	bh = int64(uint64(R)>>2) - bT + bU ^ bg
Q:
	bz = base.I32_rem_u_s(base.I32_wrap_i64(bS), int32(365))
	aH = base.I32_wrap_i64(bh + base.I64_extend_i32_u(bz))
	w = base.I32_wrap_i64(bf)
	aI = w & 65535
	bA = base.I32_rem_u_s(aI, int32(100))
	if bA == 0 {
		goto R
	}
	aJ = w & 3
S:
	aK = aH + 1
	if 32767 <= uint32(aH&65535) {
		goto T
	}
	aP = base.B2i32(aJ == 0)
	aQ = w
	b = aK
U:
	if aP != 0 {
		goto V
	}
	aR = b & 65535
	if uint32(aR) < 32 {
		goto W
	}
	if uint32(aR) < 60 {
		goto X
	}
	aS = b & 65535
	if uint32(aS) < 91 {
		goto Y
	}
	if uint32(aS) < 121 {
		goto Z
	}
	aT = b & 65535
	if uint32(aT) < 152 {
		goto aa
	}
	if uint32(aT) < 182 {
		goto ab
	}
	aU = b & 65535
	if uint32(aU) < 213 {
		goto ac
	}
	if uint32(aU) < 244 {
		goto ad
	}
	aV = b & 65535
	if uint32(aV) < 274 {
		goto ae
	}
	if uint32(aV) < 305 {
		goto af
	}
	if uint32(b&65535) < 335 {
		goto ag
	}
	c = 786432
	d = b + -78
a:
	bi = 86400
	S = base.I64_rem_s(o, bi)
	if S < 0 {
		goto ah
	}
	bj = S
ai:
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(bj)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d<<24 | c | aQ&65535
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bI)
k:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if bJ != 1 {
		goto aj
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	i = bK
	goto c
L:
	if 9223372036854775808 < uint64(q) {
		i = l
		goto c
	}
	k = 0 - q
	goto j
N:
	if -1 < k {
		bb = k
		goto l
	}
	if k != int64(-9223372036854775807-1) {
		goto ak
	}
	i = 37
	goto c
M:
	P = base.I64_rem_s(k, int64(1000))
	aD = base.I32_wrap_i64(P) * 1000
	if P < 0 {
		goto al
	}
	aE = aD
am:
	bR = base.I64_div_s(k, int64(1000))
	v = aE
	o = P>>63 + bR
	goto e
al:
	aE = aD + 1000000
	goto am
l:
	if uint64(bb) < 20000000001 {
		v = 0
		o = k
		goto e
	}
	bc = 1000
	bd = base.I64_div_s(k, bc)
	Q = k - bd*bc
	aF = base.I32_wrap_i64(Q) * 1000
	if Q < 0 {
		goto an
	}
	aG = aF
ao:
	v = aG
	o = Q>>63 + bd
	goto e
ak:
	bb = 0 - k
	goto l
an:
	aG = aF + 1000000
	goto ao
P:
	bG = 38
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bG)
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bH)
	goto k
O:
	bE = 37
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bE)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bF)
	goto k
R:
	bB = base.I32_rem_u_s(aI, int32(400))
	aJ = bB
	goto S
T:
	aL = w
	aM = aK
ap:
	x = aL + -1
	aN = x & 65535
	bC = base.I32_rem_u_s(aN, int32(100))
	if bC == 0 {
		goto aq
	}
	J = x & 3
ar:
	if J != 0 {
		goto as
	}
	aO = 366
at:
	K = base.I32_extend16_s(aO + aM)
	if K < 1 {
		aL = x
		aM = K
		goto ap
	}
	aP = base.B2i32(J == 0)
	aQ = x
	b = K
	goto U
aq:
	bD = base.I32_rem_u_s(aN, int32(400))
	J = bD
	goto ar
as:
	aO = 365
	goto at
au:
	c = 655360
	d = b + -18
	goto a
av:
	c = 589824
	d = b + 12
	goto a
aw:
	c = 524288
	d = b + 43
	goto a
ax:
	c = 458752
	d = b + 74
	goto a
ay:
	c = 393216
	d = b + 104
	goto a
az:
	c = 327680
	d = b + -121
	goto a
aA:
	c = 262144
	d = b + -91
	goto a
aB:
	c = 196608
	d = b + -60
	goto a
aC:
	c = 131072
	d = b + -31
	goto a
aD:
	c = 65536
	d = b
	goto a
af:
	c = 655360
	d = b + -17
	goto a
ae:
	c = 589824
	d = b + 13
	goto a
ad:
	c = 524288
	d = b + 44
	goto a
ac:
	c = 458752
	d = b + 75
	goto a
ab:
	c = 393216
	d = b + 105
	goto a
aa:
	c = 327680
	d = b + -120
	goto a
Z:
	c = 262144
	d = b + -90
	goto a
Y:
	c = 196608
	d = b + -59
	goto a
X:
	c = 131072
	d = b + -31
	goto a
W:
	c = 65536
	d = b
	goto a
m:
	c = 720896
	d = a1
	goto a
V:
	aW = b & 65535
	if uint32(aW) < 32 {
		goto aD
	}
	if uint32(aW) < 61 {
		goto aC
	}
	aX = b & 65535
	if uint32(aX) < 92 {
		goto aB
	}
	if uint32(aX) < 122 {
		goto aA
	}
	aY = b & 65535
	if uint32(aY) < 153 {
		goto az
	}
	if uint32(aY) < 183 {
		goto ay
	}
	aZ = b & 65535
	if uint32(aZ) < 214 {
		goto ax
	}
	if uint32(aZ) < 245 {
		goto aw
	}
	a0 = b & 65535
	if uint32(a0) < 275 {
		goto av
	}
	if uint32(a0) < 306 {
		goto au
	}
	if uint32(b&65535) < 336 {
		goto aE
	}
	c = 786432
	d = b + -79
	goto a
ag:
	a1 = b + -48
	goto m
aE:
	a1 = b + -49
	goto m
ah:
	bj = S + bi
	goto ai
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bL|v == 0 {
		bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
		N = bM
		goto p
	}
	i = 4
	goto c
y:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, h, Z, aa, ab, e, v, w, i, ac, ad, ae, af, ag int32
	var j, x, ah, y, c, ai, z, A, B, k, aj, ak, C, D, E, F int32
	var f, G, H, r, l, n, I, al, am, o, J, K, L, N, s, an int32
	var d, t, O, ao, P, u, ap, aq, ar, as, at, p, Q, g, R, S int32
	var q, T, U, au, av, V, W, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN int64
	X = m.G0
	b = X - 224
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch Y + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
a:
	m.G0 = b + 224
	return
b:
	W = b + 12
	Fn1884(m, W)
	a = m.M
	Fn1885(m, W)
	a = m.M
	aw = base.I32_div_u_s(V-f, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	V = r
	goto b
j:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	au = m.G1
	av = m.G1
	Fn217(m, av+206009, 145, au+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	H = F * 72
	r = f + H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if F == 0 {
		V = f
		goto b
	}
	l = b + 200
	n = f
	I = H
m:
	base.MemoryCopy(m, b+144, n, int32(72))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if am <= 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
n:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if N == -1 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if s != N {
		goto c
	}
	an = m.G0
	d = an - 16
	m.G0 = d
	t = 4
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = O << 1
	if uint32(t) < uint32(P) {
		goto p
	}
	u = t
q:
	Fn259(m, d+t, O, ao, u, 8, 16)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 1 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aq, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
s:
	w = m.Env.PyDict_SetItem(m, aa, e, h)
	a = m.M
	if -1 < w {
		goto d
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto t
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	if ae == 2 {
		goto u
	}
	Fn187(m, b+223)
	a = m.M
u:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	if ad == ag {
		goto l
	}
	j = b + 40
	x = 0
	ah = m.G0
	y = 48
	c = ah - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ai)
	Fn3039(m, c+36, c+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	m.G0 = c + y
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	B = -1
	if B < w {
		goto v
	}
	k = b + 40
	aB = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aI
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	C = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
t:
	Fn189(m, b+40)
	a = m.M
	goto d
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	C = B
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	q = 72
	T = b + q
	base.MemoryCopy(m, T, b+144, q)
	base.MemoryCopy(m, n, T, q)
	U = I + -72
	if U == 0 {
		goto i
	}
	n = n + q
	I = U
	goto m
o:
	g = m.Env.Malloc(m, int32(48))
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	R = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	S = R
	goto f
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+204))
	p = at + s<<4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	S = s + Q
	goto f
p:
	u = P
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	m.G0 = d + 16
	goto c
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, r, s, J, K, L, N, n, t, u, o, v, w, x int32
	var f, O, h, p, q, d, y, z, g, A, P, i, j, Q, R, S int32
	var T, U, k, B, V, C, c, W, l, X, D, E, F, e, Y, Z int32
	var G, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay int64
	H = m.G0
	b = H - 160
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if r == 2 {
		goto f
	}
	s = r
g:
	if s&1 == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if J&255 == 0 {
		goto i
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((K+-1)&255) {
		goto j
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(L)
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2531(m, b+72, N, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u != -1 {
		goto k
	}
	if t == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= v {
		x = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == 0 {
		goto b
	}
	x = w
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
a:
	m.G0 = b + 160
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if i != 0 {
		goto m
	}
	e = b + 8
	Y = Fn2049(m, e)
	a = m.M
	if Y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = au
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	goto a
o:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = X
	ak = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	goto a
p:
	Fn2746(m, 72, 8)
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
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = m.Env.PyObject_CallOneArg(m, P, g)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	D = 0
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto t
	}
	p = 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
u:
	z = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	s = I
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = m.Env.Malloc(m, f)
	a = m.M
	if h == 0 {
		goto q
	}
	if f == 0 {
		p = h
		goto e
	}
	base.MemoryCopy(m, h, O, f)
	p = h
	goto e
s:
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	if S == 2 {
		goto w
	}
	Fn187(m, b+159)
	a = m.M
w:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	if R == U {
		goto o
	}
	k = b + 120
	B = 0
	V = m.G0
	C = 48
	c = V - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(W)
	Fn3039(m, c+36, c+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	m.G0 = c + C
x:
	l = b + 120
	ag = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	D = 1
	goto c
v:
	Fn189(m, b+120)
	a = m.M
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
n:
	av = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	G = b + 72
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1289(m, G|4, aa, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn1265(m, l0, G, g)
	a = m.M
	Fn656(m, b+40)
	a = m.M
	goto a
}
func Fn2610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, l, E, ai, F, aj, ak, G, H, n, o, I, al, J int32
	var p, g, q, K, L, am, an, ao, h, ap, c, r, N, aq, O, s int32
	var P, ar, as, at, au, av, t, u, Q, f, aw, ax, ay, i, az, d int32
	var v, R, aA, S, w, T, aB, aC, aD, aE, aF, aG, j, aH, aI, x int32
	var aJ, U, y, V, W, aK, aL, aM, aN, aO, aP, aQ, z, X, A, Y int32
	var B, Z, aa, ab, aR, aS, aT, aU, C, k, ac, aV, aW, ad, aX, e int32
	var aY, ae, aZ, D, af, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if l <= -1 {
		goto h
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = l + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))))
	if ai == 0 {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	F = l0 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aj == -1 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	G = ak + 1
	H = G << 2
	n = m.Env.Malloc(m, H)
	a = m.M
	if n == 0 {
		goto k
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if I == o {
		f = o
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	J = 0
	p = al
	g = J
	q = J
	K = n
	L = I * 72
l:
	Fn2611(m, b+56, p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto m
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	z = g
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 0 {
		goto o
	}
	A = X
	Y = z
p:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c:
	ab = Y + -1
	if ab != 0 {
		A = A + 4
		Y = ab
		goto p
	}
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aR == 0 {
		goto d
	}
	m.Env.Free(m, X)
	a = m.M
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = aT
	k = aS
	ac = aU
q:
	if ac != 1 {
		goto r
	}
	if C != 0 {
		goto s
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
	D = 0
e:
	af = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = a0 + -1
	m.G0 = b + 96
	return D
a:
	aL = m.G1
	Fn1254(m, b+56, b|4, aL+494320)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM != 1 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = aO
	k = aN
	ac = aP
	goto q
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto a
v:
	W = 4
	Fn2746(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G0
	x = aI - 16
	m.G0 = x
	if l != -1 {
		goto w
	}
	aJ = m.G2
	U = 8
	y = m.G1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(aJ+U)<<32 | base.I64_extend_i32_u(y+525684)
	Fn217(m, y+3861, x+U, y+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aG == 0 {
		goto x
	}
	j = m.Env.Malloc(m, int32(4))
	a = m.M
	if j == 0 {
		goto v
	}
	Fn2611(m, b+56, F)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aH != 1 {
		goto u
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.Env.Free(m, j)
	a = m.M
	goto d
b:
	Fn2611(m, b+56, F)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto y
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	z = f
	goto n
z:
	f = u
	goto b
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != ao {
		t = K
		goto f
	}
	h = b + 44
	ap = m.G0
	c = ap - 16
	m.G0 = c
	r = 4
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = N << 1
	if uint32(r) < uint32(O) {
		goto A
	}
	s = r
B:
	P = 4
	Fn259(m, c+r, N, aq, s, P, P)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar != 1 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(t+q))) = an
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	Q = L + -72
	if Q != 0 {
		p = p + 72
		g = u
		q = q + 4
		K = t
		L = Q
		goto l
	}
	goto z
D:
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = av
	goto f
A:
	s = O
	goto B
C:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = au
	m.G0 = c + 16
	goto D
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != ay {
		goto g
	}
	i = b + 44
	az = m.G0
	d = az - 16
	m.G0 = d
	v = 4
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = R << 1
	if uint32(v) < uint32(S) {
		goto E
	}
	w = v
F:
	T = 4
	Fn259(m, d+v, R, aA, w, T, T)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB != 1 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aC, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aF+f<<2))) = ax
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto a
E:
	w = S
	goto F
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aE
	m.G0 = d + 16
	goto g
x:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto a
w:
	V = m.G1
	Fn217(m, V+205296, 125, V+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = aQ
	goto e
r:
	ad = m.G1
	aX = m.G0
	e = aX - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 205095
	aY = m.G2
	ae = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aY+ae)<<32 | base.I64_extend_i32_u(e)
	aZ = m.G1
	Fn217(m, aZ+3861, e+ae, ad+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, C, aV, aW)
	a = m.M
	D = 0
	goto e
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, h, t, i, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, e, P, Q, R, S, k int32
	var T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, f, aq, ar, as, at, l, au, av int32
	var aw, c, ax, ay, n, az, o, p, q, d, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, g int32
	var aL, aM int64
	r = m.G0
	b = r - 32
	m.G0 = b
	s = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, s+209253, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if u != 0 {
		c = 1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto d
	}
	w = m.G1
	x = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, w+75093, 3)
	a = m.M
	if x != 0 {
		c = 1
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+203326, 4)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+209296, 2)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn783(m, I+203334, 19, J, K)
	a = m.M
	if L == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ax = m.G2
	ay = m.G1
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	az = Fn302(m, b+8, ay+210298, 9, l0+40, ax+334)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		g = q
		goto b
	}
	if p&1 != 0 {
		g = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aA&128 != 0 {
		goto e
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+75274, 2)
	a = m.M
	g = aF
b:
	m.G0 = b + 32
	return g & 1
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if W&128 != 0 {
		goto f
	}
	X = m.G1
	j = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+208540, 2)
	a = m.M
	if ab != 0 {
		c = j
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+461950, 4)
	a = m.M
	if ag != 0 {
		c = j
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+209296, 2)
	a = m.M
	if al != 0 {
		c = j
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn783(m, am+203353, 21, an, ao)
	a = m.M
	c = ap
	goto a
d:
	N = m.G1
	O = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, N+75096, 3)
	a = m.M
	if O != 0 {
		c = 1
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	Q = Fn838(m, b+16, P+203326, 4)
	a = m.M
	if Q != 0 {
		c = e
		goto a
	}
	R = m.G1
	S = Fn838(m, b+16, R+209296, 2)
	a = m.M
	if S != 0 {
		c = e
		goto a
	}
	k = m.G1
	T = Fn783(m, k+203334, 19, b+16, k+521756)
	a = m.M
	if T != 0 {
		c = e
		goto a
	}
	U = m.G1
	V = Fn838(m, b+16, U+75099, 2)
	a = m.M
	if V != 0 {
		c = 1
		goto a
	}
	goto c
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = Fn838(m, b+16, aq+461950, 4)
	a = m.M
	if ar != 0 {
		c = f
		goto a
	}
	as = m.G1
	at = Fn838(m, b+16, as+209296, 2)
	a = m.M
	if at != 0 {
		c = f
		goto a
	}
	l = m.G1
	au = Fn783(m, l+203353, 21, b+16, l+521756)
	a = m.M
	if au != 0 {
		c = f
		goto a
	}
	av = m.G1
	aw = Fn838(m, b+16, av+75099, 2)
	a = m.M
	c = aw
	goto a
e:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+208578, 1)
	a = m.M
	g = aK
	goto b
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, d, U, V, W, a9, ba, bb, bc, bd, X, Y, p, be, q, bf int32
	var Z, bg, A, aa, ab, ac, ad, bh, bi, B, bj, ae, af, bk, C, bl int32
	var bm, bn, ag, e, bo, bp, bq, br, ah, ai, bs, bt, c, aj, b, ak int32
	var y, D, E, F, al, am, n, h, bu, an, bv, bw, bx, ao, ap, r int32
	var by, s, bz, aq, bA, G, ar, as, at, au, bB, bC, H, bD, av, aw int32
	var bE, ax, I, bF, bG, ay, o, az, bH, bI, bJ, bK, bL, t, bM, bN int32
	var aA, bO, z, k, aB, aC, aD, bP, bQ, bR, bS, bT, aE, aF, u, bU int32
	var v, bV, aG, bW, J, aH, aI, aJ, aK, bX, bY, K, bZ, aL, aM, b0 int32
	var L, b1, b2, b3, aN, f, b4, b5, aO, aP, N, O, l, aQ, aR, aS int32
	var b6, b7, b8, b9, ca, aT, aU, w, cb, x, cc, aV, cd, P, aW, aX int32
	var aY, aZ, ce, cf, Q, cg, a0, a1, ch, R, ci, cj, ck, a2, g, cl int32
	var cm, a3, a4, a5, a6, S, a7, T, cn, a8, i int32
	if l2 == 0 {
		goto i
	}
	if l3 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if U != 0 {
		goto n
	}
	V = 65535
o:
	if uint32(V) < uint32(j) {
		goto p
	}
	W = int32(uint32(j) >> 6)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(W) < uint32(a9) {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = ba + -1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(bo) <= uint32(e) {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+e))))
	ah = bq
s:
	ai = 1
	if ai<<(uint(ah&255)%32)&448 != 0 {
		i = ai
		goto a
	}
i:
	if l4 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bt != 0 {
		goto t
	}
	c = bs
u:
	aj = -4
	b = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	ak = 0
	y = ak
	D = ak
	E = l1 + 4
	F = l2<<2 + aj
v:
	al = l1 + y<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&2097150 != 8204 {
		goto g
	}
	n = 1
	if y == 0 {
		i = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(al+-4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bu != 0 {
		goto w
	}
	an = 65535
x:
	if uint32(h) <= uint32(an) {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bv) <= uint32(h) {
		goto z
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bw != 0 {
		goto A
	}
	ao = 1020
B:
	ap = int32(uint32(h)>>14) + ao
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ap) < uint32(r) {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = by + -1
e:
	t = o
h:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(bN) {
		goto D
	}
	aA = c
E:
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bO == 55305 {
		goto g
	}
	if am == 8205 {
		i = n
		goto a
	}
	z = D
F:
	if z == 0 {
		i = n
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+aj+z)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aB != 0 {
		goto G
	}
	aC = 65535
H:
	if uint32(aC) < uint32(k) {
		goto I
	}
	aD = int32(uint32(k) >> 6)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aD) < uint32(bP) {
		goto J
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bQ + -1
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(f) < uint32(b5) {
		goto K
	}
	aO = b + 44
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if int32(1)<<(uint(aP)%32)&12 != 0 {
		goto M
	}
	if aP&255 != 5 {
		i = n
		goto a
	}
	z = z + -4
	goto F
a:
	return i
p:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bd) <= uint32(j) {
		goto N
	}
	if U != 0 {
		goto O
	}
	X = 1020
P:
	Y = X + int32(uint32(j)>>14)
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Y) < uint32(p) {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = be + -1
	goto b
n:
	V = 4095
	goto o
q:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+W<<1))))
	e = j&63 + bc
	goto b
j:
	e = ag + j&15
	goto b
N:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bn + -2
	goto b
Q:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(q+Y<<1))))
	Z = int32(uint32(j)>>9)&31 + bf
	if uint32(Z) < uint32(p) {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bg + -1
	goto b
O:
	X = 64
	goto P
R:
	A = int32(uint32(j) >> 4)
	aa = A & 31
	ab = int32(*(*int16)(unsafe.Add(a, uint32(q+Z<<1))))
	ac = ab & 65535
	if ab < 0 {
		goto S
	}
	ad = aa + ac
	if uint32(ad) < uint32(p) {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bh + -1
	goto b
S:
	B = ac&32767 + (int32(uint32(aa)>>3) | A&24)
	if uint32(B) < uint32(p) {
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bj + -1
	goto b
T:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(q+ad<<1))))
	ag = bi
	goto j
U:
	ae = A & 7
	af = ae + B + 1
	if !(uint32(af) < uint32(p)) {
		bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
		e = bk + -1
		goto b
	}
	C = 1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(q+B<<(uint(C)%32)))))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(q+af<<(uint(C)%32)))))
	ag = bl<<(uint(ae<<(uint(C)%32)+2)%32)&196608 | bm
	goto j
r:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	ah = br
	goto s
f:
	S = 0
	if l2 == S {
		i = S
		goto a
	}
	a7 = l2 << 2
	T = l1
V:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 128 <= uint32(cn) {
		goto W
	}
	a8 = a7 + -4
	if a8 == 0 {
		i = S
		goto a
	}
	a7 = a8
	T = T + 4
	goto V
t:
	c = l0 + 208
	goto u
g:
	a5 = 4
	a6 = y + 1
	if a6 != l2 {
		y = a6
		D = D + a5
		E = E + a5
		F = F + -4
		goto v
	}
	goto f
z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = bL + -2
	goto h
y:
	az = int32(uint32(h) >> 6)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(az) < uint32(bH) {
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = bI + -1
	goto h
w:
	an = 4095
	goto x
k:
	o = ay + h&15
	goto e
Y:
	I = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(s+H<<(uint(I)%32)))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(s+aw<<(uint(I)%32)))))
	ay = bF<<(uint(av<<(uint(I)%32)+2)%32)&196608 | bG
	goto k
Z:
	ax = m.G1
	Fn296(m, ax+200983, 93, ax+523432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bx) <= uint32(h) {
		goto Z
	}
	ao = 64
	goto B
C:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(s+ap<<1))))
	aq = int32(uint32(h)>>9)&31 + bz
	if !(uint32(aq) < uint32(r)) {
		bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
		o = bA + -1
		goto e
	}
	G = int32(uint32(h) >> 4)
	ar = G & 31
	as = int32(*(*int16)(unsafe.Add(a, uint32(s+aq<<1))))
	at = as & 65535
	if as < 0 {
		goto aa
	}
	au = ar + at
	if uint32(au) < uint32(r) {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bB + -1
	goto e
aa:
	H = int32(uint32(ar)>>3) | G&24 + at&32767
	if uint32(H) < uint32(r) {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bD + -1
	goto e
ab:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(s+au<<1))))
	ay = bC
	goto k
ac:
	av = G & 7
	aw = av + H + 1
	if uint32(aw) < uint32(r) {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bE + -1
	goto e
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+az<<1))))
	t = h&63 + bK
	goto h
D:
	aA = bM + t<<2
	goto E
M:
	N = F
	O = E
ad:
	if N == 0 {
		i = n
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aQ != 0 {
		goto ae
	}
	aR = 65535
af:
	if uint32(aR) < uint32(l) {
		goto ag
	}
	aS = int32(uint32(l) >> 6)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aS) < uint32(b6) {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b7 + -1
d:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(g) < uint32(cm) {
		goto ai
	}
	a3 = b + 44
aj:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if int32(1)<<(uint(a4)%32)&20 != 0 {
		goto g
	}
	if a4&255 != 5 {
		i = n
		goto a
	}
	N = N + -4
	O = O + 4
	goto ad
I:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bT) <= uint32(k) {
		goto ak
	}
	if aB != 0 {
		goto al
	}
	aE = 1020
am:
	aF = aE + int32(uint32(k)>>14)
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aF) < uint32(u) {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bU + -1
	goto c
G:
	aC = 4095
	goto H
J:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR+aD<<1))))
	f = k&63 + bS
	goto c
l:
	f = aN + k&15
	goto c
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b3 + -2
	goto c
an:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(v+aF<<1))))
	aG = int32(uint32(k)>>9)&31 + bV
	if uint32(aG) < uint32(u) {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bW + -1
	goto c
al:
	aE = 64
	goto am
ao:
	J = int32(uint32(k) >> 4)
	aH = J & 31
	aI = int32(*(*int16)(unsafe.Add(a, uint32(v+aG<<1))))
	aJ = aI & 65535
	if aI < 0 {
		goto ap
	}
	aK = aH + aJ
	if uint32(aK) < uint32(u) {
		goto aq
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bX + -1
	goto c
ap:
	K = aJ&32767 + (int32(uint32(aH)>>3) | J&24)
	if uint32(K) < uint32(u) {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bZ + -1
	goto c
aq:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(v+aK<<1))))
	aN = bY
	goto l
ar:
	aL = J & 7
	aM = aL + K + 1
	if !(uint32(aM) < uint32(u)) {
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = b0 + -1
		goto c
	}
	L = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(v+K<<(uint(L)%32)))))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(v+aM<<(uint(L)%32)))))
	aN = b1<<(uint(aL<<(uint(L)%32)+2)%32)&196608 | b2
	goto l
K:
	aO = b4 + f
	goto L
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ca) <= uint32(l) {
		goto as
	}
	if aQ != 0 {
		goto at
	}
	aT = 1020
au:
	aU = aT + int32(uint32(l)>>14)
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aU) < uint32(w) {
		goto av
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cb + -1
	goto d
ae:
	aR = 4095
	goto af
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+aS<<1))))
	g = l&63 + b9
	goto d
m:
	g = a2 + l&15
	goto d
as:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = ck + -2
	goto d
av:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(x+aU<<1))))
	aV = int32(uint32(l)>>9)&31 + cc
	if uint32(aV) < uint32(w) {
		goto aw
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cd + -1
	goto d
at:
	aT = 64
	goto au
aw:
	P = int32(uint32(l) >> 4)
	aW = P & 31
	aX = int32(*(*int16)(unsafe.Add(a, uint32(x+aV<<1))))
	aY = aX & 65535
	if aX < 0 {
		goto ax
	}
	aZ = aW + aY
	if uint32(aZ) < uint32(w) {
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = ce + -1
	goto d
ax:
	Q = aY&32767 + (int32(uint32(aW)>>3) | P&24)
	if uint32(Q) < uint32(w) {
		goto az
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cg + -1
	goto d
ay:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(x+aZ<<1))))
	a2 = cf
	goto m
az:
	a0 = P & 7
	a1 = a0 + Q + 1
	if !(uint32(a1) < uint32(w)) {
		ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
		g = ch + -1
		goto d
	}
	R = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(x+Q<<(uint(R)%32)))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(x+a1<<(uint(R)%32)))))
	a2 = ci<<(uint(a0<<(uint(R)%32)+2)%32)&196608 | cj
	goto m
ai:
	a3 = cl + g
	goto aj
W:
	return base.B2i32(1000 < uint32(l2))
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, al, c, aG, aH, am, aI, aJ, aK, bc, bd, ae, l, aL, af int32
	var aM, aN, aA, aO, be, bf, bg, an, aP, aQ, bh, aR, ao, aS, aT, bi int32
	var aU, bj, aB, ap, aC, aV, aW, aX int32
	var bk, aY, bl, bm, aD, aZ, a0, bn, bo, bp, bq, aq, ar, ag, ah, u int64
	var v, w, x, y, z, A, ai, aj, n, br, bs, bt, e, B, C, D int64
	var E, F, G, H, bu, bv, f, o, bw, a1, bx, g, I, J, K, L int64
	var N, O, P, a2, by, h, p, a3, a4, bz, i, Q, R, S, T, U int64
	var V, W, bA, j, q, a5, t, ak, as, at, au, av, aw, ax, ay, r int64
	var k, X, Y, Z, aa, ab, ac, ad, d, s, a6, a7, aE, a8, a9, az int64
	var ba, aF, bB int64
	_ = bd
	bb = m.G0
	b = bb - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	c = 1
b:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	aD = (aY + base.I64_extend_i32_u(l3)) * 6364136223846793005
	if 8 < uint32(l3) {
		goto g
	}
	if 1 < uint32(l3) {
		goto h
	}
	aZ = 0
	if l3 != 1 {
		aq = aZ
		ar = aZ
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	aq = a0
	ar = a0
a:
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = ag ^ aq
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = ai ^ ar
	n = (ah<<(uint(u)%64) | ah&v<<(uint(w)%64) | (ah&x<<(uint(y)%64) | ah&z<<(uint(A)%64)) | (int64(uint64(ag)>>(uint(A)%64))&z | int64(uint64(ag)>>(uint(y)%64))&x | (int64(uint64(ag)>>(uint(w)%64))&v | int64(uint64(ag)>>(uint(u)%64))))) * (aj ^ -1)
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(br+aD)^(aj<<(uint(u)%64)|aj&v<<(uint(w)%64)|(aj&x<<(uint(y)%64)|aj&z<<(uint(A)%64))|(int64(uint64(ai)>>(uint(A)%64))&z|int64(uint64(ai)>>(uint(y)%64))&x|(int64(uint64(ai)>>(uint(w)%64))&v|int64(uint64(ai)>>(uint(u)%64)))))*ah, int64(23))
c:
	ak = t ^ 255
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	r = (ak<<(uint(as)%64) | ak&at<<(uint(au)%64) | (ak&av<<(uint(aw)%64) | ak&ax<<(uint(ay)%64)) | (int64(uint64(t)>>(uint(ay)%64))&ax | int64(uint64(t)>>(uint(aw)%64))&av | (int64(uint64(t)>>(uint(au)%64))&at | int64(uint64(t)>>(uint(as)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(as)%64) | r&at<<(uint(au)%64) | (r&av<<(uint(aw)%64) | r&ax<<(uint(ay)%64)) | (int64(uint64(r)>>(uint(ay)%64))&ax | int64(uint64(r)>>(uint(aw)%64))&av | (int64(uint64(r)>>(uint(au)%64))&at | int64(uint64(r)>>(uint(as)%64)))) ^ ak*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (k ^ -1)
	a6 = base.I64_rotl((k<<(uint(X)%64)|k&Y<<(uint(Z)%64)|(k&aa<<(uint(ab)%64)|k&ac<<(uint(ad)%64))|(int64(uint64(k)>>(uint(ad)%64))&ac|int64(uint64(k)>>(uint(ab)%64))&aa|(int64(uint64(k)>>(uint(Z)%64))&Y|int64(uint64(k)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bc != 0 {
		goto i
	}
	bd = Fn1144(m, l1, l1+16)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = int64(uint64(a6) >> 25)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = 0
	af = ae & base.I32_wrap_i64(a6)
	aM = aL
	aN = aL
	aA = 0
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l+af)))
	a8 = aE ^ a7&127*72340172838076673
	a9 = (a8 ^ -1) & (a8 + -72340172838076673) & -9187201950435737472
	if a9 == 0 {
		goto k
	}
	az = a9
l:
	aO = l + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>3)+af)&ae)*12
	be = *(*int32)(unsafe.Add(a, uint32(aO+-4)))
	if l3 != be {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aO+-8)))
	bg = m.Env.Memcmp(m, c, bf, l3)
	a = m.M
	if bg == 0 {
		goto n
	}
m:
	ba = (az + -1) & az
	if ba != 0 {
		az = ba
		goto l
	}
k:
	aF = aE & -9187201950435737472
	if aM == 1 {
		an = aA
		goto o
	}
	if aF == 0 {
		goto p
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aF)))>>3) + af) & ae
o:
	if aF&(aE<<1) != 0 {
		goto q
	}
	aV = 1
	aW = an
r:
	aX = aN + 8
	af = (aX + af) & ae
	aM = aV
	aN = aX
	aA = aW
	goto j
s:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.Env.Malloc(m, l3)
	a = m.M
	if al == 0 {
		goto s
	}
	if l3 == 0 {
		c = al
		goto b
	}
	base.MemoryCopy(m, al, l2, l3)
	c = al
	goto b
g:
	if 16 < uint32(l3) {
		goto t
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(c)))
	e = bs ^ bt
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(c+l3+-8)))
	f = bu ^ bv
	o = (e<<(uint(B)%64) | e&C<<(uint(D)%64) | (e&E<<(uint(F)%64) | e&G<<(uint(H)%64)) | (int64(uint64(e)>>(uint(H)%64))&G | int64(uint64(e)>>(uint(F)%64))&E | (int64(uint64(e)>>(uint(D)%64))&C | int64(uint64(e)>>(uint(B)%64))))) * (f ^ -1)
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bw+aD)^(f<<(uint(B)%64)|f&C<<(uint(D)%64)|(f&E<<(uint(F)%64)|f&G<<(uint(H)%64))|(int64(uint64(f)>>(uint(H)%64))&G|int64(uint64(f)>>(uint(F)%64))&E|(int64(uint64(f)>>(uint(D)%64))&C|int64(uint64(f)>>(uint(B)%64)))))*e, int64(23))
	goto c
h:
	aG = c + l3
	if !(3 < uint32(l3)) {
		bn = int64(*(*uint8)(unsafe.Add(a, uint32(aG+-1))))
		bo = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
		aq = bo
		ar = bn
		goto a
	}
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(aG+-4))))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	aq = bq
	ar = bp
	goto a
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)))
	aH = c + l3 + -16
	bx = *(*int64)(unsafe.Add(a, uint32(aH)))
	g = a1 ^ bx
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	by = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	h = a2 ^ by
	p = (g<<(uint(I)%64) | g&J<<(uint(K)%64) | (g&L<<(uint(N)%64) | g&O<<(uint(P)%64)) | (int64(uint64(g)>>(uint(P)%64))&O | int64(uint64(g)>>(uint(N)%64))&L | (int64(uint64(g)>>(uint(K)%64))&J | int64(uint64(g)>>(uint(I)%64))))) * (h ^ -1)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = c
	aI = l3
	a4 = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(a3+aD)^(h<<(uint(I)%64)|h&J<<(uint(K)%64)|(h&L<<(uint(N)%64)|h&O<<(uint(P)%64))|(int64(uint64(h)>>(uint(P)%64))&O|int64(uint64(h)>>(uint(N)%64))&L|(int64(uint64(h)>>(uint(K)%64))&J|int64(uint64(h)>>(uint(I)%64)))))*g, int64(23))
u:
	bz = *(*int64)(unsafe.Add(a, uint32(am)))
	i = a1 ^ bz
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bA = *(*int64)(unsafe.Add(a, uint32(am)+8))
	j = a2 ^ bA
	q = (i<<(uint(Q)%64) | i&R<<(uint(S)%64) | (i&T<<(uint(U)%64) | i&V<<(uint(W)%64)) | (int64(uint64(i)>>(uint(W)%64))&V | int64(uint64(i)>>(uint(U)%64))&T | (int64(uint64(i)>>(uint(S)%64))&R | int64(uint64(i)>>(uint(Q)%64))))) * (j ^ -1)
	a5 = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(a4+a3)^(j<<(uint(Q)%64)|j&R<<(uint(S)%64)|(j&T<<(uint(U)%64)|j&V<<(uint(W)%64))|(int64(uint64(j)>>(uint(W)%64))&V|int64(uint64(j)>>(uint(U)%64))&T|(int64(uint64(j)>>(uint(S)%64))&R|int64(uint64(j)>>(uint(Q)%64)))))*i, int64(23))
	aJ = 16
	aK = aI + -16
	if uint32(aJ) < uint32(aK) {
		am = am + aJ
		aI = aK
		a4 = a5
		goto u
	}
	t = a5
	goto c
v:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aV = 0
	aW = aA
	goto r
d:
	m.G0 = b + 32
	return
n:
	if l3 == 0 {
		aC = 1
		goto e
	}
	m.Env.Free(m, c)
	a = m.M
	ap = m.Env.Malloc(m, l3)
	a = m.M
	if ap == 0 {
		goto v
	}
	if l3 == 0 {
		aC = ap
		goto e
	}
	base.MemoryCopy(m, ap, l2, l3)
	aC = ap
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
q:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l+an))))
	if aP < 0 {
		aR = aP
		ao = an
		goto w
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l)))
	aQ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB&-9187201950435737472))) >> 3)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l+aQ))))
	aR = bh
	ao = aQ
w:
	aS = base.I32_wrap_i64(a7) & 127
	*(*uint8)(unsafe.Add(a, uint32(l+ao))) = uint8(aS)
	aT = -8
	*(*uint8)(unsafe.Add(a, uint32(l+(ao+aT)&ae+8))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bi - aR&aU
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bj + aU
	aB = l + (0-ao)*12
	*(*int32)(unsafe.Add(a, uint32(aB+-12))) = l3
	*(*int32)(unsafe.Add(a, uint32(aB+aT))) = c
	*(*int32)(unsafe.Add(a, uint32(aB+-4))) = l3
	goto d
}
func Fn3002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, i, V, W, c, X, Y, g, e, d, h, z, f, j, k int32
	var A, B, C, Z, D, aa, ab, E, ac, F, l, ad, G, ae, af, n int32
	var ag, H, ah, ai, I, o, p, aj, q, J, ak, al, K, L, N, O int32
	var P, Q, am, an, R, ao, ap, S, r, s, t, u, T, v, w, x int32
	var y, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	U = m.G0
	b = U - 32
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if i != 1 {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, W)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if i == 0 {
		goto e
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(C) <= uint32(B) {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3006(m, b+4, b+16, D, aa)
	a = m.M
	if B != 0 {
		F = D
		goto f
	}
g:
	l = 1
	if c == l {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad != 0 {
		goto q
	}
	G = 1
r:
	n = G
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	goto a
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, ar)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	goto a
s:
	if uint32(p) < 4 {
		v = p
		w = q
		x = 0
		y = o
		goto c
	}
	m.Env.Free(m, o)
	a = m.M
	T = 0
	v = T
	w = q
	x = T
	y = 4
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn3007(m, b+16, e, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto t
	}
	m.Env.Free(m, e)
	a = m.M
t:
	if R != 0 {
		goto u
	}
	S = 1
v:
	r = ao
	s = ap
	t = R
	u = S
	goto d
w:
	Q = 0
	goto i
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn3007(m, b+16, e, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		goto y
	}
	m.Env.Free(m, e)
	a = m.M
y:
	N = 4
	O = 1
	if uint32(N) <= uint32(L) {
		goto z
	}
	r = K
	s = L
	t = 0
	u = O
	goto d
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn3007(m, b+16, g, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 0 {
		goto B
	}
	m.Env.Free(m, g)
	a = m.M
B:
	q = 1
	if c == q {
		goto s
	}
	if I != 0 {
		goto C
	}
	J = 1
D:
	v = p
	w = J
	x = I
	y = o
	goto c
j:
	H = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah == 0 {
		goto b
	}
	m.Env.Free(m, g)
	a = m.M
	goto b
E:
	switch c {
	default:
		Q = 2
		goto i
	case 1:
		goto x
	case 2:
		goto w
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == h {
		goto F
	}
	A = base.B2i32(uint32(h) < uint32(d)) - base.B2i32(uint32(d) < uint32(h))
G:
	switch A & 255 {
	case 0:
		goto j
	case 1:
		goto A
	default:
		goto E
	}
m:
	if i == 0 {
		goto n
	}
	goto e
l:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	Y = 2 - X
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Y)
	goto b
F:
	z = -4
	f = d << 2
H:
	if f == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+z+f)))
	k = *(*int32)(unsafe.Add(a, uint32(g+z+f)))
	if j == k {
		f = f + -4
		goto H
	}
	A = base.B2i32(uint32(k) < uint32(j)) - base.B2i32(uint32(j) < uint32(k))
	goto G
f:
	m.Env.Free(m, F)
	a = m.M
	goto g
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3006(m, b+4, b+16, E, ac)
	a = m.M
	if C == 0 {
		goto g
	}
	F = E
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ae) < 4 {
		n = l
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, af)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	n = l
	goto h
q:
	G = c
	goto r
C:
	J = c
	goto D
z:
	m.Env.Free(m, K)
	a = m.M
	P = 0
	r = N
	s = P
	t = P
	u = O
	goto d
u:
	S = Q
	goto v
}
func Fn3220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, v, b, w, be, al, i, c, j, K, L, bf, N, O, am, p int32
	var q, P, an, ao, e, x, G, H, y, z, A, r, ap, s, aq, d int32
	var ar, bg, as, at, bh, bi, k, Q, au, bj, av, R, aw, bk, bl, bm int32
	var bn, bo, S, T, ax, ay, bp, B, U, V, C, D, az, bq, br, l int32
	var W, aA, bs, aB, X, aC, bt, bu, bv, bw, bx, aD, Y, aE, aF, by int32
	var bz, aG, f, bA, bB, aH, aI, aJ, aK, aL, Z, E, aa, ab, bC, bD int32
	var n, ac, aM, bE, aN, ad, aO, bF, bG, bH, bI, aP, aQ, bJ, aR, aS int32
	var aT, g, t, I, bK, aU, J, F, ae, af, aV, aW, bL, bM, bN, bO int32
	var o, ag, aX, bP, aY, ah, aZ, bQ, bR, bS, bT, bU, a0, a1, ai, aj int32
	var a2, a3, u, a4, a5, a6, bV, bW, a7, bX, bY, a8, h, bZ, b0, ak int32
	var b1, a9, ba, b2, b3 int32
	var bb, bc int64
	_, _ = bg, bK
	bd = m.G0
	v = bd - 16
	m.G0 = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 0
	i = al
	c = b
	j = al
l:
	if uint32(c) <= uint32(i) {
		goto m
	}
	K = 1
	L = be + j<<(uint(K)%32)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	N = bf & 255
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = O + i<<(uint(K)%32)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(p) <= uint32(N) {
		goto n
	}
	g = i
	t = c
	I = j + 1
d:
	bK = base.B2i32(uint32(b) <= uint32(g))
	if uint32(b) <= uint32(g) {
		goto o
	}
	if uint32(I) < uint32(w) {
		i = g
		c = t
		j = I
		goto l
	}
o:
	if uint32(b) <= uint32(g) {
		u = t
		goto e
	}
	aU = 1
	J = g
	F = t
	ae = t << (uint(aU) % 32)
	af = g << (uint(aU) % 32)
p:
	if uint32(F) <= uint32(J) {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = aV + af
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != bN {
		a0 = aV
		goto f
	}
	bO = m.G0
	o = bO - 16
	m.G0 = o
	ag = 4
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = aX << 1
	if uint32(ag) < uint32(aY) {
		goto r
	}
	ah = ag
s:
	aZ = 1
	Fn3691(m, o+ag, aX, bP, ah, aZ, 2)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ != aZ {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	ak = v + 4
	b1 = m.G1
	a9 = b1 + 534252
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b2 != 1 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	Fn241(m, ba, b3, u, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bX = m.G1
	bY = m.G0
	a8 = 32
	h = bY - a8
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	bZ = m.G2
	bc = base.I64_extend_i32_u(bZ+a8) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bc | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bc | base.I64_extend_i32_u(h+12)
	b0 = m.G1
	Fn217(m, b0+1375, h+16, bX+534444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = v + 16
	return
g:
	g = i + 1
	t = aS
	I = aT
	goto d
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != bC {
		goto h
	}
	bD = m.G0
	n = bD - 16
	m.G0 = n
	ac = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = aM << 1
	if uint32(ac) < uint32(aN) {
		goto w
	}
	ad = ac
x:
	aO = 1
	Fn3691(m, n+ac, aM, bE, ad, aO, 2)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bF != aO {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bG, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = aJ
	E = aI
	aa = aK
	ab = aL
	goto b
z:
	aH = m.G1
	Fn217(m, aH+210959, 147, aH+534476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = m.G1
	bz = m.G0
	aG = 32
	f = bz - aG
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	bA = m.G2
	bb = base.I64_extend_i32_u(bA+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bb | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bb | base.I64_extend_i32_u(f+12)
	bB = m.G1
	Fn217(m, bB+1375, f+16, by+534460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(q) < uint32(P) {
		goto A
	}
	if uint32(P) < uint32(p) {
		goto B
	}
	an = P
C:
	if uint32(q) < uint32(N) {
		goto D
	}
	ao = N
E:
	if uint32(ao) < uint32(an) {
		goto z
	}
	if uint32(w) <= uint32(j) {
		aI = c
		aJ = j
		aK = p
		aL = q
		goto i
	}
	e = c
	x = j
	G = L
	H = O
	y = p
	z = q
F:
	A = y & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32(r) < uint32(A) {
		goto G
	}
	ap = r
H:
	s = z & 255
	aq = G + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(s) < uint32(d) {
		goto I
	}
	ar = d
J:
	if uint32(ar) < uint32(ap) {
		aI = e
		aJ = x
		aK = y
		aL = z
		goto i
	}
	bg = base.B2i32(uint32(A) < uint32(r))
	if uint32(A) < uint32(r) {
		goto K
	}
	if uint32(s) <= uint32(d) {
		aS = e
		aT = x
		goto g
	}
K:
	if uint32(A) < uint32(r) {
		goto L
	}
	if uint32(d) < uint32(s) {
		goto M
	}
	as = m.G1
	Fn217(m, as+462098, 81, as+594620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != bq {
		aD = O
		goto j
	}
	br = m.G0
	l = br - 16
	m.G0 = l
	W = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = aA << 1
	if uint32(W) < uint32(aB) {
		goto N
	}
	X = W
O:
	aC = 1
	Fn3691(m, l+W, aA, bs, X, aC, 2)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt != aC {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	an = p
	goto C
D:
	ao = q
	goto E
Q:
	Z = w
	E = B
	aa = D
	ab = C
	goto b
G:
	ap = A
	goto H
I:
	ar = s
	goto J
c:
	if uint32(U&255) <= uint32(s) {
		goto R
	}
	Z = x
	E = B
	aa = D
	ab = C
	goto b
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != bh {
		S = H
		goto k
	}
	bi = m.G0
	k = bi - 16
	m.G0 = k
	Q = 4
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = au << 1
	if uint32(Q) < uint32(av) {
		goto T
	}
	R = Q
U:
	aw = 1
	Fn3691(m, k+Q, au, bj, R, aw, 2)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bk != aw {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	B = e
	U = d
	V = H
	C = z
	D = d + 1
	goto c
L:
	at = r + -1
	if uint32(d) < uint32(s) {
		goto S
	}
	B = e
	U = d
	V = H
	C = at
	D = y
	goto c
k:
	T = 1
	ax = S + e<<(uint(T)%32)
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(y)
	ay = e + T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	B = ay
	U = bp
	V = S
	C = z
	D = d + T
	goto c
W:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = bo
	goto k
T:
	R = av
	goto U
V:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	m.G0 = k + 16
	goto W
R:
	az = x + 1
	if w != az {
		e = B
		x = az
		G = G + 2
		H = V
		y = D
		z = C
		goto F
	}
	goto Q
j:
	Y = 1
	aE = c + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = aD + c<<(uint(Y)%32)
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(p)
	g = i + Y
	t = aE
	I = j
	goto d
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = bx
	goto j
N:
	X = aB
	goto O
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	m.G0 = l + 16
	goto X
h:
	aP = 1
	aQ = E + aP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = bJ + E<<(uint(aP)%32)
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aa)
	aS = aQ
	aT = Z
	goto g
w:
	ad = aN
	goto x
y:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	m.G0 = n + 16
	goto h
e:
	if uint32(u) < uint32(b) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if u == b {
		goto Y
	}
	a4 = u - b
	a5 = a4 << 1
	if a5 == 0 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6, a6+b<<1, a5)
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
Y:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bW != 0 {
		goto aa
	}
	a7 = 0
ab:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(a7)
	goto a
ac:
	u = aj
	goto e
f:
	a1 = a0 + ae
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(bL)
	ai = 1
	aj = F + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(a1+ai))) = uint8(bM)
	a2 = 2
	a3 = J + ai
	if b != a3 {
		J = a3
		F = aj
		ae = ae + a2
		af = af + a2
		goto p
	}
	goto ac
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = bU
	goto f
r:
	ah = aY
	goto s
t:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT
	m.G0 = o + 16
	goto ad
aa:
	a7 = bV
	goto ab
v:
	Fn241(m, 0, ba, u, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, a5, c, aa, g, s, k, ab, a6, h, f, a7, a8, t, a9, n int32
	var ba, i, u, ac, bb, ad, v, ae, bc, bd, be, bf, bg, w, af, ag int32
	var d, x, y, ah, ai, aj, ak, al, am, an, ao, z, ap, aq, ar, as int32
	var at, A, au, av, aw, ax, ay, az, o, p, B, C, q, r, aA, aB int32
	var aC, e, aD, bh, D, aE, aF, bi, aG, aH, E, bj, aI, bk, F, aJ int32
	var aK, aL, aM, aN, aO, aP, G, H, aQ, bl, bm, bn, bo, bp, aR, aS int32
	var aT, aU, aV, aW, I, J, aX, aY, aZ, a0, a1, a2, K, a3, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, b, a4, bq, l int32
	var br, bs, bt, bu, bv, bw, bx int64
	j = 0
	a5 = m.G0
	c = a5 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 17179869184
	if l2 != 0 {
		goto c
	}
	aa = 1
	g = 0
	L = aa
	N = j
	O = aa
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = j
	Y = j
	Z = j
a:
	b = m.Env.Malloc(m, int32(52))
	a = m.M
	if b != 0 {
		goto d
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = -1
	k = 0
	ab = 4
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	h = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	f = m.Env.Malloc(m, int32(52))
	a = m.M
	if f == 0 {
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+48)))
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(a8)
	br = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bw
	t = s + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != a9 {
		w = ab
		goto b
	}
	n = c + 12
	ba = m.G0
	i = ba - 16
	m.G0 = i
	u = 4
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = ac << 1
	if uint32(u) < uint32(ad) {
		goto g
	}
	v = u
h:
	ae = 4
	Fn3157(m, i+u, ac, bb, v, ae, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bc != 1 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+40))
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 0 {
		goto k
	}
	L = ah
	N = ai
	O = aj
	P = ak
	Q = al
	R = am
	S = an
	T = ao
	U = ap
	V = x
	W = y
	X = z
	Y = aq
	Z = ar
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(w+k))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s + 2
	af = k + 4
	if l2<<2 != af {
		s = t
		k = af
		ab = w
		goto e
	}
	goto j
l:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = bg
	goto b
g:
	v = ad
	goto h
i:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bf
	m.G0 = i + 16
	goto l
k:
	as = 1
	at = ah
	A = ai
	au = aj
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
	o = x
	p = y
	B = ap
	C = ag + 8
	q = aq
	r = ar
	aA = k + 0
	aB = y ^ as
	aC = x ^ as
m:
	e = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	aD = 0
	if au&1 == aD {
		D = aD
		goto n
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	D = bh
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B != 1 {
		aG = aE
		goto o
	}
	aF = 0
	if aE == aF {
		E = aF
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = base.B2i32(z != bi)
o:
	if aG != 0 {
		goto q
	}
	aH = B
r:
	E = aH
p:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aI = 0
	if at&1 == aI {
		F = aI
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	F = bk
s:
	aJ = A + bj
	if aB&1 == 0 {
		goto t
	}
	G = p
	H = r
	aQ = 1
u:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aC&1 == 0 {
		goto v
	}
	I = o
	J = q
	aX = 1
w:
	aY = bl | av
	aZ = bm | aw
	a0 = bn & ax
	a1 = bo & ay
	a2 = bp | az
	if uint32(aJ) < uint32(A) {
		goto x
	}
	K = aJ
y:
	a3 = aA + -4
	if a3 == 0 {
		L = F
		N = K
		O = D
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		U = E
		V = I
		W = G
		X = z
		Y = J
		Z = H
		goto a
	}
	at = F
	A = K
	au = D
	av = aY
	aw = aZ
	ax = a0
	ay = a1
	az = a2
	o = I
	p = G
	B = E
	C = C + 4
	q = J
	r = H
	aA = a3
	aB = aQ
	aC = aX
	goto m
q:
	aH = 0
	goto r
t:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = p & base.B2i32(uint32(r) <= uint32(aK))
	if aL != 0 {
		goto z
	}
	aM = aK
A:
	if aL != 0 {
		goto B
	}
	aN = 1
C:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO != 0 {
		goto D
	}
	aP = 0
E:
	G = aP
	H = aM
	aQ = aO ^ 1
	goto u
z:
	aM = r
	goto A
B:
	aN = p
	goto C
D:
	aP = aN
	goto E
v:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = o & base.B2i32(uint32(aR) <= uint32(q))
	if aS != 0 {
		goto F
	}
	aT = aR
G:
	if aS != 0 {
		goto H
	}
	aU = 1
I:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto J
	}
	aW = 0
K:
	I = aW
	J = aT
	aX = aV ^ 1
	goto w
F:
	aT = q
	goto G
H:
	aU = o
	goto I
J:
	aW = aU
	goto K
x:
	K = -1
	goto y
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(L)
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	bx = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bx
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bq
	base.MemoryCopy(m, c+24, l0, int32(76))
	l = m.Env.Malloc(m, int32(100))
	a = m.M
	if l != a4 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
		base.MemoryCopy(m, l+8, c+24, int32(88))
		*(*int32)(unsafe.Add(a, uint32(l)+96)) = b
		m.G0 = c + 112
		return l
	}
	Fn2746(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, d, p, aH, v, aI, aJ, ag, w, aK, ah, ai, I, aj, J, ak int32
	var al, aL, K, x, aM, b, n, aN, L, am, aO, an, ao, aP, aQ, aR int32
	var y, aS, aT, aU, N, ap, O, o, aq, e, f, q, ar, P, g, z int32
	var A, B, as, aV, aW, Q, aX, aY, R, at, au, aZ, C, S, av, a0 int32
	var T, a1, U, a2, V, r, D, a3, aw, s, a4, h, t, a5, a6, E int32
	var W, ax, u, X, ay, Y, az, a7, aA, F, G, H, i, Z, aB, a8 int32
	var k, aC, aa, ab, aD, a9, ba, j, aE, bb, bc int32
	var bd, l, c, ac, ad, be, bf, ae, aF, af int64
	aG = m.G0
	d = aG - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH != 1 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if aI != aJ {
		goto h
	}
	ag = 1
	w = m.Env.Malloc(m, ag)
	a = m.M
	if w == 0 {
		goto s
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aK)
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	e = ag
	f = w
i:
	q = d + 16
	if e == 0 {
		goto j
	}
	ar = e + -7
	if uint32(e) < uint32(ar) {
		goto t
	}
	P = ar
u:
	g = 0
v:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	A = base.I32_extend8_s(z)
	if A < 0 {
		goto w
	}
	if ((f+3)&-4-f-g)&3 != 0 {
		goto x
	}
	if uint32(P) <= uint32(g) {
		r = g
		goto k
	}
	B = g
y:
	as = f + B
	aV = *(*int32)(unsafe.Add(a, uint32(as+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if (aV|aW)&-2139062144 != 0 {
		r = B
		goto k
	}
	Q = B + 8
	if uint32(Q) < uint32(P) {
		B = Q
		goto y
	}
	r = Q
k:
	if uint32(e) <= uint32(r) {
		s = r
		goto b
	}
	D = r
z:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f+D))))
	if a3 < 0 {
		s = D
		goto b
	}
	aw = D + 1
	if e != aw {
		D = aw
		goto z
	}
j:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = m.Env.Malloc(m, int32(52))
	a = m.M
	if h == 0 {
		goto B
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ac
	t = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	a5 = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+49)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a6 = a4 ^ t
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bb == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.Env.Free(m, bc)
	a = m.M
m:
	m.G0 = d + 32
	return
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = m.Env.Malloc(m, int32(52))
	a = m.M
	if j != 0 {
		goto C
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = m.Env.Malloc(m, int32(52))
	a = m.M
	if k == 0 {
		goto D
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ae
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aC
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(k))) = aF
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = ae
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aa
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(k)+48)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	goto l
c:
	i = m.Env.Malloc(m, int32(52))
	a = m.M
	if i != 0 {
		goto E
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aA = 1
	Fn2746(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	az = -1
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(v+p<<(uint(Y)%32)+az))))
	F = base.B2i32(az < a7)
	G = Y
	H = Y
	goto c
F:
	E = 1
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(W) < 128 {
		u = E
		goto p
	}
	if uint32(W) < 2048 {
		u = 2
		goto p
	}
	if uint32(W) < 65536 {
		goto G
	}
	ax = 4
H:
	u = ax
p:
	X = *(*int32)(unsafe.Add(a, uint32(x+p<<3+-4)))
	if 128 <= uint32(X) {
		goto I
	}
	F = E
	G = u
	H = 1
	goto c
r:
	K = d + 4
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = m.G0
	b = aM - 48
	m.G0 = b
	if p != 1 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == aN {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
L:
	m.G0 = b + 48
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap == -1 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ap) <= uint32(o) {
		goto M
	}
	if o != 0 {
		goto N
	}
	m.Env.Free(m, O)
	a = m.M
	goto o
q:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ai)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	Fn3212(m, d+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J == I {
		ab = I
		aD = ai
		goto n
	}
	ak = 1
	al = -1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aj+J<<(uint(ak)%32)+al))))
	ab = ak
	aD = base.B2i32(al < aL)
	goto n
O:
	N = m.G1
	Fn223(m, N+461777, 55, b+47, N+594460, N+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(n) < 128 {
		goto P
	}
	L = n&63 | -128
	am = int32(uint32(n) >> 6)
	if 2048 <= uint32(n) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(L)
	aO = am | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aO)
	y = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 594436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	aT = Fn436(m, b+28, b+12, y)
	a = m.M
	if aT != 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aU
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = bd
	goto L
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	y = 1
	goto e
Q:
	an = int32(uint32(n) >> 12)
	ao = am&63 | -128
	if !(65535 < uint32(n)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(L)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ao)
		aP = an | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aP)
		y = 3
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ao)
	aQ = an&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aQ)
	aR = int32(uint32(n)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aR)
	y = 4
	goto e
M:
	if o == 0 {
		goto o
	}
	e = o
	f = O
	goto i
N:
	aq = m.Env.Realloc(m, O, o)
	a = m.M
	if aq != 0 {
		e = o
		f = aq
		goto i
	}
	Fn194(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	P = 0
	goto u
b:
	if uint32(s) < uint32(e) {
		g = s
		goto v
	}
	goto j
x:
	s = g + 1
	goto b
w:
	l = 1103806595072
	aX = m.G1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+76202+z))))
	switch aY + -2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		c = l
	}
a:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = c | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto A
f:
	s = V + 1
	goto b
d:
	U = g + 2
	if uint32(e) <= uint32(U) {
		c = 0
		goto a
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f+U))))
	if a2 <= -65 {
		V = U
		goto f
	}
	c = 2203318222848
	goto a
U:
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+au))))
	switch z + -240 {
	case 0:
		goto V
	default:
	case 4:
		goto W
	}
	if 2 < uint32((A+15)&255) {
		c = l
		goto a
	}
	if S < -64 {
		goto g
	}
	c = l
	goto a
X:
	C = int32(*(*int8)(unsafe.Add(a, uint32(f+at))))
	switch z + -224 {
	case 0:
		goto Y
	default:
	case 13:
		goto Z
	}
	if uint32((A+31)&255) < 12 {
		goto aa
	}
	if A&-2 != -18 {
		c = l
		goto a
	}
	if C < -64 {
		goto d
	}
	c = l
	goto a
ab:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f+R))))
	if -65 < aZ {
		c = l
		goto a
	}
	V = R
	goto f
T:
	au = g + 1
	if uint32(au) < uint32(e) {
		goto U
	}
	c = 0
	goto a
S:
	at = g + 1
	if uint32(at) < uint32(e) {
		goto X
	}
	c = 0
	goto a
R:
	R = g + 1
	if uint32(R) < uint32(e) {
		goto ab
	}
	c = 0
	goto a
Z:
	if -97 < C {
		c = l
		goto a
	}
	goto d
Y:
	if C&-32 == -96 {
		goto d
	}
	c = l
	goto a
aa:
	if C < -64 {
		goto d
	}
	c = l
	goto a
g:
	av = g + 2
	if uint32(av) < uint32(e) {
		goto ac
	}
	c = 0
	goto a
W:
	if -113 < S {
		c = l
		goto a
	}
	goto g
V:
	if uint32((S+112)&255) < 48 {
		goto g
	}
	c = l
	goto a
ac:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f+av))))
	if !(a0 <= -65) {
		c = 2203318222848
		goto a
	}
	T = g + 3
	if uint32(e) <= uint32(T) {
		c = 0
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	if a1 < -64 {
		V = T
		goto f
	}
	c = 3302829850624
	goto a
G:
	ax = 3
	goto H
I:
	if uint32(X) < 2048 {
		F = E
		G = u
		H = 2
		goto c
	}
	if uint32(X) < 65536 {
		goto ad
	}
	ay = 4
ae:
	F = E
	G = u
	H = ay
	goto c
ad:
	ay = 3
	goto ae
E:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = ad
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = ad
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aB
	*(*uint16)(unsafe.Add(a, uint32(i)+49)) = uint16(aB)
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bf
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
	goto m
D:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = af
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = af
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aE
	*(*uint16)(unsafe.Add(a, uint32(j)+49)) = uint16(aE)
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto l
}
func Fn3301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, y, an, c, ao, ap, aq, o, ar, p, as, g, z, K, at int32
	var L, A, N, au, av, aw, ax, ay, B, O, az, n, C, P, aA, aB int32
	var aC, aD, h, aE, q, aF, i, D, Q, aG, R, E, aH, aI, aJ, aK int32
	var S, T, aL, U, aM, aN, V, aO, aP, W, F, j, G, aQ, X, aR int32
	var d, aS, aT, Y, H, aU, aV, I, aW, aX, Z, aY, aa, ab, aZ, ac int32
	var ad, a0, a1, a2, a3, J, ae, a4, a5, af, e, a6, a7, a8, a9, r int32
	var ba, bb, bc, bd, s, t, u, be, ag, bf, f, bg, bh, bi, v, bj int32
	var bk, ah, bl, k, bm, ai, bn, bo, bp, w, bq, br, bs, bt, x, bu int32
	var bv, aj, bw, l, bx, ak, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, al, bL, bM, bN int64
	var bO, bP, bQ int64
	am = m.G0
	b = am - 128
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == an {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aq != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o != ar {
		goto c
	}
	p = c + 64
	as = m.G0
	g = as - 16
	m.G0 = g
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = K << 1
	if uint32(z) < uint32(L) {
		goto k
	}
	A = z
l:
	N = 4
	Fn3157(m, g+z, K, at, A, N, N)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au != 1 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = m.G1
	bw = m.G0
	l = bw - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 208222
	bx = m.G2
	ak = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(bx+ak)<<32 | base.I64_extend_i32_u(l)
	by = m.G1
	Fn217(m, by+3861, l+ak, aj+531464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bs = m.G1
	bt = m.G0
	x = bt - 16
	m.G0 = x
	bu = m.G2
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(bu+68)<<32 | base.I64_extend_i32_u(x+15)
	bv = m.G1
	Fn217(m, bv+3861, x, bs+529720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bo = m.G1
	bp = m.G0
	w = bp - 16
	m.G0 = w
	bq = m.G2
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bq+68)<<32 | base.I64_extend_i32_u(w+15)
	br = m.G1
	Fn217(m, br+3861, w, bo+529784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = m.G1
	bl = m.G0
	k = bl - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 208222
	bm = m.G2
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(bm+ai)<<32 | base.I64_extend_i32_u(k)
	bn = m.G1
	Fn217(m, bn+3861, k+ai, ah+531464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G1
	bi = m.G0
	v = bi - 16
	m.G0 = v
	bj = m.G2
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bj+68)<<32 | base.I64_extend_i32_u(v+15)
	bk = m.G1
	Fn217(m, bk+3861, v, bh+529480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ag = m.G1
	bf = m.G0
	f = bf - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 65
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag + 208190
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag + 531416
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 128
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(ay+o<<2))) = B
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o + O
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az + O
	Fn3531(m, b+64, c, B, B, b, ap)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == -2 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bz = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	s = n
	t = P
	u = C
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	bL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bQ
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = be
	goto d
k:
	A = L
	goto l
m:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ax
	m.G0 = g + 16
	goto c
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aB != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aC == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h != aE {
		goto e
	}
	q = c + 52
	aF = m.G0
	i = aF - 16
	m.G0 = i
	D = 4
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = Q << 1
	if uint32(D) < uint32(R) {
		goto s
	}
	E = D
t:
	Fn3157(m, i+D, Q, aG, E, 4, 16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aH != 1 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = 1
	T = h + S
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = aL + h<<4
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(U))) = 9
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != S {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aN+T<<4) <= uint32(V) {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO + 1
	s = n
	t = 38
	u = V
	goto a
s:
	E = R
	goto t
u:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aK
	m.G0 = i + 16
	goto e
f:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	if W != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	F = b + 64
	j = c + 36
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(G) <= uint32(n) {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	X = 4
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = aR + n<<(uint(X)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aS {
	default:
		ab = X
	case 2:
		goto w
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9:
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = h
b:
	*(*int32)(unsafe.Add(a, uint32(F))) = -2
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == -2 {
		goto C
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = a1
	t = ad
	u = a2
	goto a
x:
	ab = 12
	goto A
g:
	Z = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = Z
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aY == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(Z+G<<4) <= uint32(aa) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F))) = 38
	goto B
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != aW {
		goto D
	}
	Fn3179(m, d+4)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aX+I<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I + 1
	goto g
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != aU {
		goto E
	}
	Fn3179(m, d+4)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aV+H<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H + 1
	goto g
w:
	Y = m.G1
	Fn217(m, Y+208293, 73, Y+531960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = m.G1
	Fn234(m, n, G, aT+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if ac != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a3 == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(J) < uint32(ae) {
		goto G
	}
	a4 = m.G1
	a5 = m.G0
	af = 32
	e = a5 - af
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	a6 = m.G2
	al = base.I64_extend_i32_u(a6+af) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = al | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al | base.I64_extend_i32_u(e+12)
	a7 = m.G1
	Fn217(m, a7+1375, e+16, a4+531432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bc+J<<2))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bd + 1
	s = h
	t = -2
	u = C
	goto a
F:
	a8 = m.G1
	a9 = m.G0
	r = a9 - 16
	m.G0 = r
	ba = m.G2
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ba+68)<<32 | base.I64_extend_i32_u(r+15)
	bb = m.G1
	Fn217(m, bb+3861, r, a8+529496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, B, aF, aG, aH, C, aI, s, D, aJ, c, E, F int32
	var aK, G, H, aL, aM, t, I, J, aN, K, u, L, N, O, P, aO int32
	var aP, aQ, Q, R, aR, e, f, aS, S, T, aT, aU, h, aV, U, v int32
	var V, o, i, j, aW, W, aX, p, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, g, aY, ag, ah, aZ, a0, k, a1, ai, w, aj, q, l, n, a2 int32
	var ak, a3, r, al, am, an, ao, ap, aq, ar, as, at, a4, a5, a6, a7 int32
	var a8, a9, ba, x, bb, d, au, av, bc, y int32
	var aw, bd, z, ax, be, ay, A, az, bf, aA, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, aB int64
	aC = m.G0
	b = aC - 112
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if aD == -1 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aE != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+304))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+308))
	if aF != aG {
		goto c
	}
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if aH == -1 {
		goto g
	}
	Fn3346(m, b+64, l0+1380, l1+600, l2, 4, 0)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 2 {
		y = C
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	s = m.G1
	D = 16
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 528952
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + D
	E = m.G2
	aw = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(E+28)<<(uint(aw)%64) | base.I64_extend_i32_u(c+F)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(E+F)<<(uint(aw)%64) | base.I64_extend_i32_u(c)
	aK = m.G1
	Fn217(m, aK+3518, c+D, s+530696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	return base.B2i32(y == 1)
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	x = m.G1
	bb = m.G0
	d = bb - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 528952
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 64
	au = m.G2
	aB = 32
	av = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(au+28)<<(uint(aB)%64) | base.I64_extend_i32_u(d+av)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(au+av)<<(uint(aB)%64) | base.I64_extend_i32_u(d)
	bc = m.G1
	Fn217(m, bc+3518, d+16, x+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G1
	a9 = m.G1
	Fn217(m, a9+203491, 51, a8+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G1
	a7 = m.G1
	Fn296(m, a7+76155, 43, a6+530680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if G == 2 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if aL != 1 {
		goto j
	}
	if 128 < uint32(H) {
		goto b
	}
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	if G&1 != 0 {
		goto k
	}
	t = 2097152
l:
	I = int32(uint32(t)>>5) + base.B2i32(t&24 != 0)
	if 134217728 <= uint32(I) {
		goto m
	}
	J = I << 5
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+336))
	if K == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	N = u - L
	if uint32(u) < uint32(N) {
		goto o
	}
	O = N
p:
	P = base.I32_div_u_s(J, K)
	if uint32(P-base.B2i32(P != 0)) < uint32(O) {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if aO != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
q:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn3347(m, b+16, l0+1352, l1+724, b+64, 4, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q == 2 {
		goto h
	}
	y = Q
	goto a
b:
	R = l0 + 1328
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if aR != -1 {
		goto r
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ax = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, e, aS)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)+324))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if T != 0 {
		goto s
	}
	h = 0
t:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(f)+348))
	U = aV << 1
	if uint32(U) < uint32(h) {
		goto u
	}
	v = U
v:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	be = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	ay = be * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(ay)>>32)) != 0 {
		goto d
	}
	V = base.I32_wrap_i64(ay)
	o = V + v
	if uint32(o) < uint32(V) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(o) <= uint32(i) {
		ae = o
		goto w
	}
	j = o - i
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(aW-i) {
		p = i
		goto x
	}
	W = 4
	Fn3153(m, b+44, i, j, W, W)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	p = aX
x:
	X = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Y = 2
	Z = X + p<<(uint(Y)%32)
	if uint32(j) < uint32(Y) {
		ac = p
		ad = Z
		goto y
	}
	aa = j<<2 + -4
	if aa == 0 {
		goto z
	}
	base.MemoryFill(m, Z, int32(0), aa)
z:
	ab = p + j
	ac = ab + -1
	ad = X + ab<<2 + -4
y:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = ac + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	az = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	g = b + 64
	aY = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, g, aY)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)+324))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if ah != 0 {
		goto A
	}
	k = 0
B:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+348))
	ai = a1 << 1
	if uint32(ai) < uint32(k) {
		goto C
	}
	w = ai
D:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	aA = bf * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(aA)>>32)) != 0 {
		goto e
	}
	aj = base.I32_wrap_i64(aA)
	q = aj + w
	if uint32(q) < uint32(aj) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if uint32(q) <= uint32(l) {
		as = q
		goto E
	}
	n = q - l
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(n) <= uint32(a2-l) {
		r = l
		goto F
	}
	ak = 4
	Fn3153(m, b+92, l, n, ak, ak)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	r = a3
F:
	al = *(*int32)(unsafe.Add(a, uint32(g)+32))
	am = 2
	an = al + r<<(uint(am)%32)
	if uint32(n) < uint32(am) {
		aq = r
		ar = an
		goto G
	}
	ao = n<<2 + -4
	if ao == 0 {
		goto H
	}
	base.MemoryFill(m, an, int32(0), ao)
H:
	ap = r + n
	aq = ap + -1
	ar = al + ap<<2 + -4
G:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = aq + 1
E:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = br
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn3348(m, b+8, R, l1+616, b+64, 4, 0)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = a5
	goto a
m:
	J = -1
	goto n
k:
	t = aM << 3
	goto l
o:
	O = 0
	goto p
s:
	aT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+T<<3+-4)))
	h = aU
	goto t
u:
	v = h
	goto v
d:
	af = m.G1
	Fn191(m, af+208156, 34, af+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+ah<<3+-4)))
	k = a0
	goto B
C:
	w = k
	goto D
e:
	at = m.G1
	Fn191(m, at+208156, 34, at+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, o, b, G, k, H, l, I, J, n, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, g, d, p, q, r, X, Y, Z, h, s int32
	var t, aa, ab, ac, u, i, v, e, w, x, ad, ae, af, ag, ah, ai int32
	var c, y, z, A, B, aj, ak, C, D, E, f, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, j int32
	var aw, ax int64
	F = m.G0
	o = 48
	b = F - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 396
	G = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, G+208921, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if I != 0 {
		c = 1
	} else {
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if J&128 != 0 {
			Y = m.G1
			Z = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, Y+75096, 3)
			a = m.M
			if Z != 0 {
				c = 1
			} else {
				aw = *(*int64)(unsafe.Add(a, uint32(l1)))
				h = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(h)
				*(*int64)(unsafe.Add(a, uint32(b)+12)) = aw
				s = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 521756
				ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+36)) = ax
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
				t = b + 12
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
				aa = Fn838(m, t, s+208926, 8)
				a = m.M
				if aa != 0 {
					c = h
				} else {
					ab = m.G1
					ac = Fn838(m, b+12, ab+209296, 2)
					a = m.M
					if ac != 0 {
						c = h
					} else {
						u = 44
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + u
						i = m.G2
						v = 28
						e = m.G1
						w = 8
						x = 11
						ad = Fn898(m, b+v, e+209253, w, e+208588, w, l0+24, i+394, e+210298, 9, l0, i+395, e+210307, x, l0+v, i+328, e+208665, x, b+u, i+112)
						a = m.M
						if ad != 0 {
							c = h
						} else {
							ae = m.G1
							af = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
							ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
							ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+75099, 2)
							a = m.M
							c = ai
						}
					}
				}
			}
		} else {
			n = 1
			K = m.G1
			L = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, K+75093, 3)
			a = m.M
			if L != 0 {
				c = n
			} else {
				N = m.G1
				O = *(*int32)(unsafe.Add(a, uint32(l1)))
				P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
				R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+208926, 8)
				a = m.M
				if R != 0 {
					c = n
				} else {
					S = m.G1
					T = *(*int32)(unsafe.Add(a, uint32(l1)))
					U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					V = *(*int32)(unsafe.Add(a, uint32(U)+12))
					W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+209296, 2)
					a = m.M
					if W != 0 {
						c = n
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 44
						g = m.G2
						d = m.G1
						p = 8
						q = 11
						r = 28
						X = Fn898(m, l1, d+209253, p, d+208588, p, l0+24, g+394, d+210298, 9, l0, g+395, d+210307, q, l0+r, g+328, d+208665, q, b+r, g+112)
						a = m.M
						c = X
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	y = m.G2
	z = m.G1
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(A)
	B = 11
	aj = Fn302(m, b+4, z+208934, B, l0+o, y+396)
	a = m.M
	ak = Fn302(m, aj, z+208665, B, b, y+112)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	E = C | D
	if C != A {
		j = E
	} else {
		if D&1 != 0 {
			j = E
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(ak)))
			al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			if al&128 != 0 {
				ar = m.G1
				as = *(*int32)(unsafe.Add(a, uint32(f)))
				at = *(*int32)(unsafe.Add(a, uint32(f)+4))
				au = *(*int32)(unsafe.Add(a, uint32(at)+12))
				av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+208578, 1)
				a = m.M
				j = av
			} else {
				am = m.G1
				an = *(*int32)(unsafe.Add(a, uint32(f)))
				ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
				ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
				aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+75274, 2)
				a = m.M
				j = aq
			}
		}
	}
	m.G0 = b + 48
	return j & 1
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, l, n, N, O, o, h, i, j, p, P, f int32
	var Q, R, q, S, c, T, U, V, W, X, r, s, t, Y, u, Z int32
	var v, aa, ab, w, x, y, ac, ad, z, k, A, B, C, ae, g, af int32
	var ag, ah, D, E, ai, aj, F, G, ak, d, al, am, an, ao, H, ap int32
	var e, aq int32
	var ar, as, at, au, av, aw, ax, ay int64
	I = m.G0
	b = I - 64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if K == 1 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar^2|as == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if L == 2 {
		goto h
	}
	l = l2 + 216
	n = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if N != 1 {
		o = 0
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	o = O
i:
	Fn3162(m, b+8, l1, l, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 2 {
		f = h
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&o&1 == 0 {
		r = h
		s = i
		t = j
		goto b
	}
	Fn3161(m, b+48, l3, h, j, j, l1, l)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if p != 2 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = P
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(Q) < 2 {
		goto l
	}
	R = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(R+369)<<32 | base.I64_extend_i32_u(b+36)
	q = m.G1
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 3000
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + 533916
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
m:
	ao = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(ao+369)<<32 | base.I64_extend_i32_u(b+60)
	H = m.G1
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H + 3000
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H + 533916
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = m.G1
	an = m.G1
	Fn296(m, an+76155, 43, am+531112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = m.G1
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G + 207268
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G + 529912
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	F = m.G1
	Fn217(m, F+211140, 81, F+529928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G1
	aj = m.G1
	Fn296(m, aj+76155, 43, ai+531096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = m.G1
	Fn217(m, E+211140, 81, E+530600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(Y)
	u = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aa == v {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw^2|ax == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ab == 2 {
		goto n
	}
	w = l2 + 408
	x = l1 + 656
	y = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+354)))
	if ac != 1 {
		z = 0
		goto s
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+355)))
	z = ad
s:
	Fn3186(m, b+48, x, w, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 2 {
		g = k
		goto t
	}
	if A != 1 {
		goto c
	}
	if z&1 == 0 {
		D = k
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3185(m, b+36, b+8, k, B, B, x, w)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 2 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = ae
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(af) {
		goto m
	}
	m.Env.Free(m, g)
	a = m.M
	Fn3334(m, b+8, l1, l2, l3)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto q
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(ay, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = X
	s = p
	t = W
	goto b
l:
	m.Env.Free(m, f)
	a = m.M
	Fn3334(m, b+8, l1, l2, l3)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != 1 {
		goto v
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(au, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	Fn3334(m, b+8, l1, l2, l3)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 1 {
		goto r
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(at, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	if C == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = ah
	goto d
}
func Fn3522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, ab, c, R, t, ac, N, E, v, S, ad, F, G, O, H, I int32
	var w, x, ae, af, ag, ah, ai, aj, P, ak, al, T, u, J, K, L int32
	var Q, am, f, g, an, A, U, B, V, y, ao, W, h, i, ap, C int32
	var X, D, Y, z, aq, Z, j, k, e, l, n, o, p, q, r, s int32
	var d, ar, as, aa int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	b = 0
	ab = m.G0
	c = ab - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch R {
	default:
		n = b
		o = b
		p = b
		q = b
		r = b
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = m.Env.Malloc(m, int32(52))
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = R
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(r)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+50)))
		*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(ar)
		as = int32(*(*uint16)(unsafe.Add(a, uint32(s)+48)))
		*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(as)
		az = *(*int64)(unsafe.Add(a, uint32(s)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(s)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(s)+24))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(s)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d))) = aE
		m.G0 = c + 32
		return
	}
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G1
	Fn217(m, aa+201954, 35, aa+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, u, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = j
	o = e
	p = k
	q = e
	r = l
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 76695845 <= uint32(h) {
		goto e
	}
	i = h * 28
	if i != 0 {
		goto u
	}
	j = 4
	k = b
	e = h
	l = i
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 76695845 <= uint32(f) {
		goto e
	}
	g = f * 28
	if g != 0 {
		goto v
	}
	j = 4
	k = b
	e = f
	l = g
	goto a
j:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != 0 {
		goto w
	}
	K = b
	L = 0
d:
	Q = m.Env.Malloc(m, int32(28))
	a = m.M
	if Q == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3522(m, Q, am)
	a = m.M
	n = al
	o = Q
	p = K
	q = L
	r = b
	goto b
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.Env.Malloc(m, int32(28))
	a = m.M
	if P == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn3522(m, P, ak)
	a = m.M
	n = ah
	o = ai
	p = aj
	q = P
	r = ag
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = b
	o = af
	p = b
	q = b
	r = b
	goto b
g:
	E = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != E {
		goto x
	}
	if v != 0 {
		goto y
	}
	w = E
	x = 1
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	n = v
	o = w
	p = v
	q = x
	r = ae
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		n = t
		o = 1
		p = b
		q = b
		r = b
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.Env.Malloc(m, t)
	a = m.M
	if N == 0 {
		goto t
	}
	if t == 0 {
		goto z
	}
	base.MemoryCopy(m, N, ac, t)
z:
	n = t
	o = N
	p = b
	q = b
	r = b
	goto b
x:
	O = 0
	if v != 0 {
		goto A
	}
	w = O
	x = 4
	goto c
y:
	F = v << 1
	G = m.Env.Malloc(m, F)
	a = m.M
	if G == 0 {
		goto s
	}
	if F == 0 {
		w = E
		x = G
		goto c
	}
	base.MemoryCopy(m, G, S, F)
	w = E
	x = G
	goto c
A:
	H = v << 3
	I = m.Env.Malloc(m, H)
	a = m.M
	if I == 0 {
		goto r
	}
	if H == 0 {
		w = O
		x = I
		goto c
	}
	base.MemoryCopy(m, I, S, H)
	w = O
	x = I
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		K = 0
		L = 1
		goto d
	}
	J = m.Env.Malloc(m, u)
	a = m.M
	if J == 0 {
		goto p
	}
	if u == 0 {
		K = u
		L = J
		goto d
	}
	base.MemoryCopy(m, J, T, u)
	K = u
	L = J
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = m.Env.Malloc(m, g)
	a = m.M
	if A == 0 {
		goto n
	}
	if f == 0 {
		j = A
		k = b
		e = f
		l = g
		goto a
	}
	U = f
	B = 0
	V = b
B:
	if g == B {
		j = A
		k = V
		e = f
		l = g
		goto a
	}
	Fn3522(m, c+4, an+B)
	a = m.M
	y = A + B
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ao
	at = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(y))) = av
	W = U + -1
	if W != 0 {
		U = W
		B = B + 28
		V = y
		goto B
	}
	j = A
	k = y
	e = f
	l = g
	goto a
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.Malloc(m, i)
	a = m.M
	if C == 0 {
		goto m
	}
	if h == 0 {
		j = C
		k = b
		e = h
		l = i
		goto a
	}
	X = h
	D = 0
	Y = b
C:
	if i == D {
		j = C
		k = Y
		e = h
		l = i
		goto a
	}
	Fn3522(m, c+4, ap+D)
	a = m.M
	z = C + D
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = aq
	aw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = ay
	Z = X + -1
	if Z != 0 {
		X = Z
		D = D + 28
		Y = z
		goto C
	}
	j = C
	k = z
	e = h
	l = i
	goto a
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, j, e, b, L, N, al, am, an, a6, ao, ap, O, aq, P, ar int32
	var as, Q, R, q, at, au, av, F, aw, G, ax, r, s, ay, az, t int32
	var u, f, c, k, l, H, S, I, aA, J, aB, v, w, T, U, aC int32
	var aD, aE, x, y, z, d, aF, aG, aH, V, a7, aI, aJ, a8, a9, ba int32
	var aK, bb, g, W, aL, X, aM, bc, aN, Y, Z, bd, be, bf, bg, bh int32
	var bi, aO, aa, aP, ab, aQ, bj, aR, bk, h, ac, aS, ad, aT, bl, aU int32
	var ae, af, bm, bn, bo, bp, bq, br, n, A, ag, B, bs, aV, aW, bt int32
	var bu, i, ah, aX, ai, aY, bv, aZ, aj, ak, bw, bx, by, bz, bA, bB int32
	var o, C, K, a0, a1, D, E, p, a2, a3, a4, bC int32
	_ = bs
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch b {
	case 0:
		t = l1
		u = l2
		f = b
		c = b
		goto a
	case 1:
		P = 0
		goto j
	default:
	}
	L = 0
	N = b
k:
	al = int32(uint32(N) >> 1)
	am = al + L
	an = e + am<<3
	a6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == l1 {
		goto l
	}
	ap = base.B2i32(uint32(l1) < uint32(ao))
m:
	if ap != 0 {
		goto n
	}
	O = am
o:
	aq = N - al
	if 1 < uint32(aq) {
		L = O
		N = aq
		goto k
	}
	P = O
j:
	ar = e + P<<3
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)))
	if Q == l1 {
		goto p
	}
	R = base.B2i32(uint32(l1) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(l1))
q:
	if R&255 == 0 {
		goto c
	}
	q = P + base.B2i32(R == -1)
	if q != 0 {
		goto r
	}
	at = 0
	t = l1
	u = l2
	f = at
	c = at
a:
	if uint32(b) <= uint32(f) {
		aD = t
		aE = u
		x = f
		goto d
	}
	k = t
	l = u
	H = e + f<<3
	S = f
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(k) {
		goto t
	}
	aA = I
u:
	J = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(l) < uint32(J) {
		goto v
	}
	aB = J
w:
	if uint32(aB+1) < uint32(aA) {
		aD = k
		aE = l
		x = S
		goto d
	}
	if uint32(k) < uint32(I) {
		goto x
	}
	v = I
y:
	if uint32(J) < uint32(l) {
		goto z
	}
	w = J
A:
	if uint32(w) < uint32(v) {
		goto B
	}
	T = w
C:
	if uint32(v) < uint32(w) {
		goto D
	}
	U = w
E:
	aC = S + 1
	if b != aC {
		k = U
		l = T
		H = H + 8
		S = aC
		goto s
	}
	y = U
	z = T
	d = b
F:
	if uint32(c) <= uint32(d) {
		goto G
	}
	aF = 1
	aG = d
	aH = c
H:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aF
	V = j + 4
	a7 = m.G1
	aI = a7 + 534252
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a8 != 1 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Fn241(m, aJ, a9, b, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = j + 16
	return
l:
	ap = base.B2i32(uint32(l2) < uint32(a6))
	goto m
n:
	O = L
	goto o
p:
	R = base.B2i32(uint32(l2) < uint32(as)) - base.B2i32(uint32(as) < uint32(l2))
	goto q
r:
	au = q + -1
	av = e + au<<3
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(l1) < uint32(F) {
		goto J
	}
	aw = l1
K:
	G = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(G) < uint32(l2) {
		goto L
	}
	ax = l2
M:
	if !(uint32(aw) <= uint32(ax+1)) {
		t = l1
		u = l2
		f = q
		c = q
		goto a
	}
	if uint32(F) < uint32(l1) {
		goto N
	}
	r = l1
O:
	if uint32(l2) < uint32(G) {
		goto P
	}
	s = l2
Q:
	if uint32(s) < uint32(r) {
		goto R
	}
	ay = s
S:
	if uint32(r) < uint32(s) {
		goto T
	}
	az = s
U:
	t = az
	u = ay
	f = q
	c = au
	goto a
J:
	aw = F
	goto K
L:
	ax = G
	goto M
N:
	r = F
	goto O
P:
	s = G
	goto Q
R:
	ay = r
	goto S
T:
	az = r
	goto U
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if b != d {
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba != c {
		aO = e
		aa = c
		goto e
	}
	aK = 1
	bb = m.G0
	g = bb - 16
	m.G0 = g
	W = aK + c
	if uint32(aK) <= uint32(W) {
		goto W
	}
	aL = 0
	Fn257(m, aL, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(x) <= uint32(b) {
		y = aD
		z = aE
		d = x
		goto F
	}
	aF = 0
	aG = x
	aH = x
	goto H
t:
	aA = k
	goto u
v:
	aB = l
	goto w
x:
	v = k
	goto y
z:
	w = l
	goto A
B:
	T = v
	goto C
D:
	U = v
	goto E
I:
	Fn241(m, 0, aJ, b, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	goto c
V:
	ab = b - d
	if uint32(d) <= uint32(c) {
		goto X
	}
	aQ = e + c<<3
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y
	D = e
	E = d
	p = c + 1
b:
	if E == p {
		goto g
	}
	a2 = ab << 3
	if a2 == 0 {
		goto g
	}
	a3 = 3
	base.MemoryCopy(m, D+p<<(uint(a3)%32), D+E<<(uint(a3)%32), a2)
g:
	a4 = p + ab
	goto f
e:
	aP = aO + aa<<3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aP))) = y
	a4 = aa + 1
	goto f
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = bh
	aa = bi
	goto e
W:
	X = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = aM << 1
	if uint32(W) < uint32(aN) {
		goto Z
	}
	Y = W
aa:
	if uint32(Y) < uint32(X) {
		goto ab
	}
	Z = Y
ac:
	Fn3691(m, g+X, aM, bc, Z, 4, 8)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bd != 1 {
		goto ad
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Y = aN
	goto aa
ab:
	Z = X
	goto ac
ad:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	m.G0 = g + 16
	goto Y
X:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj != b {
		n = e
		A = c
		goto h
	}
	aR = 1
	bk = m.G0
	h = bk - 16
	m.G0 = h
	ac = aR + b
	if uint32(aR) <= uint32(ac) {
		goto ae
	}
	aS = 0
	Fn257(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = d + 1
	B = ab << 3
	bs = base.B2i32(B == 0)
	if B == 0 {
		goto af
	}
	aV = 3
	base.MemoryCopy(m, n+ag<<(uint(aV)%32), n+d<<(uint(aV)%32), B)
af:
	if uint32(d) < uint32(A) {
		goto ag
	}
	aW = n + A<<3
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	D = n
	E = ag
	p = A + 1
	goto b
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = br
	A = bq
	goto h
ae:
	ad = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = aT << 1
	if uint32(ac) < uint32(aU) {
		goto ai
	}
	ae = ac
aj:
	if uint32(ae) < uint32(ad) {
		goto ak
	}
	af = ae
al:
	Fn3691(m, h+ad, aT, bl, af, 4, 8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bm != 1 {
		goto am
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bn, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ae = aU
	goto aj
ak:
	af = ad
	goto al
am:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	m.G0 = h + 16
	goto ah
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt != b+1 {
		o = n
		C = A
		goto i
	}
	bu = m.G0
	i = bu - 16
	m.G0 = i
	ah = b + 2
	if 1 <= uint32(ah) {
		goto an
	}
	aX = 0
	Fn257(m, aX, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = d + 2
	if B == 0 {
		goto ao
	}
	a0 = 3
	base.MemoryCopy(m, o+K<<(uint(a0)%32), o+ag<<(uint(a0)%32), B)
ao:
	if uint32(K) <= uint32(C) {
		D = o
		E = K
		p = C
		goto b
	}
	a1 = o + C<<3
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	D = o
	E = K
	p = C + 1
	goto b
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = bB
	C = bA
	goto i
an:
	ai = 4
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = aY << 1
	if uint32(ah) < uint32(aZ) {
		goto aq
	}
	aj = ah
ar:
	if uint32(aj) < uint32(ai) {
		goto as
	}
	ak = aj
at:
	Fn3691(m, i+ai, aY, bv, ak, 4, 8)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bw != 1 {
		goto au
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aj = aZ
	goto ar
as:
	ak = ai
	goto at
au:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	m.G0 = i + 16
	goto ap
}
func Fn3782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, c, bv, o, D, aa, bw, e, bx, N, E, by, az, ab, bz, aA int32
	var bA, aB, bB, F, bC, ac, bD, p, aC, q, aD, r, aE, ad, bE, aF int32
	var bF, bG, aG, aH, ae, aI, af, f, ag, bH, aJ, bI, O, bJ, bK, s int32
	var G, ah, bL, g, bM, P, H, bN, aK, ai, bO, aL, bP, aM, bQ, Q int32
	var bR, aN, t, aO, u, aP, aj, bS, aQ, bT, bU, aR, aS, ak, aT, al int32
	var h, am, bV, aU, bW, R, bX, bY, v, I, an, bZ, i, b0, S, J int32
	var b1, aV, ao, b2, aW, b3, aX, b4, T, b5, aY, w, aZ, x, a0, ap int32
	var b6, a1, b7, b8, a2, a3, aq, a4, ar, j, as, b9, a5, ca, U, cb int32
	var a6, n, cc, y, K, at, cd, k, ce, V, L, cf, a7, au, cg, a8 int32
	var ch, a9, ci, W, cj, ba, z, bb, A, bc, av, ck, bd, cl, cm, be int32
	var bf, aw, bg, ax, l, ay, cn, bh, co, X, cp, B, Y, Z, cq, cr int32
	var cs, ct, b, cu, bi, cv, cw, cx, cy, bj, cz, cA, cB, bk, cC, cD int32
	var cE, bl, cF, cG, cH, cI, bm, cJ, cK, cL, cM, bn, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, d, cV, cW, bo, bp, bq, cX, C, cY, br, cZ, c0 int32
	var bs int32
	var c1, bt, c2, c3, c4, c5 int64
	bu = m.G0
	c = bu - 48
	m.G0 = c
	bv = m.G0
	o = bv - 16
	m.G0 = o
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(D) {
		goto A
	}
	if e == D {
		goto h
	}
B:
	bC = m.G1
	Fn258(m, aa, D, e, D, bC+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if F != 91 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bD
	p = ac + 80
	aC = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD == r {
		O = aC
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+84))
	bE = Fn3196(m, l1)
	a = m.M
	if bE != 10 {
		goto E
	}
	if ad == -1 {
		goto F
	}
	aF = 1
	aG = aF
	aH = ad + aF
G:
	ae = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ae) {
		goto H
	}
	af = 1
t:
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = aH
	f = af + aD
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto i
	}
	if uint32(f) < uint32(r) {
		goto I
	}
	if f == r {
		goto i
	}
J:
	bJ = m.G1
	Fn258(m, ag, r, f, r, bJ+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == D {
		goto K
	}
	N = aa + e
	E = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if E <= -1 {
		goto L
	}
	F = E & 255
j:
	m.G0 = o + 16
	goto C
A:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aa+e))))
	if bx < -64 {
		goto B
	}
	goto h
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	F = aA<<6 | bB&63 | ab<<18&1835008
	goto j
K:
	bA = m.G2
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(bA+32)<<32 | base.I64_extend_i32_u(o+4)
	aB = m.G1
	Fn217(m, aB+1099, o+8, aB+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	az = by & 63
	ab = E & 31
	if !(4294967263 < uint32(E)) {
		F = ab<<6 | az
		goto j
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	aA = az<<6 | bz&63
	if 4294967280 <= uint32(E) {
		goto M
	}
	F = aA | ab<<12
	goto j
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(bs)
	m.G0 = c + 48
	return
b:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c0
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = c5
	bs = 2
	goto u
d:
	cZ = m.G1
	Fn2784(m, Z, Y, n, B, cZ+535916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bo = 8
	bp = m.G1
	bq = 0
	cX = m.G0
	C = cX - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bp + 211184
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c + bo
	cY = m.G1
	br = cY + 534316
	Fn781(m, bq, C+bo, br, C+12, br, bq, C, bp+535932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if O == 0 {
		goto b
	}
	bK = m.G0
	s = bK - 16
	m.G0 = s
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	if g == 0 {
		goto k
	}
	if uint32(g) < uint32(G) {
		goto O
	}
	if g == G {
		goto k
	}
P:
	bR = m.G1
	Fn258(m, ah, G, g, G, bR+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto N
F:
	bG = m.G1
	Fn247(m, bG+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if aE != -1 {
		aG = aE + 1
		aH = ad
		goto G
	}
	bF = m.G1
	Fn247(m, bF+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if !(2048 <= uint32(ae)) {
		af = 2
		goto t
	}
	if uint32(ae) < 65536 {
		goto Q
	}
	aI = 4
R:
	af = aI
	goto t
Q:
	aI = 3
	goto R
i:
	if f == r {
		O = aC
		goto c
	}
	aJ = 1
	bI = int32(*(*int8)(unsafe.Add(a, uint32(ag+f))))
	if -1 < bI {
		O = aJ
		goto c
	}
	O = aJ
	goto c
I:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ag+f))))
	if bH < -64 {
		goto J
	}
	goto i
S:
	if Q != 58 {
		goto b
	}
	aN = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+80))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO == u {
		R = aN
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+84))
	bS = Fn3196(m, l1)
	a = m.M
	if bS != 10 {
		goto T
	}
	if aj == -1 {
		goto U
	}
	aQ = 1
	aR = aQ
	aS = aj + aQ
V:
	ak = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ak) {
		goto W
	}
	al = 1
v:
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = aS
	h = al + aO
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = h
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto l
	}
	if uint32(h) < uint32(u) {
		goto X
	}
	if h == u {
		goto l
	}
Y:
	bX = m.G1
	Fn258(m, am, u, h, u, bX+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == G {
		goto Z
	}
	P = ah + g
	H = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if H <= -1 {
		goto aa
	}
	Q = H & 255
m:
	m.G0 = s + 16
	goto S
O:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(ah+g))))
	if bM < -64 {
		goto P
	}
	goto k
ab:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	Q = aL<<6 | bQ&63 | ai<<18&1835008
	goto m
Z:
	bP = m.G2
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(bP+32)<<32 | base.I64_extend_i32_u(s+4)
	aM = m.G1
	Fn217(m, aM+1099, s+8, aM+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	aK = bN & 63
	ai = H & 31
	if !(4294967263 < uint32(H)) {
		Q = ai<<6 | aK
		goto m
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	aL = aK<<6 | bO&63
	if 4294967280 <= uint32(H) {
		goto ab
	}
	Q = aL | ai<<12
	goto m
ac:
	if R == 0 {
		goto b
	}
	bY = m.G0
	v = bY - 16
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	if i == 0 {
		goto n
	}
	if uint32(i) < uint32(I) {
		goto ad
	}
	if i == I {
		goto n
	}
ae:
	b5 = m.G1
	Fn258(m, an, I, i, I, b5+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ac
U:
	bU = m.G1
	Fn247(m, bU+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if aP != -1 {
		aR = aP + 1
		aS = aj
		goto V
	}
	bT = m.G1
	Fn247(m, bT+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if !(2048 <= uint32(ak)) {
		al = 2
		goto v
	}
	if uint32(ak) < 65536 {
		goto af
	}
	aT = 4
ag:
	al = aT
	goto v
af:
	aT = 3
	goto ag
l:
	if h == u {
		R = aN
		goto e
	}
	aU = 1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(am+h))))
	if -1 < bW {
		R = aU
		goto e
	}
	R = aU
	goto e
X:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(am+h))))
	if bV < -64 {
		goto Y
	}
	goto l
w:
	n = *(*int32)(unsafe.Add(a, uint32(p)))
ah:
	cc = m.G0
	y = cc - 16
	m.G0 = y
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(cd)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	if k == 0 {
		goto o
	}
	if uint32(k) < uint32(K) {
		goto ai
	}
	if k == K {
		goto o
	}
aj:
	cj = m.G1
	Fn258(m, at, K, k, K, cj+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aY = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+80))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ == x {
		U = aY
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+84))
	b6 = Fn3196(m, l1)
	a = m.M
	if b6 != 10 {
		goto al
	}
	if ap == -1 {
		goto am
	}
	a1 = 1
	a2 = a1
	a3 = ap + a1
an:
	aq = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aq) {
		goto ao
	}
	ar = 1
x:
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = a3
	j = ar + aZ
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = j
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto p
	}
	if uint32(j) < uint32(x) {
		goto ap
	}
	if j == x {
		goto p
	}
aq:
	cb = m.G1
	Fn258(m, as, x, j, x, cb+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if T == 94 {
		goto ak
	}
	a6 = 0
	goto w
n:
	if i == I {
		goto as
	}
	S = an + i
	J = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if J <= -1 {
		goto at
	}
	T = J & 255
q:
	m.G0 = v + 16
	goto ar
ad:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(an+i))))
	if b0 < -64 {
		goto ae
	}
	goto n
au:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	T = aW<<6 | b4&63 | ao<<18&1835008
	goto q
as:
	b3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(b3+32)<<32 | base.I64_extend_i32_u(v+4)
	aX = m.G1
	Fn217(m, aX+1099, v+8, aX+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aV = b1 & 63
	ao = J & 31
	if !(4294967263 < uint32(J)) {
		T = ao<<6 | aV
		goto q
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	aW = aV<<6 | b2&63
	if 4294967280 <= uint32(J) {
		goto au
	}
	T = aW | ao<<12
	goto q
av:
	if U == 0 {
		goto b
	}
	a6 = 1
	goto w
f:
	goto av
am:
	b8 = m.G1
	Fn247(m, b8+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if a0 != -1 {
		a2 = a0 + 1
		a3 = ap
		goto an
	}
	b7 = m.G1
	Fn247(m, b7+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if !(2048 <= uint32(aq)) {
		ar = 2
		goto x
	}
	if uint32(aq) < 65536 {
		goto aw
	}
	a4 = 4
ax:
	ar = a4
	goto x
aw:
	a4 = 3
	goto ax
p:
	if j == x {
		U = aY
		goto f
	}
	a5 = 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(as+j))))
	if -1 < ca {
		U = a5
		goto f
	}
	U = a5
	goto f
ap:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(as+j))))
	if b9 < -64 {
		goto aq
	}
	goto p
y:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == Y {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) < uint32(n) {
		goto d
	}
	if uint32(Y) < uint32(B) {
		goto d
	}
	if n == Y {
		goto ay
	}
	if n == 0 {
		goto az
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(Z+n))))
	if cq < -64 {
		goto d
	}
az:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(Z+B))))
	if cr <= -65 {
		goto d
	}
ay:
	cs = m.G1
	ct = Fn3787(m, l1, cs+211944, 2)
	a = m.M
	if ct == 0 {
		goto b
	}
	b = Z + n
	switch B - n + -4 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		goto b
	}
aD:
	goto y
aE:
	if W == 58 {
		goto y
	}
	ba = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == A {
		X = ba
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)+88))
	av = *(*int32)(unsafe.Add(a, uint32(z)+84))
	ck = Fn3196(m, l1)
	a = m.M
	if ck != 10 {
		goto aF
	}
	if av == -1 {
		goto aG
	}
	bd = 1
	be = bd
	bf = av + bd
aH:
	aw = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aw) {
		goto aI
	}
	ax = 1
z:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bf
	l = ax + bb
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = l
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto r
	}
	if uint32(l) < uint32(A) {
		goto aJ
	}
	if l == A {
		goto r
	}
aK:
	cp = m.G1
	Fn258(m, ay, A, l, A, cp+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == K {
		goto aL
	}
	V = at + k
	L = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if L <= -1 {
		goto aM
	}
	W = L & 255
s:
	m.G0 = y + 16
	goto aE
ai:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(at+k))))
	if ce < -64 {
		goto aj
	}
	goto o
aN:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	W = a8<<6 | ci&63 | au<<18&1835008
	goto s
aL:
	ch = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(ch+32)<<32 | base.I64_extend_i32_u(y+4)
	a9 = m.G1
	Fn217(m, a9+1099, y+8, a9+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	a7 = cf & 63
	au = L & 31
	if !(4294967263 < uint32(L)) {
		W = au<<6 | a7
		goto s
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	a8 = a7<<6 | cg&63
	if 4294967280 <= uint32(L) {
		goto aN
	}
	W = a8 | au<<12
	goto s
aO:
	if X != 0 {
		goto ah
	}
	goto aD
g:
	goto aO
aG:
	cm = m.G1
	Fn247(m, cm+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if bc != -1 {
		be = bc + 1
		bf = av
		goto aH
	}
	cl = m.G1
	Fn247(m, cl+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if !(2048 <= uint32(aw)) {
		ax = 2
		goto z
	}
	if uint32(aw) < 65536 {
		goto aP
	}
	bg = 4
aQ:
	ax = bg
	goto z
aP:
	bg = 3
	goto aQ
r:
	if l == A {
		X = ba
		goto g
	}
	bh = 1
	co = int32(*(*int8)(unsafe.Add(a, uint32(ay+l))))
	if -1 < co {
		X = bh
		goto g
	}
	X = bh
	goto g
aJ:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(ay+l))))
	if cn < -64 {
		goto aK
	}
	goto r
a:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cV
	c2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	cW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cW
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	bs = a6
	goto u
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if cT^1734960248|(cU^29801) != 0 {
		goto b
	}
	d = 13
	goto a
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if cS != 1685221239 {
		goto b
	}
	d = 12
	goto a
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = b + 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cu^1970170977|(cv^109) == 0 {
		d = 0
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cw^1752198241|(cx^97) == 0 {
		d = 1
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = b + 4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cy^1768125281|(cz^105) == 0 {
		d = 2
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cA^1851878498|(cB^107) == 0 {
		d = 3
		goto a
	}
	bk = 4
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b+bk))))
	if cC^1920233059|(cD^108) == 0 {
		d = bk
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = b + 4
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cE^1768384868|(cF^116) == 0 {
		d = 5
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cG^1885434471|(cH^104) == 0 {
		d = 6
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = b + 4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cI^1702326124|(cJ^114) == 0 {
		d = 7
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cK^1852404336|(cL^116) == 0 {
		d = 8
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = b + 4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cM^1668183408|(cN^116) == 0 {
		d = 9
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cO^1667330163|(cP^101) == 0 {
		d = 10
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if cQ^1701867637|(cR^114) != 0 {
		goto b
	}
	d = 11
	goto a
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, c, aP, q, h, C, aQ, aR, aS, u, b, D, ad, E, ae, af int32
	var aT, i, F, ag, ah, aU, ai, aj, G, H, aV, aW, aX, aY, ak, al int32
	var v, I, am, an, aZ, j, J, ao, ap, a0, aq, ar, K, L, a1, a2 int32
	var a3, a4, a5, a6, w, N, a7, O, x, y, z, a8, k, P, as, at int32
	var a9, au, av, Q, R, ba, bb, bc, bd, aw, ax, be, d, r, bf, ay int32
	var S, bg, az, bh, e, s, A, aA, aB, aC, bi, l, t, p, T, B int32
	var bj, bk, aD, n, aE, U, aF, bl, bm, aG, bn, f, bo, aH, bp, g int32
	var V, W, X, bq, aI, br, o, Y, aJ, aK, bs, aL, aM, Z, aa, bt int32
	var bu, bv, bw, bx, by, ab, ac, aN, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK int64
	aO = m.G0
	c = aO - 32
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP != 1 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h != 0 {
		goto m
	}
	u = q
	b = 0
a:
	D = b + (l4 - l3)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = ad - E
	if uint32(D) <= uint32(ae) {
		v = E
		I = ad
		am = ae
		goto e
	}
	af = 1
	aT = m.G0
	i = aT - 16
	m.G0 = i
	F = D + E
	if uint32(D) <= uint32(F) {
		goto n
	}
	ag = 0
	Fn257(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G1
	Fn2784(m, q, C, 0, h, bD+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	u = aS
	b = aR
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(h) < uint32(C) {
		goto o
	}
	if h == C {
		u = q
		b = h
		goto a
	}
	goto f
o:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(q+h))))
	if aQ <= -65 {
		goto f
	}
	u = q
	b = h
	goto a
e:
	if uint32(b) <= uint32(am) {
		goto p
	}
	an = 1
	aZ = m.G0
	j = aZ - 16
	m.G0 = j
	J = b + v
	if uint32(b) <= uint32(J) {
		goto q
	}
	ao = 0
	Fn257(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = al
	I = ak
	am = ak - al
	goto e
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 8
	aj = ah << 1
	if uint32(F) < uint32(aj) {
		goto s
	}
	G = F
t:
	if uint32(G) < uint32(ai) {
		goto u
	}
	H = G
v:
	Fn3910(m, i+4, ah, aU, H, af, af)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aV != 1 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aW, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	G = aj
	goto t
u:
	H = ai
	goto v
w:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aY
	m.G0 = i + 16
	goto r
b:
	y = O + b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	if x != y {
		goto g
	}
	z = 1
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	P = z + x
	if uint32(z) <= uint32(P) {
		goto x
	}
	as = 0
	Fn257(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if b == 0 {
		O = w
		x = N
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, a7+w, u, b)
	O = w
	x = N
	goto b
p:
	if b == 0 {
		O = v
		x = I
		goto b
	}
	w = v
	N = I
	goto h
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = a6
	N = a5
	goto h
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = 8
	ar = ap << 1
	if uint32(J) < uint32(ar) {
		goto z
	}
	K = J
A:
	if uint32(K) < uint32(aq) {
		goto B
	}
	L = K
C:
	Fn3910(m, j+4, ap, a0, L, an, an)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a1 != 1 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = ar
	goto A
B:
	L = aq
	goto C
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a4
	m.G0 = j + 16
	goto y
g:
	aw = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = 35
	*(*uint8)(unsafe.Add(a, uint32(ax+y))) = uint8(be)
	if l3 == l4 {
		A = l3
		goto c
	}
	d = l3
E:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto F
	}
	e = d + 1
	s = r & 255
d:
	if 13 < uint32(s) {
		A = e
		goto c
	}
	if int32(1)<<(uint(s)%32)&9728 == 0 {
		A = e
		goto c
	}
	if e != l4 {
		d = e
		goto E
	}
	A = e
c:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	aA = aw
	aB = ax
G:
	Fn3932(m, c+8, c+16)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC == 0 {
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = bi
	t = aA
	p = aC
	T = aB
I:
	if l == 0 {
		aA = t
		aB = T
		goto G
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.I32_extend8_s(B) <= -1 {
		goto i
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj+476052+int32(uint32(B)>>3)&28)))
	if int32(uint32(bk)>>(uint(B)%32))&1 != 0 {
		goto i
	}
	aD = 1
	n = aD
J:
	if l != n {
		goto K
	}
	g = l
	V = 0
	W = p
	X = aD
j:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) <= uint32(bq-t) {
		ab = t
		ac = T
		goto k
	}
	aI = 1
	br = m.G0
	o = br - 16
	m.G0 = o
	Y = g + t
	if uint32(g) <= uint32(Y) {
		goto L
	}
	aJ = 0
	Fn257(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 8
	av = at << 1
	if uint32(P) < uint32(av) {
		goto N
	}
	Q = P
O:
	if uint32(Q) < uint32(au) {
		goto P
	}
	R = Q
Q:
	Fn3910(m, k+4, at, a9, R, z, z)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ba != 1 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Q = av
	goto O
P:
	R = au
	goto Q
R:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bd
	m.G0 = k + 16
	goto M
F:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ay = bf & 63
	S = r & 31
	if !(4294967263 < uint32(r)) {
		e = d + 2
		s = S<<6 | ay
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	az = ay<<6 | bg&63
	if !(4294967280 <= uint32(r)) {
		e = d + 3
		s = az | S<<12
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	e = d + 4
	s = az<<6 | bh&63 | S<<18&1835008
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bz
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = bH
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bB
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bK
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bC
	m.G0 = c + 32
	return
i:
	aH = 3
	bp = m.G1
	g = aH
	V = l + -1
	W = bp + 203516 + B*aH
	X = p + 1
	goto j
S:
	if uint32(l) <= uint32(n+-1) {
		goto T
	}
	g = n
	V = l - n
	W = p
	X = aE
	goto j
K:
	aE = p + n
	U = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if U <= -1 {
		goto U
	}
	aF = 1
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+476052+int32(uint32(U)>>3)&536870908)))
	if int32(uint32(bm)>>(uint(U)%32))&aF == 0 {
		n = n + aF
		goto J
	}
U:
	goto S
T:
	aG = m.G1
	bn = m.G0
	f = bn - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG + 210882
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG + 525196
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 0 {
		goto V
	}
	base.MemoryCopy(m, ac+ab, W, g)
V:
	aN = ab + g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	l = V
	t = aN
	p = X
	T = ac
	goto I
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = by
	ac = bx
	goto k
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = 8
	aM = aK << 1
	if uint32(Y) < uint32(aM) {
		goto X
	}
	Z = Y
Y:
	if uint32(Z) < uint32(aL) {
		goto Z
	}
	aa = Z
aa:
	Fn3910(m, o+4, aK, bs, aa, aI, aI)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bt != 1 {
		goto ab
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Z = aM
	goto Y
Z:
	aa = aL
	goto aa
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bw
	m.G0 = o + 16
	goto W
}
func Fn3941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, az, b, c, h, d, aA, f, aB, p, q, n, aC, R, e, i int32
	var aD, z, S, aE, aF, T, U, r, s, aG, j, A, V, W, aH, X int32
	var Y, B, C, aI, aJ, aK, aL, aM, aN, D, t, E, aO, Z, u, v int32
	var aP, k, F, aa, ab, aQ, ac, ad, G, H, aR, aS, aT, aU, aV, ae int32
	var aW, I, aX, aY, af, aZ, ag, a0, w, a1, a2, ah, ai, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, aj, ak, al, am, an, o, ao, ap, bb, bc, bd int32
	var aq, x, ar, be, l, J, as, at, bf, au, av, K, L, bg, bh, bi int32
	var bj, bk, y, bl, N, O, bm, bn, bo, bp, bq, P, br, g, aw, ax int32
	var bs, bt, bu int32
	var ay int64
	_ = aB
	Q = 0
	az = m.G0
	b = az - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == Q {
		goto a
	}
	if uint32(d) < uint32(c) {
		goto j
	}
	if c == d {
		goto a
	}
k:
	bu = m.G1
	Fn2784(m, h, c, d, c, bu+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = c - d
	aB = base.B2i32(c == d)
	if c == d {
		q = 1
		goto e
	}
	p = m.Env.Malloc(m, f)
	a = m.M
	if p == 0 {
		goto l
	}
	if f == 0 {
		q = p
		goto e
	}
	base.MemoryCopy(m, p, h+d, f)
	q = p
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(n) <= uint32(c) {
		goto m
	}
	e = c
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto b
	}
	if uint32(i) < uint32(e) {
		goto o
	}
	if e == i {
		goto b
	}
p:
	bt = m.G1
	Fn2784(m, h, e, i, e, bt+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(h+d))))
	if aA < -64 {
		goto k
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	e = n
	goto n
l:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if n == 0 {
		goto c
	}
	if uint32(c) <= uint32(n) {
		goto c
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if -65 < aC {
		goto c
	}
	R = m.G1
	Fn217(m, R+475900, 97, R+596568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = l0 + 16
	if uint32(e-i) < 3 {
		goto q
	}
	S = h + i
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if (aE^12090|(aF^47))&65535 == 0 {
		af = Q
		goto f
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T != e {
		D = h
		t = T
		goto g
	}
	U = 16
	r = l0 + U
	s = 1
	aG = m.G0
	j = aG - U
	m.G0 = j
	A = s + e
	if uint32(s) <= uint32(A) {
		goto r
	}
	V = 0
	Fn257(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(h+i))))
	if aD < -64 {
		goto p
	}
	goto b
f:
	aZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aZ+433)<<32 | base.I64_extend_i32_u(l1)
	ag = m.G1
	a0 = Fn421(m, z, ag+596872, ag+3861, b)
	a = m.M
	if a0 != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = a2
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch a3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+3))
	if a9 < 1 {
		aj = w
		goto v
	}
	m.Env.Free(m, ai)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = ba
v:
	ak = base.B2i32(ah != 0)
	al = aj
	am = z
w:
	an = ak
	o = al
	ao = am
	ap = af
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+53)) = ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(an)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ai
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) <= uint32(bd-o) {
		goto y
	}
	aq = 16
	x = l0 + aq
	ar = 1
	be = m.G0
	l = be - aq
	m.G0 = l
	J = f + o
	if uint32(f) <= uint32(J) {
		goto z
	}
	as = 0
	Fn257(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	aO = 47
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(aO)
	if t != E {
		ae = D
		goto h
	}
	Z = 16
	u = l0 + Z
	v = 1
	aP = m.G0
	k = aP - Z
	m.G0 = k
	F = v + t
	if uint32(v) <= uint32(F) {
		goto A
	}
	aa = 0
	Fn257(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = aN
	t = aM
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	X = 8
	Y = W << 1
	if uint32(A) < uint32(Y) {
		goto C
	}
	B = A
D:
	if uint32(B) < uint32(X) {
		goto E
	}
	C = B
F:
	Fn3910(m, j+4, W, aH, C, s, s)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI != 1 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	B = Y
	goto D
E:
	C = X
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	m.G0 = j + 16
	goto B
h:
	aW = 47
	*(*uint8)(unsafe.Add(a, uint32(ae+E))) = uint8(aW)
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + I
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX + I
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aY + I
	af = t
	goto f
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = aV
	goto h
A:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ac = 8
	ad = ab << 1
	if uint32(F) < uint32(ad) {
		goto I
	}
	G = F
J:
	if uint32(G) < uint32(ac) {
		goto K
	}
	H = G
L:
	Fn3910(m, k+4, ab, aQ, H, v, v)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aR != 1 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	G = ad
	goto J
K:
	H = ac
	goto L
M:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aU
	m.G0 = k + 16
	goto H
s:
	P = m.G1
	br = m.G0
	g = br - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 475794
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P + 596232
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 15
	aw = m.G2
	ay = 32
	ax = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aw+28)<<(uint(ay)%64) | base.I64_extend_i32_u(g+ax)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(aw+ax)<<(uint(ay)%64) | base.I64_extend_i32_u(g)
	bs = m.G1
	Fn217(m, bs+3518, g+16, P+596584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	an = 3
	o = w
	ao = a8
	ap = a5
	goto x
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = 2
	al = w
	am = a4
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N + f
	O = o - d
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O + bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn != 1 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + bo
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp != 1 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + bq
O:
	if c == d {
		goto P
	}
	m.Env.Free(m, q)
	a = m.M
P:
	m.G0 = b + 16
	return
i:
	if f == 0 {
		N = y
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, bl+y, q, f)
	N = y
	goto d
y:
	if c == d {
		N = o
		goto d
	}
	y = o
	goto i
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = bk
	goto i
z:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	au = 8
	av = at << 1
	if uint32(J) < uint32(av) {
		goto R
	}
	K = J
S:
	if uint32(K) < uint32(au) {
		goto T
	}
	L = K
U:
	Fn3910(m, l+4, at, bf, L, ar, ar)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bg != 1 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	K = av
	goto S
T:
	L = au
	goto U
V:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bj
	m.G0 = l + 16
	goto Q
}
